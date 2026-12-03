package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterAutoModeSetCommand asks to turn the auto mode of the character on for the kinds
// of target, or off (no kind of target).
type ZoneLayerCharacterAutoModeSetCommand struct {
	CharacterID state.CharacterID
	TargetKinds state.AutoTargetKinds
}

// decodeZoneLayerCharacterAutoModeSetCommand reads what Encode wrote.
func decodeZoneLayerCharacterAutoModeSetCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterAutoModeSetCommand, error) {
	command := ZoneLayerCharacterAutoModeSetCommand{
		CharacterID: reader.Uint[state.CharacterID](),
		TargetKinds: state.AutoTargetKinds(reader.Uint[uint8]()),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterAutoModeSetCommand) ID() sim.CommandID {
	return ZoneLayerCharacterAutoModeSetCommandID
}

func (
	command ZoneLayerCharacterAutoModeSetCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{action.ZoneLayerCharacterAutoModeSetAction{
		CharacterID: command.CharacterID, TargetKinds: command.TargetKinds,
	}}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterAutoModeSetCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.TargetKinds))
	return nil
}
