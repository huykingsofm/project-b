package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityMoved says an entity went from a position through the positions of a path, the last of
// which is where it is, in one tick, and which way it looks now. A path of one position is a
// straight step; one of more is a step that went round a point of its way.
type EntityMoved struct {
	EntityID   state.EntityID
	From       state.Vec
	Path       state.Path
	Facing     state.Facing     // the way it looks now
	Visibility state.Visibility // who is told of the entity
}

func (EntityMoved) ID() ID { return EntityMovedID }

// Audience is whoever sees the entity where it was or where it is.
func (event EntityMoved) Audience() state.Audience {
	if len(event.Path) == 0 {
		return state.AudienceSeenBy(event.Visibility, event.From)
	}
	return state.AudienceSeenBy(event.Visibility, event.From, event.Path[len(event.Path)-1])
}
