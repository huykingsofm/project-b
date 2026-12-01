package deliverygame

import (
	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// The kinds of channel of an engine. A new kind is added at the end, and a number is never changed
// or reused.
const (
	// publicChannelKind is for everyone who subscribes to the engine.
	publicChannelKind uint16 = iota + 1
	// characterChannelKind is for one character: its ID is a CharacterID.
	characterChannelKind
	// playerChannelKind is for one person: its ID is a PlayerID.
	playerChannelKind
	// groupChannelKind is for the characters of a group that share their sight: its ID is a
	// GroupID.
	groupChannelKind
)

func publicChannelKey() delivery.ChannelKey { return delivery.ChannelKey{Kind: publicChannelKind} }

func characterChannelKey(id state.CharacterID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: characterChannelKind, ID: uint64(id)}
}

func groupChannelKey(id state.GroupID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: groupChannelKind, ID: uint64(id)}
}

func playerChannelKey(id state.PlayerID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: playerChannelKind, ID: uint64(id)}
}
