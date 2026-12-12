// Package worldtext reads the words of the content of a world, one file for each language, and
// checks them: every language has every key that another has; every thing of the content that the
// server tells (a kind of item, a skill, a stat, a slot of the equipment, a kind of damage, a
// realm, a species) and every zone of the world map has its name in every language, and every
// property that a description shows has its line (`property.<name>.line`, a stat being written by
// its name); a description (`<kind>.<name>.description`) names only properties of its thing, and a
// line only `{value}`. A word is an ICU message, which the client formats (plan/en/i18n.md); the
// server does not read the words.
package worldtext

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	sharedtext "github.com/huykingsofm/project-b/shared/text"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldmap"
)

// TextFolder is the folder of the bucket that the words are in.
const TextFolder = "text/"

// ZoneKind is the kind of thing that the name of a zone of the world map is keyed by
// (`zone.<name>.name`).
const ZoneKind = "zone"

// TownsfolkKind is the kind of thing that the name and the talk of a townsfolk are keyed by, with
// the word of its role (`townsfolk.<name>.name`, TalkKey).
const TownsfolkKind = "townsfolk"

// TalkKey is the key of what a townsfolk says to a player who talks to it, by the word of its
// role: "townsfolk.porter.talk".
func TalkKey(name string) string { return TownsfolkKind + "." + name + ".talk" }

// DescriptionKey is the key of the description of a thing of the content, a template over its
// properties: "item.healing_pill.description".
func DescriptionKey(kind, name string) string { return kind + "." + name + ".description" }

// PropertyLineKey is the key of the line that shows a property of a thing ("cooldown" makes
// "property.cooldown.line"), whose message is given the value of the property as `{value}`.
func PropertyLineKey(property string) string { return "property." + property + ".line" }

// NameKey is the key of the name of a thing of the content: the kind of the thing ("item") and its
// name in the configuration ("healing_pill") make "item.healing_pill.name".
func NameKey(kind, name string) string { return kind + "." + name + ".name" }

// File is what the file of the text says: the languages, each with the file of its words.
type File struct {
	Languages []Language `json:"languages"`
}

// Language is a language of the words: its BCP 47 code ("vi", "zh-Hans") and the path of its file,
// counted from the cwd of the world, which holds each key and its message.
type Language struct {
	Code string `json:"code"`
	File string `json:"file"`
}

// Catalog is the words that a client reads, as one JSON document: the file of each language by
// its code.
type Catalog struct {
	Languages map[string]CatalogFile `json:"languages"`
}

// CatalogFile is where the words of a language are.
type CatalogFile struct {
	URL string `json:"url"`
}

// Text is the words of a world, read and checked.
type Text struct {
	sources []medium.Source
	// words are the messages of each language by their keys, in the order of the file
	words []map[string]string
}

// Load reads the words of the world and checks them; a world with no file of the text has none.
// An error names the language and the keys that are wrong.
func Load(world *worldfile.File) (*Text, error) {
	text := &Text{}
	if world.Text == "" {
		return text, nil
	}
	var file File
	if err := world.ReadJSON(world.Text, "the file of the text", &file); err != nil {
		return nil, err
	}
	var problems []string
	for _, language := range file.Languages {
		words := map[string]string{}
		what := fmt.Sprintf("the words of the language %q", language.Code)
		if err := world.ReadJSON(language.File, what, &words); err != nil {
			problems = append(problems, err.Error())
			continue
		}
		text.sources = append(text.sources, medium.Source{
			ID: language.Code, Path: language.File,
			File: filepath.Join(world.Directory(), language.File),
		})
		text.words = append(text.words, words)
	}
	things, err := contentThingsOf(world)
	if err != nil {
		return nil, err
	}
	zoneNames, err := zoneNameKeysOf(world)
	if err != nil {
		return nil, err
	}
	problems = append(problems, text.check(
		file.Languages, slices.Concat(requiredKeys(things), zoneNames, townsfolkKeysOf(world)),
	)...)
	problems = append(problems, text.checkTemplates(things)...)
	if len(problems) > 0 {
		return nil, errors.New("the text of the world does not hold together: " +
			strings.Join(problems, "; "))
	}
	return text, nil
}

// Sources are the files of the languages, in the order of the file.
func (text *Text) Sources() []medium.Source { return slices.Clone(text.sources) }

// Words are the messages of each language by their keys, by the code of the language.
func (text *Text) Words() map[string]map[string]string {
	words := make(map[string]map[string]string, len(text.sources))
	for index, source := range text.sources {
		words[source.ID] = maps.Clone(text.words[index])
	}
	return words
}

// Catalog is the catalog of the words, with the URL of each language from urlOf.
func (text *Text) Catalog(urlOf func(medium.Source) string) Catalog {
	catalog := Catalog{Languages: map[string]CatalogFile{}}
	for _, source := range text.sources {
		catalog.Languages[source.ID] = CatalogFile{URL: urlOf(source)}
	}
	return catalog
}

