package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aPersonWorld is a zonelayer, in a zone that is published, with a person away from the spawn
// point (96, 160), dead when `died`.
func aPersonWorld(
	t *testing.T, died bool,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 100, 3, 12), state.Vec{X: 300, Y: 200})
	tiles := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
	registry := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	if body, _ := zoneLayerState.CharacterEntityByCharacterID(1); died {
		zoneLayerState.DamageEntity(body.ID(), 1000, 0)
	}
	return zoneLayerState, registry
}

func TestAPersonThatDiedComesBackAtTheSpawnPointWithAllItsHealth(t *testing.T) {
	zoneLayerState, registry := aPersonWorld(t, true)

	action.ZoneLayerCharacterRespawnAction{CharacterID: 1}.Apply(
		&sim.Context{Tick: 300}, zoneLayerState, registry, sim.NewPlan[*zonelayerstate.State](),
	)

	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Health() != body.MaxHealth() || body.Position() != (state.Vec{X: 96, Y: 160}) {
		t.Fatalf("the person is at %v with %d health, want the spawn point and all its health",
			body.Position(), body.Health())
	}
}

func TestALivingPersonIsNotMovedByARespawn(t *testing.T) {
	zoneLayerState, registry := aPersonWorld(t, false)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)

	action.ZoneLayerCharacterRespawnAction{CharacterID: 1}.Apply(
		&sim.Context{Tick: 300}, zoneLayerState, registry, sim.NewPlan[*zonelayerstate.State](),
	)

	after, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if after.Position() != body.Position() {
		t.Fatalf("a living person was moved to %v", after.Position())
	}
}

func TestADeadPersonCannotChangeWhatItWears(t *testing.T) {
	zoneLayerState, registry, _, sword := newInventoryActionTestLayer(t)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	zoneLayerState.DamageEntity(body.ID(), 1_000_000, 0)

	runTick(zoneLayerState, registry, 10,
		action.ZoneLayerCharacterItemEquipAction{CharacterID: 1, InventoryItemID: sword})

	if worn := wornBy(zoneLayerState); len(worn) != 0 {
		t.Fatalf("a dead person wears %v", worn)
	}
}
