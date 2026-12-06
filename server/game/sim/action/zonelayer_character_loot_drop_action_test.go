package action_test

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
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

// dropLoot runs the loot of a rabbit of the configuration that died at the point, with the random
// numbers of the seed, in a zonelayer whose tick is 50 milliseconds, on a map of 100 by 100 cells
// with the walls, and returns what lies on the ground.
func dropLoot(
	t *testing.T, seed uint64, at state.Vec, configuration map[string]string, walls []tilemap.Cell,
) []entityItem {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.PrepareOccupancy(100, 100)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshotWith(t, configuration),
		Stable: testStable{zone: zonestate.NewState(
			9, tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, walls),
		)},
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
		if item, _ := zoneLayerState.ItemEntityByID(id); item.Expiry() != ctx.Tick+20 {
			t.Fatalf("an item lies until the tick %d, want %d: 1000 ms of 50 ms ticks from now",
				item.Expiry(), ctx.Tick+20)
		}
	}
	return itemsOnTheGround(zoneLayerState)
}

func TestARabbitDropsEachItemOfItsLootByItsChanceAroundWhereItDied(t *testing.T) {
	at := state.Vec{X: 700, Y: 300}
	firstPlace := state.Vec{X: 676, Y: 276}
	pills := 0
	for seed := range uint64(40) {
		dropped := dropLoot(t, seed, at, lootConfiguration, nil)
		if !slices.Contains(dropped, entityItem{action.RabbitFurItemID, 2, firstPlace}) {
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
		first := dropLoot(t, seed, at, lootConfiguration, nil)
		if again := dropLoot(t, seed, at, lootConfiguration, nil); !slices.Equal(first, again) {
			t.Fatalf("seed %d dropped %+v and then %+v", seed, first, again)
		}
	}
}

func TestTheItemsOfOneDeathLieApartOnTheRingAroundWhereItDiedAndSkipAWall(t *testing.T) {
	everyItem := maps.Clone(lootConfiguration)
	everyItem["monster.rabbit.loot.sword.chance_basis_points"] = "10000"
	everyItem["monster.rabbit.loot.healing_pill.chance_basis_points"] = "10000"
	// the cell (41, 17) holds (656, 276), the first place of the ring around (680, 300)
	got := dropLoot(t, 1, state.Vec{X: 680, Y: 300}, everyItem, tilemaptest.Block(41, 17, 1, 1))
	want := []entityItem{
		{action.RabbitFurItemID, 2, state.Vec{X: 680, Y: 276}},
		{action.SwordItemID, 1, state.Vec{X: 704, Y: 276}},
		{action.HealingPillItemID, 1, state.Vec{X: 704, Y: 300}},
	}
	order := func(a, b entityItem) int { return int(a.itemID) - int(b.itemID) }
	slices.SortFunc(got, order)
	slices.SortFunc(want, order)
	if !slices.Equal(got, want) {
		t.Fatalf("the loot lies at %+v, want %+v: on the ring around where the rabbit died, "+
			"24 units apart, past the wall, and not where it died", got, want)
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

func TestTheLootOfARabbitFallsFromWhereItDied(t *testing.T) {
	at := state.Vec{X: 700, Y: 300}
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.PrepareOccupancy(100, 100)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshotWith(t, lootConfiguration),
		Stable:      testStable{zone: zonestate.NewState(9, tilemaptest.New(t, 100, 100, at, nil))},
	}
	plan := sim.NewPlan[*zonelayerstate.State]()
	(action.ZoneLayerCharacterLootDropAction{Species: state.SpeciesRabbit, At: at}).Apply(
		&sim.Context{Tick: 10, Rand: rand.New(rand.NewPCG(1, 1))}, zoneLayerState, reg, plan,
	)
	entry, planned := plan.Next(8)
	added, isAdd := entry.Action().(action.ZoneLayerItemEntityAddAction)
	if !planned || !isAdd || added.From != at || added.At == at {
		t.Fatalf("the first item of the loot is %+v, want it to fall from %v to a place around it",
			entry, at)
	}
}
