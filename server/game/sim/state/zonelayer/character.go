package zonelayer

import (
	"errors"
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/stablemap"
)

// ErrUnknownCooldownKey is returned when bytes name a cooldown key that is too large to be the
// number of a key.
var ErrUnknownCooldownKey = errors.New("zonelayer: the number is not one of a cooldown key")

// CooldownKey names what a cooldown is for. The register of the keys, with their numbers, is in
// package action.
type CooldownKey uint16

// Character is a character that has a body in a zonelayer, and everything the zonelayer knows of
// it, its health included. It travels whole from one zonelayer to another:
// RemoveCharacterEntityToMove returns it and AddCharacterEntity takes it, and the body it had (an
// entity) is made again when it is added, so the character does not know which entity is its body:
// the state does. Its cooldowns travel with it.
//
// Health, MaxHealth and Radius are those of the character while it is outside a zonelayer. In a
// zonelayer they are on the body (the health on a damageable entity, entity.DamageableEntity), and
// CharacterByID reads them from there.
type Character struct {
	// who it is, which person plays it (0: none), and how much health it has
	characterID state.CharacterID
	name        string
	playerID    state.PlayerID
	health      int32
	stats       state.Stats

	// the skills that the character owns: it can use a skill only when it owns it
	skills state.Skills

	// its body: how far it reaches from its position, in units (a square of any size: a boss may
	// cover many tiles), and how many units it goes in a second when it moves
	radius int32
	speed  int32

	// how far the character sees, in units: the area around it that it is told of
	sight int32

	// the group that the character is in, which the world gave it when it joined: none, or one
	group state.Group

	// what the character is, the spawner that made it (0: none), how many ticks its corpse lies
	// when it dies (0: none), and what it does by itself
	species     state.Species
	spawnerID   state.SpawnerID
	corpseTicks uint32
	auto        state.AutoMode

	// the number of the last order that the character was given (a move or an attack): an order
	// that goes on over many ticks stops when the number is no longer its own
	orderNumber uint64

	// for each key, the first tick at which the character is free of what the key stands for (a
	// key is a number of the register of the cooldown keys, see package action)
	cooldowns stablemap.Map[CooldownKey, uint64]
}

// NewCharacter makes a character that has just been made, with its stats and all its health, the
// speed, in units a second, that it moves at, and the radius of its body, in units. It owns no
// skill: SetSkills gives them. It returns an error, and no
// character, when a value cannot be (a negative radius): what is outside the gateway is not
// trusted, and the caller logs the error and goes no further.
func NewCharacter(
	characterID state.CharacterID, name string, stats state.Stats, speed int32, radius int32,
) (Character, error) {
	if radius < 0 {
		return Character{}, fmt.Errorf(
			"zonelayer: the radius of a body is not negative, got %d", radius,
		)
	}
	return Character{
		characterID: characterID,
		name:        name,
		health:      stats.MaxHealth,
		stats:       stats,
		speed:       speed,
		radius:      radius,
	}, nil
}

// DecodeCharacter reads what Character.Encode wrote, of the data version given. It returns an error
// of the bytes (binary.ErrShort), or one that wraps ErrUnknownCooldownKey.
func DecodeCharacter(r *binary.Reader, version codec.Version) (Character, error) {
	c := Character{
		characterID: r.Uint[state.CharacterID](),
		name:        r.String(),
		playerID:    r.Uint[state.PlayerID](),
		health:      r.Int[int32](),
		radius:      r.Int[int32](),
		speed:       r.Int[int32](),
		sight:       r.Int[int32](),
		orderNumber: r.Uvarint(),
	}
	stats, err := state.DecodeStats(r)
	if err != nil {
		return Character{}, err
	}
	skills, err := state.DecodeSkills(r, version)
	if err != nil {
		return Character{}, err
	}
	c.stats, c.skills = stats, skills
	group, err := state.DecodeGroup(r)
	if err != nil {
		return Character{}, err
	}
	c.group = group
	c.species = state.Species(r.Uint[uint8]())
	c.spawnerID = r.Uint[state.SpawnerID]()
	c.corpseTicks = r.Uint[uint32]()
	auto, err := state.DecodeAutoMode(r, version)
	if err != nil {
		return Character{}, err
	}
	c.auto = auto
	n := r.Uvarint()
	for i := uint64(0); i < n && r.Err() == nil; i++ {
		code, until := r.Uvarint(), r.Uvarint()
		if r.Err() != nil {
			break
		}
		if code > 0xffff {
			return Character{}, fmt.Errorf("%w: %d", ErrUnknownCooldownKey, code)
		}
		c.cooldowns.Set(CooldownKey(code), until)
	}
	return c, r.Err()
}

// Clone returns a copy of the character that shares nothing with it: its cooldowns and its skills
// are copied, because they hold a map and slices that assignment does not copy.
func (c Character) Clone() Character {
	c.cooldowns = c.cooldowns.Clone()
	c.skills = c.skills.Clone()
	return c
}

// Encode writes a character: its fields and its cooldowns, each as the number of its key and the
// tick it ends at, in the order they were set.
func (c Character) Encode(w *binary.Writer) {
	w.Uvarint(uint64(c.characterID))
	w.String(c.name)
	w.Uvarint(uint64(c.playerID))
	w.Varint(int64(c.health))
	w.Varint(int64(c.radius))
	w.Varint(int64(c.speed))
	w.Varint(int64(c.sight))
	w.Uvarint(c.orderNumber)
	c.stats.Encode(w)
	c.skills.Encode(w)
	c.group.Encode(w)
	w.Uvarint(uint64(c.species))
	w.Uvarint(uint64(c.spawnerID))
	w.Uvarint(uint64(c.corpseTicks))
	c.auto.Encode(w)
	w.Uvarint(uint64(c.cooldowns.Len()))
	for key, until := range c.cooldowns.All() {
		w.Uvarint(uint64(key))
		w.Uvarint(until)
	}
}

