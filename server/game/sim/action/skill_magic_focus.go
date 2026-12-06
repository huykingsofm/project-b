package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/shared/text"
)

const magicFocusSkillName = "magic_focus"

// magicFocusSkillDefinition is a passive skill, sample content (R2): it is never cast, has no
// cooldown, and what it does is the modifiers of the item that taught it
// (`item.magic_focus.modifiers`), which a character has while the item is in a slot of its skills.
var magicFocusSkillDefinition = skillDefinition{
	name: magicFocusSkillName,
	properties: func(configuration config.ReadOnlySnapshot) []text.Property {
		return modifierProperties(itemModifiersOf(magicFocusSkillName, configuration))
	},
}
