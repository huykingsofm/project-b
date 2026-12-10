package engine

import (
	"fmt"
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/runtime/router"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// takenMessage is a message that an engine took, with the tick at which it took it.
type takenMessage struct {
	tick   uint64
	sender sim.StateID
	seq    uint64
}

// peer is what every engine has to talk to the other engines and to its cluster: its address and
// channels, the router it sends through, what it reads of the others, the bouncer that runs what a
// message says a failed delivery means, the numbers and acks that keep a message from being lost
// or taken twice, and the requests it hands to its cluster until they are answered. What it takes
// and what comes back is written to the event log of the engine, which the engine gives it with
// each call that writes to it.
type peer struct {
	// the configuration that the engine reads until the copy of the coordinator engine is in the
	// stable view: the one the cluster started with
	startConfig config.ReadOnlySnapshot

	// who the engine is, and what a checkpoint holds of its peer
	me   sim.StateID
	data peerData

	// the message router, the bouncer of what comes back, the channel the engine reads (the router
	// holds the other end), and what the engine reads of the other engines, kept for the tick
	messageRouter router.MessageRouter
	bounce        bouncer
	in            router.IncomingChannel
	view          *stable.View

	// the end of the channel that the router holds, and whether the engine gave it to the router:
	// an engine that a request made joins when the engine that asked took the response
	outgoing router.OutgoingChannel
	joined   bool

	// the acks of messages: what this engine took in ticks that are not safe yet, in order (the
	// number of each is acked to its sender when its tick is safe), and the board where the
	// receivers say what they hold safe; nil board for an engine that holds nothing for an ack
	takenMessages []takenMessage
	ackBoard      *stable.AckBoard

	// the requests of its actions to make and to end engines, published to the cluster, and
	// whether those that wait were published once since the engine was made
	directives        router.EngineDirectives
	requestsPublished bool
}

// newPeer makes the peer of the engine with the ID, which reads the other engines through the view.
// Its channel is not known to the router until the engine joins it (joinMessageRouter).
func newPeer(
	me sim.StateID, messages router.MessageRouter, view *stable.View, backlogWarnAt int,
	acks *stable.AckBoard, directives router.EngineDirectives,
) peer {
	in, outgoing := router.NewChannel(me, backlogWarnAt)
	return peer{
		me: me, messageRouter: messages, in: in, view: view, ackBoard: acks, directives: directives,
		outgoing: outgoing,
	}
}

// joinMessageRouter makes the engine reachable: the router knows its channel. It does nothing for
// an
// engine that joined already.
func (peer *peer) joinMessageRouter() {
	if peer.joined {
		return
	}
	peer.messageRouter.Register(peer.outgoing)
	peer.joined = true
}

// sendToUnsettled keeps a message that is to be sent again with the unsettled messages, to be sent
// at the next flush. The bouncer gives the messages it is asked to resend to it.
func (peer *peer) sendToUnsettled(message sim.Message) {
	peer.data.unsettledMessages.AddUnsent(message)
}

// publishDirectives numbers the requests that the actions of the tick made, with the tick they
// were made at, keeps them until the cluster answers, and publishes them. At its first tick the
// engine publishes the ones that waited already, which an engine made again from a checkpoint
// still holds: what the router held of them was lost with the cluster that stopped.
func (peer *peer) publishDirectives(tick uint64, made []sim.DirectiveRequest) {
	var fresh []sim.DirectiveRequest
	for _, request := range made {
		peer.data.lastDirectiveRequestID++
		request.ID, request.Tick = peer.data.lastDirectiveRequestID, tick
		peer.data.pendingDirectiveRequests = append(peer.data.pendingDirectiveRequests, request)
		fresh = append(fresh, request)
	}
	requests := fresh
	if !peer.requestsPublished {
		requests, peer.requestsPublished = peer.data.pendingDirectiveRequests, true
	}
	for _, request := range requests {
		peer.directives.PublishRequest(router.PublishedDirectiveRequest{From: peer.me,
			Request: request})
	}
}

// configSnapshot is the configuration that this tick reads, from the copy of the coordinator engine
// in
// the stable view: the first read of the tick is the one the event log records.
func (peer *peer) configSnapshot() config.ReadOnlySnapshot {
	if st, err := peer.view.Read(sim.CoordinatorStateID); err == nil {
		if cs, ok := st.(*sim.CoordinatorState); ok {
			return cs.Snapshot()
		}
	}
	return peer.startConfig
}

// handleReturnedMessages takes what came back undelivered since the last tick and runs what each
// says to do. A message that came back is settled: it is no longer one that waits for an ack, so it
// is not sent again (which would run what it says to do a second time).
func (peer *peer) handleReturnedMessages(tick uint64, rpl eventlog.Log) {
	configuration := peer.configSnapshot()
	returned := peer.in.Back.TakeNow()
	for _, r := range returned {
		header := r.Message.Head()
		rpl.Append(peer.me, tick, eventlog.Returned{Header: header, Reason: r.Reason})
		peer.data.unsettledMessages.ForgetSent(header.Seq)
		peer.bounce.handle(configuration, r.Message, r.Reason)
	}
	peer.in.Back.Recycle(returned)
}

// receivedMessages takes the messages that other engines sent since the last tick, in the order
// they arrived, and writes each to the event log. A message is shared with its sender, which keeps
// it until it is acked: nothing that runs changes it.
func (peer *peer) receivedMessages(tick uint64, rpl eventlog.Log) []sim.Message {
	var messages []sim.Message
	arrived := peer.in.In.TakeNow()
	for _, m := range arrived {
		if peer.seenBefore(m.Head()) {
			continue
		}
		rpl.Append(peer.me, tick, eventlog.Inbound{Message: m})
		if h := m.Head(); h.Seq != 0 {
			peer.takenMessages = append(
				peer.takenMessages, takenMessage{tick: tick, sender: h.From, seq: h.Seq},
			)
		}
		messages = append(messages, m)
	}
	peer.in.In.Recycle(arrived)
	return messages
}

// seenBefore reports whether a message with this header, or a later one of the same sender, was
// already taken, and keeps the header. A sender numbers its messages one after another and the
// queue of an engine keeps their order, so a number that is not larger than the last taken is a
// second copy of a message (a message that was sent again after a restart), and it is dropped. A
// message that was not numbered (Seq 0) is never a copy.
func (peer *peer) seenBefore(header sim.Header) bool {
	if header.Seq == 0 {
		return false
	}
	if last, _ := peer.data.lastRecvSeq.Get(header.From); header.Seq <= last {
		// a sender sends a message again until it is acked, so a copy is what to expect
		logging.Debug(
			"message dropped: it was already taken", "from", header.From, "seq", header.Seq,
			"engine",
			peer.me,
		)
		return true
	}
	peer.data.lastRecvSeq.Set(header.From, header.Seq)
	return false
}

// receivedActions returns the actions of the messages that were sent to an engine whose state is of
// type S, in the order they arrived.
func (peer *peer) receivedActions[S sim.State](tick uint64, rpl eventlog.Log) []sim.Action[S] {
	var out []sim.Action[S]
	for _, m := range peer.receivedMessages(tick, rpl) {
		if typed, ok := m.(*sim.ActionMessage[S]); ok {
			out = append(out, typed.Actions...)
		}
	}
	return out
}

// flushUnsettledMessages sends what the engine wants to send: first, again and with the number they
// have, the messages that went and have not been acked for a while, then the messages that earlier
// failures made necessary, then what the actions of this tick put in the outbox. The old ones go
// first so that the numbers of a sender reach its receiver in order, as the receiver lets go of a
// number that is not above the last it took: a message that goes again after a restore, with an
// older number than the new ones, would be taken for one it had. A message that cannot be
// delivered is handled at once, and the event log records that it came back, at the tick of the
// send. The tick lets go of the acked messages before it calls this.
func (peer *peer) flushUnsettledMessages(tick uint64, fresh []sim.Message, rpl eventlog.Log) {
	configuration := peer.configSnapshot()
	peer.resendUnackedMessages(tick)
	for _, m := range append(peer.data.unsettledMessages.TakeUnsent(), fresh...) {
		peer.data.sentSeq++
		m = m.Stamp(sim.Header{From: peer.me, Seq: peer.data.sentSeq, Tick: tick})
		reason, ok := peer.messageRouter.Deliver(m)
		if !ok {
			rpl.Append(peer.me, tick, eventlog.Returned{Header: m.Head(), Reason: reason})
			peer.bounce.handle(configuration, m, reason)
			continue
		}
		// a message that is not acked is not held: nothing would ever let it go
		if peer.ackBoard != nil {
			peer.data.unsettledMessages.MarkSent(m, tick, configuration)
		}
	}
}

// releaseAckedMessages lets go of the messages that their receivers say they hold safe.
func (peer *peer) releaseAckedMessages() {
	if peer.ackBoard == nil {
		return
	}
	for _, receiver := range peer.data.unsettledMessages.Receivers() {
		peer.data.unsettledMessages.Ack(receiver, peer.ackBoard.Acked(receiver, peer.me))
	}
}

// resendUnackedMessages sends the messages that went and whose ack is late. One whose receiver is
// gone comes back to this engine as a message that could not be delivered, and is let go of: the
// same way as when the receiver is retired while the message waits in its queue.
func (peer *peer) resendUnackedMessages(tick uint64) {
	configuration := peer.configSnapshot()
	var gone []int
	for _, i := range peer.data.unsettledMessages.Due(tick) {
		m := peer.data.unsettledMessages.Message(i)
		if reason, ok := peer.messageRouter.Deliver(m); !ok &&
			reason == sim.DeliveryFailureRetired {
			peer.messageRouter.Return(m, reason)
			gone = append(gone, i)
			continue
		}
		// delivered, or full or not started: it waits again
		peer.data.unsettledMessages.Reschedule(i, tick, configuration)
	}
	peer.data.unsettledMessages.Remove(gone)
}

// publishMessageAcks says to each sender the number up to which this engine holds its messages
// safe: the
// ticks up to what the event log says is safe are no longer lost to a crash. A log that records
// nothing says every tick is. The engine calls it at the end of each tick.
func (peer *peer) publishMessageAcks(rpl eventlog.Log) {
	if peer.ackBoard == nil || len(peer.takenMessages) == 0 {
		return
	}
	safe := rpl.Safe(peer.me)
	n := 0
	for n < len(peer.takenMessages) && peer.takenMessages[n].tick <= safe {
		m := peer.takenMessages[n]
		peer.ackBoard.Raise(peer.me, m.sender, m.seq)
		n++
	}
	peer.takenMessages = append(peer.takenMessages[:0], peer.takenMessages[n:]...)
}

// stopListening is what an engine does when it stops and goes on after a restart: it takes back
// what it published to the directive router and sends nothing again. Nothing is given back to the
// senders: what waits in its channel is lost with the process, and each sender holds the messages
// it sent until they are acked, in its checkpoint, so it sends them again.
func (peer *peer) stopListening() {
	peer.directives.Leave(peer.me)
	peer.bounce.Stop()
}

// leaveRoutersForGood makes the engine unreachable and gives back what is waiting in its
// channels, each message once, as retired. It is what the end of an engine does when it retires:
// whether anything else is written, and whether what it published goes, is for the caller.
func (peer *peer) leaveRoutersForGood() {
	peer.messageRouter.MarkRetired(peer.me)
	peer.directives.Leave(peer.me)
	peer.bounce.Stop()
	// a message that its sender sent again while it waited is in the channel more than once: it
	// comes back once, as it is one message
	type messageKey struct {
		from sim.StateID
		seq  uint64
	}
	returned := map[messageKey]bool{}
	peer.in.Close()
	for _, m := range peer.in.In.TakeNow() {
		header := m.Head()
		key := messageKey{header.From, header.Seq}
		if header.Seq != 0 && returned[key] {
			continue
		}
		returned[key] = true
		peer.messageRouter.Return(m, sim.DeliveryFailureRetired)
	}
}

// restoreFrom gives the peer what a checkpoint says. It cannot fail: all of it was read and checked
// before the engine was made.
func (peer *peer) restoreFrom(data peerData) {
	peer.data = data
	if peer.ackBoard == nil {
		return
	}
	// what the checkpoint says it took is in a place that no crash takes back: the state was
	// restored from it
	for sender, seq := range peer.data.lastRecvSeq.All() {
		peer.ackBoard.Raise(peer.me, sender, seq)
	}
}

// peerData is what a peer knows of the messages of its engine, and what a checkpoint writes of the
// peer: the rest of a peer is where it is, which a checkpoint does not carry.
type peerData struct {
	// the messages it sent: the number of the last, and what it has sent or is to send, until it
	// is acked as safe
	sentSeq           uint64
	unsettledMessages unsettledMessages

	// the last Seq taken from each sender, in the order the senders were first taken from
	lastRecvSeq stablemap.Map[sim.StateID, uint64]

	// the requests to its cluster: the number of the last, and those that have no answer yet, in
	// the order they were made (the engine hands them to its cluster again until the answer is
	// taken)
	lastDirectiveRequestID   uint64
	pendingDirectiveRequests []sim.DirectiveRequest
}

// decodePeerData reads what Encode wrote.
func decodePeerData(
	codecs *sim.Codecs, reader *binary.Reader, version codec.Version,
) (peerData, error) {
	d := peerData{sentSeq: reader.Uvarint()}
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return peerData{}, err
	}
	if n > uint64(reader.Left()) { // a sender takes at least one byte
		return peerData{}, fmt.Errorf("%w: %d senders", binary.ErrShort, n)
	}
	for range n {
		sender := reader.Uint[sim.StateID]()
		if d.lastRecvSeq.Has(sender) {
			return peerData{}, fmt.Errorf("%w: the sender %d is twice", binary.ErrBadValue, sender)
		}
		d.lastRecvSeq.Set(sender, reader.Uvarint())
	}
	var err error
	if d.unsettledMessages, err = decodeUnsettledMessages(codecs, reader, version); err != nil {
		return peerData{}, err
	}
	d.lastDirectiveRequestID = reader.Uvarint()
	pending := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return peerData{}, err
	}
	if pending > uint64(reader.Left()) { // a request takes at least one byte
		return peerData{}, fmt.Errorf("%w: %d requests", binary.ErrShort, pending)
	}
	for range pending {
		request, err := codecs.DecodeDirectiveRequest(reader, version)
		if err != nil {
			return peerData{}, err
		}
		d.pendingDirectiveRequests = append(d.pendingDirectiveRequests, request)
	}
	return d, reader.Err()
}

