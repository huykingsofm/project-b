package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerChatSendCommand asks to say something to the zonelayer the character is in.
type ZoneLayerChatSendCommand struct {
	FromID state.CharacterID
	Text   string
}

// decodeZoneLayerChatSendCommand reads what Encode wrote.
func decodeZoneLayerChatSendCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerChatSendCommand, error) {
	command := ZoneLayerChatSendCommand{
		FromID: reader.Uint[state.CharacterID](), Text: reader.String(),
	}
	return command, reader.Err()
}

func (ZoneLayerChatSendCommand) ID() sim.CommandID { return ZoneLayerChatSendCommandID }

func (command ZoneLayerChatSendCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerChatSendAction{FromID: command.FromID, Text: command.Text},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerChatSendCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.FromID))
	writer.String(command.Text)
	return nil
}
