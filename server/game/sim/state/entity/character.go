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
func (e CharacterEntity) SeenBy(visibility state.Visibility) CharacterEntity {
	e.visibility = visibility
	return e
}

// Visibility is who is told of the body.
func (e CharacterEntity) Visibility() state.Visibility { return e.visibility }

func (e CharacterEntity) ID() state.EntityID { return e.entityID }

func (e CharacterEntity) KindID() state.KindID { return state.CharacterKindID }

func (e CharacterEntity) Position() state.Vec { return e.pos }

func (e CharacterEntity) Radius() int32 { return e.rad }

// Facing is where the body looks.
func (e CharacterEntity) Facing() state.Facing { return e.facing }

func (e CharacterEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(e.pos, e.rad)
}

func (e CharacterEntity) Health() int32 { return e.hp }

func (e CharacterEntity) MaxHealth() int32 { return e.maxHp }

func (e CharacterEntity) OnDamage(amount int32) state.DamageableEntity {
	e.hp = max(e.hp-amount, 0)
	return e
}

func (e CharacterEntity) OnHeal(amount int32) state.DamageableEntity {
	e.hp = min(e.hp+amount, e.maxHp)
	return e
}

func (e CharacterEntity) Hash(h *sim.Hasher) {
	state.HashEntity(h, e)
	h.U64(uint64(e.facing))
	h.U64(uint64(e.visibility))
	h.U64(uint64(uint32(e.hp)))
	h.U64(uint64(uint32(e.maxHp)))
}

func (e CharacterEntity) MovedTo(pos state.Vec) state.Entity {
	e.pos = pos
	return e
}

// FacedTo returns the body looking the other way.
func (e CharacterEntity) FacedTo(facing state.Facing) CharacterEntity {
	e.facing = facing
	return e
}

func (e CharacterEntity) Encode(w *binary.Writer) {
	w.Uvarint(uint64(e.entityID))
	e.pos.Encode(w)
	w.Varint(int64(e.rad))
	w.Varint(int64(e.hp))
	w.Varint(int64(e.maxHp))
	w.Uint8(uint8(e.facing))
	w.Uint8(uint8(e.visibility))
}

func decodeCharacterEntity(
	r *binary.Reader, version codec.Version, _ state.SkillDecoder,
) (state.Entity, error) {
	e := CharacterEntity{
		entityID:   state.EntityID(r.Uvarint()),
		pos:        state.DecodeVec(r, version),
		rad:        r.Int[int32](),
		hp:         r.Int[int32](),
		maxHp:      r.Int[int32](),
		facing:     state.Facing(r.Uint8()),
		visibility: state.Visibility(r.Uint8()),
	}
	return e, r.Err()
}
