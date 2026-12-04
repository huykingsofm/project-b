package action_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// lootConfiguration is a rabbit that always drops 2 furs, never a sword, sometimes a pill, and
// names an item that is none, which is left out.
var lootConfiguration = map[string]string{
	"monster.rabbit.loot": `["rabbit_fur", "sword", "healing_pill", "stone"]`,

	"monster.rabbit.loot.rabbit_fur.chance_basis_points":   "10000",
	"monster.rabbit.loot.rabbit_fur.count":                 "2",
	"monster.rabbit.loot.sword.chance_basis_points":        "0",
	"monster.rabbit.loot.sword.count":                      "1",
	"monster.rabbit.loot.healing_pill.chance_basis_points": "5000",
	"monster.rabbit.loot.healing_pill.count":               "1",
	"zonelayer.item.expiry_milliseconds":                   "1000",
}

// dropLoot runs the loot of a rabbit that died at the point, with the random numbers of the seed,
// in a zonelayer whose tick is 50 milliseconds, and returns what lies on the ground.
func dropLoot(t *testing.T, seed uint64, at state.Vec) []entityItem {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshotWith(t, lootConfiguration),
	}
	plan := sim.NewPlan[*zonelayerstate.State]()
	plan.Build([]sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterLootDropAction{Species: state.SpeciesRabbit, At: at},
	})
	ctx := &sim.Context{Tick: 10, Rand: rand.New(rand.NewPCG(seed, seed))}
	for {
		entry, ok := plan.Next(8)
		if !ok {
			break
		}
		entry.Action().Apply(ctx, zoneLayerState, reg, plan)
	}
	for _, id := range zoneLayerState.EntityIDsOfKind(state.ItemKindID) {
		if item, _ := zoneLayerState.ItemEntityByID(id); item.Expiry() != 20 {
			t.Fatalf("an item lies for %d ticks, want 20: 1000 ms of 50 ms ticks", item.Expiry())
		}
	}
	return itemsOnTheGround(zoneLayerState)
}

func TestARabbitDropsEachItemOfItsLootByItsChanceWhereItDied(t *testing.T) {
	at := state.Vec{X: 700, Y: 300}
	pills := 0
	for seed := range uint64(40) {
		dropped := dropLoot(t, seed, at)
		if !slices.Contains(dropped, entityItem{action.RabbitFurItemID, 2, at}) {
			t.Fatalf("seed %d dropped %+v, want the 2 furs that always drop", seed, dropped)
		}
		for _, item := range dropped {
			switch item.itemID {
			case action.SwordItemID:
				t.Fatalf("seed %d dropped a sword, which never drops", seed)
			case action.HealingPillItemID:
				pills++
			}
		}
	}
	if pills == 0 || pills == 40 {
		t.Fatalf("a pill dropped %d times of 40, want some and not all with a chance of half",
			pills)
	}
}

func TestTheSameRandomNumbersDropTheSameLoot(t *testing.T) {
	at := state.Vec{X: 700, Y: 300}
	for seed := range uint64(10) {
		if first, again := dropLoot(t, seed, at), dropLoot(t, seed, at); !slices.Equal(
			first, again,
		) {
			t.Fatalf("seed %d dropped %+v and then %+v", seed, first, again)
		}
	}
}

func TestACharacterOfASpeciesWithNoLootDropsNothing(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshotWith(t, lootConfiguration),
	}
	runTick(zoneLayerState, reg, 10, action.ZoneLayerCharacterLootDropAction{
		Species: state.SpeciesPerson, At: state.Vec{X: 1, Y: 1},
	})
	if got := zoneLayerState.EntityCount(); got != 0 {
		t.Fatalf("a person dropped %d items", got)
	}
}
