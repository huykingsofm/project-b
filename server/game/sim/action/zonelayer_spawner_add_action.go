package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSpawnerAddAction puts a spawner in the zonelayer and begins its work. It is the message
// that the zone sends each of its zonelayers for each spawner (ZoneSpawnerAddAction and
// ZoneSpawnersSendAction); one that the zonelayer has already is not made again.
type ZoneLayerSpawnerAddAction struct {
	Spawner entity.SpawnerEntity
}

// decodeZoneLayerSpawnerAddAction reads what Encode wrote.
func decodeZoneLayerSpawnerAddAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerSpawnerAddAction, error) {
	spawner, err := entity.DecodeSpawnerEntity(reader, version, SkillDecoder{})
	return ZoneLayerSpawnerAddAction{Spawner: spawner}, err
}

func (action ZoneLayerSpawnerAddAction) ID() sim.ActionID { return ZoneLayerSpawnerAddActionID }

func (action ZoneLayerSpawnerAddAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerSpawnerAddAction) Actor() any { return nil }

// Clone returns the action with a spawner of its own.
func (action ZoneLayerSpawnerAddAction) Clone() sim.Action[*zonelayerstate.State] {
	action.Spawner = action.Spawner.Clone()
	return action
}

// Apply makes the spawner, which fills itself at the next tick.
func (action ZoneLayerSpawnerAddAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if zoneLayerState.AddSpawner(action.Spawner) {
		registry.ToSelfAt(
			context.Tick+1, ZoneLayerSpawnerSpawnAction{SpawnerID: action.Spawner.ID(), Fill: true},
		)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerSpawnerAddAction) Encode(
	writer *binary.Writer,
) {
	action.Spawner.Encode(writer)
}
