package zonelayer

import (
	"fmt"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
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
	lookID      state.LookID
	health      int32
	energy      int32
	stamina     int32
	gait        state.Gait
	stats       state.CharacterStats
	progress    state.CharacterProgress

	// the skills that the character owns: it can use a skill only when it owns it
	skills state.Skills

	// the items that the character holds: they belong to the zonelayer that holds the character and
	// travel with it (R12)
	inventory Inventory

	// the stacks that the character wears, one in each slot of equipment (an empty slot has a count
	// of 0), of which the slot of the weapon is told to everyone who sees it
	equipment           []InventorySlot
	weaponEquipmentSlot uint32

	// what changes its stats for as long as it has them, and the ID of the last one it was given
	modifiers      []state.Modifier
	lastModifierID state.ModifierID

	// the slots of its skills, each with the stack that taught the skill; the slots that name a
	// kind of item that it uses (0: none); and when each kind of item that it used is ready again
	skillSlots      []SkillSlot
	usableItemSlots []state.ItemID
	itemCooldowns   []ItemCooldown

	// the group that the character is in, which the world gave it when it joined: none, or one
	group state.Group

	// what the character is, the spawner that made it (0: none), how many ticks its corpse lies
	// when it dies (0: none), and what it does by itself
	species     state.Species
	formID      state.FormID
	hitsTaken   uint32 // how many times it was hit since it took its form
	spawnerID   state.EntityID
	corpseTicks uint32
	auto        state.AutoMode
	// way is the way that a townsfolk walks
	way state.Way
	// qiFromMajorRealm is the first major realm in which it holds spiritual qi and energy
	qiFromMajorRealm uint32

	// the number that the last activity of the character was given, counted up from 1: an action
	// that goes on over many ticks carries the number of its activity, and stops when the activity
	// with the number no longer runs. It goes with the character, so a number is never given twice.
	lastActivityNumber uint64

	// bodyHidden is whether the body of a character that died is taken off the ground for all the
	// others to see (HideDeadBody): the body is still held, and so is the sight of its character
	bodyHidden bool

	// sayReadyTick is the first tick at which the character may say a line again (Say)
	sayReadyTick uint64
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
		stamina:     stats.MaxStamina,
		stats:       stats,
	}, nil
}

// DecodeCharacter reads what Character.Encode wrote, of the data version given, with the decoder
// for its skills. It returns an error
// of the bytes (binary.ErrShort), or of a skill that is none.
func DecodeCharacter(
	reader *binary.Reader, version codec.Version,
) (Character, error) {
	character := Character{
		characterID:        reader.Uint[state.CharacterID](),
		name:               reader.String(),
		playerID:           reader.Uint[state.PlayerID](),
		lookID:             reader.Uint[state.LookID](),
		health:             reader.Int[int32](),
		energy:             reader.Int[int32](),
		stamina:            reader.Int[int32](),
		gait:               state.Gait(reader.Uint[uint8]()),
		lastActivityNumber: reader.Uvarint(),
	}
	stats, err := state.DecodeCharacterStats(reader)
	if err != nil {
		return Character{}, err
	}
	skills, err := state.DecodeSkills(reader)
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
	character.formID = state.FormID(reader.Uint[uint8]())
	character.hitsTaken = reader.Uint[uint32]()
	character.spawnerID = reader.Uint[state.EntityID]()
	character.corpseTicks = reader.Uint[uint32]()
	character.qiFromMajorRealm = reader.Uint[uint32]()
	auto, err := state.DecodeAutoMode(reader, version)
	if err != nil {
		return Character{}, err
	}
	character.auto = auto
	if character.way, err = state.DecodeWay(reader, version); err != nil {
		return Character{}, err
	}
	character.bodyHidden = reader.Bool()
	character.sayReadyTick = reader.Uvarint()
	inventory, err := DecodeInventory(reader)
	if err != nil {
		return Character{}, err
	}
	character.inventory = inventory
	if character.equipment, err = decodeEquipment(reader); err != nil {
		return Character{}, err
	}
	character.weaponEquipmentSlot = reader.Uint[uint32]()
	if character.modifiers, err = decodeModifiers(reader); err != nil {
		return Character{}, err
	}
	character.lastModifierID = reader.Uint[state.ModifierID]()
	if character.skillSlots, err = decodeList(reader, decodeSkillSlot); err != nil {
		return Character{}, err
	}
	if character.usableItemSlots, err = decodeList(
		reader, func(reader *binary.Reader) state.ItemID { return reader.Uint[state.ItemID]() },
	); err != nil {
		return Character{}, err
	}
	if character.itemCooldowns, err = decodeList(reader, decodeItemCooldown); err != nil {
		return Character{}, err
	}
	return character, reader.Err()
}

