package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CorpseEntity is what a monster leaves where it died: it lies for a while, and what removes it
// when its time is up is ZoneLayerCorpseEntityRemoveAction. Its kind says whose it is.
type CorpseEntity struct {
	entityID state.EntityID
	pos      state.Vec
	kind     state.KindID
	// expiry is the tick at which it is removed
	expiry uint64
	// visibility is who is told of the corpse: the ones that see it, or everyone
	visibility state.Visibility
}

// NewCorpseEntity makes the corpse of a kind (a monster of a species) that is removed at the tick
// expiry.
func NewCorpseEntity(
	id state.EntityID, pos state.Vec, kind state.KindID, expiry uint64,
) CorpseEntity {
	return CorpseEntity{entityID: id, pos: pos, kind: kind, expiry: expiry}
}

// SeenBy returns the corpse seen by those that visibility says.
func (corpseEntity CorpseEntity) SeenBy(visibility state.Visibility) CorpseEntity {
	corpseEntity.visibility = visibility
	return corpseEntity
}

// Visibility is who is told of the corpse.
func (corpseEntity CorpseEntity) Visibility() state.Visibility { return corpseEntity.visibility }

func (corpseEntity CorpseEntity) ID() state.EntityID { return corpseEntity.entityID }

func (corpseEntity CorpseEntity) KindID() state.KindID { return corpseEntity.kind }

func (corpseEntity CorpseEntity) Position() state.Vec { return corpseEntity.pos }

func (corpseEntity CorpseEntity) Radius() int32 { return 0 }

func (corpseEntity CorpseEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(corpseEntity.pos, 0)
}

func (corpseEntity CorpseEntity) MovedTo(pos state.Vec) state.Entity {
	corpseEntity.pos = pos
	return corpseEntity
}

// Expiry is the tick at which the corpse is removed.
func (corpseEntity CorpseEntity) Expiry() uint64 { return corpseEntity.expiry }

func (corpseEntity CorpseEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, corpseEntity)
	hasher.U64(corpseEntity.expiry)
	hasher.U64(uint64(corpseEntity.visibility))
}

func (corpseEntity CorpseEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(corpseEntity.entityID))
	corpseEntity.pos.Encode(writer)
	writer.Uvarint(corpseEntity.expiry)
	writer.Uint8(uint8(corpseEntity.visibility))
}

// decodeCorpseEntity reads a corpse of the kind.
func decodeCorpseEntity(
	kind state.KindID,
) func(*binary.Reader, codec.Version, state.SkillEntityDetailDecoder) (state.Entity, error) {
	return func(
		reader *binary.Reader, version codec.Version, _ state.SkillEntityDetailDecoder,
	) (state.Entity, error) {
		corpseEntity := CorpseEntity{
			entityID: state.EntityID(
				reader.Uvarint(),
			), pos: state.DecodeVec(reader, version), kind: kind,
			expiry: reader.Uvarint(), visibility: state.Visibility(reader.Uint8()),
		}
		return corpseEntity, reader.Err()
	}
}
