package worldfile_test

import (
	"strings"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/server/game"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/worldfile"

	// the server declares the variable of the replay as well, and the file gives its value
	_ "github.com/huykingsofm/project-b/platform/journal/replay"
)

// theFile is the small world file of the repository, with two zones; theVillage is the world of
// the map of Thanh Khe, 400 by 400 cells.
const (
	theFile    = "../../../test/world-test-small.json"
	theVillage = "../../../test/world-test-big.json"
)

func TestTheWorldFileOfTheRepositoryGivesEveryVariableAndNoOther(t *testing.T) {
	file, err := worldfile.Load(theFile)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.CheckConfig(); err != nil {
		t.Fatal(err)
	}

	if _, err := config.Build(file.ConfigDocument()); err != nil {
		t.Fatal(err)
	}
}

func TestTheClientsAreToldTheRootOfTheGameAndTheNumbersOfTheAttack(t *testing.T) {
	file, err := worldfile.Load(theFile)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := config.Build(file.ConfigDocument())
	if err != nil {
		t.Fatal(err)
	}

	told := snapshot.PublicTexts()

	for name, want := range map[string]string{
		"world.cell_unit":               "16",
		"zonelayer.normal_attack.range": "64", "zonelayer.normal_attack.cooldown_ms": "800",
	} {
		if told[name] != want {
			t.Errorf("the clients are told %q for %s, want %q", told[name], name, want)
		}
	}
}

