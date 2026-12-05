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
// character or a point, as the skill is aimed. A client that predicts the cast gives it a number,
// Seq, and the skill tells it once what became of it, with the entities it made (0 is no number).
type ZoneLayerCharacterSkillCastCommand struct {
	CharacterID       state.CharacterID
	SkillID           state.SkillID
	TargetCharacterID state.CharacterID
	TargetPoint       state.Vec
	Seq               uint32
}

// decodeZoneLayerCharacterSkillCastCommand reads what Encode wrote.
func decodeZoneLayerCharacterSkillCastCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterSkillCastCommand, error) {
	command := ZoneLayerCharacterSkillCastCommand{
		CharacterID: reader.Uint[state.CharacterID](), SkillID: reader.Uint[state.SkillID](),
		TargetCharacterID: reader.Uint[state.CharacterID](),
		TargetPoint:       state.DecodeVec(reader, version),
		Seq:               reader.Uint[uint32](),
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
			CharacterID: command.CharacterID, SkillID: command.SkillID,
			TargetCharacterID: command.TargetCharacterID, TargetPoint: command.TargetPoint,
			Seq: command.Seq,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterSkillCastCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.SkillID))
	writer.Uvarint(uint64(command.TargetCharacterID))
	command.TargetPoint.Encode(writer)
	writer.Uvarint(uint64(command.Seq))
	return nil
}
