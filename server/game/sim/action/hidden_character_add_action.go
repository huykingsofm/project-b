package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenCharacterAddAction keeps a character in the hidden engine, and says so (CharacterHidden):
// one that a zonelayer took out to hide it (ZoneLayerCharacterHideAction), or a new one that the
// world made (WorldPlayerCharacterCreateAction). A character that it holds already is not changed.
// It runs before anything else of its tick, so that the show or the removal of a character that
// arrives in the same tick finds it: the engine ticks slowly, and both messages often wait for
// the same tick.
type HiddenCharacterAddAction struct {
	Hidden hiddenstate.HiddenCharacter
}

// decodeHiddenCharacterAddAction reads what Encode wrote.
func decodeHiddenCharacterAddAction(
	reader *binary.Reader, version codec.Version,
) (HiddenCharacterAddAction, error) {
	hidden, err := hiddenstate.DecodeHiddenCharacter(reader, version, SkillDecoder{})
	if err != nil {
		return HiddenCharacterAddAction{}, err
	}
	return HiddenCharacterAddAction{Hidden: hidden}, reader.Err()
}

func (action HiddenCharacterAddAction) ID() sim.ActionID { return HiddenCharacterAddActionID }

func (action HiddenCharacterAddAction) Priority() int16 { return PrioritySystem }

func (action HiddenCharacterAddAction) Actor() any { return action.Hidden.Character.CharacterID() }

// Clone returns the action with a clone of the character it holds.
func (action HiddenCharacterAddAction) Clone() sim.Action[*hiddenstate.State] {
	action.Hidden = action.Hidden.Clone()
	return action
}

// Apply keeps the character: a copy, since the action is shared with the message that holds it.
func (action HiddenCharacterAddAction) Apply(
	_ *sim.Context, hiddenState *hiddenstate.State,
	_ *sim.ActionRegistry[*hiddenstate.State], _ *sim.Plan[*hiddenstate.State],
) {
	hiddenState.HideCharacter(action.Hidden.Clone())
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action HiddenCharacterAddAction) Encode(writer *binary.Writer) {
	action.Hidden.Encode(writer)
}
