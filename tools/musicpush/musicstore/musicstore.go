// Package musicstore puts the songs of the music of a world in the folder of the audio of an object
// store (tools/objectstore), each under a key that holds its ID and the hash of the song, puts the
// catalog last, and deletes the songs that the catalog no longer names: the client names no song
// in its code, so a song that no catalog names is asked for by no client.
package musicstore

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/huykingsofm/project-b/tools/musicpush/musicfile"
	"github.com/huykingsofm/project-b/tools/objectstore"
)

const (
	// AudioFolder is the folder of the bucket that the sounds are in, beside the images.
	AudioFolder = "audio/"
	// CatalogKey is the key of the catalog: fixed, so that a client finds the newest one.
	CatalogKey = AudioFolder + objectstore.CatalogName
	// SongsPrefix is where the songs are, under the folder of the audio: the keys under it that
	// the catalog does not name are deleted after it is put.
	SongsPrefix = AudioFolder + musicfile.SongBranch
)

// Songs reads the songs of the music and works out the key of each.
func Songs(music *musicfile.Music) ([]objectstore.Object, error) {
	var songs []objectstore.Object
	for _, source := range music.Sources() {
		song, err := objectstore.ObjectOf(AudioFolder, source.ID, source.File)
		if err != nil {
			return nil, err
		}
		songs = append(songs, song)
	}
	return songs, nil
}

// WriteLocal writes the catalog of the music to the directory, for a client that is developed with
// the songs on the disk: the URL of a song is the prefix followed by its path counted from the cwd
// of the world, where the server of the page serves that cwd.
func WriteLocal(music *musicfile.Music, directory, prefix string) (string, error) {
	catalog := music.Catalog(func(source musicfile.Source) string { return prefix + source.Path })
	file := filepath.Join(directory, objectstore.CatalogName)
	if err := objectstore.WriteJSON(file, catalog); err != nil {
		return "", err
	}
	return file, nil
}

// Verify reads the catalog at the URL as a client does, then asks for each song that it names, and
// returns the number of songs and an error that lists what is not as a client needs it: not found,
// not JSON or not audio, and, when an origin is given, a catalog with no header that lets that
// origin fetch it (an <audio> plays a song of another origin without one).
func Verify(catalogURL, origin string, client *http.Client) (int, error) {
	var catalog musicfile.Catalog
	if problem := objectstore.ReadCatalog(catalogURL, origin, client, &catalog); problem != "" {
		return 0, fmt.Errorf("the catalog is not as the clients need it: %s", problem)
	}
	urls := make(map[string]string, len(catalog.Songs))
	for id, song := range catalog.Songs {
		urls[id] = song.URL
	}
	problems := objectstore.CheckEach(urls, "", "audio/", client)
	if len(problems) == 0 {
		return len(urls), nil
	}
	return len(urls), fmt.Errorf("%d of %d songs are not as the clients need them:\n%s",
		len(problems), len(urls), strings.Join(problems, "\n"))
}

// Options say what is put, where it is put, and how the program of the store is run.
type Options struct {
	Music *musicfile.Music
	// BaseURL is the address of the CDN in front of the bucket, which the URLs of the catalog
	// start with.
	BaseURL string
	Store   objectstore.Store
	// DryRun says what would be done and does none of it: no object is put or deleted.
	DryRun bool
	// Out is where what is done is told.
	Out io.Writer
}

// Push puts the songs that the bucket has not yet in the folder of the audio, then the catalog of
// every song, then deletes the songs that the catalog no longer names (objectstore.Push).
func Push(o Options) (objectstore.Result, error) {
	songs, err := Songs(o.Music)
	if err != nil {
		return objectstore.Result{}, err
	}
	return objectstore.Push(objectstore.Upload{
		Store: o.Store, Folder: AudioFolder, Objects: songs, BaseURL: o.BaseURL,
		DeletePrefix: SongsPrefix,
		Catalog: func(urlOf func(string) string) any {
			return o.Music.Catalog(func(source musicfile.Source) string { return urlOf(source.ID) })
		},
		DryRun: o.DryRun, Out: o.Out,
	})
}
