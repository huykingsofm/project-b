package state

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Skills is the skills that a character owns, one of each kind at most, in the order they were
// given.
type Skills []Skill

// DecodeSkills reads what Skills.Encode wrote, with the decoder for the kind of each skill. It
// returns an error for bytes that are cut or that name a kind of skill that the decoder refuses.
func DecodeSkills(r *binary.Reader, decoder SkillDecoder) (Skills, error) {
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
		id := r.Uint[SkillID]()
		if err := r.Err(); err != nil {
			return nil, err
		}
		skill, err := decoder.DecodeSkill(id, r)
		if err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	return skills, nil
}

// Clone returns a list that shares nothing with this one.
func (s Skills) Clone() Skills {
	if s == nil {
		return nil
	}
	cloned := make(Skills, len(s))
	for i, skill := range s {
		cloned[i] = skill.Clone()
	}
	return cloned
}

// ByID returns the skill of the kind, and false when the character does not own one.
func (s Skills) ByID(id SkillID) (Skill, bool) {
	for _, skill := range s {
		if skill.ID() == id {
			return skill, true
		}
	}
	return nil, false
}

// Replaced returns the list with the skill of the same kind as replacement taken out and
// replacement put in its place; the list is the same when it has no skill of the kind.
func (s Skills) Replaced(replacement Skill) Skills {
	at := slices.IndexFunc(s, func(owned Skill) bool { return owned.ID() == replacement.ID() })
	if at < 0 {
		return s
	}
	replaced := slices.Clone(s)
	replaced[at] = replacement
	return replaced
}

// Encode writes the skills, each as its kind and then its fields.
func (s Skills) Encode(w *binary.Writer) {
	w.Uvarint(uint64(len(s)))
	for _, skill := range s {
		w.Uvarint(uint64(skill.ID()))
		skill.Encode(w)
	}
}

// Hash adds the skills to the hash, each as its kind and then its fields.
func (s Skills) Hash(h *sim.Hasher) {
	h.U64(uint64(len(s)))
	for _, skill := range s {
		h.U64(uint64(skill.ID()))
		skill.Hash(h)
	}
}
