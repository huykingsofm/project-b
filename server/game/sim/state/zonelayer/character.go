package zonelayer

import (
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Character is a character that has a body in a zonelayer, and everything the zonelayer knows of
// it, its health included. It travels whole from one zonelayer to another:
// RemoveCharacterEntityToMove returns it and AddCharacterEntity takes it, and the body it had (an
// entity) is made again when it is added, so the character does not know which entity is its body:
// the state does. Its skills, with their cooldowns, travel with it.
//
// The health is that of the character while it is outside a zonelayer. In a zonelayer it is on the
// body (a damageable entity, entity.DamageableEntity), and CharacterByID reads it from there. The
// body holds a copy of the stats that it is made of (the radius, the most health and who it is
// shown to), which the state keeps the same as the stats of the character.
type Character struct {
	// who it is, which person plays it (0: none), and how much health it has
	characterID state.CharacterID
	name        string
	playerID    state.PlayerID
	health      int32
	energy      int32
	stats       state.CharacterStats
	progress    state.CharacterProgress

	// the skills that the character owns: it can use a skill only when it owns it
	skills state.Skills

	// the items that the character holds: they belong to the zonelayer that holds the character and
	// travel with it (R12)
	inventory Inventory

	// the group that the character is in, which the world gave it when it joined: none, or one
	group state.Group

	// what the character is, the spawner that made it (0: none), how many ticks its corpse lies
	// when it dies (0: none), and what it does by itself
	species     state.Species
	spawnerID   state.EntityID
	corpseTicks uint32
	auto        state.AutoMode

	// the number of the last order that the character was given (a move or an attack): an order
	// that goes on over many ticks stops when the number is no longer its own
	orderNumber uint64
}

// NewCharacter makes a character that has just been made, with its stats and all its health. It
// owns no skill: SetSkills gives them. It returns an error, and no character, when a value cannot
// be (a negative radius): what is outside the gateway is not trusted, and the caller logs the error
// and goes no further. The sight is held to MaxSightUnits.
func NewCharacter(
	characterID state.CharacterID, name string, stats state.CharacterStats,
) (Character, error) {
	if stats.Radius < 0 {
		return Character{}, fmt.Errorf(
			"zonelayer: the radius of a body is not negative, got %d", stats.Radius,
		)
	}
	stats.SightUnits = min(max(stats.SightUnits, 0), MaxSightUnits)
	return Character{
		characterID: characterID,
		name:        name,
		health:      stats.MaxHealth,
		energy:      stats.MaxEnergy,
		stats:       stats,
	}, nil
}

// DecodeCharacter reads what Character.Encode wrote, of the data version given, with the decoder
// for its skills. It returns an error
// of the bytes (binary.ErrShort), or of a skill that is none.
func DecodeCharacter(
	reader *binary.Reader, version codec.Version, skillDecoder state.SkillDecoder,
) (Character, error) {
	character := Character{
		characterID: reader.Uint[state.CharacterID](),
		name:        reader.String(),
		playerID:    reader.Uint[state.PlayerID](),
		health:      reader.Int[int32](),
		energy:      reader.Int[int32](),
		orderNumber: reader.Uvarint(),
	}
	stats, err := state.DecodeCharacterStats(reader)
	if err != nil {
		return Character{}, err
	}
	skills, err := state.DecodeSkills(reader, skillDecoder)
	if err != nil {
		return Character{}, err
	}
	character.stats, character.skills = stats, skills
	progress, err := state.DecodeCharacterProgress(reader)
	if err != nil {
		return Character{}, err
	}
	character.progress = progress
	group, err := state.DecodeGroup(reader)
	if err != nil {
		return Character{}, err
	}
	character.group = group
	character.species = state.Species(reader.Uint[uint8]())
	character.spawnerID = reader.Uint[state.EntityID]()
	character.corpseTicks = reader.Uint[uint32]()
	auto, err := state.DecodeAutoMode(reader, version)
	if err != nil {
		return Character{}, err
	}
	character.auto = auto
	inventory, err := DecodeInventory(reader)
	if err != nil {
		return Character{}, err
	}
	character.inventory = inventory
	return character, reader.Err()
}

// Clone returns a copy of the character that shares nothing with it: its skills and its inventory
// are copied, because they are lists that assignment does not copy.
func (character Character) Clone() Character {
	character.skills = character.skills.Clone()
	character.inventory = character.inventory.Clone()
	return character
}

// Encode writes a character.
func (character Character) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(character.characterID))
	writer.String(character.name)
	writer.Uvarint(uint64(character.playerID))
	writer.Varint(int64(character.health))
	writer.Varint(int64(character.energy))
	writer.Uvarint(character.orderNumber)
	character.stats.Encode(writer)
	character.skills.Encode(writer)
	character.progress.Encode(writer)
	character.group.Encode(writer)
	writer.Uvarint(uint64(character.species))
	writer.Uvarint(uint64(character.spawnerID))
	writer.Uvarint(uint64(character.corpseTicks))
	character.auto.Encode(writer)
	character.inventory.Encode(writer)
}

