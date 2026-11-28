package delivery

import "github.com/huykingsofm/project-b/platform/sim"

// TagTracker is how the game keeps what is true of the things that connections hold. It is called
// on the goroutine of the Hub.
type TagTracker interface {
	// ApplyEvent takes the event into what the game keeps, and returns the claims whose tags it
	// changed. It is called for every event of every engine, in the order they were emitted.
	ApplyEvent(from sim.StateID, event sim.Event) []ClaimKey
	// EngineRetired forgets what the game kept about the engine, which ended and will emit no more,
	// and returns the claims whose tags that changed.
	EngineRetired(engine sim.StateID) []ClaimKey
}

// InterestMaker is how the game says what a connection listens to. It is called on the goroutine
// of the Hub.
type InterestMaker interface {
	// Interest returns the channels that a connection that holds the claims should listen to.
	Interest(claims []ClaimKey) []Channel
}

// EventRouter is how the game says where an event goes. It is called on the goroutine of the Hub.
type EventRouter interface {
	// Resolve returns the keys of the channels of the engine that the event belongs to.
	Resolve(from sim.StateID, event sim.Event) []ChannelKey
}

// EventEncoder is how the game turns an event into bytes. It is called on the goroutine of the
// Hub, once for an event, and only for an event that a connection listens to.
type EventEncoder interface {
	EncodeEvent(from sim.StateID, event sim.Event) []byte
}

// ViewBuilder is how the game makes the state that a connection asks for.
type ViewBuilder[V any] interface {
	// ViewerOf returns what the game needs to know of the connection that holds the claims, to
	// make a state for it. It is called on the goroutine of the Hub, and what it returns is not
	// changed after.
	ViewerOf(claims []ClaimKey) V
	// BuildState returns the bytes of what the viewer may see of a published copy of an engine. It
	// is called off the goroutine of the engine, on a copy that is never changed.
	BuildState(from sim.StateID, published sim.State, viewer V) ([]byte, error)
}
