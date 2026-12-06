package action

import (
	"fmt"
	"maps"
	"slices"
)

// skillFormulasByName are the formulas of the skills that the clients work out as well, by name
// (`<skill>.<what>`): each takes its inputs by name and gives a whole number. The client holds the
// same formulas (client/src/skills), and a table of cases that both run
// (server/game/worldfile/testdata/skill_formula_vectors.json) says that they agree (R8). A
// formula of a skill is a function in the file of the skill, and its entry here only reads its
// inputs; a new formula is a new entry (R0).
var skillFormulasByName = map[string]skillFormula{
	"normal_attack.range_units": {
		inputs: []string{"min_range_units", "weapon_attack_range_units"},
		workOut: func(inputs []int64) int64 {
			return int64(normalAttackRangeUnitsOf(int32(inputs[0]), int32(inputs[1])))
		},
	},
	"dragon_flight.range_units": {
		inputs: []string{
			"range_units", "max_range_units", "charge_milliseconds", "charged_milliseconds",
		},
		workOut: func(inputs []int64) int64 {
			return int64(grownEvenly(int32(inputs[0]), int32(inputs[1]), inputs[2], inputs[3]))
		},
	},
	"charge.broken_cooldown_milliseconds": {
		inputs: []string{"cooldown_milliseconds", "broken_cooldown_percent"},
		workOut: func(inputs []int64) int64 {
			return int64(partOfCooldown(int32(inputs[0]), int32(inputs[1])))
		},
	},
}

// SkillFormulaNames are the names of the formulas of the skills, sorted.
func SkillFormulaNames() []string { return slices.Sorted(maps.Keys(skillFormulasByName)) }

// SkillFormulaInputs are the names of the inputs of the formula, in their order, and false for a
// name that is no formula.
func SkillFormulaInputs(name string) ([]string, bool) {
	formula, known := skillFormulasByName[name]
	return slices.Clone(formula.inputs), known
}

// WorkOutSkillFormula is what the formula of the name gives for the inputs, by name. It returns an
// error for a name that is no formula, and for an input that is missing.
func WorkOutSkillFormula(name string, inputs map[string]int64) (int64, error) {
	formula, known := skillFormulasByName[name]
	if !known {
		return 0, fmt.Errorf("action: %q is not a formula of a skill", name)
	}
	values := make([]int64, len(formula.inputs))
	for index, input := range formula.inputs {
		value, given := inputs[input]
		if !given {
			return 0, fmt.Errorf("action: the formula %q has no input %q", name, input)
		}
		values[index] = value
	}
	return formula.workOut(values), nil
}

// skillFormula is a formula of a skill: the names of its inputs, and what it gives for their
// values, in that order.
type skillFormula struct {
	inputs  []string
	workOut func(inputs []int64) int64
}

// grownEvenly is a number that grows evenly from `from` to `to` in growMilliseconds, after
// grownMilliseconds of it: `to` from then on, and at once when it takes no time. The part is
// rounded toward 0.
func grownEvenly(from, to int32, growMilliseconds, grownMilliseconds int64) int32 {
	if growMilliseconds <= 0 || grownMilliseconds >= growMilliseconds {
		return to
	}
	grown := max(grownMilliseconds, 0)
	return from + int32(int64(to-from)*grown/growMilliseconds)
}

// partOfCooldown is percent of the cooldown, rounded toward 0: what a charge that is broken leaves.
func partOfCooldown(cooldownMilliseconds, percent int32) int32 {
	return int32(int64(cooldownMilliseconds) * int64(max(percent, 0)) / 100)
}