// Clone returns a copy of the character that shares nothing with it: its skills, its inventory, its
// equipment, its modifiers and its slots are copied, because they are lists that assignment does
// not copy.
func (character Character) Clone() Character {
	character.skills = character.skills.Clone()
	character.inventory = character.inventory.Clone()
	character.equipment = slices.Clone(character.equipment)
	character.modifiers = slices.Clone(character.modifiers)
	character.skillSlots = slices.Clone(character.skillSlots)
	character.usableItemSlots = slices.Clone(character.usableItemSlots)
	character.itemCooldowns = slices.Clone(character.itemCooldowns)
	character.way = character.way.Clone()
	return character
}

// Encode writes a character.
func (character Character) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(character.characterID))
	writer.String(character.name)
	writer.Uvarint(uint64(character.playerID))
	writer.Uvarint(uint64(character.lookID))
	writer.Varint(int64(character.health))
	writer.Varint(int64(character.energy))
	writer.Varint(int64(character.stamina))
	writer.Uvarint(uint64(character.gait))
	writer.Uvarint(character.lastActivityNumber)
	character.stats.Encode(writer)
	character.skills.Encode(writer)
	character.progress.Encode(writer)
	character.group.Encode(writer)
	writer.Uvarint(uint64(character.species))
	writer.Uvarint(uint64(character.formID))
	writer.Uvarint(uint64(character.hitsTaken))
	writer.Uvarint(uint64(character.spawnerID))
	writer.Uvarint(uint64(character.corpseTicks))
	writer.Uvarint(uint64(character.qiFromMajorRealm))
	character.auto.Encode(writer)
	character.way.Encode(writer)
	writer.Bool(character.bodyHidden)
	writer.Uvarint(character.sayReadyTick)
	character.inventory.Encode(writer)
	writer.Uvarint(uint64(len(character.equipment)))
	for _, slot := range character.equipment {
		slot.encode(writer)
	}
	writer.Uvarint(uint64(character.weaponEquipmentSlot))
	writer.Uvarint(uint64(len(character.modifiers)))
	for _, modifier := range character.modifiers {
		modifier.Encode(writer)
	}
	writer.Uvarint(uint64(character.lastModifierID))
	writer.Uvarint(uint64(len(character.skillSlots)))
	for _, slot := range character.skillSlots {
		slot.encode(writer)
	}
	writer.Uvarint(uint64(len(character.usableItemSlots)))
	for _, itemID := range character.usableItemSlots {
		writer.Uvarint(uint64(itemID))
	}
	writer.Uvarint(uint64(len(character.itemCooldowns)))
	for _, cooldown := range character.itemCooldowns {
		cooldown.encode(writer)
	}
}

// Hash works the character into a hash, but for its health and its energy: in a zonelayer they
// live in its body, which is hashed with the entities.
func (character Character) Hash(hasher *sim.Hasher) {
	hasher.U64(uint64(character.characterID))
	hasher.String(character.name)
	hasher.U64(uint64(character.playerID))
	hasher.U64(uint64(character.lookID))
	hasher.U64(uint64(uint32(character.stamina)))
	hasher.U64(uint64(character.gait))
	character.stats.Hash(hasher)
	hasher.U64(uint64(character.group.ID))
	hasher.Bool(character.group.ShareSight)
	hasher.U64(uint64(character.species))
	hasher.U64(uint64(character.formID))
	hasher.U64(uint64(character.hitsTaken))
	hasher.U64(uint64(character.spawnerID))
	hasher.U64(uint64(character.corpseTicks))
	hasher.U64(uint64(character.qiFromMajorRealm))
	hashAutoMode(hasher, character.auto)
	hasher.U64(uint64(len(character.way.Points)))
	for _, point := range character.way.Points {
		hasher.U64(uint64(uint32(point.X)))
		hasher.U64(uint64(uint32(point.Y)))
	}
	hasher.U64(uint64(character.way.Next))
	hasher.Bool(character.way.Backward)
	hasher.U64(uint64(character.way.Facing))
	hasher.Bool(character.bodyHidden)
	hasher.U64(character.sayReadyTick)
	hasher.U64(character.lastActivityNumber)
	character.skills.Hash(hasher)
	character.inventory.Hash(hasher)
	character.hashSlots(hasher)
}

