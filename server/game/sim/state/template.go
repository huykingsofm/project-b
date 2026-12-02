package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerID names a spawner of a zonelayer, from 1: the number that the zonelayer counts for
// itself. 0 is none.
type SpawnerID uint32

// CharacterTemplate is what a character that the world makes, and not a person that joins, is made
// from: the monster of a spawner. It is a value (R13) that goes in the message that asks the world
// for the character.
type CharacterTemplate struct {
	Species Species
	Name    string
	// MaxHealth is the health that the character has when it is made, SpeedPerSecond how far it
	// goes in a second, Radius how far its body reaches, and Sight how far it sees, in units
	MaxHealth      int32
	SpeedPerSecond int32
	Radius         int32
	Sight          int32
	// CorpseTicks is how many ticks its corpse lies where it died, 0 for none
	CorpseTicks uint32
	// Auto is what it does by itself; its home is the place where it is made
	Auto AutoMode
}

// DecodeCharacterTemplate reads what Encode wrote.
func DecodeCharacterTemplate(r *binary.Reader, version codec.Version) (CharacterTemplate, error) {
	t := CharacterTemplate{
		Species:        Species(r.Uint[uint8]()),
		Name:           r.String(),
		MaxHealth:      r.Int[int32](),
		SpeedPerSecond: r.Int[int32](),
		Radius:         r.Int[int32](),
		Sight:          r.Int[int32](),
		CorpseTicks:    r.Uint[uint32](),
	}
	auto, err := DecodeAutoMode(r, version)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Auto = auto
	return t, r.Err()
}

// Encode writes the template.
func (t CharacterTemplate) Encode(w *binary.Writer) {
	w.Uvarint(uint64(t.Species))
	w.String(t.Name)
	w.Varint(int64(t.MaxHealth))
	w.Varint(int64(t.SpeedPerSecond))
	w.Varint(int64(t.Radius))
	w.Varint(int64(t.Sight))
	w.Uvarint(uint64(t.CorpseTicks))
	t.Auto.Encode(w)
}
