package worldart_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldart"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
)

// configFrom is the small world file of the repository, whose config the worlds of the tests take.
const configFrom = "../../../test/world-test-small.json"

const aZone = `[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`

const theArt = `{
	"tilesets": [{"id": "ground", "image": "ground.png", "tileSize": 64, "columns": 8,
		"padding": 1}],
	"sprites": [{"id": "oak", "image": "oak.png", "anchorX": 30, "anchorY": 60}],
	"pictures": [
		{"id": "ui/cursor", "image": "ui/cursor.png"},
		{"id": "character/monster/rabbit", "image": "character/monster/rabbit.webp",
		 "atlas": {"cell": 96, "columns": 12, "baseline": 81, "rows": {"east": 0},
		           "clips": {"idle": {"column": 0, "frames": 2},
		                     "walk": {"column": 2, "frames": 5}}}}]}`

const theEntities = `{"static": [
	{"id": 1, "name": "oak", "art": "oak",
	 "collision": {"shape": "ellipse", "width": 96, "depth": 96}},
	{"id": 2, "name": "gate", "foot": {"x": 48, "y": 16},
	 "collision": {"widthCells": 6, "heightCells": 2, "cells": [[0, 0], [5, 0]]}}
]}`

const theMap = `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32},
	"placements": [{"type": "oak", "origin": {"x": 320, "y": 160}}],
	"art": {"layers": [{"name": "grass", "tileset": "ground", "cells": [[0, 0, 3], [1, 0, 4]]}],
		"minimap": "maps/1-minimap.png"}}`

func theFiles() map[string]string {
	return map[string]string{
		"entities.json": theEntities, "art.json": theArt, "map.json": theMap,
		"ground.png": "png", "oak.png": "png", "maps/1-minimap.png": "png",
		"ui/cursor.png": "png", "character/monster/rabbit.webp": "webp",
	}
}

func loadArt(t *testing.T, files map[string]string) (*worldart.Art, error) {
	t.Helper()
	world, err := worldfile.Load(worldfiletest.Write(t, configFrom, aZone, `[]`, files))
	if err != nil {
		t.Fatal(err)
	}
	return worldart.Load(world)
}

func TestTheCatalogTellsEveryPictureByItsBranchAndTheNumbersOfTheServerByTheirIDs(t *testing.T) {
	art, err := loadArt(t, theFiles())
	if err != nil {
		t.Fatal(err)
	}
	catalog := art.Catalog(func(source worldart.Source) string { return "/at/" + source.Path })

	ground := catalog.Pictures["ground/tileset/ground"]
	if ground.URL != "/at/ground.png" || ground.TileSize != 64 || ground.Padding != 1 {
		t.Errorf("the tileset is %+v", ground)
	}
	if oak := catalog.Pictures["ground/sprite/oak"]; oak.URL != "/at/oak.png" || oak.AnchorY != 60 {
		t.Errorf("the sprite is %+v", oak)
	}
	if cursor := catalog.Pictures["ui/cursor"]; cursor.URL != "/at/ui/cursor.png" ||
		cursor.Atlas != nil {
		t.Errorf("the cursor is %+v", cursor)
	}
	rabbit := catalog.Pictures["character/monster/rabbit"]
	if rabbit.Atlas == nil || rabbit.Atlas.Cell != 96 || rabbit.Atlas.Clips["walk"].Frames != 5 {
		t.Errorf("the atlas of the rabbit is %+v", rabbit)
	}
	if minimap := catalog.Pictures["minimap/zone-1"]; minimap.URL != "/at/maps/1-minimap.png" {
		t.Errorf("the minimap is %+v", minimap)
	}
	if len(catalog.Pictures) != 5 {
		t.Errorf("the catalog has %d pictures, want 5: %v", len(catalog.Pictures), catalog.Pictures)
	}

	rabbitNumber, _ := worldfile.SpeciesNumber("rabbit")
	if got := catalog.Species[strconv.Itoa(int(rabbitNumber))]; got != "character/monster/rabbit" {
		t.Errorf("the species are %v", catalog.Species)
	}
	if oak := catalog.Types["1"]; oak.Sprite != "ground/sprite/oak" || oak.FootX != 48 {
		t.Errorf("the type 1 is %+v", oak)
	}
	if gate := catalog.Types["2"]; gate.Sprite != "" || gate.FootX != 48 || gate.FootY != 16 {
		t.Errorf("the type 2 is %+v", gate)
	}
	zone := catalog.Zones["1"]
	if len(zone.Layers) != 1 || zone.Layers[0].Tileset != "ground/tileset/ground" ||
		zone.Minimap != "minimap/zone-1" {
		t.Errorf("the zone 1 is %+v", zone)
	}
}