// hashSlots works what the character wears, its modifiers, the slots of its skills and of the items
// that it uses, and the cooldowns of those items into a hash.
func (character Character) hashSlots(hasher *sim.Hasher) {
	hasher.U64(uint64(len(character.equipment)))
	for _, slot := range character.equipment {
		slot.hash(hasher)
	}
	hasher.U64(uint64(character.weaponEquipmentSlot))
	hasher.U64(uint64(len(character.modifiers)))
	for _, modifier := range character.modifiers {
		modifier.Hash(hasher)
	}
	hasher.U64(uint64(character.lastModifierID))
	hasher.U64(uint64(len(character.skillSlots)))
	for _, slot := range character.skillSlots {
		slot.hash(hasher)
	}
	hasher.U64(uint64(len(character.usableItemSlots)))
	for _, itemID := range character.usableItemSlots {
		hasher.U64(uint64(itemID))
	}
	hasher.U64(uint64(len(character.itemCooldowns)))
	for _, cooldown := range character.itemCooldowns {
		cooldown.hash(hasher)
	}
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

// Stamina is the stamina of the character, in units; Gait is how it goes now.
func (character Character) Stamina() int32 { return character.stamina }

// Gait is how the character goes now.
func (character Character) Gait() state.Gait { return character.gait }

// Progress is how far the character has come.
func (character Character) Progress() state.CharacterProgress { return character.progress }

// Stats are the numbers that the character is by, without its modifiers: what it was given.
func (character Character) Stats() state.CharacterStats { return character.stats }

// FinalStats are the stats that the rules read at the tick: the stats with the modifiers that have
// not ended by the tick (state.CharacterStats.Modified), the sight held to MaxSightUnits.
func (character Character) FinalStats(tick uint64) state.CharacterStats {
	final := character.stats.Modified(character.modifiers, tick)
	final.SightUnits = min(final.SightUnits, MaxSightUnits)
	if character.HoldsNoQi() {
		final.MaxEnergy = 0
	}
	return final
}

// HoldsNoQi says whether the character is in a major realm below the one that its species holds
// spiritual qi from: whatever its base stats, its equipment and its points add, its energy is 0,
// and nothing gives it qi.
func (character Character) HoldsNoQi() bool {
	return uint32(character.progress.MajorRealm) < character.qiFromMajorRealm
}

// Equipment returns the slots of equipment in order, the empty ones included, in a slice made for
// the caller.
func (character Character) Equipment() []InventorySlot { return slices.Clone(character.equipment) }

// WeaponItemID is the kind of the weapon that the character wears, which everyone who sees it is
// told of, 0 for none.
func (character Character) WeaponItemID() state.ItemID {
	if int(character.weaponEquipmentSlot) >= len(character.equipment) {
		return 0
	}
	return character.equipment[character.weaponEquipmentSlot].itemID
}

// LookID is the look that the player of the character chose, 0 for none.
func (character Character) LookID() state.LookID { return character.lookID }

// Modifiers returns the modifiers of the character, in a slice made for the caller.
func (character Character) Modifiers() []state.Modifier {
	return slices.Clone(character.modifiers)
}

// Leave turns every time of the character that is a tick of the zonelayer it leaves (the ends of
// its modifiers, when its skills and the items that it uses are ready again) into the milliseconds
// left, in ticks of `milliseconds`, so the zonelayer it enters, whose ticks are others, can turn
// them back (Arrive). A modifier that has ended by the tick keeps a millisecond, so it still ends
// where it arrives.
func (character *Character) Leave(tick uint64, milliseconds uint32) {
	character.carryTimes(
		func(at uint64) uint64 { return state.MillisecondsLeft(at, tick, milliseconds) },
		func(at uint64) uint64 { return max(state.MillisecondsLeft(at, tick, milliseconds), 1) },
	)
}

// Arrive turns the milliseconds that Leave made into ticks of the zonelayer the character enters,
// from the tick, rounded up so that nothing ends early.
func (character *Character) Arrive(tick uint64, milliseconds uint32) {
	ticks := func(left uint64) uint64 {
		if left == 0 {
			return 0
		}
		return state.TickAfter(left, tick, milliseconds)
	}
	character.carryTimes(ticks, ticks)
}

// Elapse takes the milliseconds of real time that passed while the character was in no zonelayer
// off the milliseconds left that Leave made: each skill and each item used is that much nearer to
// ready, down to 0 (ready), and each modifier that ends is that much nearer to its end. A modifier
// that ended meanwhile keeps a millisecond, as Leave does, so it ends, and is told, at the first
// tick where the character arrives: Arrive reads 0 as a modifier that never ends.
func (character *Character) Elapse(milliseconds uint64) {
	less := func(left uint64) uint64 { return left - min(left, milliseconds) }
	character.carryTimes(less, func(left uint64) uint64 { return max(less(left), 1) })
}

// carryTimes changes when each skill, each item used and the next breakthrough is ready with
// ofSkill and the end of each modifier that ends with ofModifier.
func (character *Character) carryTimes(ofSkill, ofModifier func(uint64) uint64) {
	character.progress.BreakthroughReadyTick = ofSkill(character.progress.BreakthroughReadyTick)
	for index := range character.skills {
		character.skills[index].ReadyAtTick = ofSkill(character.skills[index].ReadyAtTick)
	}
	for index := range character.itemCooldowns {
		cooldown := &character.itemCooldowns[index]
		cooldown.readyAtTick = ofSkill(cooldown.readyAtTick)
	}
	for index := range character.modifiers {
		if modifier := &character.modifiers[index]; modifier.ExpiresAtTick != 0 {
			modifier.ExpiresAtTick = ofModifier(modifier.ExpiresAtTick)
		}
	}
}

// SkillSlots returns the slots of the skills of the character in order, the empty ones included,
// in a slice made for the caller.
func (character Character) SkillSlots() []SkillSlot { return slices.Clone(character.skillSlots) }

// UsableItemSlots returns the kinds of item that the slots of the items that the character uses
// name, in order, 0 for an empty one, in a slice made for the caller.
func (character Character) UsableItemSlots() []state.ItemID {
	return slices.Clone(character.usableItemSlots)
}

// ItemReadyAtTick is the first tick at which the character can use an item of the kind again, 0
// for at once.
func (character Character) ItemReadyAtTick(itemID state.ItemID) uint64 {
	for _, cooldown := range character.itemCooldowns {
		if cooldown.itemID == itemID {
			return cooldown.readyAtTick
		}
	}
	return 0
}

// skillSlotView is what the character is told of the slot of its skills at the index.
func (character Character) skillSlotView(index int) SkillSlotView {
	slot := character.skillSlots[index]
	view := SkillSlotView{InventoryItemID: slot.inventoryItemID}
	if skill, owned := character.skills.ByID(slot.skillID); owned && !slot.IsEmpty() {
		view.Skill = skill
	}
	return view
}

// skillSlotViews is what the character is told of each slot of its skills, in order.
func (character Character) skillSlotViews() []SkillSlotView {
	if len(character.skillSlots) == 0 {
		return nil
	}
	views := make([]SkillSlotView, len(character.skillSlots))
	for index := range views {
		views[index] = character.skillSlotView(index)
	}
	return views
}

// modifierViews is what the character is told of each of its modifiers at the tick, in ticks of
// `milliseconds`.
func (character Character) modifierViews(tick uint64, milliseconds uint32) []ModifierView {
	var views []ModifierView
	for _, modifier := range character.modifiers {
		views = append(views, ModifierView{
			Modifier:         modifier,
			MillisecondsLeft: modifierMillisecondsLeft(modifier, tick, milliseconds),
		})
	}
	return views
}

// modifierMillisecondsLeft is how many milliseconds are left of a modifier at the tick, in ticks
// of `milliseconds`: 0 for one that never ends, and at least 1 for one that ends, so that one whose
// tick has come but that is not removed yet is not told as one that never ends.
func modifierMillisecondsLeft(modifier state.Modifier, tick uint64, milliseconds uint32) uint64 {
	if modifier.ExpiresAtTick == 0 {
		return 0
	}
	return max(state.MillisecondsLeft(modifier.ExpiresAtTick, tick, milliseconds), 1)
}

// itemCooldownViews is how many milliseconds are left of each kind of item that the character
// cannot use yet at the tick, in ticks of `milliseconds`.
func (character Character) itemCooldownViews(
	tick uint64, milliseconds uint32,
) []ItemCooldownView {
	var views []ItemCooldownView
	for _, cooldown := range character.itemCooldowns {
		if left := state.MillisecondsLeft(cooldown.readyAtTick, tick, milliseconds); left > 0 {
			views = append(views, ItemCooldownView{ItemID: cooldown.itemID, MillisecondsLeft: left})
		}
	}
	return views
}

// skillCooldownViews is how many milliseconds are left of each skill that the character owns and
// cannot use yet at the tick, in ticks of `milliseconds`.
func (character Character) skillCooldownViews(
	tick uint64, milliseconds uint32,
) []SkillCooldownView {
	var views []SkillCooldownView
	for _, skill := range character.skills {
		if left := state.MillisecondsLeft(skill.ReadyAtTick, tick, milliseconds); left > 0 {
			views = append(views, SkillCooldownView{SkillID: skill.ID, MillisecondsLeft: left})
		}
	}
	return views
}

// teaches reports whether the stack taught a skill that the character has in a slot.
func (character Character) teaches(id state.InventoryItemID) bool {
	_, found := character.skillSlotIndexOf(id)
	return found
}

// skillSlotIndexOf returns the index of the slot of the skill that the stack taught, and false
// when it taught none.
func (character Character) skillSlotIndexOf(id state.InventoryItemID) (int, bool) {
	index := slices.IndexFunc(character.skillSlots, func(slot SkillSlot) bool {
		return !slot.IsEmpty() && slot.inventoryItemID == id
	})
	return index, index >= 0
}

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

// SetPlayerID sets the person who plays the character.
func (character *Character) SetPlayerID(playerID state.PlayerID) { character.playerID = playerID }

// SetLookID sets the look that the player of the character chose.
func (character *Character) SetLookID(lookID state.LookID) { character.lookID = lookID }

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
	characterID state.CharacterID, characterTemplate state.CharacterTemplate, group state.Group,
	spawnerID state.EntityID,
) (Character, error) {
	character, err := NewCharacter(characterID, characterTemplate.Name, characterTemplate.Stats)
	if err != nil {
		return Character{}, err
	}
	character.SetSkills(characterTemplate.Skills.Clone())
	character.progress = characterTemplate.Progress
	character.SetGroup(group)
	character.species, character.formID = characterTemplate.Species, characterTemplate.Form
	character.lookID, character.way = characterTemplate.LookID, characterTemplate.Way.Clone()
	character.spawnerID, character.corpseTicks, character.auto = spawnerID,
		characterTemplate.CorpseTicks, characterTemplate.Auto
	character.qiFromMajorRealm = characterTemplate.QiFromMajorRealm
	character.inventory = NewInventory(characterTemplate.InventorySlotCount)
	if characterTemplate.EquipmentSlotCount > 0 {
		character.equipment = make([]InventorySlot, characterTemplate.EquipmentSlotCount)
	}
	character.weaponEquipmentSlot = characterTemplate.WeaponEquipmentSlot
	if characterTemplate.SkillSlotCount > 0 {
		character.skillSlots = make([]SkillSlot, characterTemplate.SkillSlotCount)
	}
	if characterTemplate.UsableItemSlotCount > 0 {
		character.usableItemSlots = make([]state.ItemID, characterTemplate.UsableItemSlotCount)
	}
	return character, nil
}

