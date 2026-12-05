package state

import "slices"

// EntityView is what a viewer is told of one entity of a zonelayer, in a state and in the event of
// an entity that comes into a cell. Which of the fields beyond the first four mean something
// depends on the kind of the entity.
type EntityView struct {
	ID     EntityID
	Kind   KindID
	Pos    Vec
	Radius int32

	// of the body of a character
	Facing      Facing
	CharacterID CharacterID
	Name        string
	Health      int32
	Energy      int32
	Stats       CharacterStats // the public ones only; the others are 0
	Species     Species
	Skills      Skills
	Group       GroupID // 0 when the character is in no group
	// SharesSight is true when the group of the character shares its sight
	SharesSight bool
	// Look is the kinds of item that it wears that everyone is told of, 0 for an empty slot
	Look Look

	// of an item on the ground
	ItemID ItemID
	Count  uint32

	// of a static entity: what it is made of
	Static StaticSpec

	// of a projectile: how it flies
	Flight ProjectileFlight
}

// Look is the kinds of item that a character wears in the slots that change its look, in order, 0
// for an empty slot: what everyone who sees it is told of.
type Look []ItemID

// Clone returns a look that shares nothing with this one.
func (look Look) Clone() Look { return slices.Clone(look) }
