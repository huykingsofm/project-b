package tilemap_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
)

// aWallOfCells is a wall of cells from (x, y) down for `length` cells.
func aWallOfCells(x, y, length int32) []tilemap.Cell {
	var walls []tilemap.Cell
	for k := range length {
		walls = append(walls, tilemap.Cell{X: x, Y: y + k})
	}
	return walls
}

// walkTo walks the points from a position and says where the body is when the walk ends.
func walkTo(readOnlyTileMap tilemap.ReadOnlyTileMap, from state.Vec, points []state.Vec,
	radius int32) state.Vec {
	w, at := tilemap.NewWalk(points), from
	for range 5000 {
		next, path, _ := readOnlyTileMap.StepWalk(w, at, 6, radius)
		if len(path) == 0 {
			break
		}
		w, at = next, path[len(path)-1]
		if w.Done() {
			break
		}
	}
	return at
}

func TestAWayInTheOpenIsTheStretchToThePointWithAPointEverySixtyFourUnits(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	from, target := state.Vec{X: 200, Y: 200}, state.Vec{X: 520, Y: 200}
	got := m.FindPath(from, target, 16, 6, tilemap.PathOptions{MaxPoints: 512})
	if len(got) != 6 || got[len(got)-1] != target {
		t.Fatalf("the way is %v, want 5 points between and the point", got)
	}
	for _, p := range got {
		if p.Y != 200 {
			t.Fatalf("the way leaves the line: %v", got)
		}
	}
	if m.FindPath(from, from, 16, 6, tilemap.PathOptions{MaxPoints: 512}) != nil {
		t.Fatal("there is a way from a position to itself")
	}
}

func TestAWayGoesRoundAWallAndTheBodyWalksItToItsEnd(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, aWallOfCells(20, 5, 30))
	from, target := state.Vec{X: 250, Y: 400}, state.Vec{X: 450, Y: 400}
	got := m.FindPath(from, target, 16, 6, tilemap.PathOptions{MaxPoints: 512})
	if len(got) == 0 || got[len(got)-1] != target {
		t.Fatalf("the way is %v, want one that ends at the point", got)
	}
	if end := walkTo(m, from, got, 16); end != target {
		t.Fatalf("the body that walks the way ends at %v, want %v", end, target)
	}
	if direct := tilemap.NewWalk([]state.Vec{target}); direct.Done() {
		t.Fatal("a walk with a point is done")
	}
	if end := walkTo(m, from, []state.Vec{target}, 16); end == target {
		t.Fatal("the straight walk gets to the point through the wall: the test shows nothing")
	}
}

func TestAPointInAWallIsAWayToTheNearestPlaceWhereTheBodyFits(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, aWallOfCells(20, 5, 30))
	from, inWall := state.Vec{X: 200, Y: 200}, state.Vec{X: 328, Y: 200}
	got := m.FindPath(from, inWall, 16, 6, tilemap.PathOptions{MaxPoints: 512})
	if len(got) == 0 {
		t.Fatal("there is no way to a point in a wall")
	}
	end := got[len(got)-1]
	if !m.FreeForBody(end, 16) || end == inWall {
		t.Fatalf("the way ends at %v, which is not a place where the body fits", end)
	}
}

func TestAWayThatMustGoFartherThanTheWindowIsNotFound(t *testing.T) {
	// a wall that cuts the whole map: the other side cannot be reached at all
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, aWallOfCells(50, 0, 100))
	from, target := state.Vec{X: 400, Y: 400}, state.Vec{X: 1200, Y: 400}
	if got := m.FindPath(from, target, 16, 6, tilemap.PathOptions{MaxPoints: 512}); got != nil {
		t.Fatalf("there is a way through a wall that closes the map: %v", got)
	}
}

func TestAWayHasNoMorePointsThanTheMostItIsGivenAndEndsAtThePoint(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	from, target := state.Vec{X: 100, Y: 100}, state.Vec{X: 1500, Y: 100}
	got := m.FindPath(from, target, 16, 6, tilemap.PathOptions{MaxPoints: 5})
	if len(got) > 5 || len(got) == 0 || got[len(got)-1] != target {
		t.Fatalf("the way is %v, want at most 5 points and the last at the point", got)
	}
}

func TestABodyThatSeesAPlaceCanWalkInALineToIt(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, aWallOfCells(20, 5, 30))
	if !m.Sees(state.Vec{X: 100, Y: 100}, state.Vec{X: 200, Y: 160}, 16) {
		t.Fatal("a body does not see a place in the open")
	}
	if m.Sees(state.Vec{X: 250, Y: 400}, state.Vec{X: 450, Y: 400}, 16) {
		t.Fatal("a body sees through a wall")
	}
}

