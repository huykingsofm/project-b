// Package worldtext reads the words of the content of a world, one file for each language, and
// checks them: every language has every key that another has, and every thing of the content that
// the server tells (a kind of item, a skill, a stat, a slot of the equipment, a kind of damage, a
// species) has its name in every language. A word is an ICU message, which the client
// formats (plan/en/i18n.md); the server does not read the words.
package worldtext

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
)

// TextFolder is the folder of the bucket that the words are in.
const TextFolder = "text/"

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
	names, err := contentNameKeys(world)
	if err != nil {
		return nil, err
	}
	problems = append(problems, text.check(file.Languages, names)...)
	if len(problems) > 0 {
		return nil, errors.New("the text of the world does not hold together: " +
			strings.Join(problems, "; "))
	}
	return text, nil
}

// Sources are the files of the languages, in the order of the file.
func (text *Text) Sources() []medium.Source { return slices.Clone(text.sources) }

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
// language has and another has not, and a name of the content (names) that a language has not.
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

// contentNameKeys are the keys of the names of every thing of the content that the server of the
// world tells (`ContentView`).
func contentNameKeys(world *worldfile.File) ([]string, error) {
	store, err := config.NewStore(world.ConfigDocument())
	if err != nil {
		return nil, fmt.Errorf("the config of the world file: %w", err)
	}
	things := append(action.ContentThings(store.Snapshot()), worldfile.SpeciesContentThings()...)
	keys := make([]string, 0, len(things))
	for _, thing := range things {
		keys = append(keys, NameKey(thing.Kind, thing.Name))
	}
	return keys, nil
}
