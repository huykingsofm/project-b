package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ItemDisappeared says an item is no longer on the ground: it was picked up, or its time was up.
type ItemDisappeared struct {
	EntityID state.EntityID
	At       state.Vec // where the item lay
	// PickedBy is the entity of the character that picked it up, which the clients show it fly
	// into; 0 for an item whose time was up
	PickedBy   state.EntityID
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (ItemDisappeared) ID() ID { return ItemDisappearedID }

// Audience is whoever could see the place where the item lay.
func (event ItemDisappeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
