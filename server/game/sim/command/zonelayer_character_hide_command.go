package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterHideCommand takes a character that no connection holds out of the zonelayer, to
// the hidden engine. The game of the delivery sends it when the claims of a guest are released.
type ZoneLayerCharacterHideCommand struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterHideCommand reads what Encode wrote.
func decodeZoneLayerCharacterHideCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterHideCommand, error) {
	command := ZoneLayerCharacterHideCommand{CharacterID: reader.Uint[state.CharacterID]()}
	return command, reader.Err()
}

func (ZoneLayerCharacterHideCommand) ID() sim.CommandID { return ZoneLayerCharacterHideCommandID }

func (command ZoneLayerCharacterHideCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterHideAction{CharacterID: command.CharacterID},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterHideCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	return nil
}
