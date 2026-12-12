package action_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aTownsfolkWorld is a zonelayer of 50 ms ticks, in a zone that is published, with the townsfolk 1
// at the start of the way from (96, 160) to (300, 160) and the person 2 near it.
func aTownsfolkWorld(
	t *testing.T,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	configuration := testkit.ConfigSnapshot(t)
	way := state.Way{Points: []state.Vec{{X: 96, Y: 160}, {X: 300, Y: 160}}}
	townsfolk, err := zonelayerstate.NewCharacterOfTemplate(
		1, action.TownsfolkTemplateOf(configuration, "farm_pig", 1, way), state.Group{}, 0,
	)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(townsfolk, way.Points[0])
	zoneLayerState.AddCharacterEntity(newCharacter(2, "a", 100, 3, 12), state.Vec{X: 120, Y: 200})
	tiles := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
	registry := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: configuration, Stable: testStable{zone: zonestate.NewState(9, tiles)},
	}
	return zoneLayerState, registry
}

// walkTownsfolk runs the walk of the townsfolk 1 from the tick 1 to the last, with what it sets
// for later, and gives the X of the townsfolk at each tick.
func walkTownsfolk(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	last uint64,
) []int32 {
	random := rand.New(rand.NewPCG(1, 2))
	waiting := []sim.ScheduledAction[*zonelayerstate.State]{
		{At: 1, Action: action.ZoneLayerTownsfolkWalkAction{CharacterID: 1, Go: true}},
	}
	var xs []int32
	for tick := uint64(1); tick <= last; tick++ {
		registry.Tick = tick
		plan := sim.NewPlan[*zonelayerstate.State]()
		var due []sim.Action[*zonelayerstate.State]
		var later []sim.ScheduledAction[*zonelayerstate.State]
		for _, scheduled := range waiting {
			if scheduled.At <= tick {
				due = append(due, scheduled.Action)
			} else {
				later = append(later, scheduled)
			}
		}
		plan.Build(due)
		for entry, ok := plan.Next(8); ok; entry, ok = plan.Next(8) {
			context := &sim.Context{Tick: tick, Rand: random}
			entry.Action().Apply(context, zoneLayerState, registry, plan)
		}
		waiting = append(later, registry.TakeSelf()...)
		body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
		xs = append(xs, body.Position().X)
	}
	return xs
}

func TestATownsfolkWalksToTheEndOfItsWayAndBackAgain(t *testing.T) {
	zoneLayerState, registry := aTownsfolkWorld(t)

	xs := walkTownsfolk(zoneLayerState, registry, 600)

	reachedEnd := -1
	for tick, x := range xs {
		if x == 300 {
			reachedEnd = tick
			break
		}
	}
	if reachedEnd < 0 {
		t.Fatalf("the townsfolk never came to the end of its way: it went to x %d at most",
			slices.Max(xs))
	}
	cameBack := false
	for _, x := range xs[reachedEnd:] {
		if x == 96 {
			cameBack = true
		}
	}
	if !cameBack {
		t.Fatal("the townsfolk never walked back to the start of its way")
	}
}

func TestNoHitHurtsATownsfolk(t *testing.T) {
	zoneLayerState, registry := aTownsfolkWorld(t)
	before, _ := zoneLayerState.CharacterEntityByCharacterID(1)

	runTick(zoneLayerState, registry, 10, action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 2, TargetCharacterID: 1, SkillID: action.NormalAttackSkillID,
		DamageScaleBasisPoints: 100_000,
	})

	after, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if after.Health() != before.Health() {
		t.Fatalf("the townsfolk has %d health of %d after a hit", after.Health(), before.Health())
	}
}
