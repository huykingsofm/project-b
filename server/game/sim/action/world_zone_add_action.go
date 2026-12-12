package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneAddAction asks the cluster for a zone of the world, on a map. The world lists the zone
// when the cluster answers (worldstate.State.HandleDirective), not here (R12): the request only
// makes the engine.
type WorldZoneAddAction struct {
	Tiles   *tilemap.TileMap
	Statics []state.StaticSpec
	// Townsfolk are the townsfolk that each zonelayer of the zone has from when it is made
	Townsfolk []state.TownsfolkSpec
	TickMs    uint32 // how long a tick of the zone is, in milliseconds
	// SpiritualQiPerSecond and SpiritualQiCapacity are the units of spiritual qi that the zone
	// makes in a second and holds at most (0: none)
	SpiritualQiPerSecond, SpiritualQiCapacity uint32
}

// decodeWorldZoneAddAction reads what Encode wrote.
func decodeWorldZoneAddAction(
	reader *binary.Reader, version codec.Version,
) (WorldZoneAddAction, error) {
	tiles, err := tilemap.Decode(reader, version)
	if err != nil {
		return WorldZoneAddAction{}, err
	}
	statics, err := state.DecodeStaticSpecs(reader, version)
	if err != nil {
		return WorldZoneAddAction{}, err
	}
	townsfolk, err := state.DecodeTownsfolkSpecs(reader, version)
	if err != nil {
		return WorldZoneAddAction{}, err
	}
	tickMs := uint32(reader.Uvarint())
	return WorldZoneAddAction{
		Tiles: tiles, Statics: statics, Townsfolk: townsfolk, TickMs: tickMs,
		SpiritualQiPerSecond: reader.Uint[uint32](), SpiritualQiCapacity: reader.Uint[uint32](),
	}, reader.Err()
}

func (action WorldZoneAddAction) ID() sim.ActionID { return WorldZoneAddActionID }

func (action WorldZoneAddAction) Priority() int16 { return PriorityResolve }

func (action WorldZoneAddAction) Actor() any { return nil }

// Clone returns a copy that shares no map with the action.
func (action WorldZoneAddAction) Clone() sim.Action[*worldstate.State] {
	return WorldZoneAddAction{
		Tiles: action.Tiles.Clone(), Statics: state.CloneStaticSpecs(
			action.Statics,
		), Townsfolk: state.CloneTownsfolkSpecs(action.Townsfolk), TickMs: action.TickMs,
		SpiritualQiPerSecond: action.SpiritualQiPerSecond,
		SpiritualQiCapacity:  action.SpiritualQiCapacity,
	}
}

// Apply asks for the zone, which is of this world.
func (action WorldZoneAddAction) Apply(
	context *sim.Context, worldState *worldstate.State,
	registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	zone := zonestate.NewState(
		context.Self, action.Tiles,
	).WithStatics(action.Statics).WithTownsfolk(action.Townsfolk).WithTickMs(
		action.TickMs,
	).WithClock(state.Clock{
		UnixMs: worldState.UnixMsAt(context.Tick),
	}).WithSpiritualQi(action.SpiritualQiPerSecond, action.SpiritualQiCapacity)
	var start []sim.Action[*zonestate.State]
	if action.SpiritualQiPerSecond > 0 {
		start = append(start, ZoneSpiritualQiShareAction{
			Every: spiritualQiPeriodTicks(registry.Config(), action.TickMs),
		})
	}
	registry.RequestCreateEngine([]byte{worldstate.TagZone}, zone, start...)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldZoneAddAction) Encode(writer *binary.Writer) {
	action.Tiles.Encode(writer)
	state.EncodeStaticSpecs(writer, action.Statics)
	state.EncodeTownsfolkSpecs(writer, action.Townsfolk)
	writer.Uvarint(uint64(action.TickMs))
	writer.Uvarint(uint64(action.SpiritualQiPerSecond))
	writer.Uvarint(uint64(action.SpiritualQiCapacity))
}
