package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldCharacterForgetAction forgets a character: its inventory, with the items in it, and the
// player that played it, who is told. It is a message from a zonelayer that took the character out
// of the world for good: the items of a character and who plays it belong to the world (R12), so
// the world is the one that lets them go.
type WorldCharacterForgetAction struct {
	CharacterID state.CharacterID
}

// decodeWorldCharacterForgetAction reads what Encode wrote.
func decodeWorldCharacterForgetAction(
	r *binary.Reader, _ codec.Version,
) (WorldCharacterForgetAction, error) {
	a := WorldCharacterForgetAction{CharacterID: r.Uint[state.CharacterID]()}
	return a, r.Err()
}

func (a WorldCharacterForgetAction) ID() sim.ActionID {
	return WorldCharacterForgetActionID
}

func (a WorldCharacterForgetAction) Priority() int16 { return PriorityResolve }

func (a WorldCharacterForgetAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a WorldCharacterForgetAction) Clone() sim.Action[*worldstate.State] { return a }

// Apply forgets the character, and does nothing for one that the world does not know.
func (a WorldCharacterForgetAction) Apply(
	_ *sim.Context, s *worldstate.State, _ *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	s.ForgetCharacter(a.CharacterID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldCharacterForgetAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
}
