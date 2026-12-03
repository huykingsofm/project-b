package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CharacterEntity is the body of a character in a zonelayer. Which character it is the body of is
// in the state of the zonelayer, not here.
type CharacterEntity struct {
	entityID state.EntityID
	pos      state.Vec
	rad      int32
	hp       int32
	maxHp    int32
	facing   state.Facing
	// visibility is who is told of the body: the ones that see it, or everyone
	visibility state.Visibility
}

// NewCharacterEntity makes the body of a character: where it stands, how far it reaches, and its
// health.
func NewCharacterEntity(
	id state.EntityID, pos state.Vec, radius, health, maxHealth int32,
) CharacterEntity {
	return CharacterEntity{
		entityID: id, pos: pos, rad: radius, hp: health, maxHp: maxHealth,
		facing: state.FacingSouth,
	}
}

// SeenBy returns the body seen by those that visibility says.
func (characterEntity CharacterEntity) SeenBy(visibility state.Visibility) CharacterEntity {
	characterEntity.visibility = visibility
	return characterEntity
}

// Visibility is who is told of the body.
func (characterEntity CharacterEntity) Visibility() state.Visibility {
	return characterEntity.visibility
}

func (characterEntity CharacterEntity) ID() state.EntityID { return characterEntity.entityID }

func (characterEntity CharacterEntity) KindID() state.KindID { return state.CharacterKindID }

func (characterEntity CharacterEntity) Position() state.Vec { return characterEntity.pos }

func (characterEntity CharacterEntity) Radius() int32 { return characterEntity.rad }

// Facing is where the body looks.
func (characterEntity CharacterEntity) Facing() state.Facing { return characterEntity.facing }

func (characterEntity CharacterEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(characterEntity.pos, characterEntity.rad)
}

func (characterEntity CharacterEntity) Health() int32 { return characterEntity.hp }

func (characterEntity CharacterEntity) MaxHealth() int32 { return characterEntity.maxHp }

func (characterEntity CharacterEntity) OnDamage(amount int32) state.DamageableEntity {
	characterEntity.hp = max(characterEntity.hp-amount, 0)
	return characterEntity
}

func (characterEntity CharacterEntity) OnHeal(amount int32) state.DamageableEntity {
	characterEntity.hp = min(characterEntity.hp+amount, characterEntity.maxHp)
	return characterEntity
}

func (characterEntity CharacterEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, characterEntity)
	hasher.U64(uint64(characterEntity.facing))
	hasher.U64(uint64(characterEntity.visibility))
	hasher.U64(uint64(uint32(characterEntity.hp)))
	hasher.U64(uint64(uint32(characterEntity.maxHp)))
}

func (characterEntity CharacterEntity) MovedTo(pos state.Vec) state.Entity {
	characterEntity.pos = pos
	return characterEntity
}

// FacedTo returns the body looking the other way.
func (characterEntity CharacterEntity) FacedTo(facing state.Facing) CharacterEntity {
	characterEntity.facing = facing
	return characterEntity
}

func (characterEntity CharacterEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(characterEntity.entityID))
	characterEntity.pos.Encode(writer)
	writer.Varint(int64(characterEntity.rad))
	writer.Varint(int64(characterEntity.hp))
	writer.Varint(int64(characterEntity.maxHp))
	writer.Uint8(uint8(characterEntity.facing))
	writer.Uint8(uint8(characterEntity.visibility))
}

func decodeCharacterEntity(
	reader *binary.Reader, version codec.Version, _ state.SkillDecoder,
) (state.Entity, error) {
	characterEntity := CharacterEntity{
		entityID:   state.EntityID(reader.Uvarint()),
		pos:        state.DecodeVec(reader, version),
		rad:        reader.Int[int32](),
		hp:         reader.Int[int32](),
		maxHp:      reader.Int[int32](),
		facing:     state.Facing(reader.Uint8()),
		visibility: state.Visibility(reader.Uint8()),
	}
	return characterEntity, reader.Err()
}
