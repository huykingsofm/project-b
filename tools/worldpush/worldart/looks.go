package worldart

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/action"
)

// catalogLooks is the pictures of each look of the art file, by its number from 1 in the looks of
// the configuration.
func (a *Art) catalogLooks() map[string]CatalogLook {
	names := a.lookNames()
	looks := map[string]CatalogLook{}
	for _, look := range a.file.Looks {
		if index := slices.Index(names, look.Name); index >= 0 {
			looks[strconv.Itoa(index+1)] = a.catalogLook(look)
		}
	}
	return looks
}

// checkLooks is what is wrong with the pictures of the looks: a name that is no look or is named
// twice, a portrait that is none or not one for each tier, a manifest that does not hold together
// (actor.go), and, in a world with an art file, a look with no pictures.
func (a *Art) checkLooks(seen map[string]bool) []string {
	var problems []string
	names := a.lookNames()
	named := map[string]bool{}
	for _, look := range a.file.Looks {
		if !slices.Contains(names, look.Name) || named[look.Name] {
			problems = append(problems, fmt.Sprintf(
				"the look %q of the art is no look or is named twice", look.Name,
			))
		}
		named[look.Name] = true
		if len(look.Portraits) != len(ActorTiers) {
			problems = append(problems, fmt.Sprintf(
				"the look %q has %d portraits, want one for each of the %d tiers", look.Name,
				len(look.Portraits), len(ActorTiers),
			))
		}
		for _, portrait := range look.Portraits {
			if !seen[portrait] {
				problems = append(problems, fmt.Sprintf(
					"the look %q has the portrait %q, which is none", look.Name, portrait,
				))
			}
		}
		problems = append(problems, a.checkActor(look, seen)...)
	}
	if a.world.Art == "" {
		return problems
	}
	for _, name := range names {
		if !named[name] {
			problems = append(problems, fmt.Sprintf("the look %q has no pictures", name))
		}
	}
	return problems
}

// lookNames are the names of the looks of the configuration of the world, in the order of their
// numbers, or none when the configuration does not hold together (the world reports it).
func (a *Art) lookNames() []string {
	store, err := config.NewStore(a.world.ConfigDocument())
	if err != nil {
		return nil
	}
	return action.PlayerLookNames(store.Snapshot())
}
