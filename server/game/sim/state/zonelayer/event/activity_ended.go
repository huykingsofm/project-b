package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ActivityEnded says that an activity of a character ended, and why: it came to its end, or
// something broke it. What a skill leaves when it ends is told by the skill, not by this.
type ActivityEnded struct {
	EntityID   state.EntityID
	Number     uint64
	Kind       state.ActivityKindID
	Reason     state.ActivityEndReason
	Footprint  state.Footprint // what the body covers
	Visibility state.Visibility
}

func (ActivityEnded) ID() ID { return ActivityEndedID }

// Audience is whoever sees the body.
func (event ActivityEnded) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
