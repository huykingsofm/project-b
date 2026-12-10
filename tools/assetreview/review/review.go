// Package review serves a page that shows the media of a world as the game has them now: every
// picture, song and sound with its key in the catalog and what in the game uses it, and every
// skill with its words, numbers, owners, activity and rules, and pictures. The world is read again
// each time the page asks, so a change to a file of the world is seen on a reload.
package review

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
	"github.com/huykingsofm/project-b/tools/worldpush/worldaudio"
)

// FilesPrefix is where the page finds the files of the cwd of the world: the URL of a picture, a
// song or a sound in the catalogs that the page is given.
const FilesPrefix = "/files/"

//go:embed page
var page embed.FS

// Handler serves the page at "/", the media of the world file at the path at "/media.json", its
// skills at "/skills.json", and the files of the cwd of the world under FilesPrefix. A world that
// does not hold together is answered with what is wrong with it.
func Handler(worldPath string) http.Handler {
	files, _ := fs.Sub(page, "page")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /media.json", func(writer http.ResponseWriter, _ *http.Request) {
		world, err := worldfile.Load(worldPath)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		media, err := MediaOf(world)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(media)
	})
	mux.HandleFunc("GET /skills.json", func(writer http.ResponseWriter, _ *http.Request) {
		world, err := worldfile.Load(worldPath)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		skills, err := SkillsOf(world)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(skills)
	})
	mux.HandleFunc("GET "+FilesPrefix, func(writer http.ResponseWriter, request *http.Request) {
		world, err := worldfile.Load(worldPath)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusInternalServerError)
			return
		}
		writer.Header().Set("Cache-Control", "no-store")
		http.StripPrefix(FilesPrefix, http.FileServer(http.Dir(world.Directory()))).
			ServeHTTP(writer, request)
	})
	return mux
}

// MediaOf reads the art and the audio of the world, checked as the tools that publish them check
// them. A world with no file of audio has no song and no sound.
func MediaOf(world *worldfile.File) (Media, error) {
	art, err := worldart.Load(world)
	if err != nil {
		return Media{}, err
	}
	urlOfPicture := func(source medium.Source) string { return FilesPrefix + source.Path }
	media := Media{
		Art:   art.Catalog(urlOfPicture),
		Audio: worldaudio.Catalog{},
		Names: Names{Skills: map[string]string{}, Items: map[string]string{},
			Forms: map[string]string{}},
	}
	if world.Audio != "" {
		audio, err := worldaudio.Load(world)
		if err != nil {
			return Media{}, err
		}
		media.Audio = audio.Catalog(func(source medium.Source) string {
			return FilesPrefix + source.Path
		})
	}
	media.Player = playerSpeedsOf(world)
	for _, name := range action.SkillNames() {
		skillID, _ := action.SkillIDByName(name)
		media.Names.Skills[strconv.Itoa(int(skillID))] = name
	}
	for _, name := range action.ItemNames() {
		itemID, _ := action.ItemIDByName(name)
		media.Names.Items[strconv.Itoa(int(itemID))] = name
	}
	for _, name := range worldfile.SpeciesNames() {
		species, _ := worldfile.SpeciesNumber(name)
		for form, formName := range worldfile.FormNames(species) {
			number := worldfile.FormNumber(species, state.FormID(form))
			media.Names.Forms[strconv.Itoa(int(number))] = formName
		}
	}
	return media, nil
}

// playerSpeedsOf reads the speed of a player's character, in units a second, from the
// configuration of the world: what the page shows a look walking and running at.
func playerSpeedsOf(world *worldfile.File) PlayerSpeeds {
	number := func(name string) float64 {
		var value float64
		_ = json.Unmarshal(world.Config[name], &value)
		return value
	}
	return PlayerSpeeds{
		WalkPerSecond:     number("player.stats.walk_speed_per_second"),
		RunBonusPerSecond: number("player.stats.run_speed_bonus_per_second"),
	}
}

// PlayerSpeeds are the speeds of a player's character at the start, in units a second.
type PlayerSpeeds struct {
	WalkPerSecond     float64 `json:"walkPerSecond"`
	RunBonusPerSecond float64 `json:"runBonusPerSecond"`
}

// Names are the names that the configuration calls each skill, kind of item and form by, by
// the number that the catalogs tell it by.
type Names struct {
	Skills map[string]string `json:"skills"`
	Items  map[string]string `json:"items"`
	Forms  map[string]string `json:"forms"`
}

// Media is what the page is given: the catalogs of the art and of the audio, as the client is
// given them, with their URLs under FilesPrefix, and the names of the numbers that they are told
// by.
type Media struct {
	Art   worldart.Catalog   `json:"art"`
	Audio worldaudio.Catalog `json:"audio"`
	Names Names              `json:"names"`
	// Player is the speed that a player's character has at the start.
	Player PlayerSpeeds `json:"player"`
}
