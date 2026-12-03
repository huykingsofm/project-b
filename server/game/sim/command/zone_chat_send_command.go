package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneChatSendCommand asks to say something to the zone.
type ZoneChatSendCommand struct {
	FromID state.CharacterID
	Text   string
}

// decodeZoneChatSendCommand reads what Encode wrote.
func decodeZoneChatSendCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneChatSendCommand, error) {
	command := ZoneChatSendCommand{FromID: reader.Uint[state.CharacterID](), Text: reader.String()}
	return command, reader.Err()
}

func (ZoneChatSendCommand) ID() sim.CommandID { return ZoneChatSendCommandID }

func (command ZoneChatSendCommand) Translate() []sim.Action[*zonestate.State] {
	return []sim.Action[*zonestate.State]{
		action.ZoneChatSendAction{FromID: command.FromID, Text: command.Text},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneChatSendCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.FromID))
	writer.String(command.Text)
	return nil
}
