package delivery

import "github.com/huykingsofm/project-b/platform/sim"

// TagTracker is how the game keeps what is true of the things that connections hold. It is called
// on the goroutine of the Hub.
type TagTracker interface {
	// ApplyEvent takes the event into what the game keeps, and returns the claims whose tags it
	// changed. It is called for every event of every engine, in the order they were emitted.
	ApplyEvent(from sim.StateID, event sim.Event) []ClaimKey
	// ApplyEngineRetirement forgets what the game kept about the engine, which retired and will
	// emit no more, and returns the claims whose tags that changed.
	ApplyEngineRetirement(engine sim.StateID) []ClaimKey
}

// ClaimObserver is how the game learns that a connection let go of what it held. It is called on
// the goroutine of the Hub.
type ClaimObserver interface {
	// ClaimsReleased is called when a connection that held claims is closed, by the one that
	// opened it, or because its queue was full, or because a newer connection took its place.
	// It is not called when the hub stops, nor for a connection that held no claim.
	ClaimsReleased(claims []ClaimKey)
}

// SubscriptionMaker is how the game says what a connection subscribes to. It is called on the
// goroutine of the Hub.
type SubscriptionMaker interface {
	// ChannelsOf returns the channels that a connection that holds the claims subscribes to.
	ChannelsOf(claims []ClaimKey) []Channel
}

// EventRouter is how the game says where an event goes. It is called on the goroutine of the Hub.
type EventRouter interface {
	// Resolve returns the keys of the channels of the engine that the event belongs to. The hub
	// only reads the list, so the game may give the same one for many events.
	Resolve(from sim.StateID, event sim.Event) []ChannelKey
}

// EventEncoder is how the game turns an event into the entry that goes in a frame. It is called on
// the goroutine of the Hub, once for an event, and only for an event that a connection subscribes
// to.
type EventEncoder interface {
	// EncodeEvent returns the event with its number in the tick of its engine (the same for every
	// connection) as an entry of a frame. The entries of a block are put one after the other, then
	// after a header of the connection, and the whole must be a frame: the bytes of the entry are
	// joined as they are, so they must be bytes that can be. It returns no bytes for an event that
	// a client is never told: the event is left out of the block, and not counted.
	EncodeEvent(from sim.StateID, number uint32, event sim.Event) []byte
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
