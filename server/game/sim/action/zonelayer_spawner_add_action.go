package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSpawnerAddAction puts a spawner in the zonelayer and begins its work. It is the message
// that the zone sends each of its zonelayers for each spawner, once (ZoneSpawnerAddAction and
// ZoneZoneLayerAddAction); one that the zonelayer has already is not made again.
type ZoneLayerSpawnerAddAction struct {
	Spawner entity.SpawnerEntity
}

// decodeZoneLayerSpawnerAddAction reads what Encode wrote.
func decodeZoneLayerSpawnerAddAction(
	r *binary.Reader, version codec.Version,
) (ZoneLayerSpawnerAddAction, error) {
	spawner, err := entity.DecodeSpawnerEntity(r, version, SkillDecoder{})
	return ZoneLayerSpawnerAddAction{Spawner: spawner}, err
}

func (a ZoneLayerSpawnerAddAction) ID() sim.ActionID { return ZoneLayerSpawnerAddActionID }

func (a ZoneLayerSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (a ZoneLayerSpawnerAddAction) Actor() any { return nil }

// Clone returns the action with a spawner of its own.
func (a ZoneLayerSpawnerAddAction) Clone() sim.Action[*zonelayerstate.State] {
	a.Spawner = a.Spawner.Clone()
	return a
}

// Apply makes the spawner, which fills itself at the next tick.
func (a ZoneLayerSpawnerAddAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if s.AddSpawner(a.Spawner) {
		r.ToSelfAt(c.Tick+1, ZoneLayerSpawnerSpawnAction{SpawnerID: a.Spawner.ID(), Fill: true})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerSpawnerAddAction) Encode(w *binary.Writer) { a.Spawner.Encode(w) }
