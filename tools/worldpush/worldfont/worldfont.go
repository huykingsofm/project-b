// Package worldfont reads the fonts of a world and checks them: each face is a file of the family,
// the style, the weight and the characters it draws (its unicode-range), so that a page loads only
// the faces of the characters it shows (plan/en/i18n.md). The server does not read the fonts.
package worldfont

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
)

// FontsFolder is the folder of the bucket that the fonts are in.
const FontsFolder = "fonts/"

// File is what the file of the fonts says: its faces.
type File struct {
	Faces []Face `json:"faces"`
}

// Face is one file of a font: its ID, the family it is a face of, its style ("normal"), its weight
// or range of weights ("100 900"), the characters it draws, as a CSS unicode-range, and its path
// counted from the cwd of the world.
type Face struct {
	ID           string `json:"id"`
	Family       string `json:"family"`
	Style        string `json:"style"`
	Weight       string `json:"weight"`
	UnicodeRange string `json:"unicodeRange"`
	File         string `json:"file"`
}

// Catalog is the fonts that a client loads, as one JSON document: its faces, in the order of the
// file.
type Catalog struct {
	Faces []CatalogFace `json:"faces"`
}

// CatalogFace is a face of the catalog: what a @font-face of CSS says, with where its file is.
type CatalogFace struct {
	Family       string `json:"family"`
	Style        string `json:"style"`
	Weight       string `json:"weight"`
	UnicodeRange string `json:"unicodeRange"`
	URL          string `json:"url"`
}

// Fonts are the fonts of a world, read and checked.
type Fonts struct {
	faces   []Face
	sources []medium.Source
}

// Load reads the fonts of the world and checks them: no ID twice, a family, a style and a weight
// for each, and a file of WOFF2 that is there. A world with no file of the fonts has none.
func Load(world *worldfile.File) (*Fonts, error) {
	fonts := &Fonts{}
	if world.Fonts == "" {
		return fonts, nil
	}
	var file File
	if err := world.ReadJSON(world.Fonts, "the file of the fonts", &file); err != nil {
		return nil, err
	}
	fonts.faces = file.Faces
	for _, face := range file.Faces {
		fonts.sources = append(fonts.sources, medium.Source{
			ID: face.ID, Path: face.File, File: filepath.Join(world.Directory(), face.File),
		})
	}
	if problems := fonts.check(); len(problems) > 0 {
		return nil, errors.New("the fonts of the world do not hold together: " +
			strings.Join(problems, "; "))
	}
	return fonts, nil
}

// Sources are the files of the faces, in the order of the file.
func (fonts *Fonts) Sources() []medium.Source { return slices.Clone(fonts.sources) }

// Catalog is the catalog of the fonts, with the URL of each face from urlOf.
func (fonts *Fonts) Catalog(urlOf func(medium.Source) string) Catalog {
	catalog := Catalog{Faces: []CatalogFace{}}
	for index, face := range fonts.faces {
		catalog.Faces = append(catalog.Faces, CatalogFace{
			Family: face.Family, Style: face.Style, Weight: face.Weight,
			UnicodeRange: face.UnicodeRange, URL: urlOf(fonts.sources[index]),
		})
	}
	return catalog
}

// Medium is the fonts as a medium of tools/worldpush: a face that the catalog no longer names is
// left, as a client of `main` may still ask for it, and each is fetched by the page.
func (fonts *Fonts) Medium() medium.Medium {
	return medium.Of(medium.Row[Catalog]{
		Folder: FontsFolder, Sources: fonts.Sources(), Catalog: fonts.Catalog,
		Fetches: func(catalog Catalog) []medium.Fetch {
			var fetches []medium.Fetch
			for _, face := range catalog.Faces {
				fetches = append(fetches, medium.Fetch{
					Name: face.Family + " " + face.UnicodeRange, URL: face.URL, Kind: "font/",
					ByPage: true,
				})
			}
			return fetches
		},
	})
}

// check is what is wrong with the faces: an ID that is empty or twice, a family, a style or a
// weight that is empty, and a file that is not there or not WOFF2.
func (fonts *Fonts) check() []string {
	var problems []string
	seen := map[string]bool{}
	for index, face := range fonts.faces {
		if _, err := os.Stat(fonts.sources[index].File); err != nil {
			problems = append(problems, fmt.Sprintf("the face %q has no file: %v", face.ID, err))
		}
		if face.ID == "" || seen[face.ID] {
			problems = append(problems, fmt.Sprintf("the face %q is empty or twice", face.ID))
		}
		seen[face.ID] = true
		if face.Family == "" || face.Style == "" || face.Weight == "" {
			problems = append(problems, fmt.Sprintf(
				"the face %q has no family, style or weight", face.ID))
		}
		if filepath.Ext(face.File) != ".woff2" {
			problems = append(problems, fmt.Sprintf("the face %q is not a file of WOFF2", face.ID))
		}
	}
	return problems
}
