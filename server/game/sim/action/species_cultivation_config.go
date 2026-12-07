package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// speciesCultivationVars are the variables of the configuration that say how the characters of one
// species cultivate, all beginning with the prefix (`cultivation.person`): the ladder of its
// realms (`<prefix>.ladder`), the table of its levels (`<prefix>.levels`) and the experience that
// whoever kills one of them is given (`<prefix>.experience_when_killed`), and when they absorb the
// spiritual qi of their zone (`<prefix>.absorbs_when`, a state.AbsorbWhenKind).
type speciesCultivationVars struct {
	ladder               config.Var[cultivationLadder]
	levels               config.Var[levelTable]
	experienceWhenKilled config.Var[int]
	absorbsWhen          config.Var[int]
}

// newSpeciesCultivationVars declares the variables of a species, whose names begin with the prefix.
// The ones that a client shows (the ladder and the levels of a person) are told in `Welcome`.
func newSpeciesCultivationVars(prefix string, told bool) speciesCultivationVars {
	ladderOptions := []config.Option[cultivationLadder]{config.Check(cultivationLadder.check)}
	levelOptions := []config.Option[levelTable]{config.Check(levelTable.check)}
	if told {
		ladderOptions = append(ladderOptions, config.Public[cultivationLadder])
		levelOptions = append(levelOptions, config.Public[levelTable])
	}
	return speciesCultivationVars{
		ladder: config.NewVar(prefix+".ladder", ladderOptions...),
		levels: config.NewVar(prefix+".levels", levelOptions...),
		experienceWhenKilled: config.NewVar[int](
			prefix+".experience_when_killed", config.Range(0, maxProgressNumber),
		),
		absorbsWhen: config.NewVar[int](
			prefix+".absorbs_when", config.Range(0, int(state.AbsorbInSeclusion)),
		),
	}
}
