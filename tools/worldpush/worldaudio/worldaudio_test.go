package worldaudio_test

import (
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/worldpush/worldaudio"
)

// aWorldWithAudio writes a world of two zones with the file of the audio, the songs "music/a.ogg"
// and "music/b.ogg" and the sound "sound/step.ogg", and reads the audio.
func aWorldWithAudio(t *testing.T, audioFile string) (*worldaudio.Audio, error) {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5},
		  {"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"audio.json":    audioFile,
			"music/a.ogg":   "a", "music/b.ogg": "b", "sound/step.ogg": "s",
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return worldaudio.Load(world)
}

func TestTheAudioOfAWorldIsItsSongsAndThePlaylistOfEachZone(t *testing.T) {
	audio, err := aWorldWithAudio(t, `{"songs": [{"id": "a", "file": "music/a.ogg"},
		{"id": "b", "file": "music/b.ogg"}], "zones": {"2": ["b", "a"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	sources := audio.Sources()
	if len(sources) != 2 || sources[0].ID != "music/a" || sources[0].Path != "music/a.ogg" ||
		!strings.HasSuffix(sources[0].File, "/files/music/a.ogg") {
		t.Fatalf("the songs are %+v", sources)
	}
	catalog := audio.Catalog(func(source medium.Source) string { return "/" + source.Path })
	if catalog.Songs["music/b"].URL != "/music/b.ogg" ||
		!slices.Equal(catalog.Zones["2"], []string{"music/b", "music/a"}) ||
		len(catalog.Zones) != 1 {
		t.Fatalf("the catalog is %+v", catalog)
	}
}

func TestAudioThatDoesNotHoldTogetherIsRefusedWithWhatIsWrong(t *testing.T) {
	cases := []struct {
		name, audioFile, want string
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
		{"a sound with no file", `{"sounds": [{"id": "hit", "file": "sound/hit.ogg"}]}`,
			`the sound "hit" has no file at "sound/hit.ogg"`},
		{"a sound named twice", `{"sounds": [{"id": "step", "file": "sound/step.ogg"},
			{"id": "step", "file": "sound/step.ogg"}]}`, `the sound "step" is named twice`},
		{"a skill that is none", `{"skills": {"fly": {}}}`, `the skill "fly" is none`},
		{"a skill of a sound that is none", `{"skills": {"normal_attack": {"hit": "hit"}}}`,
			`the skill normal_attack names the sound "hit", which is none`},
		{"an item that is none", `{"items": {"stone": {}}}`, `the item "stone" is none`},
		{"an item of a sound that is none", `{"items": {"healing_pill": {"use": "drink"}}}`,
			`the item healing_pill names the sound "drink", which is none`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := aWorldWithAudio(t, c.audioFile)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("the error is %v, want one that says %s", err, c.want)
			}
		})
	}
}

func TestTheSoundsOfASkillAndAnItemAreToldByTheirNumbers(t *testing.T) {
	audio, err := aWorldWithAudio(t, `{"sounds": [{"id": "step", "file": "sound/step.ogg"}],
		"skills": {"dragon_flight": {"cast": "step"}}, "items": {"healing_pill": {"use": "step"}}}`)
	if err != nil {
		t.Fatal(err)
	}
	sources := audio.Sources()
	if len(sources) != 1 || sources[0].ID != "sfx/step" || sources[0].Path != "sound/step.ogg" {
		t.Fatalf("the sounds are %+v", sources)
	}
	catalog := audio.Catalog(func(source medium.Source) string { return "/" + source.Path })
	skillID, _ := action.SkillIDByName("dragon_flight")
	itemID, _ := action.ItemIDByName("healing_pill")
	if catalog.Sounds["sfx/step"].URL != "/sound/step.ogg" ||
		catalog.Skills[strconv.Itoa(int(skillID))] != (worldaudio.SkillSounds{Cast: "sfx/step"}) ||
		catalog.Items[strconv.Itoa(int(itemID))] != (worldaudio.ItemSounds{Use: "sfx/step"}) {
		t.Fatalf("the catalog is %+v", catalog)
	}
}
