package state

// SkillID names a kind of skill, the same for every skill of the kind and different for every
// kind. 0 is none. The register of the kinds, with their numbers, is in package action.
type SkillID uint32

// Skill is a skill that a character owns: its kind, and the first tick at which it can be used
// again (0 for at once); outside a zonelayer the tick is the milliseconds that are left (the
// zonelayer/Character Leave and Arrive). What a skill does, and its numbers, are the business of
// the package that defines it (package action), which the state knows nothing of (R1): a
// character holds only what is its own of a skill. A value (R13).
type Skill struct {
	ID          SkillID
	ReadyAtTick uint64
}
