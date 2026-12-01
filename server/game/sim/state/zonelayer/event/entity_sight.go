package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityEnteredSight says an entity that is seen only by the ones in sight is now where the sight
// of the viewers reaches it, and did not before: it tells the whole entity. It is told after the
// EntityMoved that brought the entity there.
type EntityEnteredSight struct {
	Entity  state.EntityView
	Viewers []state.CharacterID
}

func (EntityEnteredSight) ID() ID { return EntityEnteredSightID }

// Audience is the characters that newly see the entity.
func (e EntityEnteredSight) Audience() state.Audience {
	return state.AudienceCharacters(e.Viewers...)
}

// EntityLeftSight says an entity that is seen only by the ones in sight is out of the sight of the
// viewers, which reached it before: they take it off their screen.
type EntityLeftSight struct {
	EntityID state.EntityID
	Viewers  []state.CharacterID
}

func (EntityLeftSight) ID() ID { return EntityLeftSightID }

// Audience is the characters that no longer see the entity.
func (e EntityLeftSight) Audience() state.Audience { return state.AudienceCharacters(e.Viewers...) }
