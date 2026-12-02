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
	SpawnerID state.SpawnerID
	Fill      bool
}

// decodeZoneLayerSpawnerSpawnAction reads what Encode wrote.
func decodeZoneLayerSpawnerSpawnAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerSpawnerSpawnAction, error) {
	a := ZoneLayerSpawnerSpawnAction{SpawnerID: r.Uint[state.SpawnerID](), Fill: r.Bool()}
	return a, r.Err()
}

func (a ZoneLayerSpawnerSpawnAction) ID() sim.ActionID { return ZoneLayerSpawnerSpawnActionID }

func (a ZoneLayerSpawnerSpawnAction) Priority() int16 { return PriorityIntent }

func (a ZoneLayerSpawnerSpawnAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerSpawnerSpawnAction) Clone() sim.Action[*zonelayerstate.State] { return a }

// Apply asks the world for the monsters that the spawner lacks and sets the action again.
func (a ZoneLayerSpawnerSpawnAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	spawner, ok := s.SpawnerByID(a.SpawnerID)
	if !ok {
		return
	}
	zone, err := r.Get[zonestate.ReadOnlyZoneState](s.ZoneID())
	if err != nil || !s.OccupancyReady() {
		r.ToSelfAt(c.Tick+1, a)
		return
	}
	next := ZoneLayerSpawnerSpawnAction{SpawnerID: a.SpawnerID}
	r.ToSelfAt(c.Tick+max(spawner.Spec().RefillEveryTicks, 1), next)
	s.DropStalePendingMonsters(a.SpawnerID, c.Tick, spawnerAskTimeout)
	spawner, _ = s.SpawnerByID(a.SpawnerID)
	wanted := min(spawner.Missing(), 1)
	if a.Fill {
		wanted = spawner.Missing()
	}
	tiles := zone.TileMap().WithOccupancy(s.Occupancy())
	spec, template := spawner.Spec(), spawner.Template()
	for range wanted {
		at, found := a.place(c, tiles, spec, template.Radius)
		if !found {
			continue
		}
		s.AddPendingMonsters(a.SpawnerID, 1, c.Tick, spawnerAskTimeout)
		r.Send(s.WorldID(), onfail.Drop{}, WorldCharacterCreateAction{
			Template: template, Group: spawner.Group().ID, SpawnerID: a.SpawnerID,
			ZoneLayerID: c.Self, At: at,
		})
	}
}

// place is a place of the area of the spawner where a body of the radius fits, by chance, and false
// when the tries find none.
func (a ZoneLayerSpawnerSpawnAction) place(
	c *sim.Context, tiles interface {
		FreeForBody(position state.Vec, radius int32) bool
	}, spec state.SpawnerSpec, radius int32,
) (state.Vec, bool) {
	reach := int(spec.Radius)
	for range spawnerPlaceTries {
		dx, dy := c.Rand.IntN(2*reach+1)-reach, c.Rand.IntN(2*reach+1)-reach
		if dx*dx+dy*dy > reach*reach {
			continue
		}
		at := state.Vec{X: spec.Center.X + int32(dx), Y: spec.Center.Y + int32(dy)}
		if tiles.FreeForBody(at, radius) {
			return at, true
		}
	}
	return state.Vec{}, false
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerSpawnerSpawnAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.SpawnerID))
	w.Bool(a.Fill)
}
