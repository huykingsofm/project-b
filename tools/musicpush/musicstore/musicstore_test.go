package musicstore_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/musicpush/musicfile"
	"github.com/huykingsofm/project-b/tools/musicpush/musicstore"
	"github.com/huykingsofm/project-b/tools/objectstore"
	"github.com/huykingsofm/project-b/tools/objectstore/objectstoretest"
)

const baseURL = "https://cdn.example.com"

// aMusic writes a world of one zone whose music is the songs "a" and "b", with the bytes given,
// both in the playlist of the zone, and reads its music.
func aMusic(t *testing.T, a, b string) *musicfile.Music {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"music.json": `{"songs": [{"id": "a", "file": "music/a.ogg"},
				{"id": "b", "file": "music/b.ogg"}], "zones": {"1": ["a", "b"]}}`,
			"music/a.ogg": a, "music/b.ogg": b,
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	music, err := musicfile.Load(world)
	if err != nil {
		t.Fatal(err)
	}
	return music
}

func push(
	t *testing.T, music *musicfile.Music, program string, dryRun bool,
) (objectstore.Result, string, error) {
	t.Helper()
	var out bytes.Buffer
	result, err := musicstore.Push(musicstore.Options{
		Music: music, BaseURL: baseURL,
		Store:  objectstore.Store{AWS: program, Profile: "r2", Bucket: "project-b"},
		DryRun: dryRun, Out: &out,
	})
	return result, out.String(), err
}

func catalogIn(t *testing.T, file string) musicfile.Catalog {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var catalog musicfile.Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestAPushPutsTheSongsInTheAudioFolderThenTheCatalogOfTheirURLs(t *testing.T) {
	program, objects, calls := objectstoretest.FakeAWS(t)
	if _, _, err := push(t, aMusic(t, "a", "b"), program, false); err != nil {
		t.Fatal(err)
	}
	log, _ := os.ReadFile(calls)
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) != 3 ||
		strings.Count(string(log), "--cache-control public, max-age=31536000, immutable") != 2 ||
		strings.Count(string(log), "--content-type audio/ogg") != 2 {
		t.Fatalf("the calls were:\n%s", log)
	}
	last := lines[len(lines)-1]
	if !strings.Contains(last, "s3://project-b/audio/catalog.json") ||
		!strings.Contains(last, "--cache-control no-cache") {
		t.Fatalf("the catalog is not put last, with no-cache: %s", last)
	}
	catalog := catalogIn(t, filepath.Join(objects, musicstore.CatalogKey))
	song := catalog.Songs["music/a"].URL
	key := strings.TrimPrefix(song, baseURL+"/")
	if !strings.HasPrefix(key, "audio/music/a.") || !strings.HasSuffix(key, ".ogg") ||
		len(key) != len("audio/music/a..ogg")+12 {
		t.Fatalf("the song a is at %q", song)
	}
	if _, err := os.Stat(filepath.Join(objects, key)); err != nil {
		t.Fatalf("the catalog names %s, which the bucket has not: %v", key, err)
	}
	if !slices.Equal(catalog.Zones["1"], []string{"music/a", "music/b"}) {
		t.Fatalf("the playlists are %+v", catalog.Zones)
	}
}

func TestASongThatIsReplacedIsDeletedOnceTheCatalogIsPut(t *testing.T) {
	program, objects, _ := objectstoretest.FakeAWS(t)
	if _, _, err := push(t, aMusic(t, "a", "b"), program, false); err != nil {
		t.Fatal(err)
	}
	old := catalogIn(t, filepath.Join(objects, musicstore.CatalogKey)).Songs["music/b"].URL
	result, _, err := push(t, aMusic(t, "a", "a new b"), program, false)
	if err != nil || result.Uploaded != 1 || result.Present != 1 || result.Deleted != 1 {
		t.Fatalf("the push put %d, found %d and deleted %d, %v",
			result.Uploaded, result.Present, result.Deleted, err)
	}
	if _, err := os.Stat(filepath.Join(objects, strings.TrimPrefix(old, baseURL+"/"))); err == nil {
		t.Fatal("the song that was replaced is still in the bucket")
	}
	if _, err := os.Stat(filepath.Join(objects, musicstore.CatalogKey)); err != nil {
		t.Fatalf("the catalog is gone: %v", err)
	}
}

func TestADryRunSaysWhatItWouldPutAndPutsNothing(t *testing.T) {
	program, _, calls := objectstoretest.FakeAWS(t)
	result, said, err := push(t, aMusic(t, "a", "b"), program, true)
	if err != nil || result.Uploaded != 2 {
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

func TestALocalCatalogTellsTheSongsOnTheDiskAtThePrefix(t *testing.T) {
	file, err := musicstore.WriteLocal(aMusic(t, "a", "b"), t.TempDir(), "/music/")
	if err != nil {
		t.Fatal(err)
	}
	if got := catalogIn(t, file).Songs["music/a"].URL; got != "/music/music/a.ogg" {
		t.Fatalf("the song a is at %q", got)
	}
}

func TestVerifyFindsASongThatIsMissingOrNotAudio(t *testing.T) {
	type answer struct{ kind, body string }
	served := map[string]answer{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given, ok := served[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", given.kind)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_, _ = w.Write([]byte(given.body))
	}))
	defer server.Close()
	catalog := musicfile.Catalog{Songs: map[string]musicfile.CatalogSong{}}
	for _, id := range []string{"music/a", "music/b"} {
		catalog.Songs[id] = musicfile.CatalogSong{URL: server.URL + "/" + id + ".ogg"}
		served["/"+id+".ogg"] = answer{"audio/ogg", "x"}
	}
	data, _ := json.Marshal(catalog)
	served["/audio/catalog.json"] = answer{"application/json", string(data)}
	catalogURL := server.URL + "/audio/catalog.json"

	count, err := musicstore.Verify(catalogURL, "https://game.example.com", server.Client())
	if err != nil || count != 2 {
		t.Fatalf("a catalog that is all right was refused: %d, %v", count, err)
	}
	delete(served, "/music/a.ogg")
	served["/music/b.ogg"] = answer{"text/html", "x"}
	_, err = musicstore.Verify(catalogURL, "", server.Client())
	for _, want := range []string{"2 of 2", "music/a: status 404", "music/b: content type"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("the error is %v, want one that says %q", err, want)
		}
	}
}
