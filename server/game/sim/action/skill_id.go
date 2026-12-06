package action

import "github.com/huykingsofm/project-b/server/game/sim/state"

// The kinds of skill: the register of what a character can own. The numbers count up from 1 and 0
// is no skill. A new kind takes the next number, at the end of the list, and a number is never
// changed or reused, because checkpoints and the event log write it.
const (
	// NormalAttackSkillID is hitting one character within reach.
	NormalAttackSkillID state.SkillID = iota + 1
	// MagicFocusSkillID is a passive skill: what it does is the modifiers of the item that taught
	// it.
	MagicFocusSkillID
	// DragonFlightSkillID is dragons thrown at a point after a charge, which go through what they
	// hit.
	DragonFlightSkillID
)
