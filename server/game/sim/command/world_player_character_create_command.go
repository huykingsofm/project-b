package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldPlayerCharacterCreateCommand asks to make the character of a player, with the name, in the
// group with the ID (0: in none), with the look and the zone to start in (its number, counted from
// 1) that the player chose.
type WorldPlayerCharacterCreateCommand struct {
	PlayerID  state.PlayerID
	Name      string
	GroupID   state.GroupID
	LookID    state.LookID
	StartZone int
}

// decodeWorldPlayerCharacterCreateCommand reads what Encode wrote.
func decodeWorldPlayerCharacterCreateCommand(
	reader *binary.Reader, _ codec.Version,
) (WorldPlayerCharacterCreateCommand, error) {
	command := WorldPlayerCharacterCreateCommand{
		PlayerID: reader.Uint[state.PlayerID](), Name: reader.String(),
		GroupID: reader.Uint[state.GroupID](), LookID: reader.Uint[state.LookID](),
		StartZone: int(reader.Uvarint()),
	}
	return command, reader.Err()
}

func (WorldPlayerCharacterCreateCommand) ID() sim.CommandID {
	return WorldPlayerCharacterCreateCommandID
}

func (command WorldPlayerCharacterCreateCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{
		action.WorldPlayerCharacterCreateAction{
			PlayerID: command.PlayerID, Name: command.Name, GroupID: command.GroupID,
			LookID: command.LookID, StartZone: command.StartZone,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldPlayerCharacterCreateCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.PlayerID))
	writer.String(command.Name)
	writer.Uvarint(uint64(command.GroupID))
	writer.Uvarint(uint64(command.LookID))
	writer.Uvarint(uint64(command.StartZone))
	return nil
}
