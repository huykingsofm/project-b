package worldfile_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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
)

// aWorld writes the files of a world to a directory: the world file with the config of the world
// of the repository, and the files that it points to, given by name and content. The entry named
// "spawners" is not a file: it is the list of spawners of the world file (none when it is left
// out).
func aWorld(t *testing.T, zones string, tunnels string, files map[string]string) string {
	t.Helper()
	small, err := worldfile.Load(theFile)
	if err != nil {
		t.Fatal(err)
	}
	config, _ := json.Marshal(small.Config)
	dir := t.TempDir()
	spawners, hasSpawners := files["spawners"]
	if !hasSpawners {
		spawners = `[]`
	}
	delete(files, "spawners")
	files["world.json"] = `{"cwd": "files", "config": ` + string(config) + `, "tickMs": 50,
		"entities": "entities.json", "art": "art.json", "zones": ` + zones + `,
		"tunnels": ` + tunnels + `, "spawners": ` + spawners + `}`
	for name, content := range files {
		path := filepath.Join(dir, "files", name)
		if name == "world.json" {
			path = filepath.Join(dir, name)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "world.json")
}

const aZone = `[{"map": "map.json", "tickMs": 50, "layers": 2, "capacity": 5, "regenEveryMs": 500}]`

const theArt = `{
	"tilesets": [{"id": "ground", "image": "ground.png", "tileSize": 64, "columns": 8,
		"padding": 1}],
	"sprites": [{"id": "oak", "image": "oak.png", "anchorX": 30, "anchorY": 60}]}`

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
		"entities.json": theEntities, "art.json": theArt, "map.json": theMap,
		"ground.png": "png", "oak.png": "png", "minimap.png": "png",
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
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, theFiles()))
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
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, theFiles()))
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

func TestTheClientsAreGivenTheArtTheTypesAndTheGroundAndOnlyThePicturesOfTheArt(
	t *testing.T,
) {
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, theFiles()))
	if err != nil {
		t.Fatal(err)
	}
	bytes, err := file.ClientDocument()
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]map[string]map[string]any
	if err := json.Unmarshal(bytes, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["art"]["ground"]["image"] != "/world/assets/ground.png" ||
		doc["art"]["ground"]["padding"] != float64(1) ||
		doc["art"]["oak"]["anchorY"] != float64(60) {
		t.Fatalf("the art is %v", doc["art"])
	}
	if doc["types"]["1"]["sprite"] != "oak" || doc["types"]["1"]["footX"] != float64(48) ||
		doc["types"]["3"]["footX"] != float64(48) || doc["types"]["2"]["footY"] != float64(10) {
		t.Fatalf("the types are %v", doc["types"])
	}
	if layers, _ := doc["zones"]["1"]["layers"].([]any); len(layers) != 1 {
		t.Fatalf("the zone 1 has the layers %v", doc["zones"]["1"])
	}
	if doc["zones"]["1"]["minimap"] != "/world/assets/minimap.png" {
		t.Fatalf("the zone 1 has the minimap %v", doc["zones"]["1"]["minimap"])
	}
	if path, ok := file.Asset("/world/assets/minimap.png"); !ok ||
		!strings.HasSuffix(path, "minimap.png") {
		t.Fatalf("Asset of the minimap = %q, %v", path, ok)
	}
	if path, ok := file.Asset("/world/assets/oak.png"); !ok || !strings.HasSuffix(path, "oak.png") {
		t.Fatalf("Asset = %q, %v", path, ok)
	}
	for _, other := range []string{"/world/assets/entities.json", "/world/assets/../world.json"} {
		if _, ok := file.Asset(other); ok {
			t.Fatalf("a file that is no picture of the art was given: %s", other)
		}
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
		"a type with the art of no picture": {
			with("entities.json", strings.Replace(theEntities, `"art": "oak"`, `"art": "elm"`, 1)),
			`[]`, `the art "elm", which is none`,
		},
		"a type whose ID is used": {
			with("entities.json", strings.Replace(theEntities, `"id": 2`, `"id": 1`, 1)),
			`[]`, "an ID or a name that is used",
		},
		"a picture that is not a file": {
			with("art.json", strings.Replace(theArt, `oak.png`, `missing.png`, 1)),
			`[]`, "no such file",
		},
		"a minimap that is not a file": {
			with("map.json", strings.Replace(theMap, `minimap.png`, `missing.png`, 1)),
			`[]`, "the minimap of the zone 1",
		},
		"a layer with a tileset that is none": {
			with("map.json", strings.Replace(
				theMap, `"tileset": "ground"`, `"tileset": "sand"`, 1,
			)),
			`[]`, `the tileset "sand", which is none`,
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
		_, err := worldfile.Load(aWorld(t, zones, c.tunnels, c.files))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one that says %q", name, err, c.want)
		}
	}
}

func TestASpawnerWhoseRefillIsNotWholeTicksOfItsZoneIsRefused(t *testing.T) {
	files := theFiles()
	files["spawners"] = `[{"zone": 1, "species": "rabbit", "center": {"x": 100, "y": 100},
		"radius": 50}]`
	path := aWorld(t, aZone, `[]`, files)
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
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, files))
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
	if _, err := worldfile.Load(aWorld(t, aZone, `[]`, files)); err == nil ||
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
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, files))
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

const theArtWithUI = `{
	"tilesets": [{"id": "ground", "image": "ground.png", "tileSize": 64, "columns": 8,
		"padding": 1}],
	"sprites": [{"id": "oak", "image": "oak.png", "anchorX": 30, "anchorY": 60}],
	"ui": [{"id": "body.east", "image": "ui/bodies east.webp"},
		{"id": "cursor", "image": "ui/cursor.png"}]}`

