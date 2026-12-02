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
	r *binary.Reader, version codec.Version,
) (WorldZoneSpawnerAddCommand, error) {
	c := WorldZoneSpawnerAddCommand{ZoneID: r.Uint[sim.StateID]()}
	place, err := state.DecodeSpawnerPlace(r, version)
	c.Place = place
	return c, err
}

func (WorldZoneSpawnerAddCommand) ID() sim.CommandID { return WorldZoneSpawnerAddCommandID }

func (c WorldZoneSpawnerAddCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{action.WorldZoneSpawnerAddAction(c)}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c WorldZoneSpawnerAddCommand) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(c.ZoneID))
	c.Place.Encode(w)
	return nil
}
