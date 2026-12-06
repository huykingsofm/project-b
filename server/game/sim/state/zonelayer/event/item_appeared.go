package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ItemAppeared says an item is now lying on the ground at a position.
type ItemAppeared struct {
	EntityID state.EntityID
	ItemID   state.ItemID
	Count    uint32
	Pos      state.Vec
	// From is where the item fell from, Pos for an item put down where it lies
	From       state.Vec
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (ItemAppeared) ID() ID { return ItemAppearedID }

// Audience is whoever can see the place where the item lies.
func (event ItemAppeared) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