// CharacterID is the ID of the character.
func (character Character) CharacterID() state.CharacterID { return character.characterID }

// Name is the name of the character.
func (character Character) Name() string { return character.name }

// PlayerID is the person who plays the character, and 0 when none does.
func (character Character) PlayerID() state.PlayerID { return character.playerID }

// Health is the health of the character; once it is in a zonelayer it is on the body.
func (character Character) Health() int32 { return character.health }

// Energy is the energy of the character; once it is in a zonelayer it is on the body.
func (character Character) Energy() int32 { return character.energy }

// Progress is how far the character has come.
func (character Character) Progress() state.CharacterProgress { return character.progress }

// Stats are the numbers that the character is by.
func (character Character) Stats() state.CharacterStats { return character.stats }

// MaxHealth is the most health of the character.
func (character Character) MaxHealth() int32 { return character.stats.MaxHealth }

// Skills returns the skills that the character owns.
func (character Character) Skills() state.Skills { return character.skills.Clone() }

// SkillByID returns the skill of the kind that the character owns, and false when it owns none:
// a character can use a skill only when it owns it.
func (character Character) SkillByID(id state.SkillID) (state.Skill, bool) {
	return character.skills.ByID(id)
}

// SetSkills gives the character the skills that it owns, before it enters a zonelayer. The caller
// does not change the list afterwards.
func (character *Character) SetSkills(skills state.Skills) { character.skills = skills }

// Inventory returns the items that the character holds, in a copy made for the caller.
func (character Character) Inventory() Inventory { return character.inventory.Clone() }

// OrderNumber is the number of the last order that the character was given.
func (character Character) OrderNumber() uint64 { return character.orderNumber }

// SetPlayerID sets the person who plays the character.
func (character *Character) SetPlayerID(playerID state.PlayerID) { character.playerID = playerID }

// SetHealth sets the health of the character, before it enters a zonelayer.
func (character *Character) SetHealth(health int32) { character.health = health }

// SetStats sets the stats of the character, before it enters a zonelayer. Inside a zonelayer,
// change them with SetCharacterStats, which tells whoever sees the character. The sight is held to
// MaxSightUnits.
func (character *Character) SetStats(stats state.CharacterStats) {
	stats.SightUnits = min(max(stats.SightUnits, 0), MaxSightUnits)
	character.stats = stats
}

// NewCharacterOfTemplate makes the character that the world makes from a template, with the ID that
// the world gave it, in the group, and made by the spawner (0: none). Its home is where it enters:
// the zonelayer puts it there.
func NewCharacterOfTemplate(
	characterID state.CharacterID, t state.CharacterTemplate, group state.Group,
	spawnerID state.EntityID,
) (Character, error) {
	character, err := NewCharacter(characterID, t.Name, t.Stats)
	if err != nil {
		return Character{}, err
	}
	character.SetSkills(t.Skills.Clone())
	character.progress = t.Progress
	character.SetGroup(group)
	character.species, character.spawnerID, character.corpseTicks, character.auto = t.Species,
		spawnerID, t.CorpseTicks, t.Auto
	character.inventory = NewInventory(t.InventorySlotCount)
	return character, nil
}

// Species is what the character is: a person, or a monster.
func (character Character) Species() state.Species { return character.species }

// SpawnerID is the spawner that made the character, 0 when none did.
func (character Character) SpawnerID() state.EntityID { return character.spawnerID }

// CorpseTicks is how many ticks the corpse of the character lies when it dies, 0 for none.
func (character Character) CorpseTicks() uint32 { return character.corpseTicks }

// SetAutoHome puts the home of what the character does by itself where it is, when it does
// something: the middle of its ranges is the place where it began.
func (character *Character) SetAutoHome(at state.Vec) {
	if character.auto.Enabled {
		character.auto.Home = at
	}
}

// Auto is what the character does by itself.
func (character Character) Auto() state.AutoMode { return character.auto }

// SetProgress sets how far the character has come.
func (character *Character) SetProgress(progress state.CharacterProgress) {
	character.progress = progress
}

// SetGroup puts the character in the group that the world gave it: it is what the group says of
// sharing sight from then on, until it is put in another.
func (character *Character) SetGroup(group state.Group) { character.group = group }

// Group is the group that the character is in, with ID 0 when it is in none.
func (character Character) Group() state.Group { return character.group }

// SightOwner is whose sight the character sees by: its group when the group shares its sight, and
// the character itself when it has none or the group does not.
func (character Character) SightOwner() state.SightOwner {
	if character.group.IsSharing() {
		return state.SightOwnerOfGroup(character.group.ID)
	}
	return state.SightOwnerOfCharacter(character.characterID)
}
