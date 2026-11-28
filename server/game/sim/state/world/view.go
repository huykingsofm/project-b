package world

import "github.com/huykingsofm/project-b/server/game/sim/state"

// ItemStackView is a stack of items that a viewer holds.
type ItemStackView struct {
	ItemID state.ItemID
	Count  uint32
}

// WorldView is what a viewer is told of the world: the items that its own character holds, and
// nothing of what another character holds.
type WorldView struct {
	Items []ItemStackView
}
