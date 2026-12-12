package worldart_test

import (
	"fmt"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart/worldarttest"
	"github.com/huykingsofm/project-b/tools/worldpush/worldmap"
)

// configFrom is the small world file of the repository, whose config the worlds of the tests take.
const configFrom = "../../../test/world-test-small.json"

const aZone = `[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`

var theArt = `{
	"tilesets": [{"id": "ground", "image": "ground.png", "tileSize": 64, "columns": 8,
		"padding": 1}],
	"sprites": [{"id": "oak", "image": "oak.png", "anchorX": 30, "anchorY": 60}],
	"pictures": [
		{"id": "ui/cursor", "image": "ui/cursor.png"},
		{"id": "character/monster/rabbit", "image": "character/monster/rabbit.webp",
		 "atlas": {"cell": 96, "columns": 12, "baseline": 81, "rows": {"east": 0},
		           "clips": {"idle": {"column": 0, "frames": 2},
		                     "walk": {"column": 2, "frames": 5}}}},
		{"id": "character/monster/piglet", "image": "character/monster/piglet.webp",
		 "atlas": {"cell": 192, "columns": 24, "facings": 16, "scale": 0.5,
		           "clips": {"idle": {"column": 0, "frames": 8, "fps": 6}}}},
		{"id": "character/monster/student", "image": "character/monster/student.webp",
		 "atlas": {"cell": 192, "columns": 24, "facings": 16}},
		{"id": "character/monster/deer", "image": "character/monster/deer.webp",
		 "atlas": {"cell": 96, "columns": 12, "facings": 16}},
		{"id": "ui/icon/item", "image": "ui/item.png"},
		{"id": "effect/dragon", "image": "effect/dragon.webp",
		 "frames": [[0, 0, 7, 22, 88, -11], [7, 0, 10, 22, 88, -11]]}],
	"items": ` + itemsArt("ui/icon/item") + `,
	"skills": [{"name": "dragon_flight", "icon": "ui/icon/item"}],
	"looks": ` + worldarttest.Looks + `}`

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
	files := map[string]string{}
	maps.Copy(files, worldarttest.LookFiles("look_1"))
	maps.Copy(files, worldarttest.LookFiles("look_2"))
	maps.Copy(files, theOtherFiles())
	return files
}

func theOtherFiles() map[string]string {
	return map[string]string{
		"entities.json": theEntities, "art.json": theArt, "map.json": theMap,
		"ground.png": "png", "oak.png": "png", "maps/1-minimap.png": "png",
		"ui/cursor.png": "png", "character/monster/rabbit.webp": "webp",
		"character/monster/piglet.webp": "webp", "character/monster/student.webp": "webp",
		"character/monster/deer.webp": "webp",
		"ui/item.png":                 "png", "effect/dragon.webp": "webp",
	}
}

