package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ItemEntity is an item lying on the ground of a zonelayer. It can be picked up for as long as it
// is in the state; what removes it when its time is up is ZoneLayerItemEntityRemoveAction.
type ItemEntity struct {
	// where it lies
	entityID state.EntityID
	pos      state.Vec
	rad      int32

	// what it is, how many of that kind lie together, and how many ticks it lies on the ground
	// before ZoneLayerItemEntityRemoveAction takes it off (0 means never; it starts again each
	// time the item is put on the ground)
	itemID state.ItemID
	count  uint32
	expiry uint64
}

// NewItemEntity makes a stack of count items of a kind on the ground, which is removed at the tick
// expiry (0 for never).
func NewItemEntity(
	id state.EntityID, pos state.Vec, itemID state.ItemID, count uint32, expiry uint64,
) ItemEntity {
	return ItemEntity{entityID: id, pos: pos, itemID: itemID, count: count, expiry: expiry}
}

func (itemEntity ItemEntity) ID() state.EntityID { return itemEntity.entityID }

func (itemEntity ItemEntity) KindID() state.KindID { return state.ItemKindID }

func (itemEntity ItemEntity) Position() state.Vec { return itemEntity.pos }

func (itemEntity ItemEntity) Radius() int32 { return itemEntity.rad }

func (itemEntity ItemEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(itemEntity.pos, itemEntity.rad)
}

func (itemEntity ItemEntity) MovedTo(pos state.Vec) state.Entity {
	itemEntity.pos = pos
	return itemEntity
}

func (itemEntity ItemEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, itemEntity)
	hasher.U64(uint64(itemEntity.itemID))
	hasher.U64(uint64(itemEntity.count))
	hasher.U64(itemEntity.expiry)
}

func (itemEntity ItemEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(itemEntity.entityID))
	itemEntity.pos.Encode(writer)
	writer.Varint(int64(itemEntity.rad))
	writer.Uvarint(uint64(itemEntity.itemID))
	writer.Uvarint(uint64(itemEntity.count))
	writer.Uvarint(itemEntity.expiry)
}

// ItemID is the kind of item that lies on the ground.
func (itemEntity ItemEntity) ItemID() state.ItemID { return itemEntity.itemID }

// Count is how many items there are in the stack.
func (itemEntity ItemEntity) Count() uint32 { return itemEntity.count }

// Expiry is the tick at which the item is removed, or 0 for never.
func (itemEntity ItemEntity) Expiry() uint64 { return itemEntity.expiry }

func decodeItemEntity(
	reader *binary.Reader, version codec.Version, _ state.SkillEntityDetailDecoder,
) (state.Entity, error) {
	itemEntity := ItemEntity{
		entityID: state.EntityID(reader.Uvarint()),
		pos:      state.DecodeVec(reader, version),
		rad:      reader.Int[int32](),
		itemID:   reader.Uint[state.ItemID](),
		count:    reader.Uint[uint32](),
		expiry:   reader.Uvarint(),
	}
	return itemEntity, reader.Err()
}
