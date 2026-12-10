package delivery

import (
	"errors"

	"github.com/huykingsofm/project-b/platform/sim"
)

// ErrStaleGeneration is the reason of a refused request for a state whose generation is not the
// one that the connection has for the engine.
var ErrStaleGeneration = errors.New("delivery: the generation is not the current one")

// ErrTooFarAhead is the reason of a refused request for a state at a tick too far above the
// tick of the engine.
var ErrTooFarAhead = errors.New("delivery: the tick is too far above the tick of the engine")

// ErrStateTimedOut is the reason of a request for a state that was not answered in time.
var ErrStateTimedOut = errors.New("delivery: the state was not ready in time")

// ErrStateNotMade is the reason of a request for a state that the game could not make; what went
// wrong is in the log.
var ErrStateNotMade = errors.New("delivery: the state could not be made")

// Frame is what a Hub gives a connection, in order: the gateway reads them from the channel of the
// connection and turns each into what goes on the wire.
type Frame interface {
	// EngineOf is the engine that the frame is about.
	EngineOf() sim.StateID
}

// SubscribedFrame says that the connection subscribes to an engine, or that what it subscribes to
// in it changed: the events of a channel change the state of the engine, so what the client has of
// it is not enough any more. The client keeps the frames it gets from now on and asks for a state
// of the generation.
type SubscribedFrame struct {
	Engine     sim.StateID
	Generation uint64
}

// EngineOf is the engine that the connection subscribes to.
func (subscribedFrame SubscribedFrame) EngineOf() sim.StateID { return subscribedFrame.Engine }

// UnsubscribedFrame says that the connection does not subscribe to the engine any more.
type UnsubscribedFrame struct {
	Engine sim.StateID
}

// EngineOf is the engine that the connection does not subscribe to any more.
func (unsubscribedFrame UnsubscribedFrame) EngineOf() sim.StateID {
	return unsubscribedFrame.Engine
}

// TickFrame is one tick of one engine for one connection: the blocks of the channels that it
// subscribes to in that engine and that had events at the tick. It has no block when nothing
// happened (a beat), so a client always knows where an engine is.
type TickFrame struct {
	Engine     sim.StateID
	Tick       uint64
	Generation uint64
	Blocks     []*Block
}

// EngineOf is the engine of the tick.
func (tickFrame TickFrame) EngineOf() sim.StateID { return tickFrame.Engine }

// StateReadyFrame is the state that a connection asked for: what the game made of the published
// copy at the tick, which holds every event up to it.
type StateReadyFrame struct {
	Engine     sim.StateID
	Generation uint64
	Tick       uint64
	View       []byte
}

// EngineOf is the engine that the state is of.
func (stateReadyFrame StateReadyFrame) EngineOf() sim.StateID { return stateReadyFrame.Engine }

// StateRefusedFrame says that a request for a state was not taken, or not answered, and why.
type StateRefusedFrame struct {
	Engine     sim.StateID
	Generation uint64
	Reason     error
}

// EngineOf is the engine that the request was for.
func (stateRefusedFrame StateRefusedFrame) EngineOf() sim.StateID {
	return stateRefusedFrame.Engine
}
