package engine

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// How long a message that was sent waits for its ack before it is sent again: the first time, then
// longer by the step each time, up to the most, all in ticks of the sender. The receiver drops a
// message it has taken, so a second copy costs a channel slot and nothing else; the numbers are
// those of an ack that comes within a sync of the log of the receiver, which is a second or so.
var (
	unsettledResendFirst = config.NewVar[int](
		"unsettled_messages.resend_first_ticks", config.Range(1, 1000000),
	)
	unsettledResendStep = config.NewVar[int](
		"unsettled_messages.resend_step_ticks", config.Range(1, 1000000),
	)
	unsettledResendMost = config.NewVar[int](
		"unsettled_messages.resend_most_ticks", config.Range(1, 1000000),
	)
)

// sentMessage is a message that went into the channel of its receiver and has not been acked yet.
type sentMessage struct {
	message sim.Message
	due     uint64 // the tick at which it is sent again
	wait    uint64 // how long it waited for the last time
}

// unsettledMessages holds what an engine has sent or is to send, for as long as it can be lost: the
// messages that are to go (a message that its OnFail sends again, which gets a new number when it
// goes) and the messages that went and have not been acked as safe (each is sent again, with the
// number it has, until the receiver has it in a place that no crash takes back). Both are in a
// checkpoint. Only the goroutine of the engine uses it.
type unsettledMessages struct {
	unsent []sim.Message
	sent   []sentMessage // in the order they were sent, which is the order of their numbers
}

// decodeUnsettledMessages reads what Encode wrote with the sent messages.
func decodeUnsettledMessages(
	codecs *sim.Codecs, reader *binary.Reader, version codec.Version,
) (unsettledMessages, error) {
	var u unsettledMessages
	for _, what := range []string{"that is to go", "that went and was not acked"} {
		n := reader.Uvarint()
		if err := reader.Err(); err != nil {
			return unsettledMessages{}, err
		}
		if n > uint64(reader.Left()) { // a message takes at least one byte
			return unsettledMessages{}, fmt.Errorf("%w: %d messages", binary.ErrShort, n)
		}
		messages := make([]sim.Message, 0, n)
		for range n {
			m, err := codecs.DecodeMessage(reader, version)
			if err != nil {
				return unsettledMessages{}, fmt.Errorf("a message %s: %w", what, err)
			}
			messages = append(messages, m)
		}
		if what == "that is to go" {
			u.SetUnsent(messages)
		} else {
			u.SetSent(messages)
		}
	}
	return u, reader.Err()
}

// Clone returns a copy that shares nothing with the messages it holds: each is copied with its
// Clone.
func (u *unsettledMessages) Clone() unsettledMessages {
	c := unsettledMessages{
		unsent: make([]sim.Message, len(u.unsent)), sent: make([]sentMessage, len(u.sent)),
	}
	for i, m := range u.unsent {
		c.unsent[i] = m.Clone()
	}
	for i, s := range u.sent {
		s.message = s.message.Clone()
		c.sent[i] = s
	}
	return c
}

// AddUnsent puts a message that is to go at the next flush.
func (unsettledMessages *unsettledMessages) AddUnsent(message sim.Message) {
	unsettledMessages.unsent = append(unsettledMessages.unsent, message)
}

// SetUnsent sets the messages that are to go, as a checkpoint says.
func (unsettledMessages *unsettledMessages) SetUnsent(messages []sim.Message) {
	unsettledMessages.unsent = messages
}

// TakeUnsent returns the messages that are to go and forgets them.
func (unsettledMessages *unsettledMessages) TakeUnsent() []sim.Message {
	out := unsettledMessages.unsent
	unsettledMessages.unsent = nil
	return out
}

// Sent is the messages that went and have not been acked, in the order they went.
func (unsettledMessages *unsettledMessages) Sent() []sim.Message {
	out := make([]sim.Message, len(unsettledMessages.sent))
	for i, s := range unsettledMessages.sent {
		out[i] = s.message
	}
	return out
}

// SetSent sets the messages that went and have not been acked, as a checkpoint says: each is sent
// again at the next flush.
func (unsettledMessages *unsettledMessages) SetSent(messages []sim.Message) {
	unsettledMessages.sent = make([]sentMessage, len(messages))
	for i, m := range messages {
		unsettledMessages.sent[i] = sentMessage{message: m}
	}
}

