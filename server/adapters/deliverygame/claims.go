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

// PlayerClaimKey is the claim on the person who plays: one connection for a person.
func PlayerClaimKey(id state.PlayerID) delivery.ClaimKey {
	return delivery.ClaimKey{Kind: playerClaimKind, ID: uint64(id)}
}

// CharacterClaimKey is the claim on a character: one connection for a character.
func CharacterClaimKey(id state.CharacterID) delivery.ClaimKey {
	return delivery.ClaimKey{Kind: characterClaimKind, ID: uint64(id)}
}
