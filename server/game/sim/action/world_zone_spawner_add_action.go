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
	reader *binary.Reader, version codec.Version,
) (WorldZoneSpawnerAddAction, error) {
	action := WorldZoneSpawnerAddAction{ZoneID: reader.Uint[sim.StateID]()}
	var err error
	if action.Place, err = state.DecodeSpawnerPlace(reader, version); err != nil {
		return action, err
	}
	return action, reader.Err()
}

func (action WorldZoneSpawnerAddAction) ID() sim.ActionID { return WorldZoneSpawnerAddActionID }

func (action WorldZoneSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (action WorldZoneSpawnerAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action WorldZoneSpawnerAddAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply sends the zone the spawner. A zone that the world does not list, and a species that has no
// monster, are logged and give none.
func (action WorldZoneSpawnerAddAction) Apply(
	_ *sim.Context, worldState *worldstate.State, registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	if !slices.Contains(worldState.ZoneIDs(), action.ZoneID) {
		logging.Warn("action: a spawner for a zone that the world does not list is left out",
			"zone", action.ZoneID)
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](action.ZoneID)
	if err != nil {
		registry.ToSelf(action)
		return
	}
	template, isMonster := characterTemplateOf(
		action.Place.Species, 0, registry.Config(), zone.TickMs(),
	)
	spec, hasLimits := monsterSpawnerSpecOf(action.Place, registry.Config(), zone.TickMs())
	if !isMonster || !hasLimits {
		logging.Warn("action: a spawner of a species that has no monster is left out",
			"zone", action.ZoneID, "species", action.Place.Species)
		return
	}
	registry.Send(
		action.ZoneID, onfail.Retry{},
		ZoneSpawnerAddAction{Spec: spec, Template: template, Group: worldState.RegisterGroup()},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldZoneSpawnerAddAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.ZoneID))
	action.Place.Encode(writer)
}
