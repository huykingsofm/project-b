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
func (a *Art) catalogLooks() map[string]LookArt {
	names := a.lookNames()
	looks := map[string]LookArt{}
	for _, look := range a.file.Looks {
		if index := slices.Index(names, look.Name); index >= 0 {
			looks[strconv.Itoa(index+1)] = look
		}
	}
	return looks
}

// checkLooks is what is wrong with the pictures of the looks: a name that is no look or is named
// twice, a portrait that is none, a look with no body or a cell below 0, and, in a world with an
// art file, a look with no pictures.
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
		if !seen[look.Portrait] {
			problems = append(problems, fmt.Sprintf(
				"the look %q has the portrait %q, which is none", look.Name, look.Portrait,
			))
		}
		if len(look.Bodies) == 0 {
			problems = append(problems, fmt.Sprintf("the look %q has no body", look.Name))
		}
		for _, body := range look.Bodies {
			if body.Row < 0 || body.Column < 0 {
				problems = append(problems, fmt.Sprintf(
					"the look %q has the body at row %d, column %d", look.Name, body.Row,
					body.Column,
				))
			}
		}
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
