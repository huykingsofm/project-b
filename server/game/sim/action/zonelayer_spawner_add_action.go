package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSpawnerAddAction puts a spawner in the zonelayer and begins its work: the world makes
// the spawner from its configuration and sends it, with the template of its monsters and the group
// that the world registered for them (WorldZoneLayerAddAction).
type ZoneLayerSpawnerAddAction struct {
	Spec     state.SpawnerSpec
	Template state.CharacterTemplate
	Group    state.Group
}

// decodeZoneLayerSpawnerAddAction reads what Encode wrote.
func decodeZoneLayerSpawnerAddAction(
	r *binary.Reader, version codec.Version,
) (ZoneLayerSpawnerAddAction, error) {
	var a ZoneLayerSpawnerAddAction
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

func (a ZoneLayerSpawnerAddAction) ID() sim.ActionID { return ZoneLayerSpawnerAddActionID }

func (a ZoneLayerSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (a ZoneLayerSpawnerAddAction) Actor() any { return nil }

// Clone returns the action with a template of its own.
func (a ZoneLayerSpawnerAddAction) Clone() sim.Action[*zonelayerstate.State] {
	a.Template = a.Template.Clone()
	return a
}

// Apply makes the spawner, which fills itself at the next tick.
func (a ZoneLayerSpawnerAddAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	id := s.AddSpawner(a.Spec, a.Template, a.Group)
	r.ToSelfAt(c.Tick+1, ZoneLayerSpawnerSpawnAction{SpawnerID: id, Fill: true})
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerSpawnerAddAction) Encode(w *binary.Writer) {
	a.Spec.Encode(w)
	a.Template.Encode(w)
	a.Group.Encode(w)
}
