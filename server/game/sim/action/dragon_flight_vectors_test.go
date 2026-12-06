package action_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// The flights that the client works out of the dragons of dragon flight: the rule of the server for
// where they are at each tick (action.DragonFlightEntityDetail), for random lines, numbers and
// lengths of a tick, written to a file that the client reads to check that it follows the same
// rule. A rule of the server that changes makes this test fail until the file is made again with
// `go test ./server/game/sim/action -run FlightVectors -update`, and the client follows it.
var updateFlightVectors = flag.Bool("update", false, "write the flight vectors again")

const (
	flightVectorsFile = "testdata/dragon_flight_vectors.json"
	flightVectorCases = 300
	flightVectorSeed  = 20261205
)

// flightVector is one flight: what the dragons are sent with, the length of a tick in
// milliseconds, and where it is when it is thrown and after each tick, to the end of its range.
type flightVector struct {
	Origin         [2]int32   `json:"origin"`
	Toward         [2]int32   `json:"toward"`
	StartUnits     int32      `json:"startUnits"`
	RangeUnits     int32      `json:"rangeUnits"`
	SpeedPerSecond int32      `json:"speedPerSecond"`
	TickMs         uint32     `json:"tickMs"`
	Positions      [][2]int32 `json:"positions"`
}

func TestTheFlightVectorsThatTheClientWorksOutAreTheFlightsOfTheServer(t *testing.T) {
	random := rand.New(rand.NewPCG(flightVectorSeed, flightVectorSeed+1))
	var out bytes.Buffer
	out.WriteString("[\n")
	for i := range flightVectorCases {
		line, err := json.Marshal(makeFlightVector(random))
		if err != nil {
			t.Fatal(err)
		}
		out.Write(line)
		if i < flightVectorCases-1 {
			out.WriteString(",")
		}
		out.WriteString("\n")
	}
	out.WriteString("]\n")

	if *updateFlightVectors {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(flightVectorsFile, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(flightVectorsFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, out.Bytes()) {
		t.Fatalf("the flights of the server differ from %s: if the rule changed on purpose, run "+
			"`go test ./server/game/sim/action -run FlightVectors -update` "+
			"and make the client follow it", flightVectorsFile)
	}
}

// makeFlightVector makes a random flight: a line from anywhere to a point up to 2,000 units away in
// any direction (never the origin itself), a start, a range, a speed and a length of a tick.
func makeFlightVector(random *rand.Rand) flightVector {
	origin := state.Vec{X: random.Int32N(20_000) - 1_000, Y: random.Int32N(20_000) - 1_000}
	var toward state.Vec
	for toward == origin || toward == (state.Vec{}) {
		toward = state.Vec{X: random.Int32N(4_001) - 2_000, Y: random.Int32N(4_001) - 2_000}
	}
	toward = origin.Add(toward)
	startUnits := random.Int32N(100)
	rangeUnits := startUnits + 1 + random.Int32N(800)
	speedPerSecond := 50 + random.Int32N(1_000)
	tickMs := []uint32{20, 33, 45, 50, 100}[random.IntN(5)]
	dragons := action.DragonFlightEntityDetail{
		Origin: origin, Toward: toward, StartUnits: startUnits, RangeUnits: rangeUnits,
		RadiusUnits: 42, SpeedPerSecond: speedPerSecond,
		UnitsPerTick: state.RoundedPerTick(speedPerSecond, tickMs),
	}
	vector := flightVector{
		Origin: [2]int32{origin.X, origin.Y}, Toward: [2]int32{toward.X, toward.Y},
		StartUnits: startUnits, RangeUnits: rangeUnits, SpeedPerSecond: speedPerSecond,
		TickMs: tickMs,
	}
	for {
		at := dragons.Position()
		vector.Positions = append(vector.Positions, [2]int32{at.X, at.Y})
		if dragons.Spent() {
			return vector
		}
		dragons = dragons.Advanced()
	}
}
