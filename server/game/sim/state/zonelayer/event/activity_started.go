package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ActivityStarted says that a character started something that lasts (a walk, the charge of a
// skill, a channel): the activity with the number that it was given, the way the body looks now,
// and how many milliseconds are left until it ends by itself (0 for none). Whoever sees the body
// sees it start.
type ActivityStarted struct {
	EntityID     state.EntityID
	Number       uint64
	Activity     state.Activity
	Facing       state.Facing
	Milliseconds uint64
	Footprint    state.Footprint // what the body covers
	Visibility   state.Visibility
}

func (ActivityStarted) ID() ID { return ActivityStartedID }

// Audience is whoever sees the body.
func (event ActivityStarted) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
