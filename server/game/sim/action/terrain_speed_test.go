package action_test

import (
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

// roadMap is a map of 100 by 100 cells with a road on the cells from (x, y) as many wide and high.
func roadMap(t testing.TB, x, y, wide, high int32) *tilemap.TileMap {
	t.Helper()
	road := tilemap.Terrain{Kind: state.TerrainRoad, Cells: tilemaptest.Block(x, y, wide, high)}
	tiles, err := tilemap.New(100, 100, state.Vec{X: 96, Y: 96}, nil, road)
	if err != nil {
		t.Fatal(err)
	}
	return tiles
}

// firstStepOfAMove is how far a person with a speed of 200 a second goes in the first tick of a
// walk east from (800, 800), in a zonelayer of 50 ms ticks, on the map.
func firstStepOfAMove(t *testing.T, tiles *tilemap.TileMap) int32 {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(
		newCharacter(1, "a", 100, 200, 12), state.Vec{X: 800, Y: 800},
	)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	(action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 1200, Y: 800}}),
	}).Apply(
		&sim.Context{Tick: 10}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	return body.Position().X - 800
}

func TestAMoveToGoesFartherInATickFromARoadThanFromOtherGround(t *testing.T) {
	// 200 units a second are 10 in a tick of 50 ms, and the road adds 20 a second: 1 more
	if got := firstStepOfAMove(t, roadMap(t, 0, 0, 1, 1)); got != 10 {
		t.Fatalf("off the road the character went %d units, want 10", got)
	}
	if got := firstStepOfAMove(t, roadMap(t, 50, 50, 1, 1)); got != 11 {
		t.Fatalf("on the road the character went %d units, want 11", got)
	}
}

func TestAMoveToTakesTheGroundOfWhereTheCharacterIsAtTheStartOfEachTick(t *testing.T) {
	// the road is the cells 50 and 51 of the row 50, which are the units 800 to 831: a step that
	// starts on it is 11 units, and the next, which starts at 811, is on it still
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(
		newCharacter(1, "a", 100, 200, 12), state.Vec{X: 800, Y: 800},
	)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, roadMap(t, 50, 50, 2, 1))},
	}
	var run sim.Action[*zonelayerstate.State] = action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 1200, Y: 800}}),
	}
	var steps []int32
	before := int32(800)
	for tick := uint64(10); tick < 15; tick++ {
		run.Apply(
			&sim.Context{Tick: tick}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State](),
		)
		body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
		steps = append(steps, body.Position().X-before)
		before = body.Position().X
		self := reg.TakeSelf()
		if len(self) == 0 {
			break
		}
		run = self[0].Action
	}
	// 800 to 811 to 822 to 833 (the third starts on the road, at 822), then 10 from 833, off it
	want := []int32{11, 11, 11, 10, 10}
	if len(steps) != len(want) {
		t.Fatalf("steps %v, want %v", steps, want)
	}
	for i := range want {
		if steps[i] != want[i] {
			t.Fatalf("steps %v, want %v", steps, want)
		}
	}
}

func TestAnAutoCharacterOnARoadGoesFartherInAReactionThanOffIt(t *testing.T) {
	farthest := func(tiles *tilemap.TileMap) float64 {
		zoneLayerState, reg := anAutoWorld(
			t, state.Group{ID: 3}, state.TargetPlayers, state.Vec{X: 1500, Y: 1500}, state.Group{},
		)
		reg.Stable = testStable{zone: zonestate.NewState(9, tiles)}
		var farthest float64
		for tick := uint64(100); tick < 100+300*autoReaction; tick += autoReaction {
			rabbit, _ := zoneLayerState.CharacterEntityByCharacterID(autoMonster)
			_, moves := runAuto(zoneLayerState, reg, tick)
			for _, move := range moves {
				points := move.Walk.Points()
				farthest = max(farthest, distance(rabbit.Position(), points[len(points)-1]))
			}
		}
		return farthest
	}
	// a rabbit goes 6 units in a tick (120 a second), 7 on a road, and a reaction is 20 ticks
	off := farthest(roadMap(t, 0, 0, 1, 1))
	on := farthest(roadMap(t, 30, 30, 40, 40))
	if off > 6*autoReaction+16 {
		t.Fatalf("off the road a walk was %.0f units, more than a reaction", off)
	}
	if on <= 6*autoReaction+16 || on > 7*autoReaction+16 {
		t.Fatalf("on the road the farthest walk was %.0f units, want between %d and %d",
			on, 6*autoReaction+16, 7*autoReaction+16)
	}
}

// BenchmarkMoveToOnARoad is one tick of a walk of a person, which reads the ground at where it
// starts: on a road, and off it.
func BenchmarkMoveToOnARoad(b *testing.B) {
	for name, tiles := range map[string]*tilemap.TileMap{
		"off the road": roadMap(b, 0, 0, 1, 1),
		"on the road":  roadMap(b, 50, 50, 50, 50),
	} {
		b.Run(name, func(b *testing.B) {
			zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
			zoneLayerState.AddCharacterEntity(
				newCharacter(1, "a", 100, 200, 12), state.Vec{X: 800, Y: 800},
			)
			reg := &sim.ActionRegistry[*zonelayerstate.State]{
				StartConfig: testkit.ConfigSnapshot(b),
				Stable:      testStable{zone: zonestate.NewState(9, tiles)},
			}
			plan := sim.NewPlan[*zonelayerstate.State]()
			move := action.ZoneLayerCharacterMoveToAction{
				CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 1200, Y: 800}}),
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				move.Apply(&sim.Context{Tick: 10}, zoneLayerState, reg, plan)
				reg.TakeSelf()
			}
		})
	}
}
