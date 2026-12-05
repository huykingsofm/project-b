package artstore_test

import (
	"bytes"
	"crypto/sha256"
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
				"items": `+itemsArt("ui/cursor")+`}`,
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

// aFakeAWS writes a program that stands for aws: `s3api list-objects-v2` prints the keys that the
// file `bucket` holds (one a line, as a JSON list); `s3 cp` copies the file to `objects/<key>`,
// adds the key to `bucket` and logs its arguments to `calls`. A file `fail` makes every call fail
// like a store that refuses.
func aFakeAWS(t *testing.T) (program, objects, calls string) {
	t.Helper()
	dir := t.TempDir()
	program = filepath.Join(dir, "aws")
	bucket := filepath.Join(dir, "bucket")
	objects, calls = filepath.Join(dir, "objects"), filepath.Join(dir, "calls")
	script := `#!/bin/sh
if [ -e "` + dir + `/fail" ]; then echo "AccessDenied" >&2; exit 254; fi
if [ "$1" = "s3api" ]; then
  if [ -s "` + bucket + `" ]; then
    printf '['; sed 's/.*/"&"/' "` + bucket + `" | paste -sd, -; printf ']\n'
  else echo null; fi
elif [ "$1" = "s3" ]; then
  echo "$@" >> "` + calls + `"
  key="${4#s3://*/}"
  mkdir -p "$(dirname "` + objects + `/$key")"
  cp "$3" "` + objects + `/$key"
  echo "$key" >> "` + bucket + `"
fi
`
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return program, objects, calls
}

func push(
	t *testing.T, art *worldart.Art, program string, dryRun bool,
) (artstore.Result, string, error) {
	t.Helper()
	var out bytes.Buffer
	result, err := artstore.Push(artstore.Options{
		Art: art, BaseURL: baseURL, AWS: program, Profile: "r2", Bucket: "project-b",
		DryRun: dryRun, Out: &out,
	})
	return result, out.String(), err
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

func TestAKeyIsInTheFolderOfImagesWithTheIDAndTheHashOfThePicture(t *testing.T) {
	sum := sha256.Sum256([]byte("cursor"))
	key := artstore.Key("ui/cursor", ".png", sum)
	if !strings.HasPrefix(key, "images/ui/cursor.") || !strings.HasSuffix(key, ".png") ||
		len(key) != len("images/ui/cursor..png")+12 {
		t.Fatalf("the key is %q", key)
	}
	if artstore.Key("ui/cursor", ".png", sha256.Sum256([]byte("another cursor"))) == key {
		t.Fatal("two pictures that differ have the same key")
	}
	webp, png := artstore.ContentTypeOf("a/b.WEBP"), artstore.ContentTypeOf("c.png")
	if webp != "image/webp" || png != "image/png" {
		t.Fatalf("content types %q, %q", webp, png)
	}
	if got := artstore.StoreURL(baseURL+"/", "images/ui/the cursor.1.png"); got !=
		baseURL+"/images/ui/the%20cursor.1.png" {
		t.Fatalf("the URL is %q", got)
	}
}

func TestAPushPutsThePicturesOfTheCatalogThenTheCatalogOfTheirURLs(t *testing.T) {
	art := anArt(t)
	program, objects, calls := aFakeAWS(t)
	result, _, err := push(t, art, program, false)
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

func TestASecondPushPutsOnlyTheCatalogAndAChangedPictureIsAnotherKey(t *testing.T) {
	art := anArt(t)
	program, _, calls := aFakeAWS(t)
	if _, _, err := push(t, art, program, false); err != nil {
		t.Fatal(err)
	}
	again, _, err := push(t, art, program, false)
	if err != nil || again.Uploaded != 0 || again.Present != 4 {
		t.Fatalf("the second push put %d and found %d, %v", again.Uploaded, again.Present, err)
	}
	var ground string
	for _, source := range art.Sources() {
		if source.ID == "ground/tileset/ground" {
			ground = source.File
		}
	}
	if err := os.WriteFile(ground, []byte("a new ground"), 0o600); err != nil {
		t.Fatal(err)
	}
	third, _, err := push(t, art, program, false)
	if err != nil || third.Uploaded != 1 || third.Present != 3 {
		t.Fatalf("a push after a change put %d, found %d, %v", third.Uploaded, third.Present, err)
	}
	log, _ := os.ReadFile(calls)
	if strings.Count(string(log), "\n") != 5+1+2 {
		t.Fatalf("the calls were:\n%s", log)
	}
}

func TestADryRunSaysWhatItWouldPutAndPutsNothing(t *testing.T) {
	program, _, calls := aFakeAWS(t)
	result, said, err := push(t, anArt(t), program, true)
	if err != nil || result.Uploaded != 4 {
		t.Fatalf("the dry run counted %d, %v", result.Uploaded, err)
	}
	put := "would put ground/tileset/ground as images/ground/tileset/ground."
	if !strings.Contains(said, put) ||
		!strings.Contains(said, "the catalog is not put") {
		t.Fatalf("the dry run said:\n%s", said)
	}
	if _, err := os.Stat(calls); err == nil {
		t.Fatal("a dry run put an object")
	}
}

func TestAStoreThatRefusesStopsThePushWithItsWordsAndPutsNoCatalog(t *testing.T) {
	program, objects, _ := aFakeAWS(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(program), "fail"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := push(t, anArt(t), program, false)
	if err == nil || !strings.Contains(err.Error(), "AccessDenied") {
		t.Fatalf("the error is %v, want the words of the store", err)
	}
	if _, err := os.Stat(filepath.Join(objects, artstore.CatalogKey)); err == nil {
		t.Fatal("the catalog was put although the store refused")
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
