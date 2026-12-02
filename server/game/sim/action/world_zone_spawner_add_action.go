package action

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// WorldZoneSpawnerAddAction puts a spawner of monsters in a zone, at the place given. The world
// reads the configuration (what a monster of the species is, how many live at once and how often
// one is made) and registers the group of the monsters, and sends the zone the spawner that results
// (ZoneSpawnerAddAction). It waits for the zone to be published, since the length of the tick of
// the zone says how many ticks pass between two monsters.
type WorldZoneSpawnerAddAction struct {
	ZoneID sim.StateID
	Place  state.SpawnerPlace
}

// decodeWorldZoneSpawnerAddAction reads what Encode wrote.
func decodeWorldZoneSpawnerAddAction(
	r *binary.Reader, version codec.Version,
) (WorldZoneSpawnerAddAction, error) {
	a := WorldZoneSpawnerAddAction{ZoneID: r.Uint[sim.StateID]()}
	var err error
	if a.Place, err = state.DecodeSpawnerPlace(r, version); err != nil {
		return a, err
	}
	return a, r.Err()
}

func (a WorldZoneSpawnerAddAction) ID() sim.ActionID { return WorldZoneSpawnerAddActionID }

func (a WorldZoneSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (a WorldZoneSpawnerAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a WorldZoneSpawnerAddAction) Clone() sim.Action[*worldstate.State] { return a }

// Apply sends the zone the spawner. A zone that the world does not list, and a species that has no
// monster, are logged and give none.
func (a WorldZoneSpawnerAddAction) Apply(
	_ *sim.Context, s *worldstate.State, r *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	if !slices.Contains(s.ZoneIDs(), a.ZoneID) {
		logging.Warn("action: a spawner for a zone that the world does not list is left out",
			"zone", a.ZoneID)
		return
	}
	zone, err := r.Get[zonestate.ReadOnlyZoneState](a.ZoneID)
	if err != nil {
		r.ToSelf(a)
		return
	}
	template, isMonster := characterTemplateOf(a.Place.Species, r.Config(), zone.TickMs())
	spec, hasLimits := monsterSpawnerSpecOf(a.Place, r.Config(), zone.TickMs())
	if !isMonster || !hasLimits {
		logging.Warn("action: a spawner of a species that has no monster is left out",
			"zone", a.ZoneID, "species", a.Place.Species)
		return
	}
	r.Send(
		a.ZoneID, onfail.Retry{},
		ZoneSpawnerAddAction{Spec: spec, Template: template, Group: s.RegisterGroup()},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a WorldZoneSpawnerAddAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.ZoneID))
	a.Place.Encode(w)
}
