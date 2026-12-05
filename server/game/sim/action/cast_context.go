package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CastContext is what a skill is told when a character casts it: who casts it, and on what: a
// character (TargetCharacterID), or a point (TargetPoint) for a skill that is aimed at a place. A
// skill makes the actions that it needs of it, and reads the target it is for.
type CastContext struct {
	CasterID          state.CharacterID
	TargetCharacterID state.CharacterID
	TargetPoint       state.Vec
}
