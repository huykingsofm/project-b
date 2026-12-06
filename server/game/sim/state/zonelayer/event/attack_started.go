package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// AttackStarted says an entity started to attack another, and which way it looks now, and whether
// the attack hit (the cooldown that a hit begins is CharacterSkillCooldownStarted). It is told
// when the attack is taken, before the damage lands, and also when it misses: whoever can see the
// one that attacks, or the one that is attacked, sees it start.
type AttackStarted struct {
	AttackerID state.EntityID
	TargetID   state.EntityID
	Facing     state.Facing // of the attacker
	// Footprint is what the attacker and the target cover: whoever sees a part of either is told
	Footprint state.Footprint
	Hit       bool // the target was in range, so the attack hits
	// Visibility is the one of the two entities that more of the others see
	Visibility state.Visibility
}

func (AttackStarted) ID() ID { return AttackStartedID }

// Audience is whoever sees the attacker or the target.
func (event AttackStarted) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
