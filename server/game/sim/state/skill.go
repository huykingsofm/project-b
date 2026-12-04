package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SkillID names a kind of skill, the same for every skill of the kind and different for every
// kind. 0 is none. The register of the kinds, with their numbers, is in package action.
type SkillID uint32

// Skill is what a state needs of a skill that a character owns: to copy it, to write it and to hash
// it. What a skill does is the business of the package that defines it (package action), which
// the state knows nothing of (R1); a skill is a value (R13) and what it remembers, such as when it
// is ready again, is in it.
type Skill interface {
	ID() SkillID
	// Castable reports whether a character casts the skill: false for one that works only by being
	// owned (a passive skill)
	Castable() bool
	// ReadyAtTick is the first tick at which the skill can be used again, 0 for at once; outside a
	// zonelayer it is the milliseconds that are left (the zonelayer/Character Leave and Arrive)
	ReadyAtTick() uint64
	// WithReadyAtTick is the skill ready again at the tick.
	WithReadyAtTick(tick uint64) Skill
	Clone() Skill
	// Encode writes the fields of the skill, not its ID: Skills.Encode writes the ID first.
	Encode(w *binary.Writer)
	Hash(h *sim.Hasher)
}

// SkillDecoder reads the skill of the kind that the number names. It is given by the one that
// decodes a character, since only it knows the kinds of skill there are.
type SkillDecoder interface {
	DecodeSkill(id SkillID, r *binary.Reader) (Skill, error)
}
