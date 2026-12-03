package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldPlayerJoinCommand asks to give a player a character in the world, with the name, in the
// group with the ID (0: in none).
type WorldPlayerJoinCommand struct {
	PlayerID state.PlayerID
	Name     string
	GroupID  state.GroupID
}

// decodeWorldPlayerJoinCommand reads what Encode wrote.
func decodeWorldPlayerJoinCommand(
	reader *binary.Reader, _ codec.Version,
) (WorldPlayerJoinCommand, error) {
	command := WorldPlayerJoinCommand{
		PlayerID: reader.Uint[state.PlayerID](), Name: reader.String(),
		GroupID: reader.Uint[state.GroupID](),
	}
	return command, reader.Err()
}

func (WorldPlayerJoinCommand) ID() sim.CommandID { return WorldPlayerJoinCommandID }

func (command WorldPlayerJoinCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{
		action.WorldPlayerJoinAction{
			PlayerID: command.PlayerID, Name: command.Name, GroupID: command.GroupID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldPlayerJoinCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.PlayerID))
	writer.String(command.Name)
	writer.Uvarint(uint64(command.GroupID))
	return nil
}
