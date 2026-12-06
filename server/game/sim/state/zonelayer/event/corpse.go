package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CorpseAppeared says a corpse of a kind now lies at a position.
type CorpseAppeared struct {
	EntityID   state.EntityID
	Kind       state.KindID
	Pos        state.Vec
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (CorpseAppeared) ID() ID { return CorpseAppearedID }

// Audience is whoever can see the place where the corpse lies.
func (event CorpseAppeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}

// CorpseDisappeared says a corpse is gone from where it lay.
type CorpseDisappeared struct {
	EntityID   state.EntityID
	At         state.Vec
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (CorpseDisappeared) ID() ID { return CorpseDisappearedID }

// Audience is whoever can see the place where the corpse lay.
func (event CorpseDisappeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
