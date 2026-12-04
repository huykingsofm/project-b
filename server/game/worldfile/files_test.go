package worldfile_test

import (
	"os"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/server/game"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
)

const aZone = `[{"map": "map.json", "tickMs": 50, "layers": 2, "capacity": 5, "regenEveryMs": 500}]`

const theEntities = `{"static": [
	{"id": 1, "name": "oak", "art": "oak",
	 "collision": {"shape": "ellipse", "width": 96, "depth": 96}},
	{"id": 2, "name": "block", "collision": {"shape": "rect", "width": 40, "depth": 20}},
	{"id": 3, "name": "gate", "foot": {"x": 48, "y": 16},
	 "collision": {"widthCells": 6, "heightCells": 2, "cells": [[0, 0], [0, 1], [5, 0], [5, 1]]}}
]}`

const theMap = `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32},
	"exits": [{"id": "east", "min": {"x": 36, "y": 0}, "max": {"x": 39, "y": 19},
		"arrival": {"x": 544, "y": 160}}],
	"placements": [
		{"type": "oak", "origin": {"x": 320, "y": 160}, "scale": 1.5},
		{"type": "block", "origin": {"x": 100, "y": 50}},
		{"type": "gate", "origin": {"x": 200, "y": 240}}],
	"art": {"layers": [{"name": "grass", "tileset": "ground", "cells": [[0, 0, 3], [1, 0, 4]]}],
		"minimap": "minimap.png"}}`

func theFiles() map[string]string {
	return map[string]string{
		"entities.json": theEntities, "map.json": theMap,
	}
}

func clusterOf(t *testing.T, file *worldfile.File) *cluster.Cluster {
	t.Helper()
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
	return c
}

func TestEveryZonelayerOfAWorldStartsWithTheEntitiesThatTheMapPlaces(t *testing.T) {
	file, err := worldfile.Load(worldfiletest.Write(t, theFile, aZone, `[]`, theFiles()))
	if err != nil {
		t.Fatal(err)
	}
	c := clusterOf(t, file)

	layers := c.AllOfType[*zonelayerstate.State]()
	if len(layers) != 2 {
		t.Fatalf("%d zonelayers, want 2", len(layers))
	}
	for _, layer := range layers {
		st := layer.State()
		ids := st.EntityIDsOfKind(state.StaticKindID)
		if len(ids) != 3 {
			t.Fatalf("a zonelayer has %d static entities, want 3", len(ids))
		}
		oak, _ := st.StaticEntityByID(ids[0])
		spec := oak.Spec()
		// 96 by 96 units at 1.5 is 144 by 144, from (320, 160): cells 20 to 28 by 10 to 18
		if spec.TypeID != 1 || spec.Scale != 1500 || spec.Width != 9 || spec.Height != 9 {
			t.Fatalf("the oak is %+v, want type 1 at 1500, 9 by 9 cells", spec)
		}
		if len(spec.Collision) >= 81 || len(spec.Collision) < 50 {
			t.Fatalf("the ellipse of the oak blocks %d of 81 cells, want the corners free",
				len(spec.Collision))
		}
		if st.CellBlocked(tilemap.Cell{X: 20, Y: 10}) ||
			st.CellBlocked(tilemap.Cell{X: 28, Y: 18}) {
			t.Fatal("a corner of the rectangle of the oak is blocked")
		}
		if !st.CellBlocked(tilemap.Cell{X: 22, Y: 11}) ||
			st.CellBlocked(tilemap.Cell{X: 19, Y: 11}) {
			t.Fatal("the middle of the oak is free or the cell before it is blocked")
		}
		gate, _ := st.StaticEntityByID(ids[2])
		if len(gate.Collision()) != 4 || st.CellBlocked(tilemap.Cell{X: 14, Y: 15}) {
			t.Fatal("the gap of the gate is blocked")
		}
	}
}

