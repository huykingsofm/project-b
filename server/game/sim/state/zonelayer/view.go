package zonelayer

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityView is what a viewer is told of one entity of a zonelayer. Which of the fields beyond the
// first four mean something depends on the kind of the entity.
type EntityView struct {
	ID     state.EntityID
	Kind   state.KindID
	Pos    state.Vec
	Radius int32

	// of the body of a character
	Facing      state.Facing
	CharacterID state.CharacterID
	Name        string
	Health      int32
	MaxHealth   int32
	Speed       int32 // of the character: how far it goes in a tick, in units

	// of an item on the ground
	ItemID state.ItemID
	Count  uint32

	// of a static entity: its type, its size and the cells that it blocks
	StaticType state.StaticTypeID
	Width      uint16
	Height     uint16
	Collision  []state.CellOffset
}

// ZoneLayerView is what a viewer is told of a zonelayer: the entities in it, and which of them is
// its own body when it holds a character that is there. It is a value that shares nothing with the
// state it was made from.
type ZoneLayerView struct {
	ZoneID            sim.StateID
	ViewerCharacterID state.CharacterID // 0 when the viewer holds no character in the zonelayer
	ViewerEntityID    state.EntityID
	Entities          []EntityView
}
