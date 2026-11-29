package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// AttackStarted says an entity started to attack another, and which way it looks now, whether the
// attack hit, and whether it began the cooldown of the attack. It is told when the attack is taken,
// before the damage lands, and also when it misses: whoever can see the one that attacks, or the
// one that is attacked, sees it start.
type AttackStarted struct {
	AttackerID  state.EntityID
	TargetID    state.EntityID
	Facing      state.Facing // of the attacker
	AttackerPos state.Vec
	TargetPos   state.Vec
	Radius      int32 // of the attacker
	Hit         bool  // the target was in range, so the attack hits
	Cooldown    bool  // the attack began the cooldown of the attack of the attacker
}

func (AttackStarted) ID() ID { return AttackStartedID }

// Audience is whoever can see any part of the attacker or of the target.
func (e AttackStarted) Audience() state.Audience {
	return state.AudienceInSightOf(state.RectCovering(e.AttackerPos, e.TargetPos).Grown(e.Radius))
}
