package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// climbRulesByKind says, by the kind of the rule that a species has, which steps of its ladder a
// character goes up when its qi has risen: it returns the progress after them and the stats that
// they add. A new kind is a new entry (R0).
var climbRulesByKind = map[state.ClimbKind]func(
	ladder cultivationLadder, progress state.CharacterProgress,
) (state.CharacterProgress, state.CharacterStats){
	state.ClimbAutomatic: cultivationLadder.climb,
	state.ClimbByBreakthrough: func(
		_ cultivationLadder, progress state.CharacterProgress,
	) (state.CharacterProgress, state.CharacterStats) {
		return progress, state.CharacterStats{}
	},
}
