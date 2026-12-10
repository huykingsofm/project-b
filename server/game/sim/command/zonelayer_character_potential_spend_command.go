package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterPotentialSpendCommand is the player spending points of potential on a
// group of stats.
type ZoneLayerCharacterPotentialSpendCommand struct {
	CharacterID state.CharacterID
	GroupName   string
	Points      uint32
}

// decodeZoneLayerCharacterPotentialSpendCommand reads what Encode wrote.
func decodeZoneLayerCharacterPotentialSpendCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterPotentialSpendCommand, error) {
	command := ZoneLayerCharacterPotentialSpendCommand{
		CharacterID: reader.Uint[state.CharacterID](), GroupName: reader.String(),
		Points: reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterPotentialSpendCommand) ID() sim.CommandID {
	return ZoneLayerCharacterPotentialSpendCommandID
}

func (command ZoneLayerCharacterPotentialSpendCommand) Translate() (
	actions []sim.Action[*zonelayerstate.State],
) {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterPotentialSpendAction{
			CharacterID: command.CharacterID, GroupName: command.GroupName, Points: command.Points,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterPotentialSpendCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.String(command.GroupName)
	writer.Uvarint(uint64(command.Points))
	return nil
}
