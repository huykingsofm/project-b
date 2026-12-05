package artstore_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/artpush/artstore"
	"github.com/huykingsofm/project-b/tools/artpush/worldart"
	"github.com/huykingsofm/project-b/tools/objectstore"
	"github.com/huykingsofm/project-b/tools/objectstore/objectstoretest"
)

const baseURL = "https://cdn.example.com"

// anArt writes a world with a tileset, the minimap of its map, a picture of the HUD and the atlas
// of the rabbit, and a file that nothing names, and reads its art.
func anArt(t *testing.T) *worldart.Art {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"art.json": `{"tilesets": [{"id": "ground", "image": "ground.png", "tileSize": 64,
				"columns": 8, "padding": 0}],
				"pictures": [{"id": "ui/cursor", "image": "ui/the cursor.png"},
					{"id": "character/monster/rabbit", "image": "rabbit.webp",
					 "atlas": {"cell": 96, "columns": 12}}],
				"items": ` + itemsArt("ui/cursor") + `}`,
			"map.json": `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32},
				"art": {"layers": [], "minimap": "minimap.png"}}`,
			"ground.png": "ground", "minimap.png": "minimap", "ui/the cursor.png": "cursor",
			"rabbit.webp": "rabbit", "unused.png": "nothing names it",
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	art, err := worldart.Load(world)
	if err != nil {
		t.Fatal(err)
	}
	return art
}

// itemsArt is the pictures of every kind of item, all of them the picture with the ID.
func itemsArt(id string) string {
	var items []string
	for _, name := range action.ItemNames() {
		items = append(items, `{"name": "`+name+`", "icon": "`+id+`", "ground": "`+id+`"}`)
	}
	return "[" + strings.Join(items, ", ") + "]"
}

func push(t *testing.T, art *worldart.Art, program string) (objectstore.Result, error) {
	t.Helper()
	return artstore.Push(artstore.Options{
		Art: art, BaseURL: baseURL,
		Store: objectstore.Store{AWS: program, Profile: "r2", Bucket: "project-b"},
		Out:   &bytes.Buffer{},
	})
}

func catalogIn(t *testing.T, file string) worldart.Catalog {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var catalog worldart.Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestAPushPutsThePicturesOfTheCatalogThenTheCatalogOfTheirURLs(t *testing.T) {
	art := anArt(t)
	program, objects, calls := objectstoretest.FakeAWS(t)
	result, err := push(t, art, program)
	if err != nil {
		t.Fatal(err)
	}
	if result.Uploaded != 4 || result.Present != 0 {
		t.Fatalf("the push put %d and found %d, want 4 and 0", result.Uploaded, result.Present)
	}
	log, _ := os.ReadFile(calls)
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if strings.Contains(string(log), "unused") || len(lines) != 5 ||
		strings.Count(string(log), "s3://project-b/images/") != 5 ||
		strings.Count(string(log), "--cache-control public, max-age=31536000, immutable") != 4 ||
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
	catalog := catalogIn(t, filepath.Join(objects, artstore.CatalogKey))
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

func TestALocalCatalogTellsThePicturesOnTheDiskAtThePrefix(t *testing.T) {
	directory := t.TempDir()
	file, err := artstore.WriteLocal(anArt(t), directory, "/art/")
	if err != nil {
		t.Fatal(err)
	}
	catalog := catalogIn(t, file)
	if catalog.Pictures["ui/cursor"].URL != "/art/ui/the cursor.png" ||
		catalog.Pictures["minimap/zone-1"].URL != "/art/minimap.png" {
		t.Fatalf("the catalog is %+v", catalog.Pictures)
	}
}

func TestVerifyFindsACatalogOrAPictureThatIsMissingNotOfItsKindOrNotAllowedToTheOrigin(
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
	pictures := []string{"ui/cursor", "ui/marker/self", "effect/mist/haze"}
	catalog := worldart.Catalog{Pictures: map[string]worldart.CatalogPicture{}}
	for _, id := range pictures {
		catalog.Pictures[id] = worldart.CatalogPicture{URL: server.URL + "/" + id + ".png"}
		served["/"+id+".png"] = answer{"image/png", origin, "x"}
	}
	data, _ := json.Marshal(catalog)
	served["/images/catalog.json"] = answer{"application/json", "*", string(data)}
	catalogURL := server.URL + "/images/catalog.json"

	count, err := artstore.Verify(catalogURL, origin, server.Client())
	if err != nil || count != 3 {
		t.Fatalf("a catalog that is all right was refused: %d, %v", count, err)
	}
	// one is gone, one is not an image, one is not allowed to the origin
	delete(served, "/ui/cursor.png")
	served["/ui/marker/self.png"] = answer{"text/html", origin, "x"}
	served["/effect/mist/haze.png"] = answer{"image/png", "https://elsewhere.example.com", "x"}
	_, err = artstore.Verify(catalogURL, origin, server.Client())
	for _, want := range []string{"3 of 3", "status 404", `not image/`, "is not allowed"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("the error is %v, want one that says %q", err, want)
		}
	}
	served["/images/catalog.json"] = answer{"application/json", "*", "not json"}
	if _, err := artstore.Verify(catalogURL, origin, server.Client()); err == nil ||
		!strings.Contains(err.Error(), "it is not a catalog") {
		t.Fatalf("a catalog that is not JSON: %v", err)
	}
}
