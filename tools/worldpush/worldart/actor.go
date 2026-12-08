package worldart

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/tools/worldpush/medium"
)

// ActorBranch is the branch of the catalog of the pictures of the people: one atlas for each action
// of a look and one for its sword, as `actor/<look>/<action>` and `actor/<look>/weapon`.
const ActorBranch = "actor/"

// ActorWeaponPicture is the last part of the ID of the picture of the sword of a look.
const ActorWeaponPicture = "weapon"

// ActorHeadings are the headings of an atlas in the order of the facings of the server, from 0:
// east first, clockwise. An atlas has a row for each, and the atlas of the sword a cell.
var ActorHeadings = []string{
	"east", "ese", "southeast", "sse", "south", "ssw", "southwest", "wsw",
	"west", "wnw", "northwest", "nnw", "north", "nne", "northeast", "ene",
}

// ActorRequiredActions are the actions that a look has: the client plays each of them for a state
// of a person, and a look without one has nothing to draw for it.
var ActorRequiredActions = []string{
	"stand", "walk", "run", "punch-down", "punch-forward", "hurt", "fall", "meditate",
}

// ActorGaits are the actions that play by how far the person goes, and say how far one turn of
// their frames covers.
var ActorGaits = []string{"walk", "run"}

// ActorWeaponColumns is how many cells of the picture of the sword are in a row: the cell of the
// heading h is the column h % ActorWeaponColumns of the row h / ActorWeaponColumns.
const ActorWeaponColumns = 8

// swordLayers are the layers that a sword is drawn on, with the number that the catalog tells each
// by: 0 is drawn before the body (under it), 1 after it (over it).
var swordLayers = map[string]float64{"behindBody": 0, "overBody": 1}

// ActorAtlasID is the ID of the picture of the atlas of an action of a look.
func ActorAtlasID(lookName, action string) string {
	return ActorBranch + lookName + "/" + action
}

// ActorWeaponID is the ID of the picture of the sword of a look.
func ActorWeaponID(lookName string) string {
	return ActorBranch + lookName + "/" + ActorWeaponPicture
}

// CatalogWeapon is the sword that is drawn on a person: the name of its item (a person wears it
// when its weapon is this item), the ID of the picture of its cells (one for each heading, in rows
// of ActorWeaponColumns), and how wide and high a cell is.
type CatalogWeapon struct {
	Item    string `json:"item"`
	Picture string `json:"picture"`
	Cell    [2]int `json:"cell"`
}

// CatalogAction is an action of a look: the ID of its atlas (a row for each heading, a column for
// each frame), how long each frame is shown, and how it plays. ImpactMs is when a blow lands, 0
// for an action with none; DistancePerCycle the distance in units that one turn of a gait covers.
// Weapons is the place of the sword for each heading and each frame: its layer (CatalogLayer*) and
// the six numbers [a, b, c, d, tx, ty] of the transform of its cell in the pixels of the cell of
// the atlas.
type CatalogAction struct {
	Picture          string         `json:"picture"`
	Frames           int            `json:"frames"`
	DurationsMs      []int          `json:"durationsMs"`
	Loop             bool           `json:"loop,omitempty"`
	HoldLastFrame    bool           `json:"holdLastFrame,omitempty"`
	ImpactMs         int            `json:"impactMs,omitempty"`
	DistancePerCycle float64        `json:"distancePerCycle,omitempty"`
	Weapons          [][][7]float64 `json:"weapons"`
}

// CatalogLook is how a look is drawn: its portrait, the cell of its atlases and the foot in it, how
// high it stands, its sword, and each of its actions.
type CatalogLook struct {
	Name       string                   `json:"name"`
	Portrait   string                   `json:"portrait"`
	Cell       int                      `json:"cell"`
	Anchor     [2]int                   `json:"anchor"`
	RestHeight int                      `json:"restHeight"`
	Weapon     CatalogWeapon            `json:"weapon"`
	Actions    map[string]CatalogAction `json:"actions"`
}

