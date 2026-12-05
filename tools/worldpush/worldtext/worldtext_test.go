package worldtext_test

import (
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldtext"
)

// namesOfTheContent are the names of every thing of the content as JSON lines, each written by the
// function.
func namesOfTheContent(t *testing.T, write func(key string) string) string {
	var lines []string
	things := append(action.ContentThings(testkit.ConfigSnapshot(t)),
		worldfile.SpeciesContentThings()...)
	for _, thing := range things {
		key := worldtext.NameKey(thing.Kind, thing.Name)
		lines = append(lines, `"`+key+`": "`+write(key)+`"`)
	}
	return strings.Join(lines, ", ")
}

// named is a writer of names that writes each name as the word given.
func named(word string) func(string) string { return func(string) string { return word } }

// load reads the words of a world whose languages vi and en have the names of the content and
// the lines given.
func load(t *testing.T, vi, en string) (*worldtext.Text, error) {
	t.Helper()
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"text.json": `{"languages": [{"code": "vi", "file": "text/vi.json"},
				{"code": "en", "file": "text/en.json"}]}`,
			"text/vi.json": `{` + namesOfTheContent(t, named("tên")) + vi + `}`,
			"text/en.json": `{` + namesOfTheContent(t, named("name")) + en + `}`,
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return worldtext.Load(world)
}

func TestTheWordsOfEachLanguageAreAFileOfTheCatalogByItsCode(t *testing.T) {
	text, err := load(t, `, "a.b": "một"`, `, "a.b": "one"`)
	if err != nil {
		t.Fatal(err)
	}
	catalog := text.Catalog(func(source medium.Source) string { return "/world/" + source.Path })
	if catalog.Languages["vi"].URL != "/world/text/vi.json" ||
		catalog.Languages["en"].URL != "/world/text/en.json" || len(text.Sources()) != 2 {
		t.Fatalf("the catalog is %+v", catalog)
	}
}

func TestAKeyThatALanguageHasNotOrANameOfTheContentThatIsMissingIsRefused(t *testing.T) {
	_, err := load(t, `, "a.b": "một"`, ``)
	if err == nil || !strings.Contains(err.Error(), `the language "en" has no a.b`) {
		t.Fatalf("a key missing in en: %v", err)
	}
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"text.json":     `{"languages": [{"code": "vi", "file": "text/vi.json"}]}`,
			"text/vi.json":  `{}`,
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = worldtext.Load(world)
	want := worldtext.NameKey("species", "rabbit")
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("the error is %v, want one that names %s", err, want)
	}
}
