package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneSpawnerAddAction puts a spawner in the zone, which gives it its ID, and tells each zonelayer
// that the zone knows (ZoneLayerSpawnerAddAction). A zonelayer that the zone lists later asks for
// the spawners that it has (ZoneSpawnersSendAction), so every pair of a zonelayer and a spawner is
// told, and a zonelayer takes one once. It is
// the message that the world sends the zone (WorldZoneSpawnerAddAction), with what the world made
// from the configuration: the spec, the template of the monsters and the group that they are in.
type ZoneSpawnerAddAction struct {
	Spec     state.SpawnerSpec
	Template state.CharacterTemplate
	Group    state.Group
}

// decodeZoneSpawnerAddAction reads what Encode wrote.
func decodeZoneSpawnerAddAction(
	r *binary.Reader, version codec.Version,
) (ZoneSpawnerAddAction, error) {
	var a ZoneSpawnerAddAction
	var err error
	if a.Spec, err = state.DecodeSpawnerSpec(r, version); err != nil {
		return a, err
	}
	if a.Template, err = state.DecodeCharacterTemplate(r, version, SkillDecoder{}); err != nil {
		return a, err
	}
	if a.Group, err = state.DecodeGroup(r); err != nil {
		return a, err
	}
	return a, r.Err()
}

func (a ZoneSpawnerAddAction) ID() sim.ActionID { return ZoneSpawnerAddActionID }

func (a ZoneSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (a ZoneSpawnerAddAction) Actor() any { return nil }

// Clone returns the action with a template of its own.
func (a ZoneSpawnerAddAction) Clone() sim.Action[*zonestate.State] {
	a.Template = a.Template.Clone()
	return a
}

// Apply adds the spawner and sends it to the zonelayers; a message that fails is sent again, since
// a zonelayer that never gets it never has the monsters.
func (a ZoneSpawnerAddAction) Apply(
	_ *sim.Context, s *zonestate.State, r *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	spawner := s.AddSpawner(a.Spec, a.Template, a.Group)
	for zoneLayerID := range s.ZoneLayerSlots() {
		r.Send(zoneLayerID, onfail.Retry{}, ZoneLayerSpawnerAddAction{Spawner: spawner})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneSpawnerAddAction) Encode(w *binary.Writer) {
	a.Spec.Encode(w)
	a.Template.Encode(w)
	a.Group.Encode(w)
}