type manifestDirection struct {
	ID string `json:"id"`
}

type manifestBackWeapon struct {
	Layer     string    `json:"layer"`
	Transform []float64 `json:"transform"`
}

type manifestFrame struct {
	BackWeapon manifestBackWeapon `json:"backWeapon"`
}

type manifestHeading struct {
	Frames []manifestFrame `json:"frames"`
}

type manifestActionAtlas struct {
	Body string `json:"body"`
}

type manifestWeapon struct {
	ID    string `json:"id"`
	Cell  [2]int `json:"cell"`
	Atlas string `json:"atlas"`
}

type manifestAction struct {
	Loop             bool                       `json:"loop"`
	ReturnTo         string                     `json:"returnTo"`
	HoldLastFrame    bool                       `json:"holdLastFrame"`
	DurationsMs      []int                      `json:"durationsMs"`
	ImpactFrames     []int                      `json:"impactFrames"`
	DistancePerCycle float64                    `json:"distancePerCycle"`
	Atlas            manifestActionAtlas        `json:"atlas"`
	Headings         map[string]manifestHeading `json:"directions"`
}

// manifest is the file that the designer hands over with the atlases of a look.
type manifest struct {
	Cell       [2]int                    `json:"cell"`
	Anchor     [2]int                    `json:"anchor"`
	RestHeight int                       `json:"restHeight"`
	Directions []manifestDirection       `json:"directions"`
	Weapon     manifestWeapon            `json:"weapon"`
	Actions    map[string]manifestAction `json:"actions"`
}

// readManifests reads the manifest of each look of the art file.
func readManifests(directory string, looks []LookArt) (map[string]manifest, error) {
	manifests := map[string]manifest{}
	for _, look := range looks {
		var m manifest
		data, err := os.ReadFile(filepath.Join(directory, look.Manifest))
		if err == nil {
			err = json.Unmarshal(data, &m)
		}
		if err != nil {
			return nil, fmt.Errorf("the manifest of the look %q: %w", look.Name, err)
		}
		manifests[look.Name] = m
	}
	return manifests, nil
}

// webpPath is the path of a picture of the manifest, counted from the cwd of the world: the
// designer hands over PNG files and the world holds them as WebP, with the same path.
func webpPath(look LookArt, file string) string {
	folder := path.Dir(filepath.ToSlash(look.Manifest))
	return path.Join(folder, strings.TrimSuffix(file, ".png")+".webp")
}

func catalogLook(look LookArt, m manifest) CatalogLook {
	catalogLook := CatalogLook{
		Name: look.Name, Portrait: look.Portrait, Cell: m.Cell[0], Anchor: m.Anchor,
		RestHeight: m.RestHeight,
		Weapon: CatalogWeapon{
			Item: look.WeaponItem, Picture: ActorWeaponID(look.Name), Cell: m.Weapon.Cell,
		},
		Actions: map[string]CatalogAction{},
	}
	for name, action := range m.Actions {
		catalogLook.Actions[name] = catalogAction(look.Name, name, action)
	}
	return catalogLook
}

func catalogAction(lookName, name string, action manifestAction) CatalogAction {
	result := CatalogAction{
		Picture: ActorAtlasID(lookName, name), Frames: len(action.DurationsMs),
		DurationsMs: action.DurationsMs, Loop: action.Loop, HoldLastFrame: action.HoldLastFrame,
		DistancePerCycle: action.DistancePerCycle,
	}
	if len(action.ImpactFrames) > 0 {
		for _, duration := range action.DurationsMs[:action.ImpactFrames[0]] {
			result.ImpactMs += duration
		}
	}
	for _, heading := range ActorHeadings {
		var frames [][7]float64
		for _, frame := range action.Headings[heading].Frames {
			place := [7]float64{swordLayers[frame.BackWeapon.Layer]}
			for index, number := range frame.BackWeapon.Transform {
				place[index+1] = math.Round(number*1e4) / 1e4
			}
			frames = append(frames, place)
		}
		result.Weapons = append(result.Weapons, frames)
	}
	return result
}

