package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CastContext is what a skill is told when a character casts it: who casts it and on whom. A skill
// makes the actions that it needs of it.
type CastContext struct {
	CasterID state.CharacterID
	TargetID state.CharacterID
}
