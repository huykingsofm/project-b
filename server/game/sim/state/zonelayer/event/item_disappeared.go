package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ItemDisappeared says an item is no longer on the ground: it was picked up.
type ItemDisappeared struct {
	EntityID   state.EntityID
	At         state.Vec        // where the item lay
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (ItemDisappeared) ID() ID { return ItemDisappearedID }

// Audience is whoever could see the place where the item lay.
func (event ItemDisappeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
