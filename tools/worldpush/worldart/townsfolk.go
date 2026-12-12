package worldart

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
)

// TownsfolkRequiredActions are the actions that the look of a townsfolk has: it stands and walks,
// and plays nothing else. A look that stands doing something (a pig that eats) has it in its stand.
var TownsfolkRequiredActions = []string{"stand", "walk"}

// TownsfolkLookArt is how a townsfolk is drawn: the file of its manifest, counted from the cwd of
// the world, in the form of the manifest of an outfit of a look (actor.go), with only the atlas of
// the body of each action.
type TownsfolkLookArt struct {
	Name     string `json:"name"`
	Manifest string `json:"manifest"`
}

// townsfolkAsLooks are the looks of the townsfolk as looks with one outfit, from major realm 0, so
// that they are read, checked and told as the looks of the people are.
func townsfolkAsLooks(townsfolkLooks []TownsfolkLookArt) []LookArt {
	looks := make([]LookArt, 0, len(townsfolkLooks))
	for _, look := range townsfolkLooks {
		looks = append(looks, LookArt{
			Name: look.Name, Outfits: []OutfitArt{{Manifest: look.Manifest}},
		})
	}
	return looks
}

// townsfolkLookNames are the names of the looks of the townsfolk of the configuration of the world,
// in the order of their numbers, or none when the configuration does not hold together.
func (art *Art) townsfolkLookNames() []string {
	store, err := config.NewStore(art.world.ConfigDocument())
	if err != nil {
		return nil
	}
	return action.TownsfolkLookNames(store.Snapshot())
}

// catalogTownsfolkLooks is the pictures of each look of the townsfolk, by its number from 1 in
// `townsfolk.looks` of the configuration. A look has no portrait, no sword and one outfit.
func (art *Art) catalogTownsfolkLooks() map[string]CatalogLook {
	names := art.townsfolkLookNames()
	looks := map[string]CatalogLook{}
	for _, look := range townsfolkAsLooks(art.file.TownsfolkLooks) {
		index := slices.Index(names, look.Name)
		if index < 0 {
			continue
		}
		catalogLook := catalogLook(look, art.manifests)
		for _, outfit := range catalogLook.Outfits {
			for name, action := range outfit.Actions {
				action.EquippedPicture = ""
				outfit.Actions[name] = action
			}
		}
		looks[strconv.Itoa(index+1)] = catalogLook
	}
	return looks
}

// townsfolkPicturesIn are the IDs of the atlases of the looks of the townsfolk of the zone with the
// number, which the client loads when its character goes to the zone.
func (art *Art) townsfolkPicturesIn(number int) []string {
	var ids []string
	for _, townsfolk := range art.world.Townsfolk {
		if townsfolk.Zone != number {
			continue
		}
		for _, name := range TownsfolkRequiredActions {
			ids = append(ids, ActorAtlasID(townsfolk.Look, 0, name))
		}
	}
	return ids
}

// checkTownsfolkLooks is what is wrong with the pictures of the looks of the townsfolk: a name that
// is none of `townsfolk.looks`, is named twice or is the name of a look of the people, a manifest
// that does not hold together, and a look of the configuration with no pictures.
func (art *Art) checkTownsfolkLooks(seen map[string]bool) []string {
	var problems []string
	names := art.townsfolkLookNames()
	named := map[string]bool{}
	for _, look := range art.file.Looks {
		named[look.Name] = true
	}
	for _, look := range townsfolkAsLooks(art.file.TownsfolkLooks) {
		if !slices.Contains(names, look.Name) || named[look.Name] {
			problems = append(problems, fmt.Sprintf(
				"the look %q of the townsfolk is none of townsfolk.looks or is named twice",
				look.Name,
			))
		}
		named[look.Name] = true
		problems = append(problems, checkTownsfolkActor(
			art.world.Directory(), look, art.manifests[outfitKey{look.Name, 0}], seen,
		)...)
	}
	for _, name := range names {
		if !named[name] {
			problems = append(problems, fmt.Sprintf("the look %q of the townsfolk has no pictures",
				name))
		}
	}
	return problems
}

// checkTownsfolkActor is what is wrong with the manifest of the look of a townsfolk: a cell, a foot
// or a height that makes no sense, the headings that are not the sixteen in order, and an action
// that is missing, that is none, or whose atlas of the body does not hold together.
func checkTownsfolkActor(
	directory string, look LookArt, m manifest, seen map[string]bool,
) []string {
	who := fmt.Sprintf("the manifest of the look %q of the townsfolk", look.Name)
	var problems []string
	if m.Cell[0] < 1 || m.Cell[0] != m.Cell[1] || m.RestHeight < 1 || m.Scale < 0 {
		problems = append(problems, fmt.Sprintf(
			"%s has the cell %v, the height %d and the scale %v", who, m.Cell, m.RestHeight,
			m.Scale,
		))
	}
	if m.Anchor[0] < 0 || m.Anchor[1] < 0 || m.Anchor[0] >= m.Cell[0] || m.Anchor[1] >= m.Cell[1] {
		problems = append(problems,
			fmt.Sprintf("%s has the foot %v outside its cell", who, m.Anchor))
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
	outfit := look.Outfits[0]
	for _, name := range TownsfolkRequiredActions {
		manifestAction, ok := m.Actions[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s has no action %q", who, name))
			continue
		}
		problems = append(problems, checkAction(
			directory, look, outfit, m, name, manifestAction, false, seen,
		)...)
	}
	for name := range m.Actions {
		if !slices.Contains(TownsfolkRequiredActions, name) {
			problems = append(problems,
				fmt.Sprintf("%s has the action %q, which is none", who, name))
		}
	}
	slices.Sort(problems) // the actions are a map: their order is not the same each time
	return problems
}

// townsfolkSources is the atlas of the body of each action of each look of the townsfolk, for the
// list of sources.
func townsfolkSources(
	directory string, townsfolkLooks []TownsfolkLookArt, manifests map[outfitKey]manifest,
) []medium.Source {
	var sources []medium.Source
	for _, look := range townsfolkAsLooks(townsfolkLooks) {
		outfit := look.Outfits[0]
		m := manifests[outfitKey{look.Name, 0}]
		for _, name := range TownsfolkRequiredActions {
			if manifestAction, ok := m.Actions[name]; ok {
				file := webpPath(outfit, manifestAction.Atlas.Body)
				sources = append(sources, medium.Source{
					ID: ActorAtlasID(look.Name, 0, name), Path: file,
					File: filepath.Join(directory, file),
				})
			}
		}
	}
	return sources
}
