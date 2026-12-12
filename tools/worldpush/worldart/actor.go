package worldart

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/tools/worldpush/medium"
)

// ActorBranch is the branch of the catalog of the pictures of the people: two atlases for each
// action of each outfit of a look, the body alone and the body holding the sword, as
// `actor/<look>/<from major realm>/<action>` and the same with `-equipped` at the end.
const ActorBranch = "actor/"

// ActorEquippedSuffix ends the ID of the atlas of an action that draws the person holding the
// sword.
const ActorEquippedSuffix = "-equipped"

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

// ActorAtlasID is the ID of the picture of the atlas of an action of an outfit of a look.
func ActorAtlasID(lookName string, fromMajorRealm int, action string) string {
	return fmt.Sprintf("%s%s/%d/%s", ActorBranch, lookName, fromMajorRealm, action)
}

// ActorEquippedID is the ID of the picture of the atlas of an action of an outfit of a look, drawn
// holding the sword.
func ActorEquippedID(lookName string, fromMajorRealm int, action string) string {
	return ActorAtlasID(lookName, fromMajorRealm, action) + ActorEquippedSuffix
}

// CatalogAction is an action of a look: the IDs of its atlas of the body alone and of the body
// holding the sword (a row for each heading, a column for each frame), how long each frame is
// shown, and how it plays. ImpactMs is when a blow lands, 0 for an action with none;
// DistancePerCycle the distance in units that one turn of a gait covers.
type CatalogAction struct {
	Picture          string  `json:"picture"`
	EquippedPicture  string  `json:"equippedPicture"`
	Frames           int     `json:"frames"`
	DurationsMs      []int   `json:"durationsMs"`
	Loop             bool    `json:"loop,omitempty"`
	HoldLastFrame    bool    `json:"holdLastFrame,omitempty"`
	ImpactMs         int     `json:"impactMs,omitempty"`
	DistancePerCycle float64 `json:"distancePerCycle,omitempty"`
}

// CatalogLook is how a look is drawn: its portrait, the name of the item whose wearer is drawn
// holding the sword, and its outfits from the first on (the one for major realm 0).
type CatalogLook struct {
	Name       string          `json:"name"`
	Portrait   string          `json:"portrait"`
	WeaponItem string          `json:"weaponItem"`
	Outfits    []CatalogOutfit `json:"outfits"`
}

// CatalogOutfit is the dress of a look from a major realm on: the cell of its atlases and the foot
// in it, how high it stands, how large it is drawn, and each of its actions.
type CatalogOutfit struct {
	FromMajorRealm int                      `json:"fromMajorRealm"`
	Cell           int                      `json:"cell"`
	Anchor         [2]int                   `json:"anchor"`
	RestHeight     int                      `json:"restHeight"`
	Scale          float64                  `json:"scale"`
	Actions        map[string]CatalogAction `json:"actions"`
}

type manifestDirection struct {
	ID string `json:"id"`
}

type manifestActionAtlas struct {
	Body     string `json:"body"`
	Equipped string `json:"equipped"`
}

type manifestAction struct {
	Loop             bool                `json:"loop"`
	ReturnTo         string              `json:"returnTo"`
	HoldLastFrame    bool                `json:"holdLastFrame"`
	DurationsMs      []int               `json:"durationsMs"`
	ImpactFrames     []int               `json:"impactFrames"`
	DistancePerCycle float64             `json:"distancePerCycle"`
	Atlas            manifestActionAtlas `json:"atlas"`
}

// manifest is the file that the designer hands over with the atlases of a look.
type manifest struct {
	Cell       [2]int `json:"cell"`
	Anchor     [2]int `json:"anchor"`
	RestHeight int    `json:"restHeight"`
	// Scale is how large the look is drawn: 1 (also when left out) draws a pixel of the atlas as a
	// unit of the ground
	Scale      float64                   `json:"scale"`
	Directions []manifestDirection       `json:"directions"`
	Actions    map[string]manifestAction `json:"actions"`
}

// outfitKey names an outfit of a look: the look and the major realm it begins at.
type outfitKey struct {
	look           string
	fromMajorRealm int
}

// readManifests reads the manifest of each outfit of each look of the art file.
func readManifests(directory string, looks []LookArt) (map[outfitKey]manifest, error) {
	manifests := map[outfitKey]manifest{}
	for _, look := range looks {
		for _, outfit := range look.Outfits {
			var m manifest
			data, err := os.ReadFile(filepath.Join(directory, outfit.Manifest))
			if err == nil {
				err = json.Unmarshal(data, &m)
			}
			if err != nil {
				return nil, fmt.Errorf(
					"the manifest of the outfit from major realm %d of the look %q: %w",
					outfit.FromMajorRealm, look.Name, err,
				)
			}
			manifests[outfitKey{look.Name, outfit.FromMajorRealm}] = m
		}
	}
	return manifests, nil
}

// webpPath is the path of a picture of the manifest, counted from the cwd of the world: the
// designer hands over PNG files and the world holds them as WebP, with the same path.
func webpPath(outfit OutfitArt, file string) string {
	folder := path.Dir(filepath.ToSlash(outfit.Manifest))
	return path.Join(folder, strings.TrimSuffix(file, ".png")+".webp")
}

