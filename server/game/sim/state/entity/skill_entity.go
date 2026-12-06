package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SkillEntity is a thing that a skill puts in the world and that lasts (the dragons, a ring of
// fire, a band, a crack that spreads): the skill that made it and its caster, where it is, how far
// from its middle it reaches, the tick it was put in the world, and its detail, which the skill
// defines (state.SkillEntityDetail). What it does at each tick is an action of the skill that sets
// itself again, and what it hits is worked out by the skill on its true shape. It is seen by its
// footprint, which its detail gives.
type SkillEntity struct {
	entityID  state.EntityID
	pos       state.Vec
	rad       int32
	skillID   state.SkillID
	casterID  state.CharacterID
	startTick uint64
	detail    state.SkillEntityDetail
}

// NewSkillEntity makes a thing of the skill at the position, reaching radius from it, put in the
// world at the tick startTick.
func NewSkillEntity(
	id state.EntityID, skillID state.SkillID, casterID state.CharacterID, startTick uint64,
	at state.Vec, radius int32, detail state.SkillEntityDetail,
) SkillEntity {
	return SkillEntity{
		entityID: id, pos: at, rad: radius, skillID: skillID, casterID: casterID,
		startTick: startTick, detail: detail,
	}
}

func (skillEntity SkillEntity) ID() state.EntityID { return skillEntity.entityID }

func (skillEntity SkillEntity) KindID() state.KindID { return state.SkillEntityKindID }

func (skillEntity SkillEntity) Position() state.Vec { return skillEntity.pos }

// Radius is how far from its middle it reaches.
func (skillEntity SkillEntity) Radius() int32 { return skillEntity.rad }

func (skillEntity SkillEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(skillEntity.pos, skillEntity.rad)
}

// Footprint is what covers it, which its detail gives.
func (skillEntity SkillEntity) Footprint() []state.Rect {
	return skillEntity.detail.Footprint(skillEntity.pos)
}

// MovedTo is the thing at another position, with the same detail.
func (skillEntity SkillEntity) MovedTo(pos state.Vec) state.Entity {
	skillEntity.pos = pos
	return skillEntity
}

// Changed is the thing at the position, reaching radius, with the detail: what an action of its
// skill makes of it at a tick.
func (skillEntity SkillEntity) Changed(
	at state.Vec, radius int32, detail state.SkillEntityDetail,
) SkillEntity {
	skillEntity.pos, skillEntity.rad, skillEntity.detail = at, radius, detail
	return skillEntity
}

// SkillID is the skill that made it, and CasterID the character that cast it.
func (skillEntity SkillEntity) SkillID() state.SkillID { return skillEntity.skillID }

func (skillEntity SkillEntity) CasterID() state.CharacterID { return skillEntity.casterID }

// StartTick is the tick it was put in the world: its clients work out what changes by time alone
// from how long ago that was.
func (skillEntity SkillEntity) StartTick() uint64 { return skillEntity.startTick }

// Detail is what it holds of its skill.
func (skillEntity SkillEntity) Detail() state.SkillEntityDetail { return skillEntity.detail }

func (skillEntity SkillEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, skillEntity)
	hasher.U64(uint64(skillEntity.skillID))
	hasher.U64(uint64(skillEntity.casterID))
	hasher.U64(skillEntity.startTick)
	hasher.U64(uint64(uint32(skillEntity.pos.X)))
	hasher.U64(uint64(uint32(skillEntity.pos.Y)))
	skillEntity.detail.Hash(hasher)
}

func (skillEntity SkillEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(skillEntity.entityID))
	skillEntity.pos.Encode(writer)
	writer.Varint(int64(skillEntity.rad))
	writer.Uvarint(uint64(skillEntity.skillID))
	writer.Uvarint(uint64(skillEntity.casterID))
	writer.Uvarint(skillEntity.startTick)
	skillEntity.detail.Encode(writer)
}

func decodeSkillEntity(
	reader *binary.Reader, version codec.Version, details state.SkillEntityDetailDecoder,
) (state.Entity, error) {
	skillEntity := SkillEntity{
		entityID:  state.EntityID(reader.Uvarint()),
		pos:       state.DecodeVec(reader, version),
		rad:       reader.Int[int32](),
		skillID:   reader.Uint[state.SkillID](),
		casterID:  reader.Uint[state.CharacterID](),
		startTick: reader.Uvarint(),
	}
	if err := reader.Err(); err != nil {
		return nil, err
	}
	detail, err := details.DecodeSkillEntityDetail(skillEntity.skillID, reader, version)
	if err != nil {
		return nil, err
	}
	skillEntity.detail = detail
	return skillEntity, reader.Err()
}