// itemsArt is the pictures of every kind of item, all of them the picture with the ID.
func itemsArt(id string) string {
	var items []string
	for _, name := range action.ItemNames() {
		items = append(items, `{"name": "`+name+`", "icon": "`+id+`", "ground": "`+id+`"}`)
	}
	return "[" + strings.Join(items, ", ") + "]"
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
	catalog := art.Catalog(func(source medium.Source) string { return "/at/" + source.Path })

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
	if catalog.WorldMap != nil {
		t.Errorf("a world with no world map has %+v", catalog.WorldMap)
	}
	if dragon := catalog.Pictures["effect/dragon"]; len(dragon.Frames) != 2 ||
		dragon.Frames[1] != (worldart.Frame{7, 0, 10, 22, 88, -11}) {
		t.Errorf("the sheet of the dragon is %+v", dragon)
	}
	// the 10 pictures of the list and the tilesets, and two atlases for each action of each of 2
	// looks
	if len(catalog.Pictures) != 10+2*2*len(worldart.ActorRequiredActions) {
		t.Errorf("the catalog has %d pictures", len(catalog.Pictures))
	}

	rabbitSpecies, _ := worldfile.SpeciesNumber("rabbit")
	pig, _ := worldfile.SpeciesNumber("pig")
	student := strconv.Itoa(int(worldfile.FormNumber(pig, 1)))
	if got := catalog.Forms[strconv.Itoa(int(worldfile.FormNumber(rabbitSpecies, 0)))]; got !=
		"character/monster/rabbit" || catalog.Forms[student] != "character/monster/student" {
		t.Errorf("the forms are %v", catalog.Forms)
	}
	if oak := catalog.Types["1"]; oak.Sprite != "ground/sprite/oak" || oak.FootX != 48 {
		t.Errorf("the type 1 is %+v", oak)
	}
	if gate := catalog.Types["2"]; gate.Sprite != "" || gate.FootX != 48 || gate.FootY != 16 {
		t.Errorf("the type 2 is %+v", gate)
	}
	zone := catalog.Zones["1"]
	if len(zone.Layers) != 1 || zone.Layers[0].Tileset != "ground/tileset/ground" ||
		zone.Minimap != "minimap/zone-1" ||
		!slices.Equal(zone.Pictures, []string{"ground/sprite/oak", "ground/tileset/ground"}) {
		t.Errorf("the zone 1 is %+v", zone)
	}
	if !slices.Equal(catalog.StartZones, []int{1}) {
		t.Errorf("the zones to start in are %v", catalog.StartZones)
	}
	swordID, _ := action.ItemIDByName("sword")
	sword := catalog.Items[strconv.Itoa(int(swordID))]
	if sword.Name != "sword" || sword.Icon != "ui/icon/item" ||
		len(catalog.Items) != len(action.ItemNames()) {
		t.Errorf("the items are %+v", catalog.Items)
	}
	second := catalog.Looks["2"]
	if len(second.Outfits) != 1 {
		t.Fatalf("the outfits are %+v", second.Outfits)
	}
	outfit := second.Outfits[0]
	punch := outfit.Actions["punch-down"]
	if second.Name != "look_2" || second.Portrait != "ui/cursor" || outfit.Cell != 10 ||
		outfit.FromMajorRealm != 0 ||
		outfit.Anchor != [2]int{5, 7} || outfit.RestHeight != 6 || outfit.Scale != 1 ||
		second.WeaponItem != "sword" ||
		len(outfit.Actions) != len(worldart.ActorRequiredActions) ||
		punch.Picture != "actor/look_2/0/punch-down" ||
		punch.EquippedPicture != "actor/look_2/0/punch-down-equipped" || punch.Frames != 2 ||
		punch.ImpactMs != 50 || punch.DistancePerCycle != 0 || !punch.Loop ||
		outfit.Actions["walk"].DistancePerCycle != 30 ||
		len(catalog.Looks) != 2 {
		t.Errorf("the looks are %+v", catalog.Looks)
	}
	if picture := catalog.Pictures["actor/look_1/0/fall-equipped"]; picture.URL !=
		"/at/character/human/look_1/fall/atlas-equipped.webp" {
		t.Errorf("the atlas is %+v", picture)
	}
	dragonFlight := catalog.Skills[strconv.Itoa(int(action.DragonFlightSkillID))]
	if dragonFlight.Icon != "ui/icon/item" || len(catalog.Skills) != 1 {
		t.Errorf("the skills are %+v", catalog.Skills)
	}
}

func TestTheSourcesAreEveryPictureOfTheArtByID(t *testing.T) {
	art, err := loadArt(t, theFiles())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	atlases := 0
	for _, source := range art.Sources() {
		if strings.HasPrefix(source.ID, worldart.ActorBranch) {
			atlases++
			continue
		}
		ids = append(ids, source.ID)
	}
	if atlases != 2*2*len(worldart.ActorRequiredActions) {
		t.Errorf("the sources have %d atlases of looks", atlases)
	}
	want := "character/monster/deer character/monster/piglet character/monster/rabbit " +
		"character/monster/student " +
		"effect/dragon ground/sprite/oak ground/tileset/ground " +
		"minimap/zone-1 ui/cursor ui/icon/item"
	if got := strings.Join(ids, " "); got != want {
		t.Errorf("the sources are %s, want %s", got, want)
	}
}

