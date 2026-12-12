package worldmap_test

import (
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/worldpush/worldmap"
)

const threeZones = `[
	{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5},
	{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5},
	{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`

// twoTunnelsOfOneLinkAndOneMore join the zones 1 and 2 twice (once each way round) and 2 and 3
// once.
const twoTunnelsOfOneLinkAndOneMore = `[
	{"a": {"zone": 1, "exit": "north"}, "b": {"zone": 2, "exit": "south"}},
	{"a": {"zone": 3, "exit": "west"}, "b": {"zone": 2, "exit": "east"}},
	{"a": {"zone": 2, "exit": "south"}, "b": {"zone": 1, "exit": "north"}}]`

const theMap = `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32},
	"exits": [
		{"id": "north", "min": {"x": 1, "y": 0}, "max": {"x": 2, "y": 0},
		 "arrival": {"x": 96, "y": 96}},
		{"id": "south", "min": {"x": 1, "y": 19}, "max": {"x": 2, "y": 19},
		 "arrival": {"x": 96, "y": 1100}},
		{"id": "east", "min": {"x": 39, "y": 5}, "max": {"x": 39, "y": 6},
		 "arrival": {"x": 2400, "y": 352}},
		{"id": "west", "min": {"x": 0, "y": 5}, "max": {"x": 0, "y": 6},
		 "arrival": {"x": 96, "y": 352}}]}`

const threePoints = `{"width": 1000, "height": 600, "zones": [
	{"zone": 1, "name": "qingyun_village", "x": 500, "y": 450},
	{"zone": 2, "name": "tianji_pavilion", "x": 300, "y": 150},
	{"zone": 3, "name": "east_hills", "x": 800, "y": 150}]}`

func loadWorldMap(t *testing.T, worldMap string) (*worldmap.WorldMap, error) {
	t.Helper()
	files := map[string]string{"entities.json": `{"static": []}`, "map.json": theMap}
	if worldMap != "" {
		files["world-map.json"] = worldMap
	}
	path := worldfiletest.Write(t, "../../../test/world-test-small.json", threeZones,
		twoTunnelsOfOneLinkAndOneMore, files)
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return worldmap.Load(world)
}

func TestTheWorldMapHasThePointOfEachZoneAndALinkForEachPairOfZonesThatTunnelsJoin(t *testing.T) {
	worldMap, err := loadWorldMap(t, threePoints)
	if err != nil {
		t.Fatal(err)
	}
	if worldMap.Width != 1000 || worldMap.Height != 600 {
		t.Errorf("the plane is %d by %d, want 1000 by 600", worldMap.Width, worldMap.Height)
	}
	want := []worldmap.Place{
		{Zone: 1, Name: "qingyun_village", X: 500, Y: 450},
		{Zone: 2, Name: "tianji_pavilion", X: 300, Y: 150},
		{Zone: 3, Name: "east_hills", X: 800, Y: 150},
	}
	if len(worldMap.Zones) != len(want) {
		t.Fatalf("the zones are %v, want %v", worldMap.Zones, want)
	}
	for i := range want {
		if worldMap.Zones[i] != want[i] {
			t.Errorf("the zone %d is %v, want %v", i+1, worldMap.Zones[i], want[i])
		}
	}
	wantLinks := []worldmap.Link{{A: 1, B: 2}, {A: 2, B: 3}}
	if len(worldMap.Links) != len(wantLinks) ||
		worldMap.Links[0] != wantLinks[0] || worldMap.Links[1] != wantLinks[1] {
		t.Errorf("the links are %v, want %v", worldMap.Links, wantLinks)
	}
	names := worldMap.Names()
	if strings.Join(names, ",") != "qingyun_village,tianji_pavilion,east_hills" {
		t.Errorf("the names are %v", names)
	}
}

func TestAWorldWithNoWorldMapHasNone(t *testing.T) {
	worldMap, err := loadWorldMap(t, "")
	if err != nil || worldMap != nil {
		t.Errorf("the world map is %v and the error %v, want none of either", worldMap, err)
	}
}

func TestAWorldMapThatDoesNotHoldTogetherIsRefusedWithWhatIsWrong(t *testing.T) {
	cases := []struct {
		name     string
		worldMap string
		wants    []string
	}{
		{
			"a zone with no point, a zone twice and a zone that is not there",
			`{"width": 10, "height": 10, "zones": [
				{"zone": 1, "name": "a", "x": 1, "y": 1},
				{"zone": 1, "name": "b", "x": 1, "y": 1},
				{"zone": 4, "name": "c", "x": 1, "y": 1}]}`,
			[]string{"the zone 1 has two points", "the zone 4 is not in the world",
				"the zone 2 has no point", "the zone 3 has no point"},
		},
		{
			"a name that is no word, a name twice and a point off the plane",
			`{"width": 10, "height": 10, "zones": [
				{"zone": 1, "name": "Village", "x": 1, "y": 1},
				{"zone": 2, "name": "hills", "x": 11, "y": 1},
				{"zone": 3, "name": "hills", "x": 1, "y": -1}]}`,
			[]string{`the name "Village" of the zone 1`, `the name "hills" of the zone 3`,
				"the point of the zone 2 is off the plane",
				"the point of the zone 3 is off the plane"},
		},
		{
			"a plane with no size",
			`{"width": 0, "height": 10, "zones": [
				{"zone": 1, "name": "a", "x": 0, "y": 1},
				{"zone": 2, "name": "b", "x": 0, "y": 1},
				{"zone": 3, "name": "c", "x": 0, "y": 1}]}`,
			[]string{"the plane is 0 by 10"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := loadWorldMap(t, c.worldMap)
			if err == nil {
				t.Fatal("the world map is taken")
			}
			for _, want := range c.wants {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the error %q does not say %q", err, want)
				}
			}
		})
	}
}
