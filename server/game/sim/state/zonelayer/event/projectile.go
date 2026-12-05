package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ProjectileAppeared says a projectile was thrown: where it is, how far it hits a body from its
// middle, and how it flies.
type ProjectileAppeared struct {
	EntityID   state.EntityID
	Pos        state.Vec
	Radius     int32
	Flight     state.ProjectileFlight
	Visibility state.Visibility // who is told of the entity
}

func (ProjectileAppeared) ID() ID { return ProjectileAppearedID }

// Audience is whoever can see the place where the projectile is.
func (event ProjectileAppeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Pos)
}

// ProjectileDisappeared says a projectile is gone, at the end of its range.
type ProjectileDisappeared struct {
	EntityID   state.EntityID
	At         state.Vec
	Visibility state.Visibility // who is told of the entity
}

func (ProjectileDisappeared) ID() ID { return ProjectileDisappearedID }

// Audience is whoever can see the place where the projectile was.
func (event ProjectileDisappeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.At)
}
