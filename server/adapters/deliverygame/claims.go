package deliverygame

import (
	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// The kinds of claim of a connection. A new kind is added at the end, and a number is never
// changed or reused.
const (
	playerClaimKind uint16 = iota + 1
	characterClaimKind
)

// The kinds of channel of an engine. A new kind is added at the end, and a number is never changed
// or reused.
const (
	// publicChannelKind is for everyone who subscribes to the engine.
	publicChannelKind uint16 = iota + 1
	// characterChannelKind is for one character: its number is a CharacterID.
	characterChannelKind
	// playerChannelKind is for one person: its number is a PlayerID.
	playerChannelKind
)

// PlayerClaim is the claim on the person who plays: one connection for a person.
func PlayerClaim(id state.PlayerID) delivery.ClaimKey {
	return delivery.ClaimKey{Kind: playerClaimKind, ID: uint64(id)}
}

// CharacterClaim is the claim on a character: one connection for a character.
func CharacterClaim(id state.CharacterID) delivery.ClaimKey {
	return delivery.ClaimKey{Kind: characterClaimKind, ID: uint64(id)}
}

func publicChannelKey() delivery.ChannelKey { return delivery.ChannelKey{Kind: publicChannelKind} }

func characterChannelKey(id state.CharacterID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: characterChannelKind, ID: uint64(id)}
}

func playerChannelKey(id state.PlayerID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: playerChannelKind, ID: uint64(id)}
}
