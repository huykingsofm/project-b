package action

import "github.com/huykingsofm/project-b/platform/config"

// basisPointsWhole is a whole, in basis points: a chance of 10,000 never fails.
const basisPointsWhole = 10_000

// The numbers of a breakthrough that are the same for every step
// (`cultivation.person.breakthrough.*`), all told to the client, which works out the chance of what
// a player puts in. The numbers that a step has of its own are in the ladder
// (`breakthrough_base_basis_points`, `breakthrough_cooldown_milliseconds`).
var (
	// breakthroughEnlightenmentBasisPoints is the chance that a point of enlightenment adds.
	breakthroughEnlightenmentBasisPoints = breakthroughNumber(
		"enlightenment_basis_points", 0, basisPointsWhole,
	)
	// breakthroughSurplusBasisPoints is the chance that a surplus of qi as large as what the step
	// asks adds; a smaller or larger surplus adds in proportion.
	breakthroughSurplusBasisPoints = breakthroughNumber(
		"surplus_basis_points", 0, basisPointsWhole,
	)
	// breakthroughGreatestBasisPoints is the greatest chance that anything gives.
	breakthroughGreatestBasisPoints = breakthroughNumber(
		"greatest_basis_points", 0, basisPointsWhole,
	)
	// breakthroughPillBasisPoints is the chance that a pill of the level of the breakthrough adds,
	// before the minor steps that the breakthrough has gone into its realm take some off.
	breakthroughPillBasisPoints = breakthroughNumber("pill_basis_points", 0, basisPointsWhole)
	// breakthroughPillMinorStepLossBasisPoints is what each minor step that the breakthrough has
	// gone into its realm takes off the chance that a pill adds.
	breakthroughPillMinorStepLossBasisPoints = breakthroughNumber(
		"pill_minor_step_loss_basis_points", 0, basisPointsWhole,
	)
	// breakthroughPillHigherLevelBasisPoints is what a pill adds, for each level that it is above
	// the level of the breakthrough.
	breakthroughPillHigherLevelBasisPoints = breakthroughNumber(
		"pill_higher_level_basis_points", 0, basisPointsWhole,
	)
	// breakthroughPillsAtMost is how many pills one attempt takes at most.
	breakthroughPillsAtMost = breakthroughNumber("pills_at_most", 0, 64)
	// breakthroughFailureHealthBasisPoints is how much of its greatest health the failure of a
	// breakthrough to a major realm takes off a character.
	breakthroughFailureHealthBasisPoints = breakthroughNumber(
		"failure_health_basis_points", 0, basisPointsWhole,
	)
)

// breakthroughNumber declares one of the numbers of a breakthrough, told to the client.
func breakthroughNumber(name string, least, most int) config.Var[int] {
	return config.NewVar[int](
		"cultivation.person.breakthrough."+name, config.Range(least, most), config.Public[int],
	)
}

// breakthroughNumbers are the numbers of a breakthrough, read from the configuration once.
type breakthroughNumbers struct {
	enlightenmentBasisPoints     int
	surplusBasisPoints           int
	greatestBasisPoints          int
	pillBasisPoints              int
	pillMinorStepLossBasisPoints int
	pillHigherLevelBasisPoints   int
	pillsAtMost                  int
	failureHealthBasisPoints     int
}

// breakthroughNumbersOf reads the numbers of a breakthrough.
func breakthroughNumbersOf(configuration config.ReadOnlySnapshot) breakthroughNumbers {
	return breakthroughNumbers{
		enlightenmentBasisPoints:     breakthroughEnlightenmentBasisPoints.Get(configuration),
		surplusBasisPoints:           breakthroughSurplusBasisPoints.Get(configuration),
		greatestBasisPoints:          breakthroughGreatestBasisPoints.Get(configuration),
		pillBasisPoints:              breakthroughPillBasisPoints.Get(configuration),
		pillMinorStepLossBasisPoints: breakthroughPillMinorStepLossBasisPoints.Get(configuration),
		pillHigherLevelBasisPoints:   breakthroughPillHigherLevelBasisPoints.Get(configuration),
		pillsAtMost:                  breakthroughPillsAtMost.Get(configuration),
		failureHealthBasisPoints:     breakthroughFailureHealthBasisPoints.Get(configuration),
	}
}
