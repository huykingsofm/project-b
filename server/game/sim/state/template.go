package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerID names a spawner of a zonelayer, from 1: the number that the zonelayer counts for
// itself. 0 is none.
type SpawnerID uint32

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
	r *binary.Reader, version codec.Version, skillDecoder SkillDecoder,
) (CharacterTemplate, error) {
	t := CharacterTemplate{Species: Species(r.Uint[uint8]()), Name: r.String()}
	stats, err := DecodeCharacterStats(r)
	if err != nil {
		return CharacterTemplate{}, err
	}
	skills, err := DecodeSkills(r, skillDecoder)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Stats, t.Skills = stats, skills
	t.SpeedPerSecond, t.Radius, t.Sight = r.Int[int32](), r.Int[int32](), r.Int[int32]()
	t.Visibility = Visibility(r.Uint8())
	t.CorpseTicks = r.Uint[uint32]()
	auto, err := DecodeAutoMode(r, version)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Auto = auto
	return t, r.Err()
}

// Clone returns a template that shares nothing with this one.
func (t CharacterTemplate) Clone() CharacterTemplate {
	t.Skills = t.Skills.Clone()
	return t
}

// Encode writes the template.
func (t CharacterTemplate) Encode(w *binary.Writer) {
	w.Uvarint(uint64(t.Species))
	w.String(t.Name)
	t.Stats.Encode(w)
	t.Skills.Encode(w)
	w.Varint(int64(t.SpeedPerSecond))
	w.Varint(int64(t.Radius))
	w.Varint(int64(t.Sight))
	w.Uint8(uint8(t.Visibility))
	w.Uvarint(uint64(t.CorpseTicks))
	t.Auto.Encode(w)
}