// Len is how many messages it holds.
func (unsettledMessages *unsettledMessages) Len() int {
	return len(unsettledMessages.unsent) + len(unsettledMessages.sent)
}

// MarkSent says that a message went into the channel of its receiver at a tick.
func (unsettledMessages *unsettledMessages) MarkSent(message sim.Message, tick uint64,
	configuration config.ReadOnlySnapshot) {
	wait := uint64(unsettledResendFirst.Get(configuration))
	unsettledMessages.sent = append(unsettledMessages.sent,
		sentMessage{message: message, due: tick + wait, wait: wait})
}

// Due returns the indexes of the messages that are to be sent again at the tick, in order.
func (unsettledMessages *unsettledMessages) Due(tick uint64) []int {
	var due []int
	for i, s := range unsettledMessages.sent {
		if s.due <= tick {
			due = append(due, i)
		}
	}
	return due
}

// ForgetSent forgets the message that went with the number, if it is still held: it came back
// undelivered, so it is settled and no longer waits for an ack.
func (unsettledMessages *unsettledMessages) ForgetSent(seq uint64) {
	kept := unsettledMessages.sent[:0]
	for _, s := range unsettledMessages.sent {
		if s.message.Head().Seq != seq {
			kept = append(kept, s)
		}
	}
	clear(unsettledMessages.sent[len(kept):])
	unsettledMessages.sent = kept
}

// Message is the message that went, by its index.
func (unsettledMessages *unsettledMessages) Message(i int) sim.Message {
	return unsettledMessages.sent[i].message
}

// Reschedule says that the message at the index was sent again at the tick: the next time it waits
// the step longer, up to the most.
func (unsettledMessages *unsettledMessages) Reschedule(i int, tick uint64,
	configuration config.ReadOnlySnapshot) {
	s := &unsettledMessages.sent[i]
	s.wait = min(s.wait+uint64(unsettledResendStep.Get(configuration)),
		uint64(unsettledResendMost.Get(configuration)))
	s.due = tick + s.wait
}

// Remove forgets the messages at the indexes, which Due returned, in order.
func (unsettledMessages *unsettledMessages) Remove(indexes []int) {
	if len(indexes) == 0 {
		return
	}
	kept := unsettledMessages.sent[:0]
	next := 0
	for i, s := range unsettledMessages.sent {
		if next < len(indexes) && indexes[next] == i {
			next++
			continue
		}
		kept = append(kept, s)
	}
	clear(unsettledMessages.sent[len(kept):])
	unsettledMessages.sent = kept
}

// Ack forgets the messages for a receiver that have a number up to the one given: the receiver has
// them in a place that no crash takes back.
func (unsettledMessages *unsettledMessages) Ack(receiver sim.StateID, upTo uint64) {
	kept := unsettledMessages.sent[:0]
	for _, s := range unsettledMessages.sent {
		if s.message.Dest() == receiver && s.message.Head().Seq <= upTo {
			continue
		}
		kept = append(kept, s)
	}
	clear(unsettledMessages.sent[len(kept):])
	unsettledMessages.sent = kept
}

// Receivers is the receivers that have a message that was not acked, each once, in order.
func (unsettledMessages *unsettledMessages) Receivers() []sim.StateID {
	var out []sim.StateID
	seen := map[sim.StateID]bool{}
	for _, s := range unsettledMessages.sent {
		if d := s.message.Dest(); !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

// Encode writes the messages that are to go, and then the ones that went and were not acked, each
// whole. What it waits for each is not written: after a restore every one is sent again.
func (unsettledMessages *unsettledMessages) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(len(unsettledMessages.unsent)))
	for _, m := range unsettledMessages.unsent {
		if err := sim.EncodeMessage(writer, m); err != nil {
			return fmt.Errorf("a message that is to go: %w", err)
		}
	}
	writer.Uvarint(uint64(len(unsettledMessages.sent)))
	for _, s := range unsettledMessages.sent {
		if err := sim.EncodeMessage(writer, s.message); err != nil {
			return fmt.Errorf("a message that went and was not acked: %w", err)
		}
	}
	return nil
}

// withoutSent is a copy that holds the messages that are to go and none of those that went. It
// shares the messages with the original.
func (u *unsettledMessages) withoutSent() unsettledMessages {
	c := *u
	c.sent = nil
	return c
}
