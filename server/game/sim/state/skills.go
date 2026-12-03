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
func DecodeSkills(reader *binary.Reader, decoder SkillDecoder) (Skills, error) {
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if count > uint64(reader.Left()) {
		return nil, binary.ErrShort
	}
	if count == 0 {
		return nil, nil
	}
	skills := make(Skills, 0, count)
	for range count {
		id := reader.Uint[SkillID]()
		if err := reader.Err(); err != nil {
			return nil, err
		}
		skill, err := decoder.DecodeSkill(id, reader)
		if err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	return skills, nil
}

// Clone returns a list that shares nothing with this one.
func (skills Skills) Clone() Skills {
	if skills == nil {
		return nil
	}
	cloned := make(Skills, len(skills))
	for index, skill := range skills {
		cloned[index] = skill.Clone()
	}
	return cloned
}

// ByID returns the skill of the kind, and false when the character does not own one.
func (skills Skills) ByID(id SkillID) (Skill, bool) {
	for _, skill := range skills {
		if skill.ID() == id {
			return skill, true
		}
	}
	return nil, false
}

// Replaced returns the list with the skill of the same kind as replacement taken out and
// replacement put in its place; the list is the same when it has no skill of the kind.
func (skills Skills) Replaced(replacement Skill) Skills {
	at := slices.IndexFunc(skills, func(owned Skill) bool { return owned.ID() == replacement.ID() })
	if at < 0 {
		return skills
	}
	replaced := slices.Clone(skills)
	replaced[at] = replacement
	return replaced
}

// Encode writes the skills, each as its kind and then its fields.
func (skills Skills) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(len(skills)))
	for _, skill := range skills {
		writer.Uvarint(uint64(skill.ID()))
		skill.Encode(writer)
	}
}

// Hash adds the skills to the hash, each as its kind and then its fields.
func (skills Skills) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(len(skills)))
	for _, skill := range skills {
		hasher.U64(uint64(skill.ID()))
		skill.Hash(hasher)
	}
}
