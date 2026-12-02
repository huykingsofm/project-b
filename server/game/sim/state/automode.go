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

// AutoTargetKinds says whom a character in auto mode goes after, as a bitmask: the sum of the
// kinds that are chosen. A character is a target when its species is one that is chosen, and, when
// the other groups are chosen, when its group is not the group of the character that looks (a
// character in no group, group 0, is in the same group as no one, not even another that is in
// none).
type AutoTargetKinds uint8

// AutoMode is what a character does by itself: when it is enabled, the character walks about its
// patrol range, goes after a target that comes within its engage range, and attacks it when it is
// within the reach of a skill that it can use, and goes back to its patrol range when it has no
// target and is out of it. The ranges are in units, from `Home`, the place of the character when
// the mode was turned on, except the chase range, which is from where the character is. The mode
// is a value (R13); the action that runs it is ZoneLayerCharacterAutoModeRunAction.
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
}

// DecodeAutoMode reads what Encode wrote.
func DecodeAutoMode(r *binary.Reader, version codec.Version) (AutoMode, error) {
	a := AutoMode{
		Enabled:       r.Bool(),
		Home:          DecodeVec(r, version),
		PatrolRange:   r.Int[int32](),
		ActivityRange: r.Int[int32](),
		EngageRange:   r.Int[int32](),
		ChaseRange:    r.Int[int32](),
		TargetKinds:   AutoTargetKinds(r.Uint[uint8]()),
		ReactionTicks: r.Uint[uint32](),
		Focus:         r.Uint[CharacterID](),
	}
	return a, r.Err()
}

// Encode writes the mode.
func (a AutoMode) Encode(w *binary.Writer) {
	w.Bool(a.Enabled)
	a.Home.Encode(w)
	w.Varint(int64(a.PatrolRange))
	w.Varint(int64(a.ActivityRange))
	w.Varint(int64(a.EngageRange))
	w.Varint(int64(a.ChaseRange))
	w.Uvarint(uint64(a.TargetKinds))
	w.Uvarint(uint64(a.ReactionTicks))
	w.Uvarint(uint64(a.Focus))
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
