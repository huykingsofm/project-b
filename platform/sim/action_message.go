package sim

import "github.com/huykingsofm/project-b/shared/codec/binary"

// NewActionMessage makes a message for the engine with the ID, which has a state of type S.
func NewActionMessage[S State](to StateID, onFail OnFail, actions ...Action[S]) Message {
	return newActionMessage(to, onFail, actions)
}

// ActionMessage is a list of actions for one engine, whose state is of type S, that are put in its
// plan together, with what a failed delivery means. A message is delivered whole or bounced whole.
type ActionMessage[S State] struct {
	Header   Header
	To       StateID
	Actions  []Action[S]
	onFail   OnFail
	attempts int
}

func newActionMessage[S State](
	to StateID, onFail OnFail, actions []Action[S],
) *ActionMessage[S] {
	return &ActionMessage[S]{To: to, Actions: actions, onFail: onFail}
}

// Dest, Head, OnFail and Attempts make an ActionMessage a Message.
func (actionMessage *ActionMessage[S]) Dest() StateID { return actionMessage.To }

func (actionMessage *ActionMessage[S]) Head() Header { return actionMessage.Header }

func (actionMessage *ActionMessage[S]) OnFail() OnFail { return actionMessage.onFail }

func (actionMessage *ActionMessage[S]) Attempts() int { return actionMessage.attempts }

// Stamp returns a copy that carries the header.
func (actionMessage *ActionMessage[S]) Stamp(header Header) Message {
	c := *actionMessage
	c.Header = header
	return &c
}

// Clone returns a copy that shares nothing with the message: each action and the OnFail are copied
// with their Clone.
func (actionMessage *ActionMessage[S]) Clone() Message {
	c := *actionMessage
	c.Actions = make([]Action[S], len(actionMessage.Actions))
	for i, a := range actionMessage.Actions {
		c.Actions[i] = a.Clone()
	}
	if actionMessage.onFail != nil {
		c.onFail = actionMessage.onFail.Clone()
	}
	return &c
}

// Again returns a copy for one more attempt.
func (actionMessage *ActionMessage[S]) Again() Message {
	c := *actionMessage
	c.attempts++
	return &c
}

// Redirected returns a copy for another engine.
func (actionMessage *ActionMessage[S]) Redirected(to StateID) Message {
	c := *actionMessage
	c.To = to
	return &c
}

// Encode writes the message whole: where it goes (its ID says the type of state it is for), who
// sent it, how many times it was tried, its OnFail and its actions.
func (actionMessage *ActionMessage[S]) Encode(writer *binary.Writer) error {
	start := len(writer.B)
	writer.Uvarint(uint64(actionMessage.To))
	actionMessage.Header.Encode(writer)
	writer.Uvarint(uint64(actionMessage.attempts))
	if err := EncodeOnFail(writer, actionMessage.onFail); err != nil {
		writer.B = writer.B[:start]
		return err
	}
	writer.Uvarint(uint64(len(actionMessage.Actions)))
	for _, a := range actionMessage.Actions {
		if err := EncodeAction(writer, a); err != nil {
			writer.B = writer.B[:start]
			return err
		}
	}
	return nil
}

var _ Message = (*ActionMessage[State])(nil)
