package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterPotentialResetCommand is the player taking back the points of potential that it
// spent.
type ZoneLayerCharacterPotentialResetCommand struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterPotentialResetCommand reads what Encode wrote.
func decodeZoneLayerCharacterPotentialResetCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterPotentialResetCommand, error) {
	command := ZoneLayerCharacterPotentialResetCommand{
		CharacterID: reader.Uint[state.CharacterID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterPotentialResetCommand) ID() sim.CommandID {
	return ZoneLayerCharacterPotentialResetCommandID
}

func (command ZoneLayerCharacterPotentialResetCommand) Translate() (
	actions []sim.Action[*zonelayerstate.State],
) {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterPotentialResetAction{CharacterID: command.CharacterID},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterPotentialResetCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	return nil
}