// BenchmarkFindPath is a way of about 800 units round a wall and the walls of a village, found in
// a window round its two positions and in the whole map of 400 by 400 cells.
func BenchmarkFindPath(b *testing.B) {
	var walls []tilemap.Cell
	for k := range int32(60) {
		x, y := (k*37)%380+10, (k*53)%380+10
		walls = append(walls, aWallOfCells(x, y, 7)...)
		for j := range int32(5) {
			walls = append(walls, tilemap.Cell{X: x + 1, Y: y + j})
		}
	}
	walls = append(walls, aWallOfCells(94, 105, 30)...) // between the two positions
	m := tilemaptest.New(b, 400, 400, state.Vec{X: 16, Y: 16}, walls)
	from, target := state.Vec{X: 1400, Y: 1900}, state.Vec{X: 1700, Y: 1900}
	for _, c := range []struct {
		name string
		o    tilemap.PathOptions
	}{
		{"window", tilemap.PathOptions{MaxPoints: 512}},
		{"whole map", tilemap.PathOptions{MaxPoints: 512, WholeMap: true}},
	} {
		if len(m.FindPath(from, target, 16, 6, c.o)) == 0 {
			b.Fatalf("%s: no way", c.name)
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m.FindPath(from, target, 16, 6, c.o)
			}
		})
	}
}

func TestARandomNearbyPlaceIsOneWhereTheBodyFitsWithinTheLimitAndIsRepeatedBySeed(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, aWallOfCells(52, 45, 10))
	from := state.Vec{X: 800, Y: 800}
	limit := tilemap.PlaceLimit{Center: from, Range: 200, MaxDistance: 120}
	seen := map[state.Vec]bool{}
	for seed := range uint64(60) {
		place, ok := m.RandomNearbyPlace(from, 16, limit, rand.New(rand.NewPCG(seed, 1)))
		if !ok || !m.FreeForBody(place, 16) {
			t.Fatalf("the place %v is not one where the body fits (%v)", place, ok)
		}
		dx, dy := float64(place.X-from.X), float64(place.Y-from.Y)
		if math.Hypot(dx, dy) > 120 {
			t.Fatalf("the place %v is %.0f units away, the limit is 120", place, math.Hypot(dx, dy))
		}
		again, _ := m.RandomNearbyPlace(from, 16, limit, rand.New(rand.NewPCG(seed, 1)))
		if again != place {
			t.Fatalf("the same seed gave %v and %v", place, again)
		}
		seen[place] = true
	}
	if len(seen) < 15 {
		t.Fatalf("60 seeds gave %d places, want many different ones", len(seen))
	}
}

func TestARandomNearbyPlaceStaysWithinTheRangeOfItsCenter(t *testing.T) {
	m := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	from := state.Vec{X: 800, Y: 800}
	limit := tilemap.PlaceLimit{Center: state.Vec{X: 900, Y: 800}, Range: 130, MaxDistance: 400}
	for seed := range uint64(60) {
		place, ok := m.RandomNearbyPlace(from, 16, limit, rand.New(rand.NewPCG(seed, 2)))
		if !ok || math.Hypot(float64(place.X-900), float64(place.Y-800)) > 130 {
			t.Fatalf("the place %v is out of the range of the center (%v)", place, ok)
		}
	}
	if _, ok := m.RandomNearbyPlace(
		state.Vec{X: 3000, Y: 3000}, 16, limit, rand.New(rand.NewPCG(1, 1)),
	); ok {
		t.Fatal("a body far from the range got a place")
	}
}

func TestARandomNearbyPlaceFavoursNoWayWhereverTheBodyStands(t *testing.T) {
	m := tilemaptest.New(t, 400, 400, state.Vec{X: 3200, Y: 3200}, nil)
	for _, from := range []state.Vec{
		{X: 3200, Y: 3200}, {X: 3208, Y: 3208}, {X: 3207, Y: 3193}, {X: 3201, Y: 3215},
	} {
		limit := tilemap.PlaceLimit{Center: from, Range: 32_000, MaxDistance: 200}
		random := rand.New(rand.NewPCG(3, 4))
		var sumX, sumY, count int64
		for range 4_000 {
			place, ok := m.RandomNearbyPlace(from, 12, limit, random)
			if !ok {
				t.Fatalf("no place from %v", from)
			}
			sumX += int64(place.X - from.X)
			sumY += int64(place.Y - from.Y)
			count++
		}
		meanX, meanY := float64(sumX)/float64(count), float64(sumY)/float64(count)
		if math.Abs(meanX) > 8 || math.Abs(meanY) > 8 {
			t.Errorf("from %v the places are %.1f, %.1f on the average from it, want about 0: "+
				"a body that walks about this way drifts to a corner", from, meanX, meanY)
		}
	}
}
