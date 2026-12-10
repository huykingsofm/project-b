package state

import (
	"math/bits"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// StatChange is one stat of a character that went from Before to After. Stat is the bit of the one
// stat.
type StatChange struct {
	Stat   StatSet
	Before int32
	After  int32
}

// CharacterStats are the numbers that a character is by, and that anything can change while it
// plays: how much health it has at most, how hard it hits and how well it holds, how often and how
// much its hits are critical, how well it hits and avoids, how far it goes in a second walking and
// how much faster running, how far it sees, how far its body reaches, who is told of its body, its
// enlightenment and its luck. Each character has its own. A value (R13).
//
// The attack and the defense are of two kinds: the physical ones, of the body, and the magic ones,
// of the spells. The most health and the most energy are the most that the character has of each:
// what it has now is on its body. The rate of a critical hit and its damage are in basis points
// (10,000 is the whole of it). The speed is in units a second; each zonelayer works out how far
// that is in a tick of its own. The sight and the radius are in units, the radius being how far
// the body reaches from its middle.
type CharacterStats struct {
	MaxHealth                 int32
	MaxEnergy                 int32
	PhysicalAttack            int32
	MagicAttack               int32
	PhysicalDefense           int32
	MagicDefense              int32
	CriticalRateBasisPoints   int32
	CriticalDamageBasisPoints int32
	Accuracy                  int32
	Dodge                     int32
	WalkSpeedPerSecond        int32
	SightUnits                int32
	Radius                    int32
	Enlightenment             int32
	Luck                      int32
	// RunSpeedBonusPerSecond is the units a second that a character in the run gait goes faster
	// than WalkSpeedPerSecond
	RunSpeedBonusPerSecond int32
	// MaxStamina is the most stamina that the character has, in units; 0 is a character that has
	// none, which runs with no limit and pays nothing
	MaxStamina int32
	// Visibility is who is told of the body, wherever they are: everyone, or the ones that see it
	Visibility Visibility
}

// DecodeCharacterStats reads what Encode wrote.
func DecodeCharacterStats(reader *binary.Reader) (CharacterStats, error) {
	stats := CharacterStats{
		MaxHealth:                 reader.Int[int32](),
		MaxEnergy:                 reader.Int[int32](),
		PhysicalAttack:            reader.Int[int32](),
		MagicAttack:               reader.Int[int32](),
		PhysicalDefense:           reader.Int[int32](),
		MagicDefense:              reader.Int[int32](),
		CriticalRateBasisPoints:   reader.Int[int32](),
		CriticalDamageBasisPoints: reader.Int[int32](),
		Accuracy:                  reader.Int[int32](),
		Dodge:                     reader.Int[int32](),
		WalkSpeedPerSecond:        reader.Int[int32](),
		SightUnits:                reader.Int[int32](),
		Radius:                    reader.Int[int32](),
		Enlightenment:             reader.Int[int32](),
		Luck:                      reader.Int[int32](),
		RunSpeedBonusPerSecond:    reader.Int[int32](),
		MaxStamina:                reader.Int[int32](),
		Visibility:                Visibility(reader.Uint8()),
	}
	return stats, reader.Err()
}

// Encode writes the stats.
func (characterStats CharacterStats) Encode(writer *binary.Writer) {
	writer.Varint(int64(characterStats.MaxHealth))
	writer.Varint(int64(characterStats.MaxEnergy))
	writer.Varint(int64(characterStats.PhysicalAttack))
	writer.Varint(int64(characterStats.MagicAttack))
	writer.Varint(int64(characterStats.PhysicalDefense))
	writer.Varint(int64(characterStats.MagicDefense))
	writer.Varint(int64(characterStats.CriticalRateBasisPoints))
	writer.Varint(int64(characterStats.CriticalDamageBasisPoints))
	writer.Varint(int64(characterStats.Accuracy))
	writer.Varint(int64(characterStats.Dodge))
	writer.Varint(int64(characterStats.WalkSpeedPerSecond))
	writer.Varint(int64(characterStats.SightUnits))
	writer.Varint(int64(characterStats.Radius))
	writer.Varint(int64(characterStats.Enlightenment))
	writer.Varint(int64(characterStats.Luck))
	writer.Varint(int64(characterStats.RunSpeedBonusPerSecond))
	writer.Varint(int64(characterStats.MaxStamina))
	writer.Uint8(uint8(characterStats.Visibility))
}

// Hash works the stats into the hash of a state, in the order that Encode writes them.
func (characterStats CharacterStats) Hash(hasher *sim.Hasher) {
	for _, number := range [...]int32{
		characterStats.MaxHealth, characterStats.MaxEnergy, characterStats.PhysicalAttack,
		characterStats.MagicAttack,
		characterStats.PhysicalDefense, characterStats.MagicDefense,
		characterStats.CriticalRateBasisPoints, characterStats.CriticalDamageBasisPoints,
		characterStats.Accuracy, characterStats.Dodge, characterStats.WalkSpeedPerSecond,
		characterStats.SightUnits, characterStats.Radius, characterStats.Enlightenment,
		characterStats.Luck, characterStats.RunSpeedBonusPerSecond, characterStats.MaxStamina,
	} {
		hasher.U64(uint64(uint32(number)))
	}
	hasher.U64(uint64(characterStats.Visibility))
}

// StatSet is a set of the stats of a character, one bit for each, in the order of the fields of
// CharacterStats: bit 0 is the most health, and so on to the visibility. It says which stats of a
// CharacterStats mean something, in what a character tells of itself to those that may know only
// some of them (and in the protocol, by the same bits).
type StatSet uint32

// The bits of the stats. A new stat is added at the end of the list, and a bit is never changed.
const (
	StatMaxHealth StatSet = 1 << iota
	StatMaxEnergy
	StatPhysicalAttack
	StatMagicAttack
	StatPhysicalDefense
	StatMagicDefense
	StatCriticalRateBasisPoints
	StatCriticalDamageBasisPoints
	StatAccuracy
	StatDodge
	StatWalkSpeedPerSecond
	StatSightUnits
	StatRadius
	StatEnlightenment
	StatLuck
	StatRunSpeedBonusPerSecond
	StatMaxStamina
	StatVisibility
)

// PublicStats are the stats that everyone who sees a character knows of it: how much health and
// energy and stamina it has at most, how far its body reaches and who is told of it.
const PublicStats = StatMaxHealth | StatMaxEnergy | StatMaxStamina | StatRadius | StatVisibility

// PointStats are the stats that are counted in the units of the points (PointUnits to a point): a
// client divides them to show them.
const PointStats = StatMaxHealth | StatMaxEnergy | StatPhysicalAttack | StatMagicAttack |
	StatPhysicalDefense | StatMagicDefense | StatMaxStamina

// PointUnits is how many units a whole point of health, energy, stamina, attack or defense has.
const PointUnits = 100

// Has says whether the set holds all of the stats in other.
func (statSet StatSet) Has(other StatSet) bool { return statSet&other == other }

// Only returns the stats with every number that is not in the set at 0 (and the visibility at its
// zero value when it is not in the set).
func (characterStats CharacterStats) Only(statSet StatSet) CharacterStats {
	var kept CharacterStats
	keptNumbers, numbers := kept.numbers(), characterStats.numbers()
	for index := range numbers {
		if statSet.Has(StatSet(1) << index) {
			*keptNumbers[index] = *numbers[index]
		}
	}
	if statSet.Has(StatVisibility) {
		kept.Visibility = characterStats.Visibility
	}
	return kept
}

// Plus returns the stats with each number of other added to its own; the visibility is kept.
func (characterStats CharacterStats) Plus(other CharacterStats) CharacterStats {
	sum := characterStats
	sumNumbers, otherNumbers := sum.numbers(), other.numbers()
	for index := range sumNumbers {
		*sumNumbers[index] += *otherNumbers[index]
	}
	return sum
}

// Minus returns the stats with each number of other taken off its own; the visibility is kept.
func (characterStats CharacterStats) Minus(other CharacterStats) CharacterStats {
	difference := characterStats
	differenceNumbers, otherNumbers := difference.numbers(), other.numbers()
	for index := range differenceNumbers {
		*differenceNumbers[index] -= *otherNumbers[index]
	}
	return difference
}

// PlusStat returns the stats with amount added to the one stat; they are kept as they are when stat
// is no one stat of the numbers (a set, none, or the visibility).
func (characterStats CharacterStats) PlusStat(stat StatSet, amount int32) CharacterStats {
	index, isNumber := statNumberIndexOf(stat)
	if !isNumber {
		return characterStats
	}
	sum := characterStats
	*sum.numbers()[index] += amount
	return sum
}

// ChangesFrom returns what changed of the stats that are numbers from `before` to these, one change
// for each stat that is not the same, in the order of their bits. The visibility is not a number
// and is not in them.
func (characterStats CharacterStats) ChangesFrom(before CharacterStats) []StatChange {
	var changes []StatChange
	nowNumbers, beforeNumbers := characterStats.numbers(), before.numbers()
	for index := range nowNumbers {
		if *nowNumbers[index] != *beforeNumbers[index] {
			changes = append(changes, StatChange{
				Stat: StatSet(1) << index, Before: *beforeNumbers[index], After: *nowNumbers[index],
			})
		}
	}
	return changes
}

// Times returns the stats with each number multiplied by factor; the visibility is kept.
func (characterStats CharacterStats) Times(factor int32) CharacterStats {
	product := characterStats
	for _, number := range product.numbers() {
		*number *= factor
	}
	return product
}

// statNumberCount is how many of the stats are numbers: all but the visibility, which is the last.
const statNumberCount = 17

// numbers returns the stats that are numbers, in the order of their bits.
func (characterStats *CharacterStats) numbers() [statNumberCount]*int32 {
	return [statNumberCount]*int32{
		&characterStats.MaxHealth, &characterStats.MaxEnergy, &characterStats.PhysicalAttack,
		&characterStats.MagicAttack, &characterStats.PhysicalDefense, &characterStats.MagicDefense,
		&characterStats.CriticalRateBasisPoints, &characterStats.CriticalDamageBasisPoints,
		&characterStats.Accuracy, &characterStats.Dodge, &characterStats.WalkSpeedPerSecond,
		&characterStats.SightUnits, &characterStats.Radius, &characterStats.Enlightenment,
		&characterStats.Luck, &characterStats.RunSpeedBonusPerSecond, &characterStats.MaxStamina,
	}
}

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

// statNumberIndexOf is the place of a stat among the numbers, and false for a set of more than one
// stat, of none, or of the visibility.
func statNumberIndexOf(stat StatSet) (int, bool) {
	if stat == 0 || stat&(stat-1) != 0 {
		return 0, false
	}
	index := bits.TrailingZeros32(uint32(stat))
	return index, index < statNumberCount
}
