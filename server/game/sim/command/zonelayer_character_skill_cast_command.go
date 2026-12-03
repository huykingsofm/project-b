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
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterSkillCastCommand, error) {
	command := ZoneLayerCharacterSkillCastCommand{
		CharacterID: reader.Uint[state.CharacterID](), TargetID: reader.Uint[state.CharacterID](),
		SkillID: reader.Uint[state.SkillID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterSkillCastCommand) ID() sim.CommandID {
	return ZoneLayerCharacterSkillCastCommandID
}

func (
	command ZoneLayerCharacterSkillCastCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterAutoModeSetAction{CharacterID: command.CharacterID},
		action.ZoneLayerCharacterSkillCastAction{
			CharacterID: command.CharacterID, TargetID: command.TargetID, SkillID: command.SkillID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterSkillCastCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.TargetID))
	writer.Uvarint(uint64(command.SkillID))
	return nil
}
