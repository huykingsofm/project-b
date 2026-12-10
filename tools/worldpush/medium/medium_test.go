package medium_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/objectstore"
	"github.com/huykingsofm/project-b/tools/objectstore/objectstoretest"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart/worldarttest"
	"github.com/huykingsofm/project-b/tools/worldpush/worldaudio"
)

const baseURL = "https://cdn.example.com"

// aWorld writes a world of one zone with the files given beside its map and its entities.
func aWorld(t *testing.T, files map[string]string) *worldfile.File {
	t.Helper()
	files["entities.json"] = `{"static": []}`
	files["map.json"] = `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32},
		"art": {"layers": [], "minimap": "minimap.png"}}`
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`, files)
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return world
}

// anArt is the art of a world with a tileset, the minimap of its map, a picture of the HUD and
// the atlas of the rabbit, and a file that nothing names.
func anArt(t *testing.T) medium.Medium {
	t.Helper()
	files := map[string]string{
		"art.json": `{"tilesets": [{"id": "ground", "image": "ground.png", "tileSize": 64,
			"columns": 8, "padding": 0}],
			"pictures": [{"id": "ui/cursor", "image": "ui/the cursor.png"},
				{"id": "character/monster/rabbit", "image": "rabbit.webp",
				 "atlas": {"cell": 96, "columns": 12}},
				{"id": "character/monster/piglet", "image": "rabbit.webp",
				 "atlas": {"cell": 96, "columns": 12}},
				{"id": "character/monster/student", "image": "rabbit.webp",
				 "atlas": {"cell": 96, "columns": 12}},
				{"id": "character/monster/deer", "image": "rabbit.webp",
				 "atlas": {"cell": 96, "columns": 12}}],
			"items": ` + itemsArt("ui/cursor") + `,
			"looks": ` + worldarttest.Looks + `}`,
		"ground.png": "ground", "minimap.png": "minimap", "ui/the cursor.png": "cursor",
		"rabbit.webp": "rabbit", "unused.png": "nothing names it",
	}
	maps.Copy(files, worldarttest.LookFiles("look_1"))
	maps.Copy(files, worldarttest.LookFiles("look_2"))
	art, err := worldart.Load(aWorld(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return art.Medium()
}

// itemsArt is the pictures of every kind of item, all of them the picture with the ID.
func itemsArt(id string) string {
	var items []string
	for _, name := range action.ItemNames() {
		items = append(items, `{"name": "`+name+`", "icon": "`+id+`", "ground": "`+id+`"}`)
	}
	return "[" + strings.Join(items, ", ") + "]"
}

// anAudio is the audio of a world whose songs are "a" and "b", with the bytes given, both in the
// playlist of the zone, and whose sound is "step".
func anAudio(t *testing.T, a, b string) medium.Medium {
	t.Helper()
	audio, err := worldaudio.Load(aWorld(t, map[string]string{
		"audio.json": `{"songs": [{"id": "a", "file": "music/a.ogg"},
			{"id": "b", "file": "music/b.ogg"}], "zones": {"1": ["a", "b"]},
			"sounds": [{"id": "step", "file": "sound/step.ogg"}]}`,
		"music/a.ogg": a, "music/b.ogg": b, "sound/step.ogg": "step", "minimap.png": "minimap",
	}))
	if err != nil {
		t.Fatal(err)
	}
	return audio.Medium()
}

func push(
	t *testing.T, m medium.Medium, program string, dryRun bool,
) (objectstore.Result, string, error) {
	t.Helper()
	var out bytes.Buffer
	result, err := medium.Push(m, medium.Options{
		BaseURL: baseURL,
		Store:   objectstore.Store{AWS: program, Profile: "r2", Bucket: "project-b"},
		DryRun:  dryRun, Out: &out,
	})
	return result, out.String(), err
}

func catalogIn[C any](t *testing.T, file string) C {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var catalog C
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestAPushPutsTheFilesOfAMediumInItsFolderThenTheCatalogOfTheirURLs(t *testing.T) {
	art := anArt(t)
	// the 7 pictures that the art names, and the two atlases of each action of each of the 2 looks
	files := 7 + 2*2*len(worldart.ActorRequiredActions)
	program, objects, calls := objectstoretest.FakeAWS(t)
	result, _, err := push(t, art, program, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Uploaded != files || result.Present != 0 {
		t.Fatalf("the push put %d and found %d, want %d and 0",
			result.Uploaded, result.Present, files)
	}
	log, _ := os.ReadFile(calls)
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if strings.Contains(string(log), "unused") || len(lines) != files+1 ||
		strings.Count(string(log), "s3://project-b/images/") != files+1 ||
		strings.Count(string(log),
			"--cache-control public, max-age=31536000, immutable") != files ||
		!strings.Contains(string(log), "--content-type image/webp") ||
		!strings.Contains(string(log), "--profile r2") {
		t.Fatalf("the calls were:\n%s", log)
	}
	last := lines[len(lines)-1]
	if !strings.Contains(last, "s3://project-b/images/catalog.json") ||
		!strings.Contains(last, "--cache-control no-cache") ||
		!strings.Contains(last, "--content-type application/json") {
		t.Fatalf("the catalog is not put last, with no-cache: %s", last)
	}
	catalog := catalogIn[worldart.Catalog](t, filepath.Join(objects, medium.CatalogKey(art)))
	cursor := catalog.Pictures["ui/cursor"].URL
	if !strings.HasPrefix(cursor, baseURL+"/images/ui/cursor.") ||
		!strings.HasSuffix(cursor, ".png") {
		t.Fatalf("the cursor is at %q", cursor)
	}
	key := strings.TrimPrefix(cursor, baseURL+"/")
	if _, err := os.Stat(filepath.Join(objects, key)); err != nil {
		t.Fatalf("the catalog names %s, which the bucket has not: %v", key, err)
	}
	if catalog.Pictures["character/monster/rabbit"].Atlas == nil ||
		catalog.Pictures["minimap/zone-1"].URL == "" {
		t.Fatalf("the catalog is %+v", catalog)
	}
}

func TestAPushOfTheAudioPutsTheSongsAndTheSoundsWithTheirPlaylists(t *testing.T) {
	audio := anAudio(t, "a", "b")
	program, objects, _ := objectstoretest.FakeAWS(t)
	if _, _, err := push(t, audio, program, false); err != nil {
		t.Fatal(err)
	}
	catalog := catalogIn[worldaudio.Catalog](t, filepath.Join(objects, medium.CatalogKey(audio)))
	key := strings.TrimPrefix(catalog.Songs["music/a"].URL, baseURL+"/")
	if !strings.HasPrefix(key, "audio/music/a.") || !strings.HasSuffix(key, ".ogg") ||
		len(key) != len("audio/music/a..ogg")+12 {
		t.Fatalf("the song a is at %q", key)
	}
	if !strings.HasPrefix(catalog.Sounds["sfx/step"].URL, baseURL+"/audio/sfx/step.") ||
		!slices.Equal(catalog.Zones["1"], []string{"music/a", "music/b"}) {
		t.Fatalf("the catalog is %+v", catalog)
	}
}

func TestAFileThatIsReplacedIsDeletedOnceTheCatalogIsPutWhenTheMediumDeletes(t *testing.T) {
	program, objects, _ := objectstoretest.FakeAWS(t)
	audio := anAudio(t, "a", "b")
	if _, _, err := push(t, audio, program, false); err != nil {
		t.Fatal(err)
	}
	catalogFile := filepath.Join(objects, medium.CatalogKey(audio))
	old := catalogIn[worldaudio.Catalog](t, catalogFile).Songs["music/b"].URL
	result, _, err := push(t, anAudio(t, "a", "a new b"), program, false)
	if err != nil || result.Uploaded != 1 || result.Present != 2 || result.Deleted != 1 {
		t.Fatalf("the push put %d, found %d and deleted %d, %v",
			result.Uploaded, result.Present, result.Deleted, err)
	}
	if _, err := os.Stat(filepath.Join(objects, strings.TrimPrefix(old, baseURL+"/"))); err == nil {
		t.Fatal("the song that was replaced is still in the bucket")
	}
	if _, err := os.Stat(catalogFile); err != nil {
		t.Fatalf("the catalog is gone: %v", err)
	}
}

func TestADryRunSaysWhatItWouldPutAndPutsNothing(t *testing.T) {
	program, _, calls := objectstoretest.FakeAWS(t)
	result, said, err := push(t, anAudio(t, "a", "b"), program, true)
	if err != nil || result.Uploaded != 3 {
		t.Fatalf("the dry run counted %d, %v", result.Uploaded, err)
	}
	if !strings.Contains(said, "would put music/a as audio/music/a.") ||
		!strings.Contains(said, "the catalog is not put") {
		t.Fatalf("the dry run said:\n%s", said)
	}
	if _, err := os.Stat(calls); err == nil {
		t.Fatal("a dry run put an object")
	}
}

func TestALocalCatalogIsInTheFolderOfItsMediumAndTellsTheFilesAtThePrefix(t *testing.T) {
	directory := t.TempDir()
	file, err := medium.WriteLocal(anArt(t), directory, "/world/")
	if err != nil {
		t.Fatal(err)
	}
	if file != filepath.Join(directory, "images", "catalog.json") {
		t.Fatalf("the catalog is %s", file)
	}
	catalog := catalogIn[worldart.Catalog](t, file)
	if catalog.Pictures["ui/cursor"].URL != "/world/ui/the cursor.png" ||
		catalog.Pictures["minimap/zone-1"].URL != "/world/minimap.png" {
		t.Fatalf("the catalog is %+v", catalog.Pictures)
	}
}

func TestVerifyFindsACatalogOrAFileThatIsMissingNotOfItsKindOrNotAllowedToTheOrigin(
	t *testing.T,
) {
	type answer struct {
		kind, allow, body string
	}
	origin := "https://game.example.com"
	served := map[string]answer{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given, ok := served[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", given.kind)
		w.Header().Set("Access-Control-Allow-Origin", given.allow)
		_, _ = w.Write([]byte(given.body))
	}))
	defer server.Close()
	catalog := worldaudio.Catalog{
		Songs:  map[string]worldaudio.CatalogFile{},
		Sounds: map[string]worldaudio.CatalogFile{},
	}
	for _, id := range []string{"music/a", "music/b"} {
		catalog.Songs[id] = worldaudio.CatalogFile{URL: server.URL + "/" + id + ".ogg"}
		served["/"+id+".ogg"] = answer{"audio/ogg", "", "x"}
	}
	catalog.Sounds["sfx/step"] = worldaudio.CatalogFile{URL: server.URL + "/sfx/step.ogg"}
	served["/sfx/step.ogg"] = answer{"audio/ogg", origin, "x"}
	data, _ := json.Marshal(catalog)
	served["/audio/catalog.json"] = answer{"application/json", "*", string(data)}
	catalogURL := server.URL + "/audio/catalog.json"
	audio := anAudio(t, "a", "b")

	// a song is played by an <audio> and needs no header; a sound is fetched by the page
	count, err := medium.Verify(audio, catalogURL, origin, server.Client())
	if err != nil || count != 3 {
		t.Fatalf("a catalog that is all right was refused: %d, %v", count, err)
	}
	delete(served, "/music/a.ogg")
	served["/music/b.ogg"] = answer{"text/html", "", "x"}
	served["/sfx/step.ogg"] = answer{"audio/ogg", "https://elsewhere.example.com", "x"}
	_, err = medium.Verify(audio, catalogURL, origin, server.Client())
	for _, want := range []string{"3 of 3", "music/a: status 404", "music/b: content type",
		"is not allowed"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("the error is %v, want one that says %q", err, want)
		}
	}
	served["/audio/catalog.json"] = answer{"application/json", "*", "not json"}
	if _, err := medium.Verify(audio, catalogURL, origin, server.Client()); err == nil ||
		!strings.Contains(err.Error(), "it is not a catalog") {
		t.Fatalf("a catalog that is not JSON: %v", err)
	}
}
