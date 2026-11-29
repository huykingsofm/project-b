package worldfile_test

import (
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/server/game"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/worldfile"

	// the server declares the variable of the replay as well, and the file gives its value
	_ "github.com/huykingsofm/project-b/platform/journal/replay"
)

// theFile is the world file of the repository.
const theFile = "../../../world.json"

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

func TestTheClientsAreToldTheRootsOfTheGameAndTheNumbersOfTheAttack(t *testing.T) {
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
		"world.tile_unit": "64", "world.cell_unit": "16",
		"zonelayer.normal_attack.range": "64", "zonelayer.normal_attack.cooldown_ticks": "16",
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

func TestAFileThatIsNotWellFormedOrDoesNotHoldTogetherIsRefusedWithWhatIsWrong(t *testing.T) {
	for name, c := range map[string]struct{ text, want string }{
		"a field that is none": {`{"config": {}, "zones": [], "exits": [], "color": 1}`, "color"},
		"no zone":              {`{"config": {}, "zones": [], "exits": []}`, "no zone"},
		"a zone with no layer": {
			`{"config": {}, "zones": [{"map": {"widthTiles": 2, "heightTiles": 2}}], "exits": []}`,
			"no zonelayer",
		},
		"an exit to nowhere": {
			`{"config": {}, "zones": [{"zoneLayers": [{"capacity": 1}]}],
			  "exits": [{"from": 0, "to": 3}]}`, "not there",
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
		`{"config": {"no.such.variable": 1}, "exits": [],
		  "zones": [{"zoneLayers": [{"capacity": 1}]}]}`,
	))
	if err != nil {
		t.Fatal(err)
	}
	err = file.CheckConfig()
	if err == nil || !strings.Contains(err.Error(), "no.such.variable") ||
		!strings.Contains(err.Error(), "world.join.speed has no value") {
		t.Fatalf("error %v, want one that names a variable that is none and one left out", err)
	}
}
