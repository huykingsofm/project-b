package deliverygame

import (
	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// PlayerClaimKey is the claim on the person who plays: one connection for a person.
func PlayerClaimKey(id state.PlayerID) delivery.ClaimKey {
	return delivery.ClaimKey{Kind: state.PlayerClaimKind, ID: uint64(id)}
}
