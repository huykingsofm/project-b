package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CharacterProgress is how far a character has come, which grows as it plays and which a stat does
// not say: the spiritual qi and the experience, which are numbers that the game adds up, and the
// cultivation (a major realm and a minor one in it) and the level that they raise. What raises them
// is not here. A value (R13).
//
// The spiritual qi is counted in the units of the points (PointUnits to a point). The potential
// points are what the levels gave and the character has not spent; PotentialSpentPoints is how
// many it spent, and PotentialAdded what they added to each of its stats, so that they can be
// taken back exactly.
type CharacterProgress struct {
	SpiritualQi          uint32
	MajorRealm           uint8
	MinorRealm           uint8
	Experience           uint32
	Level                uint32
	PotentialPoints      uint32
	PotentialSpentPoints uint32
	PotentialAdded       CharacterStats
	// BreakthroughReadyTick is the first tick at which the character can try a breakthrough again,
	// 0 for at once
	BreakthroughReadyTick uint64
}

// DecodeCharacterProgress reads what Encode wrote.
func DecodeCharacterProgress(reader *binary.Reader) (CharacterProgress, error) {
	progress := CharacterProgress{
		SpiritualQi: reader.Uint[uint32](),
		MajorRealm:  reader.Uint[uint8](),
		MinorRealm:  reader.Uint[uint8](),
		Experience:  reader.Uint[uint32](),
		Level:       reader.Uint[uint32](),

		PotentialPoints:      reader.Uint[uint32](),
		PotentialSpentPoints: reader.Uint[uint32](),
	}
	added, err := DecodeCharacterStats(reader)
	if err != nil {
		return CharacterProgress{}, err
	}
	progress.PotentialAdded = added
	progress.BreakthroughReadyTick = reader.Uvarint()
	return progress, reader.Err()
}

// Encode writes the progress.
func (characterProgress CharacterProgress) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(characterProgress.SpiritualQi))
	writer.Uvarint(uint64(characterProgress.MajorRealm))
	writer.Uvarint(uint64(characterProgress.MinorRealm))
	writer.Uvarint(uint64(characterProgress.Experience))
	writer.Uvarint(uint64(characterProgress.Level))
	writer.Uvarint(uint64(characterProgress.PotentialPoints))
	writer.Uvarint(uint64(characterProgress.PotentialSpentPoints))
	characterProgress.PotentialAdded.Encode(writer)
	writer.Uvarint(characterProgress.BreakthroughReadyTick)
}

// Hash works the progress into the hash of a state.
func (characterProgress CharacterProgress) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(characterProgress.SpiritualQi))
	hasher.U64(uint64(characterProgress.MajorRealm))
	hasher.U64(uint64(characterProgress.MinorRealm))
	hasher.U64(uint64(characterProgress.Experience))
	hasher.U64(uint64(characterProgress.Level))
	hasher.U64(uint64(characterProgress.PotentialPoints))
	hasher.U64(uint64(characterProgress.PotentialSpentPoints))
	characterProgress.PotentialAdded.Hash(hasher)
	hasher.U64(characterProgress.BreakthroughReadyTick)
}
