// Package artstore puts the pictures of the catalog of a world in the folder of the images of an
// object store (tools/objectstore), each under a key that holds its ID and the hash of the
// picture, and puts the catalog last, whose URLs are those keys at the address of the CDN.
package artstore

import (
	"io"
	"path/filepath"

	"github.com/huykingsofm/project-b/tools/artpush/worldart"
	"github.com/huykingsofm/project-b/tools/objectstore"
)

const (
	// ImagesFolder is the folder of the bucket that the pictures are in; the other media (music,
	// video) have folders of their own.
	ImagesFolder = "images/"
	// CatalogKey is the key of the catalog: fixed, so that a client finds the newest one.
	CatalogKey = ImagesFolder + objectstore.CatalogName
)

// Pictures reads the pictures of the catalog of the art and works out the key of each.
func Pictures(art *worldart.Art) ([]objectstore.Object, error) {
	var pictures []objectstore.Object
	for _, source := range art.Sources() {
		picture, err := objectstore.ObjectOf(ImagesFolder, source.ID, source.File)
		if err != nil {
			return nil, err
		}
		pictures = append(pictures, picture)
	}
	return pictures, nil
}

// WriteLocal writes the catalog of the art to the directory, for a client that is developed with
// the pictures on the disk: the URL of a picture is the prefix followed by its path counted from
// the cwd of the world, where the server of the page serves that cwd.
func WriteLocal(art *worldart.Art, directory, prefix string) (string, error) {
	catalog := art.Catalog(func(source worldart.Source) string { return prefix + source.Path })
	file := filepath.Join(directory, objectstore.CatalogName)
	if err := objectstore.WriteJSON(file, catalog); err != nil {
		return "", err
	}
	return file, nil
}

// Options say what is put, where it is put, and how the program of the store is run.
type Options struct {
	Art *worldart.Art
	// BaseURL is the address of the CDN in front of the bucket, which the URLs of the catalog
	// start with.
	BaseURL string
	Store   objectstore.Store
	// DryRun says what would be done and does none of it: no object is put.
	DryRun bool
	// Out is where what is done is told.
	Out io.Writer
}

// Push puts the pictures that the bucket has not yet in the folder of the images, then the
// catalog of every picture (objectstore.Push). It deletes no picture: one that the catalog no
// longer names is deleted by hand, once the client of `main` no longer asks for it.
func Push(o Options) (objectstore.Result, error) {
	pictures, err := Pictures(o.Art)
	if err != nil {
		return objectstore.Result{}, err
	}
	return objectstore.Push(objectstore.Upload{
		Store: o.Store, Folder: ImagesFolder, Objects: pictures, BaseURL: o.BaseURL,
		Catalog: func(urlOf func(string) string) any {
			return o.Art.Catalog(func(source worldart.Source) string { return urlOf(source.ID) })
		},
		DryRun: o.DryRun, Out: o.Out,
	})
}
