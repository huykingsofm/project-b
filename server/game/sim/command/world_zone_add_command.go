package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneAddCommand asks the world to have a zone, on a map, made.
type WorldZoneAddCommand struct {
	Tiles *tilemap.TileMap
	// Statics are the static entities that each zonelayer of the zone starts with.
	Statics []state.StaticSpec
}

// decodeWorldZoneAddCommand reads what Encode wrote.
func decodeWorldZoneAddCommand(
	r *binary.Reader, version codec.Version,
) (WorldZoneAddCommand, error) {
	tiles, err := tilemap.Decode(r, version)
	if err != nil {
		return WorldZoneAddCommand{}, err
	}
	statics, err := state.DecodeStaticSpecs(r, version)
	return WorldZoneAddCommand{Tiles: tiles, Statics: statics}, err
}

func (WorldZoneAddCommand) ID() sim.CommandID { return WorldZoneAddCommandID }

// Clone returns a copy that shares no map with the command.
func (c WorldZoneAddCommand) Clone() sim.Command[*worldstate.State] {
	return WorldZoneAddCommand{Tiles: c.Tiles.Clone(), Statics: state.CloneStaticSpecs(c.Statics)}
}

func (c WorldZoneAddCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{
		action.WorldZoneAddAction{Tiles: c.Tiles, Statics: c.Statics},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c WorldZoneAddCommand) Encode(w *binary.Writer) error {
	c.Tiles.Encode(w)
	state.EncodeStaticSpecs(w, c.Statics)
	return nil
}
