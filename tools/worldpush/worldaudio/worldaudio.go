// Package worldaudio reads the file of the audio of a world and checks it: the songs and the
// sounds, each with an ID and its file, the playlist of each zone by its number, and the sounds of
// each skill and item by its name. The server does not read it: the audio is the client's, as the
// pictures are (see plan/en/art-storage.md).
package worldaudio

import (
	"errors"
	"fmt"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/worldfile"
)

const (
	// AudioFolder is the folder of the bucket that the songs and the sounds are in.
	AudioFolder = "audio/"
	// SongBranch is the branch of the IDs of the catalog that the songs are under: the song
	// "moonlit-night" is "music/moonlit-night" in the catalog.
	SongBranch = "music/"
	// SoundBranch is the branch of the IDs of the catalog that the sounds are under: the sound
	// "step" is "sfx/step" in the catalog.
	SoundBranch = "sfx/"
)

// File is what the file of the audio says.
type File struct {
	Songs []Song `json:"songs"`
	// Zones is the playlist of each zone, by its number counted from 1 as a string: the IDs of
	// its songs. A zone that has none is silent.
	Zones  map[string][]string `json:"zones"`
	Sounds []Sound             `json:"sounds"`
	// Skills are the sounds of each skill, by its name (`dragon_flight`): the IDs of its sounds.
	Skills map[string]SkillSounds `json:"skills"`
	// Items are the sounds of each item, by its name (`healing_pill`): the IDs of its sounds.
	Items map[string]ItemSounds `json:"items"`
}

// Song is a song of the file: its ID and the path of its file, counted from the cwd of the world.
type Song struct {
	ID   string `json:"id"`
	File string `json:"file"`
}

// Sound is a sound effect of the file: its ID and the path of its file, counted from the cwd of
// the world.
type Sound struct {
	ID   string `json:"id"`
	File string `json:"file"`
}

// SkillSounds are the sounds of a skill: when it is cast and when it hits. Either may be left
// out, and the skill is silent then.
type SkillSounds struct {
	Cast string `json:"cast,omitempty"`
	Hit  string `json:"hit,omitempty"`
}

// ItemSounds are the sounds of an item: when it is used. It may be left out.
type ItemSounds struct {
	Use string `json:"use,omitempty"`
}

// Catalog is everything that the client plays, as one JSON document.
type Catalog struct {
	// Songs are the songs by their IDs in the catalog.
	Songs map[string]CatalogFile `json:"songs"`
	// Zones is the playlist of each zone by its number: the IDs of its songs in the catalog.
	Zones map[string][]string `json:"zones"`
	// Sounds are the sounds by their IDs in the catalog.
	Sounds map[string]CatalogFile `json:"sounds"`
	// Skills are the sounds of each skill by its number: the IDs of the sounds in the catalog.
	Skills map[string]SkillSounds `json:"skills"`
	// Items are the sounds of each item by its number: the IDs of the sounds in the catalog.
	Items map[string]ItemSounds `json:"items"`
}

// CatalogFile is where a song or a sound of the catalog is.
type CatalogFile struct {
	URL string `json:"url"`
}

// Audio is the audio of a world, read and checked.
type Audio struct {
	file  File
	songs []medium.Source
	// sounds are the sounds of the file, in its order
	sounds []medium.Source
}

// Load reads the audio of the world and checks it: every song and sound is a file, no ID is used
// twice, a playlist names only songs of the file and none twice, every zone of a playlist is a zone
// of the world, and every skill and item is one of the game and names only sounds of the file. An
// error names the song, the sound, the zone, the skill or the item that is wrong.
func Load(world *worldfile.File) (*Audio, error) {
	if world.Audio == "" {
		return nil, errors.New("the world has no file of audio")
	}
	audio := &Audio{}
	if err := world.ReadJSON(world.Audio, "the file of the audio", &audio.file); err != nil {
		return nil, err
	}
	for _, song := range audio.file.Songs {
		audio.songs = append(audio.songs, medium.Source{
			ID: SongBranch + song.ID, Path: song.File,
			File: filepath.Join(world.Directory(), song.File),
		})
	}
	for _, sound := range audio.file.Sounds {
		audio.sounds = append(audio.sounds, medium.Source{
			ID: SoundBranch + sound.ID, Path: sound.File,
			File: filepath.Join(world.Directory(), sound.File),
		})
	}
	if problems := audio.check(len(world.Zones)); len(problems) > 0 {
		return nil, errors.New("the audio of the world does not hold together: " +
			strings.Join(problems, "; "))
	}
	return audio, nil
}

// Sources are the songs and then the sounds of the catalog, each in the order of the file.
func (audio *Audio) Sources() []medium.Source {
	return slices.Concat(audio.songs, audio.sounds)
}

// Medium is the audio as a medium of tools/worldpush: the songs that the catalog no longer names
// are deleted once it is put, as the client names no song in its code (it names sounds), and a
// sound is fetched by the page to be decoded, while a song is played by an <audio>.
func (audio *Audio) Medium() medium.Medium {
	return medium.Of(medium.Row[Catalog]{
		Folder: AudioFolder, DeletePrefix: AudioFolder + SongBranch,
		Sources: audio.Sources(), Catalog: audio.Catalog,
		Fetches: func(catalog Catalog) []medium.Fetch {
			var fetches []medium.Fetch
			for id, song := range catalog.Songs {
				fetches = append(fetches, medium.Fetch{Name: id, URL: song.URL, Kind: "audio/"})
			}
			for id, sound := range catalog.Sounds {
				fetches = append(fetches,
					medium.Fetch{Name: id, URL: sound.URL, Kind: "audio/", ByPage: true})
			}
			return fetches
		},
	})
}

