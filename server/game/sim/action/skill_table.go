package action

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// NewSkill makes the skill of the name for what the configuration says of the prefix: the numbers
// of `<prefix>.skill.<name>.<number>` (`monster.rabbit.skill.normal_attack.range_units`). It says
// false for a name that is no skill, which the caller logs and goes on without.
func NewSkill(
	name, prefix string, configuration config.ReadOnlySnapshot,
) (state.Skill, bool) {
	construct, known := skillConstructorsByName[name]
	if !known {
		return nil, false
	}
	return construct(prefix+".skill."+name+".", configuration), true
}

// SkillNames returns the names of the skills that the configuration can name, sorted.
func SkillNames() []string {
	return slices.SortedFunc(maps.Keys(skillConstructorsByName), strings.Compare)
}

// SkillIDByName returns the number of the skill that the configuration calls by the name, and false
// for a name that is no skill.
func SkillIDByName(name string) (state.SkillID, bool) {
	id, known := skillIDsByName[name]
	return id, known
}

// SkillDecoder reads the skills of this game: it is what a decode of a character, a template or a
// state is given (state.SkillDecoder).
type SkillDecoder struct{}

// DecodeSkill reads the fields of the skill that the number names. It returns an error for a number
// that is none, and for bytes that are cut.
func (SkillDecoder) DecodeSkill(id state.SkillID, reader *binary.Reader) (state.Skill, error) {
	decode, known := skillDecodersByID[id]
	if !known {
		return nil, fmt.Errorf("action: %d is not the number of a skill", id)
	}
	return decode(reader)
}

// skillConstructorsByName is how each kind of skill is made from the configuration, by its name,
// skillIDsByName its number, and skillDecodersByID how each is read back, by its number. A new
// kind is a new entry in each (R0), with its actions in files of their own.
var (
	skillConstructorsByName = map[string]func(string, config.ReadOnlySnapshot) state.Skill{
		normalAttackSkillName: newNormalAttackSkillFromConfiguration,
		magicFocusSkillName:   newMagicFocusSkill,
		dragonFlightSkillName: newDragonFlightSkillFromConfiguration,
	}
	skillIDsByName = map[string]state.SkillID{
		normalAttackSkillName: NormalAttackSkillID,
		magicFocusSkillName:   MagicFocusSkillID,
		dragonFlightSkillName: DragonFlightSkillID,
	}
	skillDecodersByID = map[state.SkillID]func(*binary.Reader) (state.Skill, error){
		NormalAttackSkillID: decodeNormalAttackSkill,
		MagicFocusSkillID:   decodeMagicFocusSkill,
		DragonFlightSkillID: decodeDragonFlightSkill,
	}
)
