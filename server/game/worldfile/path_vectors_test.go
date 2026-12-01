package worldfile_test

import (
	"bytes"
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// The ways that the client works out again: the way that the server works out for a body from a
// position to a point, on the map of the village, written to a file that the tests of the client
// read (client/test/pathVectors.test.ts), which must find the same points. The server looks at the
// whole map here, as the client does; that the window that it looks at in the game finds the same
// way as the whole map for the short ways of a monster is tested below. A rule of the way that
// changes makes this test fail until the file is made again with `go test ./server/game/worldfile
// -run PathVectors -update`, and the client test fails until it follows the rule.
const (
	pathVectorsFile = "testdata/path_vectors.json"
	pathVectorCases = 500
	pathVectorSeed  = 20261201
	// pathVectorReach is how far, in units, the point of a short way is from its start
	pathVectorReach = 640
)

// pathVector is one way: what it is given and the points it found.
type pathVector struct {
	Radius int32      `json:"radius"`
	Speed  int32      `json:"speed"`
	From   [2]int32   `json:"from"`
	Target [2]int32   `json:"target"`
	Points [][2]int32 `json:"points"`
}

func TestThePathVectorsThatTheClientReplaysAreTheWaysOfTheServer(t *testing.T) {
	tiles := villageMap(t)
	random := rand.New(rand.NewPCG(pathVectorSeed, pathVectorSeed+1))
	var out bytes.Buffer
	out.WriteString("[\n")
	for i := range pathVectorCases {
		v := makePathVector(tiles, random, tilemap.PathOptions{MaxPoints: 512, WholeMap: true})
		line, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(line)
		if i < pathVectorCases-1 {
			out.WriteString(",")
		}
		out.WriteString("\n")
	}
	out.WriteString("]\n")

	if *updateWalkVectors {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pathVectorsFile, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(pathVectorsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, out.Bytes()) {
		t.Fatalf("the ways of the server differ from %s: if the rule changed on purpose, run "+
			"`go test ./server/game/worldfile -run PathVectors -update` "+
			"and make the client follow it", pathVectorsFile)
	}
}

func TestTheWindowThatTheServerLooksAtFindsTheWayOfTheWholeMapForAShortWay(t *testing.T) {
	tiles := villageMap(t)
	random := rand.New(rand.NewPCG(pathVectorSeed+7, pathVectorSeed+8))
	same, total := 0, 0
	for range 400 {
		radius, speed, from, target := randomShortWay(tiles, random)
		whole := tiles.FindPath(from, target, radius, speed, tilemap.PathOptions{
			MaxPoints: 512, WholeMap: true,
		})
		window := tiles.FindPath(from, target, radius, speed, tilemap.PathOptions{MaxPoints: 512})
		// a way that goes round something far off (a river, a ridge) is not one that a window finds
		if len(whole) == 0 || wayLength(from, whole) > pathWindowReach {
			continue
		}
		total++
		if slices.Equal(whole, window) {
			same++
		}
	}
	if total < 150 || same != total {
		t.Fatalf("the window found the way of the whole map %d times of %d", same, total)
	}
}

// pathWindowReach is how long, in units, a way is at most for the window to find it: the window
// reaches 24 cells beyond the two positions.
const pathWindowReach = 1000

// wayLength is how long a way is from a position through its points, in units.
func wayLength(from state.Vec, points []state.Vec) float64 {
	length, at := 0.0, from
	for _, p := range points {
		length += math.Hypot(float64(p.X-at.X), float64(p.Y-at.Y))
		at = p
	}
	return length
}

// makePathVector makes a random short way on the map that the search finds: a body that fits at its
// start, and a point that may be anywhere within pathVectorReach (a point in a wall is a way to the
// place nearest to it). A way that the search does not find is not kept, since the client finds a
// way to the nearest place that it can reach then.
func makePathVector(
	tiles tilemap.ReadOnlyTileMap, random *rand.Rand, options tilemap.PathOptions,
) pathVector {
	for {
		radius, speed, from, target := randomShortWay(tiles, random)
		points := tiles.FindPath(from, target, radius, speed, options)
		if len(points) == 0 {
			continue
		}
		v := pathVector{
			Radius: radius, Speed: speed, From: [2]int32{from.X, from.Y},
			Target: [2]int32{target.X, target.Y},
		}
		for _, p := range points {
			v.Points = append(v.Points, [2]int32{p.X, p.Y})
		}
		return v
	}
}

func randomShortWay(
	tiles tilemap.ReadOnlyTileMap, random *rand.Rand,
) (radius, speed int32, from, target state.Vec) {
	radius = []int32{16, 24}[random.IntN(2)]
	speed = []int32{6, 10}[random.IntN(2)]
	size := tiles.WidthCells() * tilemap.CellSize
	for {
		from = state.Vec{X: random.Int32N(size), Y: random.Int32N(size)}
		if tiles.FreeForBody(from, radius) {
			break
		}
	}
	clamp := func(v int32) int32 { return max(0, min(size-1, v)) }
	target = state.Vec{
		X: clamp(from.X + random.Int32N(2*pathVectorReach) - pathVectorReach),
		Y: clamp(from.Y + random.Int32N(2*pathVectorReach) - pathVectorReach),
	}
	return radius, speed, from, target
}
