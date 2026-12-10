// Package medium is what tools/worldpush does with every medium of a world (the pictures, the
// songs and the sounds, the words, the fonts), the same for each: it puts the files of the medium
// in the folder of the medium in an object store (tools/objectstore), each under a key that holds
// its ID and its hash, puts the catalog of the medium last, deletes what the catalog no longer
// names when the medium says so, writes the catalog of the files on the disk for a client that is
// developed with them, and reads the catalog and each file as a client does. A medium is a row: its
// folder, its files, its catalog and what a client fetches of it (plan/en/i18n.md).
package medium

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/huykingsofm/project-b/tools/objectstore"
)

// CatalogKey is the key of the catalog of the medium: fixed, so that a client finds the newest one.
func CatalogKey(medium Medium) string { return medium.Folder() + objectstore.CatalogName }

// WriteLocal writes the catalog of the medium under the directory, in the folder of the medium as
// in the bucket, for a client that is developed with the files on the disk: the URL of each file is
// the prefix followed by its path counted from the cwd of the world, where the server of the page
// serves that cwd. It returns the file of the catalog.
func WriteLocal(medium Medium, directory, prefix string) (string, error) {
	catalog := medium.Catalog(func(source Source) string { return prefix + source.Path })
	file := filepath.Join(directory, filepath.FromSlash(CatalogKey(medium)))
	if err := objectstore.WriteJSON(file, catalog); err != nil {
		return "", err
	}
	return file, nil
}

// Push puts the files of the medium that the bucket has not yet in its folder, then its catalog,
// then deletes what the catalog no longer names under the prefix that the medium deletes from
// (objectstore.Push).
func Push(medium Medium, options Options) (objectstore.Result, error) {
	var objects []objectstore.Object
	for _, source := range medium.Sources() {
		object, err := objectstore.ObjectOf(medium.Folder(), source.ID, source.File)
		if err != nil {
			return objectstore.Result{}, err
		}
		objects = append(objects, object)
	}
	return objectstore.Push(objectstore.Upload{
		Store: options.Store, Folder: medium.Folder(), Objects: objects, BaseURL: options.BaseURL,
		DeletePrefix: medium.DeletePrefix(),
		Catalog: func(urlOf func(string) string) any {
			return medium.Catalog(func(source Source) string { return urlOf(source.ID) })
		},
		DryRun: options.DryRun, Out: options.Out,
	})
}

// Verify reads the catalog of the medium at the URL as a client does, then asks for each file that
// it names, and returns how many it named and an error that lists what is not as a client needs
// it: not found, not JSON or not of its kind, and, when an origin is given, a catalog or a file
// that the page fetches itself with no header that lets that origin do so.
func Verify(medium Medium, catalogURL, origin string, client *http.Client) (int, error) {
	var catalog json.RawMessage
	if problem := objectstore.ReadCatalog(catalogURL, origin, client, &catalog); problem != "" {
		return 0, fmt.Errorf("the catalog is not as the clients need it: %s", problem)
	}
	fetches, err := medium.Fetches(catalog)
	if err != nil {
		return 0, fmt.Errorf("the catalog is not as the clients need it: %w", err)
	}
	var problems []string
	for _, group := range groupsOf(fetches) {
		groupOrigin := ""
		if group.byPage {
			groupOrigin = origin
		}
		problems = append(problems,
			objectstore.CheckEach(group.urlsByName, groupOrigin, group.kind, client)...)
	}
	if len(problems) == 0 {
		return len(fetches), nil
	}
	return len(fetches), fmt.Errorf("%d of %d files are not as the clients need them:\n%s",
		len(problems), len(fetches), strings.Join(problems, "\n"))
}

// Of is the medium that the row makes.
func Of[C any](row Row[C]) Medium { return rowMedium[C]{row: row} }

// Source is a file of a medium: its ID in the catalog, its path counted from the cwd of the world,
// as the files of the world write it, and its file on the disk.
type Source struct {
	ID   string
	Path string
	File string
}

// Fetch is a file that a client asks for, as a catalog names it: its name, its URL, the start of
// the content type it must have ("image/"), and whether the page fetches it itself (a texture, a
// sound that is decoded, a word, a font), so that it needs a header that lets the origin of the
// page do so; an <audio> plays a song of another origin without one.
type Fetch struct {
	Name   string
	URL    string
	Kind   string
	ByPage bool
}

// Medium is one medium of a world, read and checked: a row of tools/worldpush.
type Medium interface {
	// Folder is the folder of the bucket that the files and the catalog are in ("images/").
	Folder() string
	// Sources are the files of the catalog, in order.
	Sources() []Source
	// Catalog is the catalog of the files, with the URL of each that urlOf gives for its source.
	Catalog(urlOf func(Source) string) any
	// DeletePrefix, when it is not empty, is where the keys that the catalog no longer names are
	// deleted from once it is put; a medium whose files the client names in its code has none.
	DeletePrefix() string
	// Fetches are the files that a client asks for, read from the JSON of a catalog.
	Fetches(catalog []byte) ([]Fetch, error)
}

// Row is what a medium is made of, with its catalog of the type C: a Medium made by Of.
type Row[C any] struct {
	Folder       string
	DeletePrefix string
	Sources      []Source
	Catalog      func(urlOf func(Source) string) C
	// Fetches are the files that a client asks for, as the catalog names them.
	Fetches func(catalog C) []Fetch
}

// Options say where the files are put and how the program of the store is run.
type Options struct {
	// BaseURL is the address of the CDN in front of the bucket, which the URLs of the catalog
	// start with.
	BaseURL string
	Store   objectstore.Store
	// DryRun says what would be done and does none of it: no object is put or deleted.
	DryRun bool
	// Out is where what is done is told.
	Out io.Writer
}

type rowMedium[C any] struct {
	row Row[C]
}

func (rowMedium rowMedium[C]) Folder() string       { return rowMedium.row.Folder }
func (rowMedium rowMedium[C]) DeletePrefix() string { return rowMedium.row.DeletePrefix }

func (rowMedium rowMedium[C]) Sources() []Source {
	return append([]Source(nil), rowMedium.row.Sources...)
}

func (rowMedium rowMedium[C]) Catalog(urlOf func(Source) string) any {
	return rowMedium.row.Catalog(urlOf)
}

func (rowMedium rowMedium[C]) Fetches(catalog []byte) ([]Fetch, error) {
	var typed C
	if err := json.Unmarshal(catalog, &typed); err != nil {
		return nil, err
	}
	return rowMedium.row.Fetches(typed), nil
}

// fetchGroup is the fetches of one kind that the page fetches itself, or not, by their names.
type fetchGroup struct {
	kind       string
	byPage     bool
	urlsByName map[string]string
}

// groupsOf puts the fetches in groups of one kind and one way of being fetched, in the order that
// each group is first met.
func groupsOf(fetches []Fetch) []*fetchGroup {
	var groups []*fetchGroup
	for _, fetch := range fetches {
		var group *fetchGroup
		for _, each := range groups {
			if each.kind == fetch.Kind && each.byPage == fetch.ByPage {
				group = each
			}
		}
		if group == nil {
			group = &fetchGroup{
				kind: fetch.Kind, byPage: fetch.ByPage, urlsByName: map[string]string{},
			}
			groups = append(groups, group)
		}
		group.urlsByName[fetch.Name] = fetch.URL
	}
	return groups
}
