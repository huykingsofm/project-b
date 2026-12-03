package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldChatPrivateSendCommand asks to send a private message from one player to another.
type WorldChatPrivateSendCommand struct {
	FromID state.PlayerID
	ToID   state.PlayerID
	Text   string
}

// decodeWorldChatPrivateSendCommand reads what Encode wrote.
func decodeWorldChatPrivateSendCommand(
	reader *binary.Reader, version codec.Version,
) (WorldChatPrivateSendCommand, error) {
	command := WorldChatPrivateSendCommand{
		FromID: reader.Uint[state.PlayerID](), ToID: reader.Uint[state.PlayerID](),
		Text: reader.String(),
	}
	return command, reader.Err()
}

func (WorldChatPrivateSendCommand) ID() sim.CommandID { return WorldChatPrivateSendCommandID }

func (command WorldChatPrivateSendCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{
		action.WorldChatPrivateSendAction{
			FromID: command.FromID, ToID: command.ToID, Text: command.Text,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldChatPrivateSendCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.FromID))
	writer.Uvarint(uint64(command.ToID))
	writer.String(command.Text)
	return nil
}