func catalogLook(look LookArt, manifests map[outfitKey]manifest) CatalogLook {
	catalogLook := CatalogLook{
		Name: look.Name, Portrait: look.Portrait, WeaponItem: look.WeaponItem,
	}
	for _, outfit := range look.Outfits {
		m := manifests[outfitKey{look.Name, outfit.FromMajorRealm}]
		catalogOutfit := CatalogOutfit{
			FromMajorRealm: outfit.FromMajorRealm, Cell: m.Cell[0], Anchor: m.Anchor,
			RestHeight: m.RestHeight, Scale: scaleOf(m.Scale),
			Actions: map[string]CatalogAction{},
		}
		for name, action := range m.Actions {
			catalogOutfit.Actions[name] = catalogAction(
				look.Name, outfit.FromMajorRealm, name, action,
			)
		}
		catalogLook.Outfits = append(catalogLook.Outfits, catalogOutfit)
	}
	return catalogLook
}

// scaleOf is the scale of a manifest, 1 when it tells none.
func scaleOf(scale float64) float64 {
	if scale == 0 {
		return 1
	}
	return scale
}

func catalogAction(
	lookName string, fromMajorRealm int, name string, action manifestAction,
) CatalogAction {
	result := CatalogAction{
		Picture:         ActorAtlasID(lookName, fromMajorRealm, name),
		EquippedPicture: ActorEquippedID(lookName, fromMajorRealm, name),
		Frames:          len(action.DurationsMs),
		DurationsMs:     action.DurationsMs, Loop: action.Loop, HoldLastFrame: action.HoldLastFrame,
		DistancePerCycle: action.DistancePerCycle,
	}
	if len(action.ImpactFrames) > 0 {
		for _, duration := range action.DurationsMs[:action.ImpactFrames[0]] {
			result.ImpactMs += duration
		}
	}
	return result
}

// checkActor is what is wrong with the manifest of an outfit of a look: a cell, a foot or a
// height that makes no sense, the headings that are not the sixteen in order, an action that is
// missing or that has an atlas (the body alone, and the body holding the sword) that is not a WebP
// file of the size of its frames, a time that is not told for each frame, an action to return to
// that is none, and a gait with no distance.
func checkActor(
	directory string, items []ItemArt, look LookArt, outfit OutfitArt, m manifest,
	seen map[string]bool,
) []string {
	who := fmt.Sprintf(
		"the manifest of the outfit from major realm %d of the look %q", outfit.FromMajorRealm,
		look.Name,
	)
	var problems []string
	if m.Cell[0] < 1 || m.Cell[0] != m.Cell[1] || m.RestHeight < 1 || m.Scale < 0 {
		problems = append(problems, fmt.Sprintf(
			"%s has the cell %v, the height %d and the scale %v",
			who, m.Cell, m.RestHeight, m.Scale,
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
	for _, name := range ActorRequiredActions {
		action, ok := m.Actions[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s has no action %q", who, name))
			continue
		}
		problems = append(
			problems, checkAction(directory, look, outfit, m, name, action, true, seen)...,
		)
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

// checkAction is what is wrong with an action of the manifest of an outfit of a look: a time that
// is not told for each frame, an action to return to that is none, an impact outside the frames, a
// gait with no distance, and an atlas that is not a WebP file of the size of its frames: the body
// alone, and the body holding the sword when withEquipped says that the look has one.
func checkAction(
	directory string, look LookArt, outfit OutfitArt, m manifest, name string,
	action manifestAction, withEquipped bool, seen map[string]bool,
) []string {
	who := fmt.Sprintf(
		"the action %q of the outfit from major realm %d of the look %q", name,
		outfit.FromMajorRealm, look.Name,
	)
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
	wide, high := frames*m.Cell[0], len(ActorHeadings)*m.Cell[1]
	atlases := []struct{ file, id string }{
		{action.Atlas.Body, ActorAtlasID(look.Name, outfit.FromMajorRealm, name)},
	}
	if withEquipped {
		atlases = append(atlases, struct{ file, id string }{
			action.Atlas.Equipped, ActorEquippedID(look.Name, outfit.FromMajorRealm, name),
		})
	}
	for _, atlas := range atlases {
		if !seen[atlas.id] {
			problems = append(problems, who+" has no atlas "+atlas.id)
			continue
		}
		width, height, err := webpSize(filepath.Join(directory, webpPath(outfit, atlas.file)))
		if err != nil {
			problems = append(problems, who+": "+err.Error())
		} else if width != wide || height != high {
			problems = append(problems, fmt.Sprintf(
				"%s has the atlas %s of %d by %d pixels, want %d by %d for %d frames of the 16 "+
					"headings", who, atlas.id, width, height, wide, high, frames,
			))
		}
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

// actorSources is the two atlases of each action of each outfit of each look, for the list of
// sources.
func actorSources(
	directory string, looks []LookArt, manifests map[outfitKey]manifest,
) []medium.Source {
	var sources []medium.Source
	source := func(id string, outfit OutfitArt, file string) {
		sources = append(sources, medium.Source{
			ID: id, Path: webpPath(outfit, file),
			File: filepath.Join(directory, webpPath(outfit, file)),
		})
	}
	for _, look := range looks {
		for _, outfit := range look.Outfits {
			m := manifests[outfitKey{look.Name, outfit.FromMajorRealm}]
			for _, name := range ActorRequiredActions {
				if action, ok := m.Actions[name]; ok {
					source(
						ActorAtlasID(look.Name, outfit.FromMajorRealm, name), outfit,
						action.Atlas.Body,
					)
					source(
						ActorEquippedID(look.Name, outfit.FromMajorRealm, name), outfit,
						action.Atlas.Equipped,
					)
				}
			}
		}
	}
	return sources
}