// Catalog is the catalog of the audio, with the URL of each song and sound from urlOf.
func (audio *Audio) Catalog(urlOf func(medium.Source) string) Catalog {
	catalog := Catalog{
		Songs:  make(map[string]CatalogFile, len(audio.songs)),
		Zones:  make(map[string][]string, len(audio.file.Zones)),
		Sounds: make(map[string]CatalogFile, len(audio.sounds)),
		Skills: make(map[string]SkillSounds, len(audio.file.Skills)),
		Items:  make(map[string]ItemSounds, len(audio.file.Items)),
	}
	for _, source := range audio.songs {
		catalog.Songs[source.ID] = CatalogFile{URL: urlOf(source)}
	}
	for _, source := range audio.sounds {
		catalog.Sounds[source.ID] = CatalogFile{URL: urlOf(source)}
	}
	for zone, songIDs := range audio.file.Zones {
		playlist := make([]string, 0, len(songIDs))
		for _, songID := range songIDs {
			playlist = append(playlist, SongBranch+songID)
		}
		catalog.Zones[zone] = playlist
	}
	for name, sounds := range audio.file.Skills {
		skillID, _ := action.SkillIDByName(name)
		catalog.Skills[strconv.Itoa(int(skillID))] = SkillSounds{
			Cast: soundIDOf(sounds.Cast), Hit: soundIDOf(sounds.Hit),
		}
	}
	for name, sounds := range audio.file.Items {
		itemID, _ := action.ItemIDByName(name)
		catalog.Items[strconv.Itoa(int(itemID))] = ItemSounds{Use: soundIDOf(sounds.Use)}
	}
	return catalog
}

// check is what does not hold together in the audio of a world of that many zones.
func (audio *Audio) check(zoneCount int) []string {
	songs := map[string]bool{}
	problems := checkIDs("song", SongBranch, audio.songs, songs)
	sounds := map[string]bool{}
	problems = append(problems, checkIDs("sound", SoundBranch, audio.sounds, sounds)...)
	problems = append(problems, checkFiles("song", SongBranch, audio.songs)...)
	problems = append(problems, checkFiles("sound", SoundBranch, audio.sounds)...)
	problems = append(problems, audio.checkZones(zoneCount, songs)...)
	for _, name := range slices.Sorted(maps.Keys(audio.file.Skills)) {
		if _, known := action.SkillIDByName(name); !known {
			problems = append(problems, fmt.Sprintf("the skill %q is none", name))
		}
		given := audio.file.Skills[name]
		problems = append(problems, checkNamed("the skill "+name, sounds, given.Cast, given.Hit)...)
	}
	for _, name := range slices.Sorted(maps.Keys(audio.file.Items)) {
		if _, known := action.ItemIDByName(name); !known {
			problems = append(problems, fmt.Sprintf("the item %q is none", name))
		}
		problems = append(problems,
			checkNamed("the item "+name, sounds, audio.file.Items[name].Use)...)
	}
	return problems
}

// checkZones is what is wrong with the playlists: a zone that is not one of the world, or a
// playlist that names a song that is none or one song twice.
func (audio *Audio) checkZones(zoneCount int, songs map[string]bool) []string {
	var problems []string
	for _, zone := range slices.Sorted(maps.Keys(audio.file.Zones)) {
		number, err := strconv.Atoi(zone)
		if err != nil || number < 1 || number > zoneCount || strconv.Itoa(number) != zone {
			problems = append(problems, fmt.Sprintf("the zone %q is not a zone of the world, "+
				"which has %d", zone, zoneCount))
		}
		named := map[string]bool{}
		for _, songID := range audio.file.Zones[zone] {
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

// soundIDOf is the ID in the catalog of the sound of the file with the ID, and nothing for none.
func soundIDOf(id string) string {
	if id == "" {
		return ""
	}
	return SoundBranch + id
}

// checkIDs is what is wrong with the IDs of the songs or the sounds, which are under the branch: an
// ID that is not a name or is used twice. The IDs that it sees, with no branch, are put in seen.
func checkIDs(kind, branch string, sources []medium.Source, seen map[string]bool) []string {
	var problems []string
	for _, source := range sources {
		id := strings.TrimPrefix(source.ID, branch)
		switch {
		case id == "" || strings.Contains(id, "/"):
			problems = append(problems, fmt.Sprintf("the %s of %q has the ID %q, not a name",
				kind, source.Path, id))
		case seen[id]:
			problems = append(problems, fmt.Sprintf("the %s %q is named twice", kind, id))
		}
		seen[id] = true
	}
	return problems
}

// checkFiles is the songs or the sounds whose file is not on the disk.
func checkFiles(kind, branch string, sources []medium.Source) []string {
	var problems []string
	for _, source := range sources {
		if info, err := os.Stat(source.File); err != nil || !info.Mode().IsRegular() {
			problems = append(problems, fmt.Sprintf("the %s %q has no file at %q", kind,
				strings.TrimPrefix(source.ID, branch), source.Path))
		}
	}
	return problems
}

// checkNamed is the sounds that the owner names and that are none; an ID left empty is no sound.
func checkNamed(owner string, sounds map[string]bool, ids ...string) []string {
	var problems []string
	for _, id := range ids {
		if id != "" && !sounds[id] {
			problems = append(problems, fmt.Sprintf("%s names the sound %q, which is none",
				owner, id))
		}
	}
	return problems
}
