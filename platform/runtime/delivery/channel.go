package delivery

import "github.com/huykingsofm/project-b/platform/sim"

// ChannelKey names a channel inside an engine: what kind of channel it is and which one of its
// kind. The meaning of both numbers is the game's: the platform never reads them.
type ChannelKey struct {
	Kind uint16
	ID   uint64
}

// Channel is a channel of an engine: the events of one engine that belong to one key.
type Channel struct {
	Engine sim.StateID
	Key    ChannelKey
}

// Interest says that a connection should listen to a channel, and whether what the channel
// carries is part of the state of its engine: a channel that is, makes a client that listens to it
// ask for a new state.
type Interest struct {
	Channel      Channel
	CarriesState bool
}