// CharacterID is the ID of the character.
func (c Character) CharacterID() state.CharacterID { return c.characterID }

// Name is the name of the character.
func (c Character) Name() string { return c.name }

// PlayerID is the person who plays the character, and 0 when none does.
func (c Character) PlayerID() state.PlayerID { return c.playerID }

// Health is the health of the character; once it is in a zonelayer it is on the body.
func (c Character) Health() int32 { return c.health }

// Stats are the numbers that the character fights by.
func (c Character) Stats() state.Stats { return c.stats }

// MaxHealth is the most health of the character.
func (c Character) MaxHealth() int32 { return c.stats.MaxHealth }

// Skills returns the skills that the character owns.
func (c Character) Skills() state.Skills { return c.skills.Clone() }

// SkillByID returns the skill of the kind that the character owns, and false when it owns none:
// a character can use a skill only when it owns it.
func (c Character) SkillByID(id state.SkillID) (state.Skill, bool) { return c.skills.ByID(id) }

// SetSkills gives the character the skills that it owns, before it enters a zonelayer. The caller
// does not change the list afterwards.
func (c *Character) SetSkills(skills state.Skills) { c.skills = skills }

// Radius is the radius of the body of the character, in units.
func (c Character) Radius() int32 { return c.radius }

// SpeedPerSecond is how far the character moves in a second, in units. A zonelayer works out how
// far that is in one of its ticks (State.SpeedPerTick), since the zones have ticks of their own.
func (c Character) SpeedPerSecond() int32 { return c.speed }

// OrderNumber is the number of the last order that the character was given.
func (c Character) OrderNumber() uint64 { return c.orderNumber }

// CooldownUntil is the tick at which the character is free of what the key stands for, and false
// when the character has no cooldown for it.
func (c Character) CooldownUntil(key CooldownKey) (uint64, bool) {
	return c.cooldowns.Get(key)
}

// CooldownKeys returns the keys of the cooldowns of the character, in the order they were set.
func (c Character) CooldownKeys() []CooldownKey { return c.cooldowns.Keys() }

// SetCooldown sets the tick at which the character is free of what the key stands for.
func (c *Character) SetCooldown(key CooldownKey, until uint64) {
	c.cooldowns.Set(key, until)
}

// SetPlayerID sets the person who plays the character.
func (c *Character) SetPlayerID(playerID state.PlayerID) { c.playerID = playerID }

// SetHealth sets the health of the character, before it enters a zonelayer.
func (c *Character) SetHealth(health int32) { c.health = health }

// SetSightUnits sets how far the character sees, in units. Inside a zonelayer, change it with
// SetCharacterSight, which tells the character.
func (c *Character) SetSightUnits(units int32) { c.sight = min(max(units, 0), MaxSightUnits) }

// NewCharacterOfTemplate makes the character that the world makes from a template, with the ID that
// the world gave it, in the group, and made by the spawner (0: none). Its home is where it enters:
// the zonelayer puts it there.
func NewCharacterOfTemplate(
	characterID state.CharacterID, t state.CharacterTemplate, group state.Group,
	spawnerID state.SpawnerID,
) (Character, error) {
	c, err := NewCharacter(characterID, t.Name, t.Stats, t.SpeedPerSecond, t.Radius)
	if err != nil {
		return Character{}, err
	}
	c.SetSkills(t.Skills.Clone())
	c.SetSightUnits(t.Sight)
	c.SetGroup(group)
	c.species, c.spawnerID, c.corpseTicks, c.auto = t.Species, spawnerID, t.CorpseTicks, t.Auto
	return c, nil
}

// Species is what the character is: a person, or a monster.
func (c Character) Species() state.Species { return c.species }

// SpawnerID is the spawner that made the character, 0 when none did.
func (c Character) SpawnerID() state.SpawnerID { return c.spawnerID }

// CorpseTicks is how many ticks the corpse of the character lies when it dies, 0 for none.
func (c Character) CorpseTicks() uint32 { return c.corpseTicks }

// SetAutoHome puts the home of what the character does by itself where it is, when it does
// something: the middle of its ranges is the place where it began.
func (c *Character) SetAutoHome(at state.Vec) {
	if c.auto.Enabled {
		c.auto.Home = at
	}
}

// Auto is what the character does by itself.
func (c Character) Auto() state.AutoMode { return c.auto }

// SetGroup puts the character in the group that the world gave it: it is what the group says of
// sharing sight from then on, until it is put in another.
func (c *Character) SetGroup(group state.Group) { c.group = group }

// Group is the group that the character is in, with ID 0 when it is in none.
func (c Character) Group() state.Group { return c.group }

// SightOwner is whose sight the character sees by: its group when the group shares its sight, and
// the character itself when it has none or the group does not.
func (c Character) SightOwner() state.SightOwner {
	if c.group.IsSharing() {
		return state.SightOwnerOfGroup(c.group.ID)
	}
	return state.SightOwnerOfCharacter(c.characterID)
}

// SightUnits is how far the character sees, in units.
func (c Character) SightUnits() int32 { return c.sight }

// SetSpeedPerSecond sets how far the character moves in a second, in units.
func (c *Character) SetSpeedPerSecond(speed int32) { c.speed = speed }
