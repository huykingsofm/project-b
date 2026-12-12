package action

import "github.com/huykingsofm/project-b/platform/config"

// BreakthroughAttempt is what decides the chance of a breakthrough.
type BreakthroughAttempt struct {
	// BaseBasisPoints is the base of the step that the character is at
	BaseBasisPoints int
	Enlightenment   int32
	// Qi is the qi that the character has, and QiToGoUp what the step asks of it
	Qi, QiToGoUp uint32
	// Level is the level of the breakthrough: the major realm of the step that it reaches. It has
	// gone into its realm by MinorStepsEntered minor steps (0 for the first step of a realm).
	Level             uint8
	MinorStepsEntered uint8
	// PillLevels are the levels of the pills put in, one for each pill
	PillLevels []uint8
}

// BreakthroughChanceBasisPoints is the chance of the attempt in basis points by the numbers of the
// configuration: the base of the step, the enlightenment, the surplus of qi in proportion to what
// the step asks and each pill, held between 0 and the greatest chance.
func BreakthroughChanceBasisPoints(
	configuration config.ReadOnlySnapshot, attempt BreakthroughAttempt,
) int {
	return breakthroughNumbersOf(configuration).breakthroughChance(attempt)
}

func (numbers breakthroughNumbers) breakthroughChance(attempt BreakthroughAttempt) int {
	chance := int64(attempt.BaseBasisPoints) +
		int64(attempt.Enlightenment)*int64(numbers.enlightenmentBasisPoints)
	if attempt.QiToGoUp > 0 && attempt.Qi > attempt.QiToGoUp {
		surplus := int64(attempt.Qi - attempt.QiToGoUp)
		chance += surplus * int64(numbers.surplusBasisPoints) / int64(attempt.QiToGoUp)
	}
	for _, pillLevel := range attempt.PillLevels {
		chance += int64(numbers.pillBonus(pillLevel, attempt.Level, attempt.MinorStepsEntered))
	}
	return int(max(0, min(chance, int64(numbers.greatestBasisPoints))))
}

// pillBonus is the chance in basis points that a pill of the level adds to a breakthrough of the
// level that has gone into its realm by minorStepsEntered minor steps: a pill of the same level
// adds its number less what each minor step takes off; one n levels lower adds that over 10 to the
// n; one n levels higher adds that and n times what a higher level adds.
func (numbers breakthroughNumbers) pillBonus(pillLevel, level, minorStepsEntered uint8) int {
	same := max(
		0, numbers.pillBasisPoints-int(minorStepsEntered)*numbers.pillMinorStepLossBasisPoints,
	)
	switch {
	case pillLevel == level:
		return same
	case pillLevel < level:
		bonus := same
		for range level - pillLevel {
			bonus /= 10
		}
		return bonus
	default:
		return same + int(pillLevel-level)*numbers.pillHigherLevelBasisPoints
	}
}
