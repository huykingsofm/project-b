package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// SkillEntityAppeared says a skill put a thing in the world (entity.SkillEntity): all of it, with
// what it holds of its skill.
type SkillEntityAppeared struct {
	Entity     state.EntityView
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (SkillEntityAppeared) ID() ID { return SkillEntityAppearedID }

// Audience is whoever sees a part of the thing.
func (event SkillEntityAppeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}

// SkillEntityDisappeared says a thing of a skill is gone: it came to its end, or its skill ended
// it.
type SkillEntityDisappeared struct {
	EntityID   state.EntityID
	At         state.Vec        // where it was
	Footprint  state.Footprint  // what the entity covered
	Visibility state.Visibility // who is told of the entity
}

func (SkillEntityDisappeared) ID() ID { return SkillEntityDisappearedID }

// Audience is whoever saw a part of the thing.
func (event SkillEntityDisappeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
