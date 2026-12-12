package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

const (
	// TargetOtherGroupPlayers is a person of another group than the one of the character that
	// looks, or of none (group 0 is the group of no one, not even of another that is in none).
	TargetOtherGroupPlayers AutoTargetKinds = 1 << iota
	// TargetMonsters is a monster.
	TargetMonsters
	// TargetOwnGroupPlayers is a person of the group of the character that looks.
	TargetOwnGroupPlayers
)

// HitReactionKind is what a character does when it is hit: a number of a register that only
// grows, and the action that reacts looks the kind up in a table (hitReactionsByKind of the
// package action), so a new kind is a new entry.
type HitReactionKind uint8

const (
	// HitReactionNone is no reaction: the character goes on as it did. It is 0, so a mode that
	// says nothing has it.
	HitReactionNone HitReactionKind = iota
	// HitReactionFlee is to run away from whoever hit it, for AlarmTicks ticks.
	HitReactionFlee
)

// RunWhenKind is when a character in auto mode runs, by what the rules of its form say: a number of
// a register that only grows, and the auto mode looks the kind up in a table (runRulesByKind of the
// package action), so a new kind is a new entry.
type RunWhenKind uint8

const (
	// RunNever is to walk always. It is 0, so a mode that says nothing has it.
	RunNever RunWhenKind = iota
	// RunChasing is to run while the character has a target that it goes after.
	RunChasing
	// RunThreatened is to run while the character is alarmed (it was hit in the last AlarmTicks
	// ticks) or a person is within ThreatRange of it, and to run away from that threat.
	RunThreatened
)

// AutoPickupGroups says what a character in auto mode picks up, as a bitmask: the sum of the
// groups of item that are chosen. The two groups of skill are one choice, the skill books.
type AutoPickupGroups uint8

const (
	// PickupEquipment is the items of the equipment group.
	PickupEquipment AutoPickupGroups = 1 << iota
	// PickupSkillBooks is the items that teach a skill, the active ones and the passive ones.
	PickupSkillBooks
	// PickupUsable is the items that are used, the pills.
	PickupUsable
	// PickupMaterial is the items that are materials.
	PickupMaterial
)

// AutoTargetKinds says whom a character in auto mode goes after, as a bitmask: the sum of the
// kinds that are chosen. A character is a target when the kind that it is to the character that
// looks is chosen: a monster, a person of another group (or of none) or a person of its own group.
type AutoTargetKinds uint8

// IsTarget says whether a character of the species and the group is a target of a character of the
// group, by what is chosen.
func (autoTargetKinds AutoTargetKinds) IsTarget(species Species, group, own GroupID) bool {
	switch {
	case species == SpeciesTownsfolk:
		return false
	case species.IsMonster():
		return autoTargetKinds&TargetMonsters != 0
	case group != 0 && group == own:
		return autoTargetKinds&TargetOwnGroupPlayers != 0
	default:
		return autoTargetKinds&TargetOtherGroupPlayers != 0
	}
}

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
	// At each reaction with nothing else to do, it walks to a place near it with a chance of
	// PatrolMovePercent in a hundred, no farther than PatrolMaxDistance units from where it is, and
	// stays where it is otherwise.
	PatrolRange       int32
	PatrolMovePercent int32
	PatrolMaxDistance int32
	// ActivityRange is how far from Home the character goes at most, after a target too; it is not
	// less than the patrol range and the engage range.
	ActivityRange int32
	// EngageRange is how near to the character a target is when the character goes after it.
	EngageRange int32
	// ChaseRange is how far from the character its target may go and still be gone after.
	ChaseRange  int32
	TargetKinds AutoTargetKinds
	// PickupGroups is what the character picks up when it has no target to go after (or before
	// one, with ItemsFirst); a monster picks up nothing. SkipOwnedSkillBooks says that a skill
	// book is not picked up when the character has one or has learned its skill.
	PickupGroups        AutoPickupGroups
	SkipOwnedSkillBooks bool
	ItemsFirst          bool
	// ReactionTicks is how often, in ticks, the character works out what to do.
	ReactionTicks uint32
	// Focus is the character that it goes after, 0 for none.
	Focus CharacterID
	// HitReaction is what the character does when it is hit. The alarm of a hit lasts AlarmTicks
	// ticks from it.
	HitReaction HitReactionKind
	AlarmTicks  uint32
	// RunWhen is when the character runs, ThreatRange how near a person is a threat to it, in
	// units, and FleeMinDistance how far a way away from a threat must reach at least, in units:
	// a shorter way is left, and the character goes the other way.
	RunWhen         RunWhenKind
	ThreatRange     int32
	FleeMinDistance int32
	// FleeFrom is where the one that hit it last was, and AlarmUntilTick the tick where the alarm
	// of that hit ends (0 or a tick that has passed: it is not alarmed).
	FleeFrom       Vec
	AlarmUntilTick uint64
	// Round goes up each time the mode is turned on: an action that runs the mode holds the round
	// it was made for, and ends when the mode is in another, so that a mode that is turned off and
	// on again is run by one chain of actions and not two.
	Round uint32
}

