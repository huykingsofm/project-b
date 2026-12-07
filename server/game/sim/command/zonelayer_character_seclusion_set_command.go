package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSeclusionSetCommand is the player going into seclusion (On), or out of it.
type ZoneLayerCharacterSeclusionSetCommand struct {
	CharacterID state.CharacterID
	On          bool
}

// decodeZoneLayerCharacterSeclusionSetCommand reads what Encode wrote.
func decodeZoneLayerCharacterSeclusionSetCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSeclusionSetCommand, error) {
	command := ZoneLayerCharacterSeclusionSetCommand{
		CharacterID: reader.Uint[state.CharacterID](), On: reader.Bool(),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterSeclusionSetCommand) ID() sim.CommandID {
	return ZoneLayerCharacterSeclusionSetCommandID
}

func (command ZoneLayerCharacterSeclusionSetCommand) Translate() (
	actions []sim.Action[*zonelayerstate.State],
) {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterSeclusionSetAction{
			CharacterID: command.CharacterID, On: command.On,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterSeclusionSetCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Bool(command.On)
	return nil
}
