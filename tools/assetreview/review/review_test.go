package review_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/assetreview/review"
)

// aWorld writes a world of one zone with the audio file, the song "music/a.ogg" and the sound
// "sound/step.ogg", and serves its review.
func aWorld(t *testing.T, audioFile string) (*httptest.Server, string) {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"audio.json":    audioFile,
			"music/a.ogg":   "a", "sound/step.ogg": "s",
		})
	server := httptest.NewServer(review.Handler(path))
	t.Cleanup(server.Close)
	return server, path
}

const theAudio = `{"songs": [{"id": "a", "file": "music/a.ogg"}], "zones": {"1": ["a"]},
	"sounds": [{"id": "step", "file": "sound/step.ogg"}],
	"skills": {"dragon_flight": {"cast": "step"}}}`

func TestTheMediaAreTheCatalogsOfTheWorldWithTheirFilesServed(t *testing.T) {
	server, _ := aWorld(t, theAudio)
	body, status := get(t, server.URL+"/media.json")
	if status != http.StatusOK {
		t.Fatalf("the media are answered %d: %s", status, body)
	}
	var media review.Media
	if err := json.Unmarshal([]byte(body), &media); err != nil {
		t.Fatal(err)
	}
	dragonFlight, _ := action.SkillIDByName("dragon_flight")
	if media.Audio.Songs["music/a"].URL != review.FilesPrefix+"music/a.ogg" ||
		media.Audio.Sounds["sfx/step"].URL != review.FilesPrefix+"sound/step.ogg" ||
		media.Audio.Skills[strconv.Itoa(int(dragonFlight))].Cast != "sfx/step" ||
		media.Names.Skills[strconv.Itoa(int(dragonFlight))] != "dragon_flight" ||
		len(media.Names.Items) == 0 || len(media.Names.Species) == 0 {
		t.Fatalf("the media are %+v", media)
	}
	if file, status := get(t, server.URL+media.Audio.Sounds["sfx/step"].URL); status != 200 ||
		file != "s" {
		t.Fatalf("the sound is answered %d: %q", status, file)
	}
}

func TestTheWorldIsReadAgainEachTimeThePageAsks(t *testing.T) {
	server, path := aWorld(t, theAudio)
	audioFile := filepath.Join(filepath.Dir(path), "files", "audio.json")
	if err := os.WriteFile(audioFile, []byte(`{"sounds": [{"id": "hit", "file": "x.ogg"}]}`),
		0o600); err != nil {
		t.Fatal(err)
	}
	body, status := get(t, server.URL+"/media.json")
	if status != http.StatusInternalServerError || !strings.Contains(body, `the sound "hit"`) {
		t.Fatalf("a world that does not hold together is answered %d: %s", status, body)
	}
}

func TestThePageIsServed(t *testing.T) {
	server, _ := aWorld(t, theAudio)
	for _, path := range []string{"/", "/review.js", "/review.css"} {
		if body, status := get(t, server.URL+path); status != http.StatusOK || body == "" {
			t.Fatalf("%s is answered %d", path, status)
		}
	}
}

func TestTheSkillsAreToldWithTheirNumbersAreaActivityAndItems(t *testing.T) {
	server, _ := aWorld(t, theAudio)
	body, status := get(t, server.URL+"/skills.json")
	if status != http.StatusOK {
		t.Fatalf("the skills are answered %d: %s", status, body)
	}
	var skills review.Skills
	if err := json.Unmarshal([]byte(body), &skills); err != nil {
		t.Fatal(err)
	}
	byName := map[string]review.Skill{}
	for _, skill := range skills.Skills {
		byName[skill.Name] = skill
	}
	if len(byName) != len(action.SkillNames()) {
		t.Fatalf("the skills told are %v, want every skill of %v", byName, action.SkillNames())
	}
	flight := byName["dragon_flight"]
	if flight.Activity == nil || !slices.Contains(flight.Activity.Tags, "busy") ||
		!flight.Activity.SettlesWhenBroken {
		t.Errorf("dragon flight has the activity %+v, want one that is busy and settles",
			flight.Activity)
	}
	if !slices.Contains(flight.Owners, "player") ||
		!slices.ContainsFunc(flight.Numbers, func(number review.Number) bool {
			return number.Field == "charge_milliseconds" && number.Value > 0
		}) {
		t.Errorf("dragon flight has the owners %v and the numbers %+v, want a player and "+
			"its charge", flight.Owners, flight.Numbers)
	}
	if len(flight.TaughtBy) != 1 || flight.TaughtBy[0].Name != "dragon_flight" {
		t.Errorf("dragon flight is taught by %+v, want its item", flight.TaughtBy)
	}
	attack := byName["normal_attack"]
	if attack.Activity != nil || !slices.Contains(attack.Owners, "monster.rabbit") {
		t.Errorf("the normal attack is told as %+v, want an instant skill a rabbit owns too",
			attack)
	}
}

func get(t *testing.T, url string) (string, int) {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body), response.StatusCode
}
