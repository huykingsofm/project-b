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
	Tiles  *tilemap.TileMap
	TickMs uint32 // how long a tick of the zone is, in milliseconds
	// SpiritualQiPerSecond and SpiritualQiCapacity are the units of spiritual qi that the zone
	// makes in a second and holds at most (0: none)
	SpiritualQiPerSecond, SpiritualQiCapacity uint32
	// Statics are the static entities that each zonelayer of the zone starts with.
	Statics []state.StaticSpec
	// Townsfolk are the townsfolk that each zonelayer of the zone has from when it is made.
	Townsfolk []state.TownsfolkSpec
}

// decodeWorldZoneAddCommand reads what Encode wrote.
func decodeWorldZoneAddCommand(
	reader *binary.Reader, version codec.Version,
) (WorldZoneAddCommand, error) {
	tiles, err := tilemap.Decode(reader, version)
	if err != nil {
		return WorldZoneAddCommand{}, err
	}
	statics, err := state.DecodeStaticSpecs(reader, version)
	if err != nil {
		return WorldZoneAddCommand{}, err
	}
	townsfolk, err := state.DecodeTownsfolkSpecs(reader, version)
	if err != nil {
		return WorldZoneAddCommand{}, err
	}
	tickMs := uint32(reader.Uvarint())
	return WorldZoneAddCommand{
		Tiles: tiles, Statics: statics, Townsfolk: townsfolk, TickMs: tickMs,
		SpiritualQiPerSecond: reader.Uint[uint32](), SpiritualQiCapacity: reader.Uint[uint32](),
	}, reader.Err()
}

func (WorldZoneAddCommand) ID() sim.CommandID { return WorldZoneAddCommandID }

func (command WorldZoneAddCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{
		action.WorldZoneAddAction{
			Tiles: command.Tiles, Statics: command.Statics, Townsfolk: command.Townsfolk,
			TickMs:               command.TickMs,
			SpiritualQiPerSecond: command.SpiritualQiPerSecond,
			SpiritualQiCapacity:  command.SpiritualQiCapacity,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldZoneAddCommand) Encode(writer *binary.Writer) error {
	command.Tiles.Encode(writer)
	state.EncodeStaticSpecs(writer, command.Statics)
	state.EncodeTownsfolkSpecs(writer, command.Townsfolk)
	writer.Uvarint(uint64(command.TickMs))
	writer.Uvarint(uint64(command.SpiritualQiPerSecond))
	writer.Uvarint(uint64(command.SpiritualQiCapacity))
	return nil
}
