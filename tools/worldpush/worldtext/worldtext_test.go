package worldtext_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/game/worldfile/worldfiletest"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldtext"
)

// namesOfTheContent are the names of every thing of the content, each written by the function,
// and the line of every property that a description shows but a stat, each "{value}", as JSON
// lines.
func namesOfTheContent(t *testing.T, write func(key string) string) string {
	var lines []string
	things := append(action.ContentThings(testkit.ConfigSnapshot(t)),
		worldfile.FormContentThings()...)
	lineKeys := map[string]bool{}
	stats := map[string]bool{}
	for _, thing := range things {
		if thing.Kind == "stat" {
			stats[thing.Name] = true
		}
	}
	for _, thing := range things {
		key := worldtext.NameKey(thing.Kind, thing.Name)
		lines = append(lines, `"`+key+`": "`+write(key)+`"`)
		for _, property := range thing.Properties {
			if !property.Shown || stats[property.Name] {
				continue
			}
			lineKeys[worldtext.PropertyLineKey(property.Name)] = true
		}
	}
	for _, key := range slices.Sorted(maps.Keys(lineKeys)) {
		lines = append(lines, `"`+key+`": "{value}"`)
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
	want := worldtext.NameKey("form", "rabbit")
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("the error is %v, want one that names %s", err, want)
	}
}

func TestADescriptionNamesOnlyThePropertiesOfItsThingAndALineOnlyItsValue(t *testing.T) {
	for _, c := range []struct {
		name  string
		words string
		want  string
	}{
		{"a property and a plural", `, "skill.dragon_flight.description": ` +
			`"{scale} {range, plural, one {# {damage}} other {# {speed}}}"`, ""},
		{"no property", `, "skill.dragon_flight.description": "{heal}"`,
			"skill.dragon_flight.description, which names {heal}"},
		{"inside a plural", `, "item.healing_pill.description": "{n, plural, other {{scale}}}"`,
			"names {n}"},
		{"no thing", `, "item.jade_ring.description": "A ring."`,
			"item.jade_ring.description, which is of no thing"},
		{"a line", `, "property.cooldown.line": "{value} {heal}"`,
			"property.cooldown.line, which names {heal}"},
		{"not closed", `, "skill.dragon_flight.description": "{scale"`, "cannot be read"},
	} {
		// the vi words hold the same keys, so that no key is missing in a language
		_, err := load(t, c.words, c.words)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: the error is %v, want one with %q", c.name, err, c.want)
		}
	}
}

func TestAPropertyThatADescriptionShowsHasItsLineInEveryLanguage(t *testing.T) {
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
	wants := []string{worldtext.PropertyLineKey("cooldown"), worldtext.NameKey("realm", "mortal")}
	for _, want := range wants {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("the error is %v, want one that names %s", err, want)
		}
	}
	if err != nil && strings.Contains(err.Error(), worldtext.PropertyLineKey("physical_attack")) {
		t.Errorf("a stat needs no line: %v", err)
	}
}

func TestEveryLanguageHasTheNameOfEachZoneOfTheWorldMap(t *testing.T) {
	path := worldfiletest.Write(t, "../../../test/world-test-small.json",
		`[{"map": "map.json", "tickMs": 50, "layers": 1, "capacity": 5}]`, `[]`,
		map[string]string{
			"entities.json": `{"static": []}`,
			"map.json":      `{"widthCells": 40, "heightCells": 20, "spawn": {"x": 32, "y": 32}}`,
			"world-map.json": `{"width": 10, "height": 10,
				"zones": [{"zone": 1, "name": "village", "x": 5, "y": 5}]}`,
			"text.json": `{"languages": [{"code": "vi", "file": "text/vi.json"},
				{"code": "en", "file": "text/en.json"}]}`,
			"text/vi.json": `{` + namesOfTheContent(t, named("tên")) + `}`,
			"text/en.json": `{` + namesOfTheContent(t, named("name")) + `}`,
		})
	world, err := worldfile.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = worldtext.Load(world)
	want := worldtext.NameKey(worldtext.ZoneKind, "village")
	if err == nil || !strings.Contains(err.Error(), `the language "vi" has no `+want) ||
		!strings.Contains(err.Error(), `the language "en" has no `+want) {
		t.Fatalf("the error is %v, want one that names %s in vi and in en", err, want)
	}
}