// Species is what the character is: a person, or a monster.
func (character Character) Species() state.Species { return character.species }

// FormID is the form of its species that the character is in.
func (character Character) FormID() state.FormID { return character.formID }

// HitsTaken is how many times the character was hit since it took its form.
func (character Character) HitsTaken() uint32 { return character.hitsTaken }

// Way is the way that a townsfolk walks.
func (character Character) Way() state.Way { return character.way }

// SpawnerID is the spawner that made the character, 0 when none did.
func (character Character) SpawnerID() state.EntityID { return character.spawnerID }

// BodyHidden says whether the body of the character, dead, is off the ground for the others.
func (character Character) BodyHidden() bool { return character.bodyHidden }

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

// decodeEquipment reads the slots of equipment that Character.Encode wrote: nil for none. It
// returns binary.ErrShort also for a number of slots that the bytes left cannot hold.
func decodeEquipment(reader *binary.Reader) ([]InventorySlot, error) {
	return decodeList(reader, decodeInventorySlot)
}

// decodeModifiers reads the modifiers that Character.Encode wrote, as decodeEquipment.
func decodeModifiers(reader *binary.Reader) ([]state.Modifier, error) {
	return decodeList(reader, state.DecodeModifier)
}

// decodeList reads a count and that many values: nil for none, and binary.ErrShort for a count
// that the bytes left cannot hold.
func decodeList[T any](reader *binary.Reader, decode func(*binary.Reader) T) ([]T, error) {
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if count > uint64(reader.Left()) {
		return nil, binary.ErrShort
	}
	if count == 0 {
		return nil, nil
	}
	values := make([]T, count)
	for index := range values {
		values[index] = decode(reader)
	}
	return values, reader.Err()
}

// BreakthroughMillisecondsLeft is how many milliseconds are left before the character can try a
// breakthrough again at the tick, in ticks of `milliseconds`, 0 when it can.
func (character Character) BreakthroughMillisecondsLeft(tick uint64, milliseconds uint32) uint64 {
	return state.MillisecondsLeft(character.progress.BreakthroughReadyTick, tick, milliseconds)
}
