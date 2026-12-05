// Package audiostore puts the songs and the sounds of the audio of a world in the folder of the
// audio of an object store (tools/objectstore), each under a key that holds its ID and its hash,
// puts the catalog last, and deletes the songs that the catalog no longer names: the client names
// no song in its code, so a song that no catalog names is asked for by no client. The sounds are
// not deleted, as the pictures are not: the client names some of them in its code.
package audiostore

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/tools/audiopush/audiofile"
	"github.com/huykingsofm/project-b/tools/objectstore"
)

const (
	// AudioFolder is the folder of the bucket that the sounds are in, beside the images.
	AudioFolder = "audio/"
	// CatalogKey is the key of the catalog: fixed, so that a client finds the newest one.
	CatalogKey = AudioFolder + objectstore.CatalogName
	// SongsPrefix is where the songs are, under the folder of the audio: the keys under it that
	// the catalog does not name are deleted after it is put.
	SongsPrefix = AudioFolder + audiofile.SongBranch
)

// Objects reads the songs and the sounds of the audio and works out the key of each.
func Objects(audio *audiofile.Audio) ([]objectstore.Object, error) {
	var objects []objectstore.Object
	for _, source := range audio.Sources() {
		object, err := objectstore.ObjectOf(AudioFolder, source.ID, source.File)
		if err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// WriteLocal writes the catalog of the audio to the directory, for a client that is developed with
// the songs and the sounds on the disk: the URL of each is the prefix followed by its path counted
// from the cwd of the world, where the server of the page serves that cwd.
func WriteLocal(audio *audiofile.Audio, directory, prefix string) (string, error) {
	catalog := audio.Catalog(func(source audiofile.Source) string { return prefix + source.Path })
	file := filepath.Join(directory, objectstore.CatalogName)
	if err := objectstore.WriteJSON(file, catalog); err != nil {
		return "", err
	}
	return file, nil
}

// Verify reads the catalog at the URL as a client does, then asks for each song and sound that it
// names, and returns how many it named and an error that lists what is not as a client needs it:
// not found, not JSON or not audio, and, when an origin is given, a catalog or a sound with no
// header that lets that origin fetch it (an <audio> plays a song of another origin without one,
// but a sound is fetched by the page to be decoded).
func Verify(catalogURL, origin string, client *http.Client) (int, error) {
	var catalog audiofile.Catalog
	if problem := objectstore.ReadCatalog(catalogURL, origin, client, &catalog); problem != "" {
		return 0, fmt.Errorf("the catalog is not as the clients need it: %s", problem)
	}
	songs := make(map[string]string, len(catalog.Songs))
	for id, song := range catalog.Songs {
		songs[id] = song.URL
	}
	sounds := make(map[string]string, len(catalog.Sounds))
	for id, sound := range catalog.Sounds {
		sounds[id] = sound.URL
	}
	problems := slices.Concat(
		objectstore.CheckEach(songs, "", "audio/", client),
		objectstore.CheckEach(sounds, origin, "audio/", client),
	)
	count := len(songs) + len(sounds)
	if len(problems) == 0 {
		return count, nil
	}
	return count, fmt.Errorf("%d of %d songs and sounds are not as the clients need them:\n%s",
		len(problems), count, strings.Join(problems, "\n"))
}

// Options say what is put, where it is put, and how the program of the store is run.
type Options struct {
	Audio *audiofile.Audio
	// BaseURL is the address of the CDN in front of the bucket, which the URLs of the catalog
	// start with.
	BaseURL string
	Store   objectstore.Store
	// DryRun says what would be done and does none of it: no object is put or deleted.
	DryRun bool
	// Out is where what is done is told.
	Out io.Writer
}

// Push puts the songs and the sounds that the bucket has not yet in the folder of the audio, then
// the catalog of all of them, then deletes the songs that the catalog no longer names
// (objectstore.Push).
func Push(o Options) (objectstore.Result, error) {
	objects, err := Objects(o.Audio)
	if err != nil {
		return objectstore.Result{}, err
	}
	return objectstore.Push(objectstore.Upload{
		Store: o.Store, Folder: AudioFolder, Objects: objects, BaseURL: o.BaseURL,
		DeletePrefix: SongsPrefix,
		Catalog: func(urlOf func(string) string) any {
			return o.Audio.Catalog(func(source audiofile.Source) string { return urlOf(source.ID) })
		},
		DryRun: o.DryRun, Out: o.Out,
	})
}
