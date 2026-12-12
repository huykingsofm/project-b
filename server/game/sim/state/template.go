package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CharacterTemplate is what a character that the world makes is made from: a person that joins,
// the monster of a spawner, or a townsfolk. It goes in the message that asks the world for the
// character, and has a Clone because it holds lists (R13).
type CharacterTemplate struct {
	Species Species
	// Form is the form of the species that the character is made in
	Form FormID
	Name string
	// LookID is the look that it is drawn with (0: none), and Way the way that it walks, for a
	// townsfolk
	LookID LookID
	Way    Way
	// Stats are the numbers that it is by (its speed, its sight, its radius and who is told of its
	// body included), and it has all its health when it is made; Skills are the skills that it
	// owns when it is made
	Stats  CharacterStats
	Skills Skills
	// Progress is how far it has come when it is made
	Progress CharacterProgress
	// CorpseTicks is how many ticks its corpse lies where it died, 0 for none
	CorpseTicks uint32
	// QiFromMajorRealm is the first major realm in which it holds spiritual qi and energy: below
	// it, it takes in no qi and has no energy (0: from the start)
	QiFromMajorRealm uint32
	// Auto is what it does by itself; its home is the place where it is made
	Auto AutoMode
	// InventorySlotCount is how many slots its inventory has, all empty when it is made: 0 for a
	// character that holds no item
	InventorySlotCount uint32
	// EquipmentSlotCount is how many slots of equipment it has, all empty when it is made, and
	// WeaponEquipmentSlot the one that holds its weapon, which everyone who sees it is told of (a
	// character with fewer slots has none)
	EquipmentSlotCount  uint32
	WeaponEquipmentSlot uint32
	// SkillSlotCount is how many slots of skills it has, which a stack of its inventory fills when
	// it teaches a skill, and UsableItemSlotCount how many slots name a kind of item that it uses
	SkillSlotCount      uint32
	UsableItemSlotCount uint32
}

// DecodeCharacterTemplate reads what Encode wrote, with the decoder for the skills in it.
func DecodeCharacterTemplate(
	reader *binary.Reader, version codec.Version,
) (CharacterTemplate, error) {
	t := CharacterTemplate{
		Species: Species(reader.Uint[uint8]()), Form: FormID(reader.Uint[uint8]()),
		Name: reader.String(), LookID: reader.Uint[LookID](),
	}
	way, err := DecodeWay(reader, version)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Way = way
	stats, err := DecodeCharacterStats(reader)
	if err != nil {
		return CharacterTemplate{}, err
	}
	skills, err := DecodeSkills(reader)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Stats, t.Skills = stats, skills
	progress, err := DecodeCharacterProgress(reader)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Progress = progress
	t.CorpseTicks = reader.Uint[uint32]()
	t.QiFromMajorRealm = reader.Uint[uint32]()
	auto, err := DecodeAutoMode(reader, version)
	if err != nil {
		return CharacterTemplate{}, err
	}
	t.Auto = auto
	t.InventorySlotCount = reader.Uint[uint32]()
	t.EquipmentSlotCount = reader.Uint[uint32]()
	t.WeaponEquipmentSlot = reader.Uint[uint32]()
	t.SkillSlotCount = reader.Uint[uint32]()
	t.UsableItemSlotCount = reader.Uint[uint32]()
	return t, reader.Err()
}

// Clone returns a template that shares nothing with this one.
func (characterTemplate CharacterTemplate) Clone() CharacterTemplate {
	characterTemplate.Skills = characterTemplate.Skills.Clone()
	characterTemplate.Way = characterTemplate.Way.Clone()
	return characterTemplate
}

// Encode writes the template.
func (characterTemplate CharacterTemplate) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(characterTemplate.Species))
	writer.Uvarint(uint64(characterTemplate.Form))
	writer.String(characterTemplate.Name)
	writer.Uvarint(uint64(characterTemplate.LookID))
	characterTemplate.Way.Encode(writer)
	characterTemplate.Stats.Encode(writer)
	characterTemplate.Skills.Encode(writer)
	characterTemplate.Progress.Encode(writer)
	writer.Uvarint(uint64(characterTemplate.CorpseTicks))
	writer.Uvarint(uint64(characterTemplate.QiFromMajorRealm))
	characterTemplate.Auto.Encode(writer)
	writer.Uvarint(uint64(characterTemplate.InventorySlotCount))
	writer.Uvarint(uint64(characterTemplate.EquipmentSlotCount))
	writer.Uvarint(uint64(characterTemplate.WeaponEquipmentSlot))
	writer.Uvarint(uint64(characterTemplate.SkillSlotCount))
	writer.Uvarint(uint64(characterTemplate.UsableItemSlotCount))
}