// Clone returns a copy that shares nothing with what the peer knows: each unsettled message is
// copied with its Clone.
func (d *peerData) Clone() peerData {
	return peerData{
		sentSeq:                  d.sentSeq,
		lastRecvSeq:              d.lastRecvSeq.Clone(),
		unsettledMessages:        d.unsettledMessages.Clone(),
		lastDirectiveRequestID:   d.lastDirectiveRequestID,
		pendingDirectiveRequests: slices.Clone(d.pendingDirectiveRequests),
	}
}

// Encode writes what the peer knows: the number of the last message of its engine, the last that
// it took from each sender in the order the peer keeps them, and its unsettled messages: the
// messages that are to go and the ones that went and were not acked, and its requests to the
// cluster that have no answer.
func (peerData *peerData) Encode(writer *binary.Writer) error {
	writer.Uvarint(peerData.sentSeq)
	writer.Uvarint(uint64(peerData.lastRecvSeq.Len()))
	for sender, seq := range peerData.lastRecvSeq.All() {
		writer.Uvarint(uint64(sender))
		writer.Uvarint(seq)
	}
	if err := peerData.unsettledMessages.Encode(writer); err != nil {
		return err
	}
	writer.Uvarint(peerData.lastDirectiveRequestID)
	writer.Uvarint(uint64(len(peerData.pendingDirectiveRequests)))
	for _, request := range peerData.pendingDirectiveRequests {
		if err := sim.EncodeDirectiveRequest(writer, request); err != nil {
			return err
		}
	}
	return nil
}

// Hash adds what the peer knows to a hash, as the bytes that a checkpoint
// writes for it, so that the hash covers exactly what the checkpoint carries, but for the messages
// that went and were not acked: when a message is acked depends on when the log of its receiver
// is synced, which a replay does not repeat. It returns the error of a peer that cannot be written,
// after it adds a mark of that to the hash, so the hash still tells it from another.
func (peerData *peerData) Hash(hasher *sim.Hasher) error {
	held := *peerData
	held.unsettledMessages = held.unsettledMessages.withoutSent()
	var w binary.Writer
	if err := held.Encode(&w); err != nil {
		hasher.String("a peer that cannot be written")
		return err
	}
	hasher.Bytes(w.B)
	return nil
}
