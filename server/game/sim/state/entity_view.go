package state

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

	// of an item on the ground
	ItemID ItemID
	Count  uint32

	// of a static entity: what it is made of
	Static StaticSpec
}
