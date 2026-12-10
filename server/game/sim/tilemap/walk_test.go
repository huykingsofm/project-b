package tilemap_test

import (
	"math"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

const (
	walkSpeed  = 10
	walkRadius = 8
)

// ticksOf runs a walk to its end, from a position, and returns what each tick went through.
func ticksOf(t *testing.T, tileMap *tilemap.TileMap, walk tilemap.Walk,
	at state.Vec) [][]state.Vec {
	t.Helper()
	var ticks [][]state.Vec
	for range 1000 {
		next, path, _ := tileMap.StepWalk(walk, at, walkSpeed, walkRadius)
		if len(path) == 0 {
			return ticks
		}
		ticks = append(ticks, path)
		walk, at = next, path[len(path)-1]
		if walk.Done() {
			return ticks
		}
	}
	t.Fatal("the walk did not end")
	return nil
}

// everyUnits is a point every `step` units along the line y = 100 from x = from, the last at `to`.
func everyUnits(step, from, to int32) []state.Vec {
	var points []state.Vec
	for x := from + step; x < to; x += step {
		points = append(points, state.Vec{X: x, Y: 100})
	}
	return append(points, state.Vec{X: to, Y: 100})
}

func lengthOf(from state.Vec, path []state.Vec) float64 {
	total := 0.0
	for _, at := range path {
		total += math.Hypot(float64(at.X-from.X), float64(at.Y-from.Y))
		from = at
	}
	return total
}

func TestAWalkThatReachesAPointGoesOnAlongTheNextStretchWithWhatIsLeftOfItsSpeed(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, nil)
	start := state.Vec{X: 100, Y: 100}
	w := tilemap.NewWalk([]state.Vec{{X: 164, Y: 100}, {X: 164, Y: 200}})
	ticks := ticksOf(t, m, w, start)
	// the first six ticks end at 110 .. 160 on the first stretch, the seventh reaches the point
	// after 4 units and goes on 6 units along the second
	if got, want := ticks[5], []state.Vec{{X: 160, Y: 100}}; len(got) != 1 || got[0] != want[0] {
		t.Fatalf("the sixth tick went through %v, want %v", got, want)
	}
	want := []state.Vec{{X: 164, Y: 100}, {X: 164, Y: 106}}
	if got := ticks[6]; len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("the seventh tick went through %v, want %v", got, want)
	}
	if got := ticks[7]; len(got) != 1 || got[0] != (state.Vec{X: 164, Y: 116}) {
		t.Fatalf("the eighth tick went through %v, want [{164 116}]", got)
	}
	last := ticks[len(ticks)-1]
	if last[len(last)-1] != (state.Vec{X: 164, Y: 200}) {
		t.Fatalf("the walk ends at %v, want {164 200}", last[len(last)-1])
	}
}

func TestAWalkGoesTheSameDistanceEachTickWhateverThePointsOnItsWay(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, nil)
	start := state.Vec{X: 100, Y: 100}
	for name, points := range map[string][]state.Vec{
		"a point":                {{X: 400, Y: 100}},
		"a point every 17 units": everyUnits(17, 100, 400),
		"a corner":               {{X: 250, Y: 100}, {X: 250, Y: 250}},
	} {
		ticks := ticksOf(t, m, tilemap.NewWalk(points), start)
		at := start
		for i, path := range ticks[:len(ticks)-1] {
			if got := lengthOf(at, path); got < 9.9 || got > 10.1 {
				t.Errorf("%s: tick %d went %.2f units, want 10", name, i, got)
			}
			at = path[len(path)-1]
		}
	}
}

func TestAWalkEndsWhereAWallStopsItAndOneThatIsBlockedAtOnceMakesNoStep(t *testing.T) {
	// the wall is the tile that holds x from 192 to 255
	walls := tilemaptest.Join(tilemaptest.Block(12, 4, 4, 4), tilemaptest.Block(12, 8, 4, 4))
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, walls)
	w := tilemap.NewWalk([]state.Vec{{X: 400, Y: 130}})
	ticks := ticksOf(t, m, w, state.Vec{X: 100, Y: 130})
	if len(ticks) == 0 {
		t.Fatal("the walk made no step")
	}
	last := ticks[len(ticks)-1]
	if got := last[len(last)-1]; got.X > 192-walkRadius {
		t.Fatalf("the walk went to %v, into the wall", got)
	}
	next, path, _ := m.StepWalk(tilemap.NewWalk([]state.Vec{{X: 400, Y: 130}}),
		state.Vec{X: 192 - walkRadius, Y: 130}, walkSpeed, walkRadius)
	if len(path) != 0 || !next.Done() {
		t.Fatalf("a walk blocked at once went through %v and is done: %v", path, next.Done())
	}
}

