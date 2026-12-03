package state

import (
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CharacterStats are the numbers that a character fights by: how much health it has at most, the
// attack that its skills scale, and the defense that takes away from what hits it. Each character
// has its own. A value (R13).
type CharacterStats struct {
	MaxHealth int32
	Attack    int32
	Defense   int32
}

// DecodeCharacterStats reads what Encode wrote.
func DecodeCharacterStats(reader *binary.Reader) (CharacterStats, error) {
	stats := CharacterStats{
		MaxHealth: reader.Int[int32](), Attack: reader.Int[int32](), Defense: reader.Int[int32](),
	}
	return stats, reader.Err()
}

// Encode writes the stats.
func (characterStats CharacterStats) Encode(writer *binary.Writer) {
	writer.Varint(int64(characterStats.MaxHealth))
	writer.Varint(int64(characterStats.Attack))
	writer.Varint(int64(characterStats.Defense))
}
