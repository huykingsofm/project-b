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
