package worldart

import (
	"fmt"
	"strconv"

	"github.com/huykingsofm/project-b/server/game/sim/action"
)

// catalogItems is the pictures of each kind of item of the art file, by its ItemID.
func (a *Art) catalogItems() map[string]ItemArt {
	items := map[string]ItemArt{}
	for _, item := range a.file.Items {
		if itemID, known := action.ItemIDByName(item.Name); known {
			items[strconv.Itoa(int(itemID))] = item
		}
	}
	return items
}

// catalogSkills is the icon of each skill of the art file, by its SkillID.
func (a *Art) catalogSkills() map[string]SkillArt {
	skills := map[string]SkillArt{}
	for _, skill := range a.file.Skills {
		if skillID, known := action.SkillIDByName(skill.Name); known {
			skills[strconv.Itoa(int(skillID))] = skill
		}
	}
	return skills
}

// checkItems is what is wrong with the pictures of the items: a name that is no item or is named
// twice, an icon or a picture on the ground that is none, a cell of the gear below 0, and, in a
// world with an art file, an item with no pictures.
func (a *Art) checkItems(seen map[string]bool) []string {
	var problems []string
	named := map[string]bool{}
	for _, item := range a.file.Items {
		if _, known := action.ItemIDByName(item.Name); !known || named[item.Name] {
			problems = append(problems, fmt.Sprintf(
				"the item %q of the art is no item or is named twice", item.Name,
			))
		}
		named[item.Name] = true
		for _, id := range []string{item.Icon, item.Ground} {
			if !seen[id] {
				problems = append(problems, fmt.Sprintf(
					"the item %q has the picture %q, which is none", item.Name, id,
				))
			}
		}
		if item.GearCell != nil && *item.GearCell < 0 {
			problems = append(problems, fmt.Sprintf(
				"the item %q has the cell %d of the gear", item.Name, *item.GearCell,
			))
		}
	}
	if a.world.Art == "" {
		return problems
	}
	for _, name := range action.ItemNames() {
		if !named[name] {
			problems = append(problems, fmt.Sprintf("the item %q has no pictures", name))
		}
	}
	return problems
}

// checkSkills is what is wrong with the icons of the skills: a name that is no skill or is named
// twice, or an icon that is none. A skill may have no icon.
func (a *Art) checkSkills(seen map[string]bool) []string {
	var problems []string
	named := map[string]bool{}
	for _, skill := range a.file.Skills {
		if _, known := action.SkillIDByName(skill.Name); !known || named[skill.Name] {
			problems = append(problems, fmt.Sprintf(
				"the skill %q of the art is no skill or is named twice", skill.Name,
			))
		}
		named[skill.Name] = true
		if !seen[skill.Icon] {
			problems = append(problems, fmt.Sprintf(
				"the skill %q has the icon %q, which is none", skill.Name, skill.Icon,
			))
		}
	}
	return problems
}
