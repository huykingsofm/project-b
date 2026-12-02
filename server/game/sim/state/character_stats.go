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
func DecodeCharacterStats(r *binary.Reader) (CharacterStats, error) {
	stats := CharacterStats{
		MaxHealth: r.Int[int32](), Attack: r.Int[int32](), Defense: r.Int[int32](),
	}
	return stats, r.Err()
}

// Encode writes the stats.
func (s CharacterStats) Encode(w *binary.Writer) {
	w.Varint(int64(s.MaxHealth))
	w.Varint(int64(s.Attack))
	w.Varint(int64(s.Defense))
}