// DecodeAutoMode reads what Encode wrote.
func DecodeAutoMode(reader *binary.Reader, version codec.Version) (AutoMode, error) {
	autoMode := AutoMode{
		Enabled:             reader.Bool(),
		Home:                DecodeVec(reader, version),
		PatrolRange:         reader.Int[int32](),
		PatrolMovePercent:   reader.Int[int32](),
		PatrolMaxDistance:   reader.Int[int32](),
		ActivityRange:       reader.Int[int32](),
		EngageRange:         reader.Int[int32](),
		ChaseRange:          reader.Int[int32](),
		TargetKinds:         AutoTargetKinds(reader.Uint[uint8]()),
		ReactionTicks:       reader.Uint[uint32](),
		Focus:               reader.Uint[CharacterID](),
		Round:               reader.Uint[uint32](),
		HitReaction:         HitReactionKind(reader.Uint8()),
		AlarmTicks:          reader.Uint[uint32](),
		RunWhen:             RunWhenKind(reader.Uint8()),
		ThreatRange:         reader.Int[int32](),
		FleeMinDistance:     reader.Int[int32](),
		FleeFrom:            DecodeVec(reader, version),
		AlarmUntilTick:      reader.Uvarint(),
		PickupGroups:        AutoPickupGroups(reader.Uint8()),
		SkipOwnedSkillBooks: reader.Bool(),
		ItemsFirst:          reader.Bool(),
	}
	return autoMode, reader.Err()
}

// Encode writes the mode.
func (autoMode AutoMode) Encode(writer *binary.Writer) {
	writer.Bool(autoMode.Enabled)
	autoMode.Home.Encode(writer)
	writer.Varint(int64(autoMode.PatrolRange))
	writer.Varint(int64(autoMode.PatrolMovePercent))
	writer.Varint(int64(autoMode.PatrolMaxDistance))
	writer.Varint(int64(autoMode.ActivityRange))
	writer.Varint(int64(autoMode.EngageRange))
	writer.Varint(int64(autoMode.ChaseRange))
	writer.Uvarint(uint64(autoMode.TargetKinds))
	writer.Uvarint(uint64(autoMode.ReactionTicks))
	writer.Uvarint(uint64(autoMode.Focus))
	writer.Uvarint(uint64(autoMode.Round))
	writer.Uint8(uint8(autoMode.HitReaction))
	writer.Uvarint(uint64(autoMode.AlarmTicks))
	writer.Uint8(uint8(autoMode.RunWhen))
	writer.Varint(int64(autoMode.ThreatRange))
	writer.Varint(int64(autoMode.FleeMinDistance))
	autoMode.FleeFrom.Encode(writer)
	writer.Uvarint(autoMode.AlarmUntilTick)
	writer.Uint8(uint8(autoMode.PickupGroups))
	writer.Bool(autoMode.SkipOwnedSkillBooks)
	writer.Bool(autoMode.ItemsFirst)
}
