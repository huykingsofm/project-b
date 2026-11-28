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

// Delivery is what a Hub gives a connection, in order: the gateway reads them from the channel
// of the connection and turns each into what goes on the wire.
type Delivery interface {
	// EngineOf is the engine that the delivery is about.
	EngineOf() sim.StateID
}

// Subscribed says that the connection listens to an engine, or that what it listens to in it
// changed in a way that needs a new state. The client keeps the frames it gets from now on and
// asks for a state of the generation.
type Subscribed struct {
	Engine     sim.StateID
	Generation uint64
}

// Unsubscribed says that the connection does not listen to the engine any more.
type Unsubscribed struct {
	Engine sim.StateID
}

// TickFrame is one tick of one engine for one connection: the blocks of the channels that it
// listens to in that engine and that had events at the tick. It has no block when nothing happened
// (a beat), so a client always knows where an engine is.
type TickFrame struct {
	Engine     sim.StateID
	Tick       uint64
	Generation uint64
	Blocks     []*Block
}

// StateReady is the state that a connection asked for: what the game made of the published copy
// at the tick, which holds every event up to it.
type StateReady struct {
	Engine     sim.StateID
	Generation uint64
	Tick       uint64
	View       []byte
}

// StateRefused says that a request for a state was not taken, or not answered, and why.
type StateRefused struct {
	Engine     sim.StateID
	Generation uint64
	Reason     error
}

func (d Subscribed) EngineOf() sim.StateID { return d.Engine }

func (d Unsubscribed) EngineOf() sim.StateID { return d.Engine }

func (d TickFrame) EngineOf() sim.StateID { return d.Engine }

func (d StateReady) EngineOf() sim.StateID { return d.Engine }

func (d StateRefused) EngineOf() sim.StateID { return d.Engine }