// theArtInAStore is theArtWithUI with a base URL and the manifest of the keys of its pictures.
func theArtInAStore(baseURL string) string {
	return `{"baseUrl": "` + baseURL + `", "manifest": "manifest.json",` +
		strings.TrimPrefix(theArtWithUI, "{")
}

const theManifest = `{"ground.png": "ground.1111.png", "oak.png": "oak.2222.png",
	"minimap.png": "minimap.3333.png", "ui/bodies east.webp": "ui/bodies east.4444.webp",
	"ui/cursor.png": "ui/cursor.5555.png"}`

func uiFiles(art string) map[string]string {
	files := theFiles()
	files["art.json"] = art
	files["ui/bodies east.webp"] = "webp"
	files["ui/cursor.png"] = "png"
	return files
}

func documentOf(t *testing.T, file *worldfile.File) map[string]map[string]any {
	t.Helper()
	bytes, err := file.ClientDocument()
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]map[string]any
	if err := json.Unmarshal(bytes, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestThePicturesForTheClientAreToldByTheirIDAndGivenFromTheDiskWhenTheArtHasNoStore(
	t *testing.T,
) {
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, uiFiles(theArtWithUI)))
	if err != nil {
		t.Fatal(err)
	}
	doc := documentOf(t, file)
	if doc["ui"]["body.east"] != "/world/assets/ui/bodies east.webp" ||
		doc["ui"]["cursor"] != "/world/assets/ui/cursor.png" {
		t.Fatalf("the pictures for the client are %v", doc["ui"])
	}
	if path, ok := file.Asset("/world/assets/ui/cursor.png"); !ok ||
		!strings.HasSuffix(path, "cursor.png") {
		t.Fatalf("Asset of a picture for the client = %q, %v", path, ok)
	}
}

func TestWithABaseURLEveryPictureIsToldAsTheBaseURLAndItsKeyInTheManifest(t *testing.T) {
	files := uiFiles(theArtInAStore("https://cdn.example.com/art/"))
	files["manifest.json"] = theManifest
	file, err := worldfile.Load(aWorld(t, aZone, `[]`, files))
	if err != nil {
		t.Fatal(err)
	}
	doc := documentOf(t, file)
	art, _ := doc["art"]["ground"].(map[string]any)
	if art["image"] != "https://cdn.example.com/art/ground.1111.png" {
		t.Fatalf("the art is %v", doc["art"])
	}
	if doc["ui"]["body.east"] != "https://cdn.example.com/art/ui/bodies%20east.4444.webp" {
		t.Fatalf("the pictures for the client are %v", doc["ui"])
	}
	zone, _ := doc["zones"]["1"].(map[string]any)
	if zone["minimap"] != "https://cdn.example.com/art/minimap.3333.png" {
		t.Fatalf("the minimap is %v", zone["minimap"])
	}
	// the server gives nothing from its disk when the pictures are in a store
	if _, ok := file.Asset("/world/assets/oak.png"); ok {
		t.Fatal("the server gave a picture that the clients are told to get from the store")
	}
}

func TestAStoreThatIsNotWholeIsRefusedWithWhatIsWrong(t *testing.T) {
	for name, c := range map[string]struct {
		art, manifest, want string
	}{
		"a base URL that is not http or https": {
			theArtInAStore("ftp://cdn.example.com"), theManifest, "not an http or https URL",
		},
		"a base URL with no host": {
			theArtInAStore("https://"), theManifest, "not an http or https URL",
		},
		"a manifest with no key for a picture": {
			theArtInAStore("https://cdn.example.com"),
			strings.Replace(theManifest, `"oak.png": "oak.2222.png",`, "", 1),
			`the manifest has no key for "oak.png"`,
		},
		"a manifest with no key for a picture for the client": {
			theArtInAStore("https://cdn.example.com"),
			strings.Replace(theManifest, `"ui/cursor.png": "ui/cursor.5555.png"`, `"x": "y"`, 1),
			`the manifest has no key for "ui/cursor.png"`,
		},
		"a manifest with no key for a minimap": {
			theArtInAStore("https://cdn.example.com"),
			strings.Replace(theManifest, `"minimap.png": "minimap.3333.png",`, "", 1),
			`the manifest has no key for "minimap.png"`,
		},
		"a base URL and no manifest": {
			strings.Replace(
				theArtInAStore("https://cdn.example.com"), `"manifest": "manifest.json",`, "", 1,
			),
			theManifest, "a base URL and no manifest",
		},
	} {
		files := uiFiles(c.art)
		files["manifest.json"] = c.manifest
		_, err := worldfile.Load(aWorld(t, aZone, `[]`, files))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one that says %q", name, err, c.want)
		}
	}
}

func TestPicturesForTheClientWithAnIDThatIsUsedOrNoFileAreRefused(t *testing.T) {
	twice := strings.Replace(theArtWithUI, `"id": "cursor"`, `"id": "body.east"`, 1)
	_, err := worldfile.Load(aWorld(t, aZone, `[]`, uiFiles(twice)))
	if err == nil ||
		!strings.Contains(err.Error(), `"body.east" for the client has an ID that is used`) {
		t.Errorf("an ID that is used: error %v", err)
	}
	files := uiFiles(theArtWithUI)
	delete(files, "ui/cursor.png")
	_, err = worldfile.Load(aWorld(t, aZone, `[]`, files))
	if err == nil || !strings.Contains(err.Error(), `the picture "cursor" for the client`) {
		t.Errorf("a picture that is not a file: error %v", err)
	}
}
