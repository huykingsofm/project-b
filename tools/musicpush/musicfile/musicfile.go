// Package musicfile reads the file of the music of a world and checks it: the songs, each with an
// ID and its file, and the playlist of each zone by its number. The server does not read it: the
// music is the client's, as the pictures are (see plan/en/art-storage.md).
package musicfile

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/huykingsofm/project-b/server/game/worldfile"
)

// SongBranch is the branch of the IDs of the catalog that the songs are under: the song
// "moonlit-night" is "music/moonlit-night" in the catalog.
const SongBranch = "music/"

// File is what the file of the music says.
type File struct {
	Songs []Song `json:"songs"`
	// Zones is the playlist of each zone, by its number counted from 1 as a string: the IDs of
	// its songs. A zone that has none is silent.
	Zones map[string][]string `json:"zones"`
}

// Song is a song of the file: its ID and the path of its file, counted from the cwd of the world.
type Song struct {
	ID   string `json:"id"`
	File string `json:"file"`
}

// Source is a song of the catalog: its ID in the catalog, its path counted from the cwd of the
// world, as the file of the music writes it, and its file on the disk.
type Source struct {
	ID   string
	Path string
	File string
}

// Catalog is everything that the client plays, as one JSON document.
type Catalog struct {
	// Songs are the songs by their IDs in the catalog.
	Songs map[string]CatalogSong `json:"songs"`
	// Zones is the playlist of each zone by its number: the IDs of its songs in the catalog.
	Zones map[string][]string `json:"zones"`
}

// CatalogSong is where a song of the catalog is.
type CatalogSong struct {
	URL string `json:"url"`
}

// Music is the music of a world, read and checked.
type Music struct {
	file    File
	sources []Source
}

// Load reads the music of the world and checks it: every song is a file, no ID is used twice, a
// playlist names only songs of the file and none twice, and every zone of a playlist is a zone of
// the world. An error names the song or the zone that is wrong.
func Load(world *worldfile.File) (*Music, error) {
	if world.Music == "" {
		return nil, errors.New("the world has no file of music")
	}
	music := &Music{}
	if err := world.ReadJSON(world.Music, "the file of the music", &music.file); err != nil {
		return nil, err
	}
	for _, song := range music.file.Songs {
		music.sources = append(music.sources, Source{
			ID: SongBranch + song.ID, Path: song.File,
			File: filepath.Join(world.Directory(), song.File),
		})
	}
	if problems := music.check(len(world.Zones)); len(problems) > 0 {
		return nil, errors.New("the music of the world does not hold together: " +
			strings.Join(problems, "; "))
	}
	return music, nil
}

// Sources are the songs of the catalog, in the order of the file.
func (music *Music) Sources() []Source { return slices.Clone(music.sources) }

// Catalog is the catalog of the music, with the URL of each song from urlOf.
func (music *Music) Catalog(urlOf func(Source) string) Catalog {
	catalog := Catalog{
		Songs: make(map[string]CatalogSong, len(music.sources)),
		Zones: make(map[string][]string, len(music.file.Zones)),
	}
	for _, source := range music.sources {
		catalog.Songs[source.ID] = CatalogSong{URL: urlOf(source)}
	}
	for zone, songIDs := range music.file.Zones {
		playlist := make([]string, 0, len(songIDs))
		for _, songID := range songIDs {
			playlist = append(playlist, SongBranch+songID)
		}
		catalog.Zones[zone] = playlist
	}
	return catalog
}

// check is what does not hold together in the music of a world of that many zones.
func (music *Music) check(zoneCount int) []string {
	var problems []string
	songs := map[string]bool{}
	for _, song := range music.file.Songs {
		switch {
		case song.ID == "" || strings.Contains(song.ID, "/"):
			problems = append(problems, fmt.Sprintf("the song of %q has the ID %q, not a name",
				song.File, song.ID))
		case songs[song.ID]:
			problems = append(problems, fmt.Sprintf("the song %q is named twice", song.ID))
		}
		songs[song.ID] = true
	}
	for _, source := range music.sources {
		if info, err := os.Stat(source.File); err != nil || !info.Mode().IsRegular() {
			problems = append(problems, fmt.Sprintf("the song %q has no file at %q",
				strings.TrimPrefix(source.ID, SongBranch), source.Path))
		}
	}
	zones := slices.Sorted(maps.Keys(music.file.Zones))
	for _, zone := range zones {
		number, err := strconv.Atoi(zone)
		if err != nil || number < 1 || number > zoneCount || strconv.Itoa(number) != zone {
			problems = append(problems, fmt.Sprintf("the zone %q is not a zone of the world, "+
				"which has %d", zone, zoneCount))
		}
		named := map[string]bool{}
		for _, songID := range music.file.Zones[zone] {
			switch {
			case !songs[songID]:
				problems = append(problems, fmt.Sprintf("the playlist of the zone %s names the "+
					"song %q, which is none", zone, songID))
			case named[songID]:
				problems = append(problems, fmt.Sprintf("the playlist of the zone %s names the "+
					"song %q twice", zone, songID))
			}
			named[songID] = true
		}
	}
	return problems
}
