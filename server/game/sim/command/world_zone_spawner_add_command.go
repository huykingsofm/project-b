package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneSpawnerAddCommand asks the world to put a spawner of monsters in a zone: the place where
// monsters of a species appear, which the world file says.
type WorldZoneSpawnerAddCommand struct {
	ZoneID sim.StateID
	Place  state.SpawnerPlace
}

// decodeWorldZoneSpawnerAddCommand reads what Encode wrote.
func decodeWorldZoneSpawnerAddCommand(
	reader *binary.Reader, version codec.Version,
) (WorldZoneSpawnerAddCommand, error) {
	command := WorldZoneSpawnerAddCommand{ZoneID: reader.Uint[sim.StateID]()}
	place, err := state.DecodeSpawnerPlace(reader, version)
	command.Place = place
	return command, err
}

func (WorldZoneSpawnerAddCommand) ID() sim.CommandID { return WorldZoneSpawnerAddCommandID }

func (command WorldZoneSpawnerAddCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{action.WorldZoneSpawnerAddAction(command)}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldZoneSpawnerAddCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.ZoneID))
	command.Place.Encode(writer)
	return nil
}