func TestAFootprintIsWhatTheShapeTouchesAtTheScaleAndTheOriginItIsPutAt(t *testing.T) {
	file, err := worldfile.Load(worldfiletest.Write(t, theFile, aZone, `[]`, theFiles()))
	if err != nil {
		t.Fatal(err)
	}
	c := clusterOf(t, file)
	st := c.AllOfType[*zonelayerstate.State]()[0].State()
	block, _ := st.StaticEntityByID(st.EntityIDsOfKind(state.StaticKindID)[1])
	// 40 by 20 units from (100, 50): x 100 to 139 is the cells 6 to 8, y 50 to 69 the cells 3 to 4
	spec := block.Spec()
	if spec.Width != 3 || spec.Height != 2 || len(spec.Collision) != 6 || spec.Scale != 1000 {
		t.Fatalf("the block is %+v, want 3 by 2 cells all blocked at 1000", spec)
	}
	last := state.CellOffset{DX: 2, DY: 1}
	if spec.Collision[0] != (state.CellOffset{}) || spec.Collision[5] != last {
		t.Fatalf("the cells are %+v", spec.Collision)
	}
}

func TestFilesThatDoNotHoldTogetherAreRefusedWithWhatIsWrong(t *testing.T) {
	with := func(name, content string) map[string]string {
		files := theFiles()
		files[name] = content
		return files
	}
	two := `[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 1},
	         {"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 1}]`
	for name, c := range map[string]struct {
		files   map[string]string
		tunnels string
		want    string
	}{
		"a placement of a type that is none": {
			with("map.json", strings.Replace(theMap, `"type": "oak"`, `"type": "elm"`, 1)),
			`[]`, `"elm", which is none`,
		},
		"a type whose ID is used": {
			with("entities.json", strings.Replace(theEntities, `"id": 2`, `"id": 1`, 1)),
			`[]`, "an ID or a name that is used",
		},
		"cells that are outside the rectangle": {
			with("entities.json", strings.Replace(theEntities, `[5, 1]`, `[6, 1]`, 1)),
			`[]`, "outside the rectangle of the collision",
		},
		"a tunnel to an exit that is none": {
			theFiles(), `[{"a": {"zone": 1, "exit": "east"}, "b": {"zone": 2, "exit": "west"}}]`,
			`the exit "west"`,
		},
		"a spawner of a species that is none": {
			with("spawners", `[{"zone": 1, "species": "wolf", "center": {"x": 100, "y": 100},
				"radius": 50}]`),
			`[]`, `"wolf", which is no species`,
		},
		"a spawner whose center is outside the map": {
			with("spawners", `[{"zone": 1, "species": "rabbit", "center": {"x": 9000, "y": 100},
				"radius": 50}]`),
			`[]`, "is outside the map",
		},
		"terrain of a kind that is none": {
			with("map.json", withTerrain(`"swamp": ["#"]`)),
			`[]`, `"swamp" is not a kind of terrain`,
		},
		"terrain with a row of the wrong length": {
			with("map.json", withTerrain(`"road": ["###"]`)),
			`[]`, "the row 0 of the terrain road has 3 cells, want 40",
		},
		"terrain with more rows than the map": {
			with("map.json", withTerrain(`"road": [`+strings.TrimSuffix(
				strings.Repeat(`"`+strings.Repeat(".", 40)+`",`, 21), ",")+`]`)),
			`[]`, "21 rows of the terrain road, the map is 20 cells high",
		},
		"a gate that is scaled": {
			with("map.json", strings.Replace(theMap,
				`{"type": "gate", "origin": {"x": 200, "y": 240}}`,
				`{"type": "gate", "origin": {"x": 200, "y": 240}, "scale": 2}`, 1)),
			`[]`, "has one size",
		},
	} {
		zones := aZone
		if strings.Contains(c.tunnels, `"zone": 2`) {
			zones = two
		}
		_, err := worldfile.Load(worldfiletest.Write(t, theFile, zones, c.tunnels, c.files))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one that says %q", name, err, c.want)
		}
	}
}

func TestASpawnerWhoseRefillIsNotWholeTicksOfItsZoneIsRefused(t *testing.T) {
	files := theFiles()
	files["spawners"] = `[{"zone": 1, "species": "rabbit", "center": {"x": 100, "y": 100},
		"radius": 50}]`
	path := worldfiletest.Write(t, theFile, aZone, `[]`, files)
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const refill = `"monster.rabbit.spawner.refill_every_milliseconds":5000`
	if !strings.Contains(string(text), refill) {
		t.Fatalf("the world of the tests does not hold %s", refill)
	}
	changed := strings.Replace(
		string(text), refill, `"monster.rabbit.spawner.refill_every_milliseconds":120`, 1,
	)
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = worldfile.Load(path)
	if err == nil || !strings.Contains(err.Error(), "not a whole number of ticks of 50 ms") {
		t.Fatalf("error %v, want one that says the refill is not whole ticks of 50 ms", err)
	}
}

