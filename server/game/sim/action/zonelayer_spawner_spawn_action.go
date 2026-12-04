package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

const (
	// spawnerPlaceTries is how many places in its area a spawner tries for a monster before it
	// gives the turn up
	spawnerPlaceTries = 8
	// spawnerAskTimeout is how many ticks a monster that was asked of the world may take to come: a
	// message that was lost is let go of after it
	spawnerAskTimeout = 200
)

// ZoneLayerSpawnerSpawnAction is the work of a spawner each time that its turn comes (every
// EveryTicks ticks, and it sets itself again): when it has fewer monsters than it may have,
// counting the ones that are on their way, it asks the world for one, at a place of its area where
// the body of the monster fits (WorldCharacterCreateAction). The first time, Fill, it asks for all
// that it lacks.
type ZoneLayerSpawnerSpawnAction struct {
	SpawnerID state.EntityID
	Fill      bool
}

// decodeZoneLayerSpawnerSpawnAction reads what Encode wrote.
func decodeZoneLayerSpawnerSpawnAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerSpawnerSpawnAction, error) {
	action := ZoneLayerSpawnerSpawnAction{
		SpawnerID: reader.Uint[state.EntityID](), Fill: reader.Bool(),
	}
	return action, reader.Err()
}

func (action ZoneLayerSpawnerSpawnAction) ID() sim.ActionID { return ZoneLayerSpawnerSpawnActionID }

func (action ZoneLayerSpawnerSpawnAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerSpawnerSpawnAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (
	action ZoneLayerSpawnerSpawnAction,
) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply asks the world for the monsters that the spawner lacks and sets the action again.
func (action ZoneLayerSpawnerSpawnAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	spawner, ok := zoneLayerState.SpawnerByID(action.SpawnerID)
	if !ok {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil || !zoneLayerState.OccupancyReady() {
		registry.ToSelfAt(context.Tick+1, action)
		return
	}
	next := ZoneLayerSpawnerSpawnAction{SpawnerID: action.SpawnerID}
	registry.ToSelfAt(context.Tick+max(spawner.Spec().RefillEveryTicks, 1), next)
	zoneLayerState.DropStalePendingMonsters(action.SpawnerID, context.Tick, spawnerAskTimeout)
	spawner, _ = zoneLayerState.SpawnerByID(action.SpawnerID)
	wanted := min(spawner.Missing(), 1)
	if action.Fill {
		wanted = spawner.Missing()
	}
	tiles := zone.TileMap().WithOccupancy(zoneLayerState.Occupancy())
	spec, template := spawner.Spec(), spawner.Template()
	for range wanted {
		at, found := action.place(context, tiles, spec, template.Stats.Radius)
		if !found {
			continue
		}
		zoneLayerState.AddPendingMonsters(action.SpawnerID, 1, context.Tick, spawnerAskTimeout)
		registry.Send(zoneLayerState.WorldID(), onfail.Drop{}, WorldCharacterCreateAction{
			Template: template, Group: spawner.Group().ID, SpawnerID: action.SpawnerID,
			ZoneLayerID: context.Self, At: at,
		})
	}
}

// place is a place of the area of the spawner where a body of the radius fits, by chance, and false
// when the tries find none.
func (action ZoneLayerSpawnerSpawnAction) place(
	context *sim.Context, tiles interface {
		FreeForBody(position state.Vec, radius int32) bool
	}, spec state.SpawnerSpec, radius int32,
) (state.Vec, bool) {
	reach := int(spec.Radius)
	for range spawnerPlaceTries {
		deltaX, deltaY := context.Rand.IntN(2*reach+1)-reach, context.Rand.IntN(2*reach+1)-reach
		if deltaX*deltaX+deltaY*deltaY > reach*reach {
			continue
		}
		at := state.Vec{X: spec.Center.X + int32(deltaX), Y: spec.Center.Y + int32(deltaY)}
		if tiles.FreeForBody(at, radius) {
			return at, true
		}
	}
	return state.Vec{}, false
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerSpawnerSpawnAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.SpawnerID))
	writer.Bool(action.Fill)
}
