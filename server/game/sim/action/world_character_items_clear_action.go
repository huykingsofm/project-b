package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldCharacterItemsClearAction forgets the inventory of a character, with the items in it. It is
// a message from a zonelayer that took the character out of the world for good: the items of a
// character belong to the world (R12), so the world is the one that lets them go.
type WorldCharacterItemsClearAction struct {
	CharacterID state.CharacterID
}

// decodeWorldCharacterItemsClearAction reads what Encode wrote.
func decodeWorldCharacterItemsClearAction(
	r *binary.Reader, _ codec.Version,
) (WorldCharacterItemsClearAction, error) {
	a := WorldCharacterItemsClearAction{CharacterID: r.Uint[state.CharacterID]()}
	return a, r.Err()
}

func (a WorldCharacterItemsClearAction) ID() sim.ActionID {
	return WorldCharacterItemsClearActionID
}

func (a WorldCharacterItemsClearAction) Priority() int16 { return PriorityResolve }

func (a WorldCharacterItemsClearAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a WorldCharacterItemsClearAction) Clone() sim.Action[*worldstate.State] { return a }

// Apply forgets the inventory, and does nothing for a character that has none.
func (a WorldCharacterItemsClearAction) Apply(
	_ *sim.Context, s *worldstate.State, _ *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	s.RemoveCharacterInventory(a.CharacterID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldCharacterItemsClearAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
}