// checkActor is what is wrong with the manifest of a look: a cell, a foot or a height that makes no
// sense, the headings that are not the sixteen in order, an action that is missing or that has an
// atlas that is not a WebP file of the size of its frames, a time that is not told for each frame,
// a heading with another number of frames, an action to return to that is none, a frame with no
// place for the sword, and a gait with no distance.
func checkActor(
	directory string, items []ItemArt, look LookArt, m manifest, seen map[string]bool,
) []string {
	who := fmt.Sprintf("the manifest of the look %q", look.Name)
	var problems []string
	if m.Cell[0] < 1 || m.Cell[0] != m.Cell[1] || m.RestHeight < 1 {
		problems = append(problems, fmt.Sprintf(
			"%s has the cell %v and the height %d", who, m.Cell, m.RestHeight,
		))
	}
	if m.Anchor[0] < 0 || m.Anchor[1] < 0 || m.Anchor[0] >= m.Cell[0] || m.Anchor[1] >= m.Cell[1] {
		problems = append(problems,
			fmt.Sprintf("%s has the foot %v outside its cell", who, m.Anchor))
	}
	if !slices.ContainsFunc(items, func(item ItemArt) bool {
		return item.Name == look.WeaponItem
	}) {
		problems = append(problems, fmt.Sprintf(
			"%s has the sword %q, which is no item of the art", who, look.WeaponItem,
		))
	}
	var headings []string
	for _, direction := range m.Directions {
		headings = append(headings, direction.ID)
	}
	if !slices.Equal(headings, ActorHeadings) {
		problems = append(problems, fmt.Sprintf(
			"%s has the headings %v, want %v", who, headings, ActorHeadings,
		))
	}
	problems = append(problems, checkWeaponAtlas(directory, look, m, seen)...)
	for _, name := range ActorRequiredActions {
		action, ok := m.Actions[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s has no action %q", who, name))
			continue
		}
		problems = append(problems, checkAction(directory, look, m, name, action, seen)...)
	}
	for name := range m.Actions {
		if !slices.Contains(ActorRequiredActions, name) {
			problems = append(problems,
				fmt.Sprintf("%s has the action %q, which is none", who, name))
		}
	}
	slices.Sort(problems) // the actions are a map: their order is not the same each time
	return problems
}

func checkWeaponAtlas(directory string, look LookArt, m manifest, seen map[string]bool) []string {
	who := fmt.Sprintf("the sword of the look %q", look.Name)
	if !seen[ActorWeaponID(look.Name)] {
		return []string{who + " has no atlas"}
	}
	width, height, err := webpSize(filepath.Join(directory, webpPath(look, m.Weapon.Atlas)))
	if err != nil {
		return []string{who + ": " + err.Error()}
	}
	wide, high := m.Weapon.Cell[0]*ActorWeaponColumns,
		m.Weapon.Cell[1]*((len(ActorHeadings)+ActorWeaponColumns-1)/ActorWeaponColumns)
	if m.Weapon.Cell[0] < 1 || m.Weapon.Cell[1] < 1 || width != wide || height != high {
		return []string{fmt.Sprintf(
			"%s is %d by %d pixels, want %d by %d for the cells of %v", who, width, height, wide,
			high, m.Weapon.Cell,
		)}
	}
	return nil
}