// outfits is the outfits of the first look of the art file, one beginning at each major realm.
func outfits(fromMajorRealms ...int) string {
	var each []string
	for _, realm := range fromMajorRealms {
		each = append(each, fmt.Sprintf(
			`{"fromMajorRealm": %d, "manifest": "character/human/look_1/manifest.json"}`, realm,
		))
	}
	return `"outfits": [` + strings.Join(each, ", ") + `]`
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
			`the form "rabbit" of the species "rabbit" has no atlas "character/monster/rabbit"`,
		},
		"an item with no pictures": {
			with("art.json", `"name": "belt"`, `"name": "belts"`),
			`the item "belt" has no pictures`,
		},
		"a picture of an item that is none": {
			with("art.json", `"ground": "ui/icon/item"`, `"ground": "ui/icon/none"`),
			`the item "belt" has the picture "ui/icon/none", which is none`,
		},
		"an item that is named twice": {
			with("art.json", `"name": "boots"`, `"name": "belt"`),
			`the item "belt" of the art is no item or is named twice`,
		},
		"a skill that is none": {
			with("art.json", `"dragon_flight", "icon": "ui/icon/item"}`,
				`"fireball", "icon": "ui/icon/item"}`),
			`the skill "fireball" of the art is no skill`,
		},
		"an icon of a skill that is none": {
			with("art.json", `"icon": "ui/icon/item"}],`, `"icon": "ui/icon/none"}],`),
			`the skill "dragon_flight" has the icon "ui/icon/none", which is none`,
		},
		"a look that is none": {
			with("art.json", `"name": "look_2"`, `"name": "look_9"`),
			`the look "look_9" of the art is no look`,
		},
		"a look of the configuration with no pictures": {
			with("art.json", `"name": "look_2"`, `"name": "look_1"`),
			`the look "look_2" has no pictures`,
		},
		"a portrait of a look that is none": {
			with("art.json", `"portrait": "ui/cursor", "weaponItem": "sword",
		 "outfits": [{"fromMajorRealm": 0, "manifest": "character/human/look_1/manifest.json"}]`,
				`"portrait": "ui/none", "weaponItem": "sword",
		 "outfits": [{"fromMajorRealm": 0, "manifest": "character/human/look_1/manifest.json"}]`),
			`the look "look_1" has the portrait "ui/none", which is none`,
		},
		"a sword of an item that is none": {
			with("art.json", `"weaponItem": "sword"`, `"weaponItem": "spear"`),
			`the manifest of the outfit from major realm 0 of the look "look_1" has the sword ` +
				`"spear", which is no item of the art`,
		},
		"an atlas that is outside its frames": {
			with("character/human/look_2/walk/atlas-body.webp",
				worldarttest.WebP(20, 160), worldarttest.WebP(20, 150)),
			`the action "walk" of the outfit from major realm 0 of the look "look_2" has the ` +
				`atlas actor/look_2/0/walk of 20 by 150 pixels, want 20 by 160`,
		},
		"an atlas that is no WebP file": {
			with("character/human/look_2/walk/atlas-body.webp",
				worldarttest.WebP(20, 160), "png"),
			`the action "walk" of the outfit from major realm 0 of the look "look_2"`,
		},
		"an action with a time too few": {
			with("character/human/look_2/manifest.json", `"durationsMs":[50,70]`,
				`"durationsMs":[50]`),
			`has the atlas actor/look_2/0/fall of 20 by 160 pixels, want 10 by 160 for 1 frames`,
		},
		"an action to return to that is none": {
			with("character/human/look_2/manifest.json", `"returnTo":"stand"`,
				`"returnTo":"crawl"`),
			`returns to "crawl", which is no action`,
		},
		"an outfit that does not begin at major realm 0": {
			with("art.json", outfits(0), outfits(1)),
			`the look "look_1" has no outfit from major realm 0`,
		},
		"outfits that do not go up": {
			with("art.json", outfits(0), outfits(0, 0)),
			`the outfits of the look "look_1" do not go up in major realm`,
		},
		"a gait with no distance": {
			with("character/human/look_2/manifest.json", `"distancePerCycle":30`,
				`"distancePerCycle":0`),
			`has the distance 0 for a turn`,
		},
		"an action that the look has not": {
			with("character/human/look_2/manifest.json", `"meditate":`, `"dance":`),
			`has no action "meditate"`,
		},
		"an atlas of the sword that is none": {
			with("character/human/look_2/walk/atlas-equipped.webp",
				worldarttest.WebP(20, 160), "png"),
			`the action "walk" of the outfit from major realm 0 of the look "look_2"`,
		},
		"a frame of a sheet with no width": {
			with("art.json", `[7, 0, 10, 22,`, `[7, 0, 0, 22,`),
			`the frame 1 of the sheet "effect/dragon" is 0 by 22 pixels at (7, 0)`,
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
	catalog := art.Catalog(func(medium.Source) string { return "" })
	if len(catalog.Pictures) != 0 || len(catalog.Forms) != 0 || len(catalog.Types) != 2 ||
		len(catalog.Items) != 0 {
		t.Errorf("the catalog is %+v", catalog)
	}
}

func TestTheCatalogTellsTheWorldMapOfTheWorld(t *testing.T) {
	files := theFiles()
	files["world-map.json"] = `{"width": 100, "height": 60,
		"zones": [{"zone": 1, "name": "village", "x": 50, "y": 30}]}`
	art, err := loadArt(t, files)
	if err != nil {
		t.Fatal(err)
	}
	worldMap := art.Catalog(func(source medium.Source) string { return source.Path }).WorldMap
	want := worldmap.Place{Zone: 1, Name: "village", X: 50, Y: 30}
	if worldMap == nil || worldMap.Width != 100 || worldMap.Height != 60 ||
		len(worldMap.Zones) != 1 || worldMap.Zones[0] != want || len(worldMap.Links) != 0 {
		t.Errorf("the world map is %+v, want the plane 100 by 60 with %+v and no link",
			worldMap, want)
	}
}
