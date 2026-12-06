package action

import (
	"maps"
	"slices"
	"strings"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/text"
)

// skillDefinitionsByID is every kind of skill, by its number: its name, its numbers, what a cast
// adds to a zonelayer, its formulas and what a description tells of it. A new kind is a new entry
// (R0), with a number of its own (skill_id.go) and its definition and actions in files of their
// own.
var skillDefinitionsByID = map[state.SkillID]skillDefinition{
	NormalAttackSkillID: normalAttackSkillDefinition,
	MagicFocusSkillID:   magicFocusSkillDefinition,
	DragonFlightSkillID: dragonFlightSkillDefinition,
}

// NewSkill is the skill of the name, ready at once. It says false for a name that is no skill,
// which the caller logs and goes on without.
func NewSkill(name string) (state.Skill, bool) {
	id, known := SkillIDByName(name)
	return state.Skill{ID: id}, known
}

// SkillNames returns the names of the skills that the configuration can name, sorted.
func SkillNames() []string {
	names := make([]string, 0, len(skillDefinitionsByID))
	for _, definition := range skillDefinitionsByID {
		names = append(names, definition.name)
	}
	return slices.SortedFunc(slices.Values(names), strings.Compare)
}

// SkillIDByName returns the number of the skill that the configuration calls by the name, and false
// for a name that is no skill.
func SkillIDByName(name string) (state.SkillID, bool) {
	for _, id := range slices.Sorted(maps.Keys(skillDefinitionsByID)) {
		if skillDefinitionsByID[id].name == name {
			return id, true
		}
	}
	return 0, false
}

// SkillCastable reports whether a character casts the skill: false for one that works only by
// being owned (a passive skill), and for a number that is no skill.
func SkillCastable(id state.SkillID) bool {
	return skillDefinitionsByID[id].zoneLayerAction != nil
}

// SkillNumberViews are the numbers of the skill of the name, in the order the skill declares them,
// with the values that the configuration gives them: what a review of the content shows. It says
// false for a name that is no skill.
func SkillNumberViews(
	name string, configuration config.ReadOnlySnapshot,
) ([]SkillNumberView, bool) {
	id, known := SkillIDByName(name)
	if !known {
		return nil, false
	}
	numbers := skillDefinitionsByID[id].numbers
	views := make([]SkillNumberView, 0, len(numbers))
	for _, number := range numbers {
		views = append(views, SkillNumberView{
			Name: number.Name(), Value: number.Get(configuration),
		})
	}
	return views, true
}

// SkillNumberView is a number of a skill: the name of its variable of the configuration
// (`skills.<skill>.<field>`) and its value.
type SkillNumberView struct {
	Name  string
	Value int32
}

// skillDefinition is what the game knows of a kind of skill.
type skillDefinition struct {
	name string
	// numbers are the variables of the configuration that the skill reads (skillNumber), public so
	// that the clients work out the formulas of the skill with them
	numbers []config.Var[int32]
	// zoneLayerAction is the action that a cast adds to a zonelayer, nil for a skill that is not
	// cast (a passive skill)
	zoneLayerAction func(CastContext) sim.Action[*zonelayerstate.State]
	// rangeUnits is how far from the caster the skill reaches, for the auto mode and the review,
	// and cooldownMilliseconds how long after a use it waits: formulas of the caster (R8), nil for
	// a skill that has none
	rangeUnits, cooldownMilliseconds func(
		configuration config.ReadOnlySnapshot, caster zonelayerstate.Character,
	) int32
	// properties are what a description tells of the skill
	properties func(configuration config.ReadOnlySnapshot) []text.Property
}

// skillNumber declares the number of the skill of the name, `skills.<skill>.<field>`: a variable of
// the configuration that the clients are told (config.Public), never negative.
func skillNumber(skillName, field string) config.Var[int32] {
	return config.NewVar[int32](
		"skills."+skillName+"."+field, config.Min[int32](0), config.Public,
	)
}

// skillReadyAfter is the skill ready again the milliseconds after the tick, in a zonelayer whose
// tick is tickMs long.
func skillReadyAfter(
	skill state.Skill, milliseconds int32, tick uint64, tickMs uint32,
) state.Skill {
	skill.ReadyAtTick = state.TickAfter(uint64(max(milliseconds, 0)), tick, tickMs)
	return skill
}