func TestOnlyThePicturesOfTheArtAreGivenAsFiles(t *testing.T) {
	art, err := loadArt(t, theFiles())
	if err != nil {
		t.Fatal(err)
	}
	file, ok := art.FileOf("maps/1-minimap.png")
	if !ok || !strings.HasSuffix(file, "1-minimap.png") {
		t.Errorf("FileOf the minimap = %q, %v", file, ok)
	}
	for _, other := range []string{"entities.json", "../world.json", "art.json"} {
		if _, ok := art.FileOf(other); ok {
			t.Errorf("%s is given, and is no picture of the art", other)
		}
	}
	var ids []string
	for _, source := range art.Sources() {
		ids = append(ids, source.ID)
	}
	want := "character/monster/rabbit ground/sprite/oak ground/tileset/ground " +
		"minimap/zone-1 ui/cursor"
	if got := strings.Join(ids, " "); got != want {
		t.Errorf("the sources are %s, want %s", got, want)
	}
}

func TestArtThatDoesNotHoldTogetherIsRefusedWithWhatIsWrong(t *testing.T) {
	with := func(name, old, new string) map[string]string {
		files := theFiles()
		files[name] = strings.Replace(files[name], old, new, 1)
		return files
	}
	for name, c := range map[string]struct {
		files map[string]string
		want  string
	}{
		"a type with a sprite that is none": {
			with("entities.json", `"art": "oak"`, `"art": "elm"`),
			`the sprite "elm", which is none`,
		},
		"a picture that is not a file": {
			with("art.json", `"ui/cursor.png"`, `"ui/missing.png"`), `the picture "ui/cursor"`,
		},
		"a minimap that is not a file": {
			with("map.json", `maps/1-minimap.png`, `missing.png`), `the picture "minimap/zone-1"`,
		},
		"a layer with a tileset that is none": {
			with("map.json", `"tileset": "ground"`, `"tileset": "sand"`),
			`the tileset "sand", which is none`,
		},
		"a picture under no branch": {
			with("art.json", `"id": "ui/cursor"`, `"id": "cursor"`),
			`the picture "cursor" is under none of the branches`,
		},
		"an ID that is used twice": {
			with("art.json", `"id": "ui/cursor"`, `"id": "character/monster/rabbit"`),
			`"character/monster/rabbit" has an ID that is used`,
		},
		"a species with no atlas": {
			with("art.json", `"id": "character/monster/rabbit"`, `"id": "character/monster/hare"`),
			`the species "rabbit" has no atlas "character/monster/rabbit"`,
		},
		"a clip outside the columns of its atlas": {
			with("art.json", `"walk": {"column": 2, "frames": 5}`,
				`"walk": {"column": 9, "frames": 5}`),
			`the clip "walk" of the atlas "character/monster/rabbit"`,
		},
	} {
		_, err := loadArt(t, c.files)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one that says %q", name, err, c.want)
		}
	}
}

func TestAWorldWithNoArtFileHasNoPictureAndIsNotAskedForAnAtlas(t *testing.T) {
	files := theFiles()
	delete(files, "art.json")
	files["entities.json"] = strings.Replace(theEntities, `"art": "oak",`, ``, 1)
	files["map.json"] = theMap[:strings.Index(theMap, `,
	"art"`)] + "}"
	art, err := loadArt(t, files)
	if err != nil {
		t.Fatal(err)
	}
	catalog := art.Catalog(func(worldart.Source) string { return "" })
	if len(catalog.Pictures) != 0 || len(catalog.Species) != 0 || len(catalog.Types) != 2 {
		t.Errorf("the catalog is %+v", catalog)
	}
}
