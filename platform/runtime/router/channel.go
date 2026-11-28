package router

import (
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/channels"
	"github.com/huykingsofm/project-b/shared/logging"
)

// defaultBacklogWarnAt is how many messages may wait for an engine before it is logged, when the
// cluster does not say.
const defaultBacklogWarnAt = 4096

// backlogWarnEvery is how often at most it is logged that many messages wait for an engine.
const backlogWarnEvery = 10 * time.Second

// ReturnedMessage is a message that came back to its sender because it could not be delivered.
type ReturnedMessage struct {
	Message sim.Message
	Reason  sim.DeliveryFailure
}

// IncomingChannel is the receiving end of the two queues of an engine: In for the messages that
// other engines send it, and Back for the messages of its own that came back undelivered. Neither
// has a limit. Only the engine itself holds it, and it only takes from it.
type IncomingChannel struct {
	In   *channels.Unbounded[sim.Message]
	Back *channels.Unbounded[ReturnedMessage]
}

// NewChannel makes the two queues of an engine, and returns the end that the engine reads and the
// end that is given to the router. It is logged when more than warnAbove messages wait in In (4096
// when it is not above 0).
func NewChannel(id sim.StateID, warnAbove int) (IncomingChannel, OutgoingChannel) {
	if warnAbove <= 0 {
		warnAbove = defaultBacklogWarnAt
	}
	in, back := channels.NewUnbounded[sim.Message](), channels.NewUnbounded[ReturnedMessage]()
	in.WarnAbove(warnAbove, backlogWarnEvery, func(waiting int) {
		logging.Warn(
			"the messages that wait for an engine are many", "engine", id, "waiting", waiting,
		)
	})
	return IncomingChannel{In: in, Back: back}, OutgoingChannel{id: id, in: in, back: back}
}

// Close ends the two queues: what was sent stays to be taken, and a later send is refused. The
// engine does it when it retires.
func (c IncomingChannel) Close() {
	c.In.Close()
	c.Back.Close()
}

// OutgoingChannel is the sending end of the same two queues. The router holds it, to carry
// messages to the engine: it never waits, and it is refused only when the engine has retired.
type OutgoingChannel struct {
	id   sim.StateID
	in   *channels.Unbounded[sim.Message]
	back *channels.Unbounded[ReturnedMessage]
}

// StateID returns the ID of the engine that the channel leads to.
func (o OutgoingChannel) StateID() sim.StateID { return o.id }

// Waiting is how many messages wait for the engine to take them.
func (o OutgoingChannel) Waiting() int { return o.in.Backlog() }

// Send puts a message in the In queue of the engine. It reports false when the engine has retired.
func (o OutgoingChannel) Send(m sim.Message) bool { return o.in.Send(m) }

// SendBack puts a returned message in the Back queue of the engine. It reports false when the
// engine has retired.
func (o OutgoingChannel) SendBack(r ReturnedMessage) bool { return o.back.Send(r) }
