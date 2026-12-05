package worldfont_test

import (
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldfont"
)

// load reads the fonts of a world whose file of the fonts has the faces given, beside the file
// "latin.woff2".
func load(t *testing.T, faces string) (*worldfont.Fonts, error) {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"fonts.json":    `{"faces": [` + faces + `]}`,
			"latin.woff2":   "font",
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return worldfont.Load(world)
}

func TestEachFaceIsInTheCatalogWithWhatAFontFaceOfCSSSays(t *testing.T) {
	fonts, err := load(t, `{"id": "sans-latin", "family": "Noto Sans", "style": "normal",
		"weight": "100 900", "unicodeRange": "U+0000-00FF", "file": "latin.woff2"}`)
	if err != nil {
		t.Fatal(err)
	}
	catalog := fonts.Catalog(func(source medium.Source) string { return "/world/" + source.Path })
	want := worldfont.CatalogFace{Family: "Noto Sans", Style: "normal", Weight: "100 900",
		UnicodeRange: "U+0000-00FF", URL: "/world/latin.woff2"}
	if len(catalog.Faces) != 1 || catalog.Faces[0] != want {
		t.Fatalf("the catalog is %+v", catalog)
	}
}

func TestAFaceWithNoFileNoFamilyOrTwiceIsRefused(t *testing.T) {
	face := func(id, family, file string) string {
		return `{"id": "` + id + `", "family": "` + family + `", "style": "normal",
			"weight": "400", "unicodeRange": "U+0000-00FF", "file": "` + file + `"}`
	}
	_, err := load(t, strings.Join([]string{
		face("a", "Noto Sans", "latin.woff2"), face("a", "", "latin.woff2"),
		face("b", "Noto Sans", "gone.woff2"), face("c", "Noto Sans", "latin.ttf"),
	}, ", "))
	for _, want := range []string{`"a" is empty or twice`, `"a" has no family`,
		`"b" has no file`, `"c" is not a file of WOFF2`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("the error is %v, want one that says %s", err, want)
		}
	}
}
