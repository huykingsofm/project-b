package state

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ModifierID names a modifier of a character, counted by the character and never given again.
// 0 is none.
type ModifierID uint64

// ModifierKind is how a modifier changes its stat: by a flat amount, or by a share of it in basis
// points (10,000 is the whole). A new kind is added at the end, and a number is never changed.
type ModifierKind uint8

const (
	FlatModifierKind ModifierKind = iota + 1
	BasisPointsModifierKind
)

// ModifierAudience is who is told that a modifier was added or removed: the character, the
// characters of its group with it, or everyone who sees it. A new audience is added at the end,
// and a number is never changed.
type ModifierAudience uint8

const (
	OwnModifierAudience ModifierAudience = iota + 1
	GroupModifierAudience
	PublicModifierAudience
)

// Modifier changes one stat of a character for as long as the character has it. A value (R13).
//
// Source is the stack that made it (an item that is worn, an item whose skill is learned), 0 for
// none: everything a stack made is removed with it. ExpiresAtTick is the tick of the zonelayer
// that holds the character at which it ends, 0 for never; while the character is outside a
// zonelayer it is the milliseconds that are left (Character.Leave).
type Modifier struct {
	ID            ModifierID
	Source        InventoryItemID
	Stat          StatSet // one stat, not the visibility
	Amount        int32
	Kind          ModifierKind
	ExpiresAtTick uint64
	Audience      ModifierAudience
}

// DecodeModifier reads what Modifier.Encode wrote.
func DecodeModifier(reader *binary.Reader) Modifier {
	return Modifier{
		ID:            reader.Uint[ModifierID](),
		Source:        reader.Uint[InventoryItemID](),
		Stat:          reader.Uint[StatSet](),
		Amount:        reader.Int[int32](),
		Kind:          ModifierKind(reader.Uint8()),
		ExpiresAtTick: reader.Uvarint(),
		Audience:      ModifierAudience(reader.Uint8()),
	}
}

// Encode writes the modifier.
func (modifier Modifier) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(modifier.ID))
	writer.Uvarint(uint64(modifier.Source))
	writer.Uvarint(uint64(modifier.Stat))
	writer.Varint(int64(modifier.Amount))
	writer.Uint8(uint8(modifier.Kind))
	writer.Uvarint(modifier.ExpiresAtTick)
	writer.Uint8(uint8(modifier.Audience))
}

// Hash works the modifier into a hash, in the order that Encode writes it.
func (modifier Modifier) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(modifier.ID))
	hasher.U64(uint64(modifier.Source))
	hasher.U64(uint64(modifier.Stat))
	hasher.U64(uint64(uint32(modifier.Amount)))
	hasher.U64(uint64(modifier.Kind))
	hasher.U64(modifier.ExpiresAtTick)
	hasher.U64(uint64(modifier.Audience))
}

// HasEndedAt says whether the modifier has ended by the tick: it ends at its tick, and one that
// never ends has not.
func (modifier Modifier) HasEndedAt(tick uint64) bool {
	return modifier.ExpiresAtTick != 0 && modifier.ExpiresAtTick <= tick
}

// basisPointsWhole is the whole of a share in basis points.
const basisPointsWhole = 10_000

// Modified returns the stats with the modifiers that have not ended by the tick: each stat, plus
// its flat amounts, times one plus its shares, rounded down and held from 0 to the largest int32.
// The stats themselves are not changed: these are what the rules read.
func (characterStats CharacterStats) Modified(modifiers []Modifier, tick uint64) CharacterStats {
	if len(modifiers) == 0 {
		return characterStats
	}
	var flat, shares [statNumberCount]int64
	for _, modifier := range modifiers {
		index, isNumber := statNumberIndexOf(modifier.Stat)
		if !isNumber || modifier.HasEndedAt(tick) {
			continue
		}
		switch modifier.Kind {
		case FlatModifierKind:
			flat[index] += int64(modifier.Amount)
		case BasisPointsModifierKind:
			shares[index] += int64(modifier.Amount)
		}
	}
	modified := characterStats
	for index, number := range modified.numbers() {
		value := (int64(*number) + flat[index]) * (basisPointsWhole + shares[index])
		value = floorDivide(value, basisPointsWhole)
		*number = int32(min(max(value, 0), int64(maxInt32)))
	}
	return modified
}

const maxInt32 = 1<<31 - 1

// floorDivide divides and rounds down, also below 0.
func floorDivide(dividend, divisor int64) int64 {
	quotient := dividend / divisor
	if dividend%divisor != 0 && (dividend < 0) != (divisor < 0) {
		quotient--
	}
	return quotient
}
