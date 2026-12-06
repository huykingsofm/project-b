package worldfile_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// The walks that the client replays: the rule of the server for a body that goes through points,
// run on the map of the village for random walks, and written to a file that the tests of the
// client read (client/test/walkVectors.test.ts). A rule of the server that changes makes this test
// fail until the file is made again with `go test ./server/game/worldfile -run WalkVectors
// -update`, and the client test fails until it follows the rule.
var updateVectors = flag.Bool("update", false, "write the vectors that the client reads again")

const (
	walkVectorsFile = "testdata/walk_vectors.json"
	walkVectorCases = 2000
	walkVectorTicks = 20  // the ticks of a walk that are written whole
	walkVectorLimit = 400 // the ticks after which a walk is cut
	walkVectorSeed  = 20261130
)

// walkVector is one walk: what it is given, the positions of its first ticks, and a hash of all of
// them, so that a walk that differs later than the ticks written is found as well.
type walkVector struct {
	Radius int32      `json:"radius"`
	Speed  int32      `json:"speed"`
	Start  [2]int32   `json:"start"`
	Points [][2]int32 `json:"points"`
	// Ticks is how many ticks the walk took, and Final where it ended
	Ticks int      `json:"ticks"`
	Final [2]int32 `json:"final"`
	// First holds, for each of the first ticks, the positions the body went through
	First [][][2]int32 `json:"first"`
	Hash  string       `json:"hash"`
}

func TestTheWalkVectorsThatTheClientReplaysAreTheWalksOfTheServer(t *testing.T) {
	tiles := villageMap(t)
	random := rand.New(rand.NewPCG(walkVectorSeed, walkVectorSeed+1))
	var out bytes.Buffer
	out.WriteString("[\n")
	for i := range walkVectorCases {
		v := makeWalkVector(tiles, random)
		line, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(line)
		if i < walkVectorCases-1 {
			out.WriteString(",")
		}
		out.WriteString("\n")
	}
	out.WriteString("]\n")

	if *updateVectors {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(walkVectorsFile, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(walkVectorsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, out.Bytes()) {
		t.Fatalf("the walks of the server differ from %s: if the rule changed on purpose, run "+
			"`go test ./server/game/worldfile -run WalkVectors -update` "+
			"and make the client follow it", walkVectorsFile)
	}
}

// makeWalkVector makes a random walk on the map: a body that fits at its start, a speed, and one
// to four points that may be anywhere (a point in a wall is a walk that ends at the wall).
func makeWalkVector(tiles tilemap.ReadOnlyTileMap, random *rand.Rand) walkVector {
	radius := []int32{8, 16, 24}[random.IntN(3)]
	speed := []int32{4, 7, 10, 15}[random.IntN(4)]
	size := tiles.WidthCells() * tilemap.CellSize
	clamp := func(v int32) int32 { return max(0, min(size-1, v)) }
	var start state.Vec
	for {
		start = state.Vec{X: random.Int32N(size), Y: random.Int32N(size)}
		if tiles.FreeForBody(start, radius) {
			break
		}
	}
	var points []state.Vec
	at := start
	for range 1 + random.IntN(4) {
		length := 20 + random.Int32N(380)
		angle := random.Float64() * 2 * math.Pi
		next := state.Vec{
			X: clamp(at.X + int32(float64(length)*math.Cos(angle))),
			Y: clamp(at.Y + int32(float64(length)*math.Sin(angle))),
		}
		// a stretch of the way is cut into pieces now and then, as the client does
		if random.IntN(3) == 0 {
			pieces := 2 + random.Int32N(5)
			for k := int32(1); k < pieces; k++ {
				points = append(points, state.Vec{
					X: at.X + (next.X-at.X)*k/pieces, Y: at.Y + (next.Y-at.Y)*k/pieces,
				})
			}
		}
		points = append(points, next)
		at = next
	}

	v := walkVector{Radius: radius, Speed: speed, Start: [2]int32{start.X, start.Y}}
	for _, p := range points {
		v.Points = append(v.Points, [2]int32{p.X, p.Y})
	}
	sum := fnv.New64a()
	walk := tilemap.NewWalk(points)
	at = start
	for v.Ticks < walkVectorLimit {
		next, path, _ := tiles.StepWalk(walk, at, speed, radius)
		if len(path) == 0 {
			break
		}
		v.Ticks++
		var tick [][2]int32
		for _, p := range path {
			tick = append(tick, [2]int32{p.X, p.Y})
			_ = binary.Write(sum, binary.BigEndian, [2]int32{p.X, p.Y})
		}
		_ = binary.Write(sum, binary.BigEndian, int32(-1)) // the end of a tick
		if v.Ticks <= walkVectorTicks {
			v.First = append(v.First, tick)
		}
		walk, at = next, path[len(path)-1]
		if walk.Done() {
			break
		}
	}
	v.Final = [2]int32{at.X, at.Y}
	v.Hash = fmt.Sprintf("%016x", sum.Sum64())
	return v
}
