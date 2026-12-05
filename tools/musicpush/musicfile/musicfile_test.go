package musicfile_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/musicpush/musicfile"
)

// aWorldWithMusic writes a world of two zones with the file of the music, the songs "music/a.ogg"
// and "music/b.ogg", and reads the music.
func aWorldWithMusic(t *testing.T, musicFile string) (*musicfile.Music, error) {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5},
		  {"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"music.json":    musicFile,
			"music/a.ogg":   "a", "music/b.ogg": "b",
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return musicfile.Load(world)
}

func TestTheMusicOfAWorldIsItsSongsAndThePlaylistOfEachZone(t *testing.T) {
	music, err := aWorldWithMusic(t, `{"songs": [{"id": "a", "file": "music/a.ogg"},
		{"id": "b", "file": "music/b.ogg"}], "zones": {"2": ["b", "a"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	sources := music.Sources()
	if len(sources) != 2 || sources[0].ID != "music/a" || sources[0].Path != "music/a.ogg" ||
		!strings.HasSuffix(sources[0].File, "/files/music/a.ogg") {
		t.Fatalf("the songs are %+v", sources)
	}
	catalog := music.Catalog(func(source musicfile.Source) string { return "/" + source.Path })
	if catalog.Songs["music/b"].URL != "/music/b.ogg" ||
		!slices.Equal(catalog.Zones["2"], []string{"music/b", "music/a"}) ||
		len(catalog.Zones) != 1 {
		t.Fatalf("the catalog is %+v", catalog)
	}
}

func TestMusicThatDoesNotHoldTogetherIsRefusedWithTheSongOrTheZoneThatIsWrong(t *testing.T) {
	cases := []struct {
		name, musicFile, want string
	}{
		{"a song with no file", `{"songs": [{"id": "c", "file": "music/c.ogg"}], "zones": {}}`,
			`the song "c" has no file at "music/c.ogg"`},
		{"an ID used twice", `{"songs": [{"id": "a", "file": "music/a.ogg"},
			{"id": "a", "file": "music/b.ogg"}], "zones": {}}`, `the song "a" is named twice`},
		{"an ID that is a path", `{"songs": [{"id": "x/a", "file": "music/a.ogg"}], "zones": {}}`,
			`has the ID "x/a"`},
		{"a playlist of a song that is none", `{"songs": [{"id": "a", "file": "music/a.ogg"}],
			"zones": {"1": ["a", "z"]}}`, `the zone 1 names the song "z", which is none`},
		{"a song twice in a playlist", `{"songs": [{"id": "a", "file": "music/a.ogg"}],
			"zones": {"1": ["a", "a"]}}`, `the zone 1 names the song "a" twice`},
		{"a zone that the world has not", `{"songs": [], "zones": {"3": []}}`,
			`the zone "3" is not a zone of the world`},
		{"a zone that is not a number", `{"songs": [], "zones": {"one": []}}`,
			`the zone "one" is not a zone of the world`},
		{"a field that is none", `{"songs": [], "zones": {}, "volume": 1}`, `unknown field`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := aWorldWithMusic(t, c.musicFile)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("the error is %v, want one that says %s", err, c.want)
			}
		})
	}
}