// Medium is the words as a medium of tools/worldpush: a language that the catalog no longer names
// is left, as a client of `main` may still ask for it, and each is fetched by the page.
func (text *Text) Medium() medium.Medium {
	return medium.Of(medium.Row[Catalog]{
		Folder: TextFolder, Sources: text.Sources(), Catalog: text.Catalog,
		Fetches: func(catalog Catalog) []medium.Fetch {
			var fetches []medium.Fetch
			for code, file := range catalog.Languages {
				fetches = append(fetches, medium.Fetch{
					Name: code, URL: file.URL, Kind: "application/json", ByPage: true,
				})
			}
			return fetches
		},
	})
}

// check is what is wrong with the languages: none, a code that is empty or twice, a key that one
// language has and another has not, and a key that the content needs (names) that a language has
// not.
func (text *Text) check(languages []Language, names []string) []string {
	if len(languages) == 0 {
		return []string{"the file of the text names no language"}
	}
	var problems []string
	seen := map[string]bool{}
	for _, language := range languages {
		if language.Code == "" || seen[language.Code] {
			problems = append(problems,
				fmt.Sprintf("the language %q is empty or twice", language.Code))
		}
		seen[language.Code] = true
	}
	every := map[string]bool{}
	for _, words := range text.words {
		for key := range words {
			every[key] = true
		}
	}
	for _, name := range names {
		every[name] = true
	}
	for index, words := range text.words {
		var missing []string
		for key := range every {
			if _, has := words[key]; !has {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			slices.Sort(missing)
			problems = append(problems, fmt.Sprintf("the language %q has no %s",
				text.sources[index].ID, strings.Join(missing, ", ")))
		}
	}
	return problems
}

// checkTemplates is what is wrong with the messages of the descriptions and of the lines of the
// properties in each language: one that cannot be read, a description of a thing that the content
// does not have, or a parameter that is no property of its thing (no `value` of its line).
func (text *Text) checkTemplates(things []sharedtext.ContentThing) []string {
	allowed := map[string][]string{}
	for _, thing := range things {
		names := make([]string, 0, len(thing.Properties))
		for _, property := range thing.Properties {
			names = append(names, property.Name)
			allowed[PropertyLineKey(property.Name)] = []string{"value"}
		}
		allowed[DescriptionKey(thing.Kind, thing.Name)] = names
	}
	var problems []string
	for index, words := range text.words {
		code := text.sources[index].ID
		for _, key := range slices.Sorted(maps.Keys(words)) {
			if !strings.HasSuffix(key, ".description") && !strings.HasPrefix(key, "property.") {
				continue
			}
			for _, problem := range templateProblems(key, words[key], allowed) {
				problems = append(problems, fmt.Sprintf("the language %q has %s", code, problem))
			}
		}
	}
	return problems
}

// contentThingsOf are the things of the content that the server of the world tells
// (`ContentView`), with their properties from the configuration of the world.
func contentThingsOf(world *worldfile.File) ([]sharedtext.ContentThing, error) {
	store, err := config.NewStore(world.ConfigDocument())
	if err != nil {
		return nil, fmt.Errorf("the config of the world file: %w", err)
	}
	return append(action.ContentThings(store.Snapshot()), worldfile.FormContentThings()...), nil
}

// zoneNameKeysOf are the keys of the names of the zones of the world map of the world, none for a
// world with no world map.
func zoneNameKeysOf(world *worldfile.File) ([]string, error) {
	worldMap, err := worldmap.Load(world)
	if err != nil || worldMap == nil {
		return nil, err
	}
	var keys []string
	for _, name := range worldMap.Names() {
		keys = append(keys, NameKey(ZoneKind, name))
	}
	return keys, nil
}

// townsfolkKeysOf are the keys of the name and the talk of each role of the townsfolk of the world.
func townsfolkKeysOf(world *worldfile.File) []string {
	var keys []string
	for _, townsfolk := range world.Townsfolk {
		keys = append(keys, NameKey(TownsfolkKind, townsfolk.Name), TalkKey(townsfolk.Name))
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

// requiredKeys are the keys that every language has: the name of each thing, and the line of each
// property that a description shows, but a stat, which is written by its name.
func requiredKeys(things []sharedtext.ContentThing) []string {
	stats := map[string]bool{}
	for _, thing := range things {
		if thing.Kind == "stat" {
			stats[thing.Name] = true
		}
	}
	var keys []string
	for _, thing := range things {
		keys = append(keys, NameKey(thing.Kind, thing.Name))
		for _, property := range thing.Properties {
			if property.Shown && !stats[property.Name] {
				keys = append(keys, PropertyLineKey(property.Name))
			}
		}
	}
	return keys
}

// templateProblems are what is wrong with the template of the key: of no thing or property, not
// read, or naming a parameter that is not allowed; each starts with the key.
func templateProblems(key, message string, allowed map[string][]string) []string {
	properties, known := allowed[key]
	if !known {
		return []string{key + ", which is of no thing or property of the content"}
	}
	arguments, err := messageArguments(message)
	if err != nil {
		return []string{fmt.Sprintf("%s, which cannot be read: %v", key, err)}
	}
	var problems []string
	for _, argument := range arguments {
		if !slices.Contains(properties, argument) {
			problems = append(problems,
				fmt.Sprintf("%s, which names {%s}, not one of %v", key, argument, properties))
		}
	}
	return problems
}
