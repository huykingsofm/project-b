package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CharacterProgress is how far a character has come, which grows as it plays and which a stat does
// not say: the spiritual qi and the experience, which are numbers that the game adds up, and the
// cultivation (a major realm and a minor one in it) and the level that they raise. What raises them
// is not here. A value (R13).
type CharacterProgress struct {
	SpiritualQi uint32
	MajorRealm  uint8
	MinorRealm  uint8
	Experience  uint32
	Level       uint32
}

// DecodeCharacterProgress reads what Encode wrote.
func DecodeCharacterProgress(reader *binary.Reader) (CharacterProgress, error) {
	progress := CharacterProgress{
		SpiritualQi: reader.Uint[uint32](),
		MajorRealm:  reader.Uint[uint8](),
		MinorRealm:  reader.Uint[uint8](),
		Experience:  reader.Uint[uint32](),
		Level:       reader.Uint[uint32](),
	}
	return progress, reader.Err()
}

// Encode writes the progress.
func (characterProgress CharacterProgress) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(characterProgress.SpiritualQi))
	writer.Uvarint(uint64(characterProgress.MajorRealm))
	writer.Uvarint(uint64(characterProgress.MinorRealm))
	writer.Uvarint(uint64(characterProgress.Experience))
	writer.Uvarint(uint64(characterProgress.Level))
}

// Hash works the progress into the hash of a state.
func (characterProgress CharacterProgress) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(characterProgress.SpiritualQi))
	hasher.U64(uint64(characterProgress.MajorRealm))
	hasher.U64(uint64(characterProgress.MinorRealm))
	hasher.U64(uint64(characterProgress.Experience))
	hasher.U64(uint64(characterProgress.Level))
}