func TestAWalkWhoseBodyIsAtItsLastPointMakesNoStepAndIsDone(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, nil)
	at := state.Vec{X: 120, Y: 100}
	next, path, _ := m.StepWalk(tilemap.NewWalk([]state.Vec{at}), at, walkSpeed, walkRadius)
	if len(path) != 0 || !next.Done() {
		t.Fatalf("a body at its last point went through %v and is done: %v", path, next.Done())
	}
}

func TestAWalkSharesNothingWithItsClone(t *testing.T) {
	w := tilemap.NewWalk([]state.Vec{{X: 164, Y: 100}, {X: 164, Y: 200}})
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, nil)
	_, path, _ := m.StepWalk(w, state.Vec{X: 100, Y: 100}, walkSpeed, walkRadius)
	if len(path) != 1 || path[0].Y != 100 || path[0].X <= 100 {
		t.Fatalf("the walk goes through %v", path)
	}
	if err := aliasing.Disjoint(w, w.Clone()); err != nil {
		t.Fatalf("the clone shares memory with the walk: %v", err)
	}
}

func TestAWalkComesBackAsItWasWrittenWithItsProgress(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, nil)
	w, path, _ := m.StepWalk(tilemap.NewWalk([]state.Vec{{X: 164, Y: 100}, {X: 164, Y: 200}}),
		state.Vec{X: 100, Y: 100}, walkSpeed, walkRadius)
	at := path[len(path)-1]
	var out binary.Writer
	w.Encode(&out)
	read, err := tilemap.DecodeWalk(binary.NewReader(out.B), 1)
	if err != nil {
		t.Fatal(err)
	}
	want, wantPath, _ := m.StepWalk(w, at, walkSpeed, walkRadius)
	got, gotPath, _ := m.StepWalk(read, at, walkSpeed, walkRadius)
	if len(wantPath) != len(gotPath) || gotPath[0] != wantPath[0] || got.Done() != want.Done() {
		t.Fatalf("the walk that was read goes %v, the one written goes %v", gotPath, wantPath)
	}
}

func BenchmarkStepWalk(b *testing.B) {
	m := tilemaptest.New(b, 40, 20, state.Vec{X: 96, Y: 96}, nil)
	w := tilemap.NewWalk([]state.Vec{{X: 164, Y: 100}, {X: 164, Y: 200}})
	// the tick that reaches the first point and goes on along the second, the longest of a walk
	at := state.Vec{X: 160, Y: 100}
	b.ReportAllocs()
	for b.Loop() {
		m.StepWalk(w, at, walkSpeed, walkRadius)
	}
}

func TestAWalkThatSlidesAlongAWallNeverGoesFasterThanItsSpeedAfterIt(t *testing.T) {
	var walls []tilemap.Cell
	for x := range int32(10) {
		walls = append(walls, tilemap.Cell{X: x, Y: 8}, tilemap.Cell{X: x, Y: 9})
	}
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 96}, walls)
	start := state.Vec{X: 100, Y: 100}
	w := tilemap.NewWalk([]state.Vec{{X: 300, Y: 220}})
	ticks := ticksOf(t, m, w, start)
	if len(ticks) < 10 {
		t.Fatalf("the walk went on for %d ticks only: %v", len(ticks), ticks)
	}
	slid := false
	from := start
	for i, path := range ticks {
		length := lengthOf(from, path)
		if length < walkSpeed-1 {
			slid = true
		}
		if length > walkSpeed+1 {
			t.Fatalf("the tick %d went %.1f units, more than the speed %d: %v", i+1, length,
				walkSpeed, path)
		}
		from = path[len(path)-1]
	}
	if !slid {
		t.Fatal("the walk never slid along the wall, so the test shows nothing")
	}
}
