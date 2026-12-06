package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// runRulesByKind says, by the kind of the rule that the auto mode of a character has, whether the
// character runs: it is given whether the character is alarmed (it was hit a short while ago),
// whether a person is within its threat range, and whether it goes after a target. A new kind is a
// new entry (R0).
var runRulesByKind = map[state.RunWhenKind]func(alarmed, threatened, chasing bool) bool{
	state.RunNever:      func(bool, bool, bool) bool { return false },
	state.RunChasing:    func(_, _, chasing bool) bool { return chasing },
	state.RunThreatened: func(alarmed, threatened, _ bool) bool { return alarmed || threatened },
}
