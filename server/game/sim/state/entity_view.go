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
	Stamina     int32 // in units
	Gait        Gait
	Stats       CharacterStats // the public ones only; the others are 0
	Species     Species
	// Form is the form of its species that it is in
	Form   FormID
	Skills Skills
	Group  GroupID // 0 when the character is in no group
	// SharesSight is true when the group of the character shares its sight
	SharesSight bool
	// LookID is the look that its player chose (of a townsfolk, its look of the townsfolk), 0
	// for none; MajorRealm its major realm: what it
	// looks like is the two together
	LookID     LookID
	MajorRealm uint8
	// WeaponItemID is the kind of the weapon that it wears, which everyone is told of, 0 for none
	WeaponItemID ItemID
	// Activities are what it does now that lasts, in the order they started
	Activities ActivityViews

	// of an item on the ground
	ItemID ItemID
	Count  uint32

	// of a static entity: what it is made of
	Static StaticSpec

	// of a thing of a skill: the skill, the body of its caster (0 when it is gone) and what it
	// holds of the skill
	SkillID           SkillID
	CasterEntityID    EntityID
	SkillEntityDetail SkillEntityDetail
	// how many milliseconds ago the thing of a skill was put in the world, at the tick of the view:
	// its clients work out from it what changes by time alone
	SkillEntityMilliseconds uint64
}

// LookID is a look that a player chooses for its character when it is made, by its place from 1 in
// the looks of the configuration of the world (`player.looks`), or the look of a townsfolk, by its
// place from 1 in `townsfolk.looks`; 0 is none.
type LookID uint32
