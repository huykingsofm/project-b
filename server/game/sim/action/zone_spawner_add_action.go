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
	reader *binary.Reader, version codec.Version,
) (ZoneSpawnerAddAction, error) {
	var action ZoneSpawnerAddAction
	var err error
	if action.Spec, err = state.DecodeSpawnerSpec(reader, version); err != nil {
		return action, err
	}
	if action.Template, err = state.DecodeCharacterTemplate(
		reader, version, SkillDecoder{},
	); err != nil {
		return action, err
	}
	if action.Group, err = state.DecodeGroup(reader); err != nil {
		return action, err
	}
	return action, reader.Err()
}

func (action ZoneSpawnerAddAction) ID() sim.ActionID { return ZoneSpawnerAddActionID }

func (action ZoneSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (action ZoneSpawnerAddAction) Actor() any { return nil }

// Clone returns the action with a template of its own.
func (action ZoneSpawnerAddAction) Clone() sim.Action[*zonestate.State] {
	action.Template = action.Template.Clone()
	return action
}

// Apply adds the spawner and sends it to the zonelayers; a message that fails is sent again, since
// a zonelayer that never gets it never has the monsters.
func (action ZoneSpawnerAddAction) Apply(
	_ *sim.Context, zoneState *zonestate.State, registry *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	spawner := zoneState.AddSpawner(action.Spec, action.Template, action.Group)
	for zoneLayerID := range zoneState.ZoneLayerSlots() {
		registry.Send(zoneLayerID, onfail.Retry{}, ZoneLayerSpawnerAddAction{Spawner: spawner})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneSpawnerAddAction) Encode(writer *binary.Writer) {
	action.Spec.Encode(writer)
	action.Template.Encode(writer)
	action.Group.Encode(writer)
}
