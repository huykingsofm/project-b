package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

const (
	// TargetOtherGroups is a character of another group than the one of the character that looks.
	TargetOtherGroups AutoTargetKinds = 1 << iota
	// TargetMonsters is a monster.
	TargetMonsters
	// TargetPlayers is a person, that is a character that is not a monster.
	TargetPlayers
)

// The kinds of target of the modes that a person chooses: the normal mode goes after monsters
// only, the combat mode after every enemy (the monsters, and the people of another group or of
// none), the aggressive mode after anyone, a person of its own group too.
const (
	AutoTargetsNormal     = TargetMonsters
	AutoTargetsCombat     = TargetOtherGroups | TargetMonsters | TargetPlayers
	AutoTargetsAggressive = TargetMonsters | TargetPlayers
)

// AutoTargetKinds says whom a character in auto mode goes after, as a bitmask: the sum of the
// kinds that are chosen. A character is a target when its species is one that is chosen, and, when
// the other groups are chosen, when its group is not the group of the character that looks (a
// character in no group, group 0, is in the same group as no one, not even another that is in
// none).
type AutoTargetKinds uint8

// AutoMode is what a character does by itself: when it is enabled, the character walks about its
// patrol range (it stays at home when the range is 0), goes after a target that comes within its
// engage range, and attacks it when it is within the reach of a skill that it can use, and goes
// back to its patrol range when it has no target and is out of it. The ranges are in units, from
// `Home`, the place of the character when the mode was turned on, except the chase range, which
// is from where the character is. The mode is a value (R13); the action that runs it is
// ZoneLayerCharacterAutoModeRunAction.
type AutoMode struct {
	Enabled bool
	// Home is where the character was when auto mode was turned on: the middle of the patrol range
	// and of the activity range.
	Home Vec
	// PatrolRange is how far from Home the character walks about when it has nothing else to do.
	PatrolRange int32
	// ActivityRange is how far from Home the character goes at most, after a target too; it is not
	// less than the patrol range and the engage range.
	ActivityRange int32
	// EngageRange is how near to the character a target is when the character goes after it.
	EngageRange int32
	// ChaseRange is how far from the character its target may go and still be gone after.
	ChaseRange  int32
	TargetKinds AutoTargetKinds
	// ReactionTicks is how often, in ticks, the character works out what to do.
	ReactionTicks uint32
	// Focus is the character that it goes after, 0 for none.
	Focus CharacterID
	// Round goes up each time the mode is turned on: an action that runs the mode holds the round
	// it was made for, and ends when the mode is in another, so that a mode that is turned off and
	// on again is run by one chain of actions and not two.
	Round uint32
}

// DecodeAutoMode reads what Encode wrote.
func DecodeAutoMode(reader *binary.Reader, version codec.Version) (AutoMode, error) {
	autoMode := AutoMode{
		Enabled:       reader.Bool(),
		Home:          DecodeVec(reader, version),
		PatrolRange:   reader.Int[int32](),
		ActivityRange: reader.Int[int32](),
		EngageRange:   reader.Int[int32](),
		ChaseRange:    reader.Int[int32](),
		TargetKinds:   AutoTargetKinds(reader.Uint[uint8]()),
		ReactionTicks: reader.Uint[uint32](),
		Focus:         reader.Uint[CharacterID](),
		Round:         reader.Uint[uint32](),
	}
	return autoMode, reader.Err()
}

// Encode writes the mode.
func (autoMode AutoMode) Encode(writer *binary.Writer) {
	writer.Bool(autoMode.Enabled)
	autoMode.Home.Encode(writer)
	writer.Varint(int64(autoMode.PatrolRange))
	writer.Varint(int64(autoMode.ActivityRange))
	writer.Varint(int64(autoMode.EngageRange))
	writer.Varint(int64(autoMode.ChaseRange))
	writer.Uvarint(uint64(autoMode.TargetKinds))
	writer.Uvarint(uint64(autoMode.ReactionTicks))
	writer.Uvarint(uint64(autoMode.Focus))
	writer.Uvarint(uint64(autoMode.Round))
}

// IsTarget says whether a character of the species and the group is a target of a character of the
// group, by what is chosen.
func (t AutoTargetKinds) IsTarget(species Species, group, own GroupID) bool {
	if t&TargetOtherGroups != 0 && group != 0 && group == own {
		return false
	}
	if species.IsMonster() {
		return t&TargetMonsters != 0
	}
	return t&TargetPlayers != 0
}
