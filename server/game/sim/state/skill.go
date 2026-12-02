package state

import (
	"slices"

	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// The kinds of skill. A new kind is added at the end of the list, and a number is never changed or
// reused, because checkpoints and the event log write it.
const (
	// NormalAttackSkillID is hitting one character within reach.
	NormalAttackSkillID SkillID = iota + 1
)

// BasisPointsPerWhole is how many basis points make a whole: a scale of 10,000 is 100 percent, so
// a scale has two decimals of a percent and is a whole number.
const BasisPointsPerWhole int32 = 10_000

// maxDamage is the most damage that one skill deals, so that a damage always fits a health.
const maxDamage int32 = 1<<31 - 1

// SkillID names a kind of skill. 0 is none.
type SkillID uint32

// Skill is a skill that a character owns, with the numbers that it has for this character: how
// far it reaches, in units, from the middle of the caster to the nearest unit of the body of the
// target, and how much of the attack of the caster it deals, in basis points. A character can use
// a skill only when it owns it. A value (R13).
type Skill struct {
	ID                     SkillID
	RangeUnits             int32
	DamageScaleBasisPoints int32
}

// DecodeSkill reads what Encode wrote.
func DecodeSkill(r *binary.Reader) (Skill, error) {
	skill := Skill{
		ID: r.Uint[SkillID](), RangeUnits: r.Int[int32](), DamageScaleBasisPoints: r.Int[int32](),
	}
	return skill, r.Err()
}

// Encode writes the skill.
func (s Skill) Encode(w *binary.Writer) {
	w.Uvarint(uint64(s.ID))
	w.Varint(int64(s.RangeUnits))
	w.Varint(int64(s.DamageScaleBasisPoints))
}

// Skills is the skills that a character owns, one of each kind at most, in the order they were
// given.
type Skills []Skill

// DecodeSkills reads what Skills.Encode wrote.
func DecodeSkills(r *binary.Reader, _ codec.Version) (Skills, error) {
	count := r.Uvarint()
	if err := r.Err(); err != nil {
		return nil, err
	}
	if count > uint64(r.Left()) {
		return nil, binary.ErrShort
	}
	if count == 0 {
		return nil, nil
	}
	skills := make(Skills, 0, count)
	for range count {
		skill, err := DecodeSkill(r)
		if err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	return skills, nil
}

// Clone returns a list that shares nothing with this one.
func (s Skills) Clone() Skills { return slices.Clone(s) }

// ByID returns the skill of the kind, and false when the character does not own one.
func (s Skills) ByID(id SkillID) (Skill, bool) {
	for _, skill := range s {
		if skill.ID == id {
			return skill, true
		}
	}
	return Skill{}, false
}

// Encode writes the skills.
func (s Skills) Encode(w *binary.Writer) {
	w.Uvarint(uint64(len(s)))
	for _, skill := range s {
		skill.Encode(w)
	}
}

// DamageOf is how much damage a skill deals: the attack of the caster times the scale of the
// skill, less the defense of the target, and never less than 0. The product is worked out whole
// and divided by BasisPointsPerWhole, which drops what is left.
func DamageOf(attack, damageScaleBasisPoints, defense int32) int32 {
	scaled := int64(attack) * int64(damageScaleBasisPoints) / int64(BasisPointsPerWhole)
	return int32(max(0, min(scaled-int64(defense), int64(maxDamage))))
}