func TestTheWorldOfTheFileHasTwoZonesThreeZonelayersAndAnExitEachWay(t *testing.T) {
	file, err := worldfile.Load(theFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := config.NewStore(file.ConfigDocument())
	if err != nil {
		t.Fatal(err)
	}
	codecs, engines, err := game.NewCodecsAndEngines()
	if err != nil {
		t.Fatal(err)
	}
	options := engine.Options{
		Seed: 1, QueueSize: 256, Codecs: codecs, Engines: engines,
		InitialConfig: store.Current().Snapshot,
	}
	orchestrator, err := cluster.NewOrchestrator(t.TempDir(), store)
	if err != nil {
		t.Fatal(err)
	}
	c, err := cluster.NewCluster(engine.NewEnvironment(options), orchestrator, nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Make(c); err != nil {
		t.Fatal(err)
	}

	world, ok := c.FindOfType[*worldstate.State](worldfile.WorldID)
	if !ok || len(world.State().ZoneIDs()) != 2 || len(world.State().ZoneLayerIDs()) != 3 {
		t.Fatalf("the world is %v, %v; want 2 zones and 3 zonelayers", world, ok)
	}
	for number, wantLayers := range map[int]int{0: 2, 1: 1} {
		zone, _ := c.FindOfType[*zonestate.State](worldfile.ZoneID(number))
		if got := zone.State().ZoneLayerCount(); got != wantLayers {
			t.Fatalf("the zone %d has %d zonelayers, want %d", number, got, wantLayers)
		}
		if got := zone.State().ExitEntityCount(); got != 1 {
			t.Fatalf("the zone %d has %d exits, want 1", number, got)
		}
	}
	if got := len(c.AllOfType[*zonelayerstate.State]()); got != 3 {
		t.Fatalf("%d zonelayers run, want 3", got)
	}
}

func TestEveryEngineTicksAtThePeriodOfItsWorldOrZoneAndAZonelayerAtThatOfItsZone(t *testing.T) {
	file, err := worldfile.Load(theFile)
	if err != nil {
		t.Fatal(err)
	}
	file.TickMs = 40
	file.Zones[1].TickMs = 25 // 200 units a second is 5 units in 25 ms; 800 ms is 32 ticks
	store, err := config.NewStore(file.ConfigDocument())
	if err != nil {
		t.Fatal(err)
	}
	codecs, engines, err := game.NewCodecsAndEngines()
	if err != nil {
		t.Fatal(err)
	}
	options := engine.Options{
		Seed: 1, QueueSize: 256, Codecs: codecs, Engines: engines,
		InitialConfig: store.Current().Snapshot,
	}
	orchestrator, err := cluster.NewOrchestrator(t.TempDir(), store)
	if err != nil {
		t.Fatal(err)
	}
	c, err := cluster.NewCluster(engine.NewEnvironment(options), orchestrator, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Make(c); err != nil {
		t.Fatal(err)
	}

	world, _ := c.FindOfType[*worldstate.State](worldfile.WorldID)
	if got := world.TickPeriod(); got != 40*time.Millisecond {
		t.Fatalf("the world ticks every %v, want 40ms", got)
	}
	zoneTicks := map[int]time.Duration{0: 50 * time.Millisecond, 1: 25 * time.Millisecond}
	for number, want := range zoneTicks {
		zone, _ := c.FindOfType[*zonestate.State](worldfile.ZoneID(number))
		if got := zone.TickPeriod(); got != want {
			t.Fatalf("the zone %d ticks every %v, want %v", number, got, want)
		}
	}
	periods := map[time.Duration]int{}
	for _, layer := range c.AllOfType[*zonelayerstate.State]() {
		periods[layer.TickPeriod()]++
	}
	if periods[50*time.Millisecond] != 2 || periods[25*time.Millisecond] != 1 {
		t.Fatalf("the zonelayers tick at %v, want two at 50ms and one at 25ms", periods)
	}
}

func TestAFileThatIsNotWellFormedOrDoesNotHoldTogetherIsRefusedWithWhatIsWrong(t *testing.T) {
	for name, c := range map[string]struct{ text, want string }{
		"a field that is none": {`{"config": {}, "zones": [], "exits": [], "color": 1}`, "color"},
		"no zone": {
			`{"config": {}, "tickMs": 50, "zones": [], "exits": []}`, "no zone",
		},
		"no tick": {`{"config": {}, "zones": [], "exits": []}`, "no tick"},
		"a zone with no layer": {
			`{"config": {}, "tickMs": 50, "exits": [],
			  "zones": [{"tickMs": 50, "map": {"widthCells": 8, "heightCells": 8}}]}`,
			"no zonelayer",
		},
		"an exit to nowhere": {
			`{"config": {}, "tickMs": 50, "exits": [{"from": 0, "to": 3}],
			  "zones": [{"tickMs": 50, "layers": 1, "capacity": 1}]}`, "not there",
		},
		"a heal that is not whole ticks": {
			`{"config": {}, "tickMs": 50, "exits": [],
			  "zones": [{"tickMs": 30, "layers": 1, "capacity": 1, "regenEveryMs": 100}]}`,
			"not a whole number of its ticks",
		},
		"a speed that is not whole units": {
			`{"config": {"world.join.speed_per_second": 190}, "tickMs": 50, "exits": [],
			  "zones": [{"tickMs": 30, "layers": 1, "capacity": 1}]}`,
			"not a whole number of units",
		},
		"a cooldown that is not whole ticks": {
			`{"config": {"zonelayer.normal_attack.cooldown_ms": 800}, "tickMs": 50, "exits": [],
			  "zones": [{"tickMs": 30, "layers": 1, "capacity": 1}]}`,
			"not a whole number of the ticks",
		},
		"not json": {`{`, "not well formed"},
	} {
		_, err := worldfile.Parse([]byte(c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one that says %q", name, err, c.want)
		}
	}
}

func TestAConfigThatLeavesAVariableOutOrNamesOneThatIsNoneIsRefused(t *testing.T) {
	file, err := worldfile.Parse([]byte(
		`{"config": {"no.such.variable": 1}, "tickMs": 50, "exits": [],
		  "zones": [{"tickMs": 50, "layers": 1, "capacity": 1}]}`,
	))
	if err != nil {
		t.Fatal(err)
	}
	err = file.CheckConfig()
	if err == nil || !strings.Contains(err.Error(), "no.such.variable") ||
		!strings.Contains(err.Error(), "world.join.speed_per_second has no value") {
		t.Fatalf("error %v, want one that names a variable that is none and one left out", err)
	}
}

// villageMap is the map of the village, as the server makes it from the world file.
func villageMap(t *testing.T) tilemap.ReadOnlyTileMap {
	t.Helper()
	file, err := worldfile.Load(theVillage)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.CheckConfig(); err != nil {
		t.Fatal(err)
	}
	store, err := config.NewStore(file.ConfigDocument())
	if err != nil {
		t.Fatal(err)
	}
	codecs, engines, err := game.NewCodecsAndEngines()
	if err != nil {
		t.Fatal(err)
	}
	options := engine.Options{
		Seed: 1, QueueSize: 256, Codecs: codecs, Engines: engines,
		InitialConfig: store.Current().Snapshot,
	}
	orchestrator, err := cluster.NewOrchestrator(t.TempDir(), store)
	if err != nil {
		t.Fatal(err)
	}
	c, err := cluster.NewCluster(engine.NewEnvironment(options), orchestrator, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Make(c); err != nil {
		t.Fatal(err)
	}
	zone, _ := c.FindOfType[*zonestate.State](worldfile.ZoneID(0))
	return zone.State().TileMap()
}

func TestTheVillageIs400By400CellsWhereEveryPlaceOfTheMapCanBeReachedFromTheSpawn(t *testing.T) {
	tiles := villageMap(t)
	if tiles.WidthCells() != 400 || tiles.HeightCells() != 400 {
		t.Fatalf(
			"the map is %d by %d cells, want 400 by 400", tiles.WidthCells(), tiles.HeightCells(),
		)
	}

	// a body of the radius of a joining character (world.join.radius), from the middle of a
	// cell to the middle of the next, is how a player goes
	const cell, radius = int32(16), int32(24)
	reached := map[state.Vec]bool{}
	spawn := tiles.SpawnPosition()
	start := state.Vec{X: spawn.X/cell*cell + cell/2, Y: spawn.Y/cell*cell + cell/2}
	reached[start] = true
	queue := []state.Vec{start}
	for len(queue) > 0 {
		at := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for _, step := range []state.Vec{{X: cell}, {X: -cell}, {Y: cell}, {Y: -cell}} {
			next := state.Vec{X: at.X + step.X, Y: at.Y + step.Y}
			if !reached[next] && tiles.FreeForBody(next, radius) {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}

	// the points of interest and the roads out of the map, in units
	for name, place := range map[string]state.Vec{
		"quest-board": {X: 3244, Y: 3347}, "village-well": {X: 3078, Y: 3072},
		"market": {X: 3456, Y: 3008}, "village-hall": {X: 3136, Y: 2195},
		"training": {X: 2278, Y: 2272}, "orchard": {X: 2188, Y: 4979},
		"main-bridge": {X: 4473, Y: 3116}, "north-bridge": {X: 4480, Y: 1260},
		"rice-fields": {X: 5625, Y: 5100}, "road-north": {X: 3456, Y: 182},
		"road-east": {X: 6224, Y: 2777}, "road-west": {X: 169, Y: 3200},
	} {
		middle := state.Vec{X: place.X/cell*cell + cell/2, Y: place.Y/cell*cell + cell/2}
		if !reached[middle] {
			t.Errorf("%s at %+v cannot be reached from the spawn", name, place)
		}
	}
	if len(reached) < 100000 {
		t.Errorf("%d cells can be reached from the spawn, want at least 100000", len(reached))
	}
}