func TestATunnelJoinsTheExitsOfTwoZonesAndComesOutAtTheArrivalOfTheOtherEnd(t *testing.T) {
	file, err := worldfile.Load(theFile)
	if err != nil {
		t.Fatal(err)
	}
	c := clusterOf(t, file)
	zone1, _ := c.FindOfType[*zonestate.State](worldfile.ZoneID(0))
	zone2, _ := c.FindOfType[*zonestate.State](worldfile.ZoneID(1))
	one, two := zone1.State(), zone2.State()
	if len(one.View(state.Tags{}).Exits) != 1 || len(two.View(state.Tags{}).Exits) != 1 {
		t.Fatal("a tunnel is not an exit at each end")
	}
}

func TestATypeIsSeenByAllUnlessItsVisibilityIsSightAndAWordThatIsNeitherIsRefused(t *testing.T) {
	files := theFiles()
	files["entities.json"] = strings.Replace(theEntities,
		`{"id": 2, "name": "block",`, `{"id": 2, "name": "block", "visibility": "sight",`, 1)
	files["entities.json"] = strings.Replace(files["entities.json"],
		`{"id": 3, "name": "gate",`, `{"id": 3, "name": "gate", "visibility": "all",`, 1)
	file, err := worldfile.Load(worldfiletest.Write(t, theFile, aZone, `[]`, files))
	if err != nil {
		t.Fatal(err)
	}
	st := clusterOf(t, file).AllOfType[*zonelayerstate.State]()[0].State()
	want := map[state.StaticTypeID]state.Visibility{
		1: state.VisibleToAll, 2: state.VisibleInSight, 3: state.VisibleToAll,
	}
	ids := st.EntityIDsOfKind(state.StaticKindID)
	if len(ids) != len(want) {
		t.Fatalf("%d static entities, want %d", len(ids), len(want))
	}
	for _, id := range ids {
		static, _ := st.StaticEntityByID(id)
		if got := static.Visibility(); got != want[static.TypeID()] {
			t.Errorf("the type %d is seen as %d, want %d",
				static.TypeID(), got, want[static.TypeID()])
		}
	}

	files = theFiles()
	files["entities.json"] = strings.Replace(theEntities,
		`{"id": 2, "name": "block",`, `{"id": 2, "name": "block", "visibility": "fog",`, 1)
	if _, err := worldfile.Load(worldfiletest.Write(t, theFile, aZone, `[]`, files)); err == nil ||
		!strings.Contains(err.Error(), `the visibility "fog"`) {
		t.Errorf("a visibility that is neither all nor sight: error %v", err)
	}
}

// withTerrain is the map of the files with the terrain that the text gives.
func withTerrain(terrain string) string {
	return strings.Replace(theMap, `"placements"`, `"terrain": {`+terrain+`}, "placements"`, 1)
}

func TestTheTerrainOfAMapIsOneSetOfCellsForEachKindAndRowsMayBeFewer(t *testing.T) {
	road := "." + strings.Repeat("#", 3) + strings.Repeat(".", 36)
	files := theFiles()
	files["map.json"] = withTerrain(`"road": ["` + strings.Repeat(".", 40) + `", "` + road + `"]`)
	file, err := worldfile.Load(worldfiletest.Write(t, theFile, aZone, `[]`, files))
	if err != nil {
		t.Fatal(err)
	}
	zone, _ := clusterOf(t, file).FindOfType[*zonestate.State](worldfile.ZoneID(0))
	tiles := zone.State().TileMap()
	for _, c := range []struct {
		cell tilemap.Cell
		want bool
	}{
		{tilemap.Cell{X: 1, Y: 1}, true}, {tilemap.Cell{X: 3, Y: 1}, true},
		{tilemap.Cell{X: 0, Y: 1}, false}, {tilemap.Cell{X: 4, Y: 1}, false},
		{tilemap.Cell{X: 1, Y: 0}, false}, {tilemap.Cell{X: 1, Y: 2}, false},
	} {
		at := state.Vec{X: c.cell.X*tilemap.CellSize + 1, Y: c.cell.Y*tilemap.CellSize + 1}
		if got := tiles.TerrainAt(at).Has(state.TerrainRoad); got != c.want {
			t.Errorf("the cell %+v is a road: %v, want %v", c.cell, got, c.want)
		}
	}
}
