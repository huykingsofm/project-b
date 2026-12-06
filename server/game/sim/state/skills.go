package state

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Skills is the skills that a character owns, one of each kind at most, in the order they were
// given.
type Skills []Skill

// DecodeSkills reads what Skills.Encode wrote. It returns an error for bytes that are cut.
func DecodeSkills(reader *binary.Reader) (Skills, error) {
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
		skills = append(skills, Skill{ID: reader.Uint[SkillID](), ReadyAtTick: reader.Uvarint()})
	}
	return skills, reader.Err()
}

// Clone returns a list that shares nothing with this one.
func (skills Skills) Clone() Skills {
	if skills == nil {
		return nil
	}
	return slices.Clone(skills)
}

// ByID returns the skill of the kind, and false when the character does not own one.
func (skills Skills) ByID(id SkillID) (Skill, bool) {
	for _, skill := range skills {
		if skill.ID == id {
			return skill, true
		}
	}
	return Skill{}, false
}

// Replaced returns the list with the skill of the same kind as replacement taken out and
// replacement put in its place; the list is the same when it has no skill of the kind.
func (skills Skills) Replaced(replacement Skill) Skills {
	at := slices.IndexFunc(skills, func(owned Skill) bool { return owned.ID == replacement.ID })
	if at < 0 {
		return skills
	}
	replaced := slices.Clone(skills)
	replaced[at] = replacement
	return replaced
}

// Encode writes the skills, each as its kind and the tick it is ready again.
func (skills Skills) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(len(skills)))
	for _, skill := range skills {
		writer.Uvarint(uint64(skill.ID))
		writer.Uvarint(skill.ReadyAtTick)
	}
}

// Hash adds the skills to the hash, each as its kind and the tick it is ready again.
func (skills Skills) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(len(skills)))
	for _, skill := range skills {
		hasher.U64(uint64(skill.ID))
		hasher.U64(skill.ReadyAtTick)
	}
}
