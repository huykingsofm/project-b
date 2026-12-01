package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// StaticEntityAppeared says a static entity now stands on the map: what it is made of, and where.
type StaticEntityAppeared struct {
	EntityID state.EntityID
	Spec     state.StaticSpec
}

func (StaticEntityAppeared) ID() ID { return StaticEntityAppearedID }

// Audience is whoever sees the origin of the entity.
func (e StaticEntityAppeared) Audience() state.Audience {
	return state.AudienceSeenBy(e.Spec.Visibility, e.Spec.Origin)
}

// StaticEntityChanged says the cells that a static entity blocks are now these.
type StaticEntityChanged struct {
	EntityID state.EntityID
	Spec     state.StaticSpec
}

func (StaticEntityChanged) ID() ID { return StaticEntityChangedID }

// Audience is whoever sees the origin of the entity.
func (e StaticEntityChanged) Audience() state.Audience {
	return state.AudienceSeenBy(e.Spec.Visibility, e.Spec.Origin)
}

// StaticEntityRemoved says a static entity is no longer on the map.
type StaticEntityRemoved struct {
	EntityID state.EntityID
	Box      state.Rect // where it stood
	// Visibility is the one that the entity had
	Visibility state.Visibility
}

func (StaticEntityRemoved) ID() ID { return StaticEntityRemovedID }

// Audience is whoever could see the origin of the place where it stood.
func (e StaticEntityRemoved) Audience() state.Audience {
	return state.AudienceSeenBy(e.Visibility, e.Box.Min)
}
