package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityEnteredSight says an entity that is seen only by the ones in sight is now where the sight
// of the owners reaches it, and did not before: it tells the whole entity. It is told after the
// EntityMoved that brought the entity there. An owner is a group whose characters share their
// sight, or a character that sees by itself.
type EntityEnteredSight struct {
	Entity state.EntityView
	Owners []state.SightOwner
}

func (EntityEnteredSight) ID() ID { return EntityEnteredSightID }

// Audience is the owners whose sight newly reaches the entity.
func (event EntityEnteredSight) Audience() state.Audience {
	return state.AudienceSightOwners(event.Owners...)
}

// EntityLeftSight says an entity that is seen only by the ones in sight is out of the sight of the
// owners, which reached it before: the ones that see by them take it off their screen.
type EntityLeftSight struct {
	EntityID state.EntityID
	Owners   []state.SightOwner
}

func (EntityLeftSight) ID() ID { return EntityLeftSightID }

// Audience is the owners whose sight no longer reaches the entity.
func (event EntityLeftSight) Audience() state.Audience {
	return state.AudienceSightOwners(event.Owners...)
}