func checkAction(
	directory string, look LookArt, m manifest, name string, action manifestAction,
	seen map[string]bool,
) []string {
	who := fmt.Sprintf("the action %q of the look %q", name, look.Name)
	var problems []string
	frames := len(action.DurationsMs)
	for _, duration := range action.DurationsMs {
		if duration < 1 {
			problems = append(problems, fmt.Sprintf("%s has a time of %d", who, duration))
		}
	}
	if frames < 1 {
		return append(problems, who+" has no frame")
	}
	if action.ReturnTo != "" {
		if _, ok := m.Actions[action.ReturnTo]; !ok {
			problems = append(problems, fmt.Sprintf(
				"%s returns to %q, which is no action", who, action.ReturnTo,
			))
		}
	}
	for _, impact := range action.ImpactFrames {
		if impact < 0 || impact >= frames {
			problems = append(problems, fmt.Sprintf(
				"%s has the impact frame %d of %d frames", who, impact, frames,
			))
		}
	}
	if slices.Contains(ActorGaits, name) && action.DistancePerCycle <= 0 {
		problems = append(problems, fmt.Sprintf(
			"%s has the distance %v for a turn", who, action.DistancePerCycle,
		))
	}
	for _, heading := range ActorHeadings {
		placed := action.Headings[heading].Frames
		if len(placed) != frames {
			problems = append(problems, fmt.Sprintf(
				"%s has %d frames and %d times in the heading %q", who, len(placed), frames,
				heading,
			))
		}
		for index, frame := range placed {
			_, known := swordLayers[frame.BackWeapon.Layer]
			if !known || len(frame.BackWeapon.Transform) != 6 {
				problems = append(problems, fmt.Sprintf(
					"%s has no place for the sword in the frame %d of %q (layer %q, %d numbers)",
					who, index, heading, frame.BackWeapon.Layer, len(frame.BackWeapon.Transform),
				))
			}
		}
	}
	if !seen[ActorAtlasID(look.Name, name)] {
		return append(problems, who+" has no atlas")
	}
	width, height, err := webpSize(filepath.Join(directory, webpPath(look, action.Atlas.Body)))
	if err != nil {
		return append(problems, who+": "+err.Error())
	}
	wide, high := frames*m.Cell[0], len(ActorHeadings)*m.Cell[1]
	if width != wide || height != high {
		problems = append(problems, fmt.Sprintf(
			"%s has an atlas of %d by %d pixels, want %d by %d for %d frames of the 16 headings",
			who, width, height, wide, high, frames,
		))
	}
	return problems
}

// webpSize is the width and the height in pixels of a WebP file, from its header: the three forms
// of the format (lossy, lossless, extended) put them in three places.
func webpSize(file string) (int, int, error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	head := make([]byte, 30)
	if _, err := io.ReadFull(f, head); err != nil {
		return 0, 0, fmt.Errorf("%s is not a WebP file: %w", file, err)
	}
	if string(head[0:4]) != "RIFF" || string(head[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("%s is not a WebP file", file)
	}
	switch string(head[12:16]) {
	case "VP8X":
		return 1 + (int(head[24]) | int(head[25])<<8 | int(head[26])<<16),
			1 + (int(head[27]) | int(head[28])<<8 | int(head[29])<<16), nil
	case "VP8L":
		bits := binary.LittleEndian.Uint32(head[21:25])
		return 1 + int(bits&0x3fff), 1 + int(bits>>14&0x3fff), nil
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(head[26:28]) & 0x3fff),
			int(binary.LittleEndian.Uint16(head[28:30]) & 0x3fff), nil
	}
	return 0, 0, fmt.Errorf("%s is not a WebP file of a known form", file)
}

// actorSources is the atlas of each action and the sword of each look, for the list of sources.
func actorSources(
	directory string, looks []LookArt, manifests map[string]manifest,
) []medium.Source {
	var sources []medium.Source
	source := func(id string, look LookArt, file string) {
		sources = append(sources, medium.Source{
			ID: id, Path: webpPath(look, file),
			File: filepath.Join(directory, webpPath(look, file)),
		})
	}
	for _, look := range looks {
		m := manifests[look.Name]
		source(ActorWeaponID(look.Name), look, m.Weapon.Atlas)
		for _, name := range ActorRequiredActions {
			if action, ok := m.Actions[name]; ok {
				source(ActorAtlasID(look.Name, name), look, action.Atlas.Body)
			}
		}
	}
	return sources
}
