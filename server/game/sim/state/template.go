package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CharacterTemplate is what a character that the world makes is made from: a person that joins,
// or the monster of a spawner. It goes in the message that asks the world for the character, and
// has a Clone because it holds a list of skills (R13).
type CharacterTemplate struct {
	Species Species
	Name    string
	// Stats are the numbers that it fights by, and it has all its health when it is made; Skills
	// are the skills that it owns when it is made
	Stats  CharacterStats
	Skills Skills
	// SpeedPerSecond is how far it goes in a second, Radius how far its body reaches, and Sight
	// how far it sees, in units
	SpeedPerSecond int32
	Radius         int32
	Sight          int32
	// Visibility is who is told of its body, wherever they are: everyone, or the ones that see it
	Visibility Visibility
	// CorpseTicks is how many ticks its corpse lies where it died, 0 for none
	CorpseTicks uint32
	// Auto is what it does by itself; its home is the place where it is made
	Auto AutoMode
}

// DecodeCharacterTemplate reads what Encode wrote, with the decoder for the skills in it.
func DecodeCharacterTemplate(
	reader *binary.Reader, version codec.Version, skillDecoder SkillDecoder,
) (CharacterTemplate, error) {
	t := CharacterTemplate{Species: Species(reader.Uint[uint8]()), Name: reader.String()}
	stats, err := DecodeCharacterStats(reader)
	if err != nil {
		return CharacterTemplate{}, err
	}
	skills, err := DecodeSkills(reader, skillDecoder)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Stats, t.Skills = stats, skills
	t.SpeedPerSecond, t.Radius, t.Sight = reader.Int[int32](), reader.Int[int32](),
		reader.Int[int32]()
	t.Visibility = Visibility(reader.Uint8())
	t.CorpseTicks = reader.Uint[uint32]()
	auto, err := DecodeAutoMode(reader, version)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Auto = auto
	return t, reader.Err()
}

// Clone returns a template that shares nothing with this one.
func (t CharacterTemplate) Clone() CharacterTemplate {
	t.Skills = t.Skills.Clone()
	return t
}

// Encode writes the template.
func (t CharacterTemplate) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(t.Species))
	writer.String(t.Name)
	t.Stats.Encode(writer)
	t.Skills.Encode(writer)
	writer.Varint(int64(t.SpeedPerSecond))
	writer.Varint(int64(t.Radius))
	writer.Varint(int64(t.Sight))
	writer.Uint8(uint8(t.Visibility))
	writer.Uvarint(uint64(t.CorpseTicks))
	t.Auto.Encode(writer)
}
