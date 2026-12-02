package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillCastCommand asks to use a skill that the character owns on a target
// character.
type ZoneLayerCharacterSkillCastCommand struct {
	CharacterID state.CharacterID
	TargetID    state.CharacterID
	SkillID     state.SkillID
}

// decodeZoneLayerCharacterSkillCastCommand reads what Encode wrote.
func decodeZoneLayerCharacterSkillCastCommand(
	r *binary.Reader, version codec.Version,
) (ZoneLayerCharacterSkillCastCommand, error) {
	c := ZoneLayerCharacterSkillCastCommand{
		CharacterID: r.Uint[state.CharacterID](), TargetID: r.Uint[state.CharacterID](),
		SkillID: r.Uint[state.SkillID](),
	}
	return c, r.Err()
}

func (ZoneLayerCharacterSkillCastCommand) ID() sim.CommandID {
	return ZoneLayerCharacterSkillCastCommandID
}

func (
	c ZoneLayerCharacterSkillCastCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterSkillCastAction{
			CharacterID: c.CharacterID, TargetID: c.TargetID, SkillID: c.SkillID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c ZoneLayerCharacterSkillCastCommand) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(c.CharacterID))
	w.Uvarint(uint64(c.TargetID))
	w.Uvarint(uint64(c.SkillID))
	return nil
}
