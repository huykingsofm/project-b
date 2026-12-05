package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenCharacterRemoveAction takes a hidden character out of the world for good, and the world
// forgets it (WorldCharacterForgetAction, dropped if not delivered): the character of a temporary
// account that never joined, when its connection is gone or the server starts. A character that
// the engine does not hold is left alone.
type HiddenCharacterRemoveAction struct {
	CharacterID state.CharacterID
}

// decodeHiddenCharacterRemoveAction reads what Encode wrote.
func decodeHiddenCharacterRemoveAction(
	reader *binary.Reader, _ codec.Version,
) (HiddenCharacterRemoveAction, error) {
	action := HiddenCharacterRemoveAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action HiddenCharacterRemoveAction) ID() sim.ActionID {
	return HiddenCharacterRemoveActionID
}

func (action HiddenCharacterRemoveAction) Priority() int16 { return PriorityIntent }

func (action HiddenCharacterRemoveAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action HiddenCharacterRemoveAction) Clone() sim.Action[*hiddenstate.State] { return action }

// Apply takes the character out and tells the world.
func (action HiddenCharacterRemoveAction) Apply(
	_ *sim.Context, hiddenState *hiddenstate.State,
	registry *sim.ActionRegistry[*hiddenstate.State], _ *sim.Plan[*hiddenstate.State],
) {
	if !hiddenState.RemoveCharacter(action.CharacterID) {
		return
	}
	registry.Send(
		hiddenState.WorldID(), onfail.Drop{},
		WorldCharacterForgetAction{CharacterID: action.CharacterID},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action HiddenCharacterRemoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
