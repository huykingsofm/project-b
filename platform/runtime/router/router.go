package router

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"maps"
	"sync"
	"sync/atomic"

	"github.com/huykingsofm/project-b/shared/logging"
)

// MessageRouter is what an engine needs of the router that carries its messages: to make itself
// reachable and to retire, to deliver a message and to give back one it could not take, and to
// stop.
// The router of a cluster that runs is a Router; a replay gives the engines another one.
type MessageRouter interface {
	Register(o OutgoingChannel)
	MarkRetired(a sim.StateID)
	Stop()
	Deliver(l sim.Message) (sim.DeliveryFailure, bool)
	Return(l sim.Message, r sim.DeliveryFailure)
}

var _ MessageRouter = (*Router)(nil)

type routerData struct {
	chans   map[sim.StateID]OutgoingChannel
	retired map[sim.StateID]bool
}

// Router carries the messages between the engines. It holds the outgoing channel of every engine,
// finds the one of an ID and puts the message in it without waiting. Reading it takes no lock:
// the table of channels is replaced as a whole when an engine is added or retired, which is rare.
type Router struct {
	mu       sync.Mutex
	data     atomic.Pointer[routerData]
	stopping atomic.Bool
}

// NewRouter makes an empty router.
func NewRouter() *Router {
	rt := &Router{}
	rt.data.Store(
		&routerData{
			chans: map[sim.StateID]OutgoingChannel{}, retired: map[sim.StateID]bool{},
		},
	)
	return rt
}

// Register makes the channel of an engine reachable.
func (router *Router) Register(outgoingChannel OutgoingChannel) {
	router.update(func(n *routerData) {
		n.chans[outgoingChannel.StateID()] = outgoingChannel
		delete(n.retired, outgoingChannel.StateID())
	})
}

// MarkRetired makes an engine unreachable for good: a message to it bounces as
// DeliveryFailureRetired.
func (router *Router) MarkRetired(stateID sim.StateID) {
	router.update(func(n *routerData) {
		delete(n.chans, stateID)
		n.retired[stateID] = true
	})
}

// Waiting is how many messages wait for the engine with the ID, and 0 when it is not reachable.
func (router *Router) Waiting(stateID sim.StateID) int {
	ch, ok := router.data.Load().chans[stateID]
	if !ok {
		return 0
	}
	return ch.Waiting()
}

// Stop makes every later delivery bounce as Stopping.
func (router *Router) Stop() { router.stopping.Store(true) }

// Deliver puts a message in the channel of its ID. When it cannot, it says why.
func (router *Router) Deliver(message sim.Message) (sim.DeliveryFailure, bool) {
	if router.stopping.Load() {
		return sim.DeliveryFailureStopping, false
	}
	data := router.data.Load()
	ch, ok := data.chans[message.Dest()]
	if !ok {
		// an engine that was retired is gone; any other ID has no engine yet
		if data.retired[message.Dest()] {
			return sim.DeliveryFailureRetired, false
		}
		return sim.DeliveryFailureNotStarted, false
	}
	if !ch.Send(message) {
		// the engine retired while the router was finding its channel
		return sim.DeliveryFailureRetired, false
	}
	return 0, true
}

// Return gives a message that its receiver could not take back to its sender. A sender that
// is gone loses it, and it is logged.
func (router *Router) Return(message sim.Message, deliveryFailure sim.DeliveryFailure) {
	from := message.Head().From
	ch, ok := router.data.Load().chans[from]
	if !ok {
		logging.Warn(
			"returned sim lost: its sender is gone",
			"from",
			from,
			"dest",
			message.Dest(),
			"reason",
			deliveryFailure,
		)
		return
	}
	if !ch.SendBack(ReturnedMessage{Message: message, Reason: deliveryFailure}) {
		logging.Warn(
			"returned sim lost: its sender is gone",
			"from",
			from,
			"dest",
			message.Dest(),
			"reason",
			deliveryFailure,
		)
	}
}

func (router *Router) update(f func(*routerData)) {
	router.mu.Lock()
	defer router.mu.Unlock()
	old := router.data.Load()
	next := &routerData{
		chans:   make(map[sim.StateID]OutgoingChannel, len(old.chans)+1),
		retired: make(map[sim.StateID]bool, len(old.retired)+1),
	}
	maps.Copy(next.chans, old.chans)
	maps.Copy(next.retired, old.retired)
	f(next)
	router.data.Store(next)
}
