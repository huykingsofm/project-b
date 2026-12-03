package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterExitToCommand asks to take the exit, an entity of the zonelayer, that the
// character stands in.
type ZoneLayerCharacterExitToCommand struct {
	CharacterID  state.CharacterID
	ExitEntityID state.EntityID
}

// decodeZoneLayerCharacterExitToCommand reads what Encode wrote.
func decodeZoneLayerCharacterExitToCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterExitToCommand, error) {
	characterID := reader.Uint[state.CharacterID]()
	exitEntityID, err := state.DecodeEntityID(reader)
	if err != nil {
		return ZoneLayerCharacterExitToCommand{}, err
	}
	return ZoneLayerCharacterExitToCommand{
		CharacterID: characterID, ExitEntityID: exitEntityID,
	}, reader.Err()
}

func (ZoneLayerCharacterExitToCommand) ID() sim.CommandID {
	return ZoneLayerCharacterExitToCommandID
}

func (command ZoneLayerCharacterExitToCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterAutoModeSetAction{CharacterID: command.CharacterID},
		action.ZoneLayerCharacterExitToAction{
			CharacterID: command.CharacterID, ExitEntityID: command.ExitEntityID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterExitToCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	command.ExitEntityID.Encode(writer)
	return nil
}
