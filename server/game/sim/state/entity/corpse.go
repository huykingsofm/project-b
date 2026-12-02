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
func (e CorpseEntity) SeenBy(visibility state.Visibility) CorpseEntity {
	e.visibility = visibility
	return e
}

// Visibility is who is told of the corpse.
func (e CorpseEntity) Visibility() state.Visibility { return e.visibility }

func (e CorpseEntity) ID() state.EntityID { return e.entityID }

func (e CorpseEntity) KindID() state.KindID { return e.kind }

func (e CorpseEntity) Position() state.Vec { return e.pos }

func (e CorpseEntity) Radius() int32 { return 0 }

func (e CorpseEntity) BoundingBox() state.Rect { return state.BoundingBoxAround(e.pos, 0) }

func (e CorpseEntity) MovedTo(pos state.Vec) state.Entity {
	e.pos = pos
	return e
}

// Expiry is the tick at which the corpse is removed.
func (e CorpseEntity) Expiry() uint64 { return e.expiry }

func (e CorpseEntity) Hash(h *sim.Hasher) {
	state.HashEntity(h, e)
	h.U64(e.expiry)
	h.U64(uint64(e.visibility))
}

func (e CorpseEntity) Encode(w *binary.Writer) {
	w.Uvarint(uint64(e.entityID))
	e.pos.Encode(w)
	w.Uvarint(e.expiry)
	w.Uint8(uint8(e.visibility))
}

// decodeCorpseEntity reads a corpse of the kind.
func decodeCorpseEntity(
	kind state.KindID,
) func(*binary.Reader, codec.Version, state.SkillDecoder) (state.Entity, error) {
	return func(
		r *binary.Reader, version codec.Version, _ state.SkillDecoder,
	) (state.Entity, error) {
		e := CorpseEntity{
			entityID: state.EntityID(r.Uvarint()), pos: state.DecodeVec(r, version), kind: kind,
			expiry: r.Uvarint(), visibility: state.Visibility(r.Uint8()),
		}
		return e, r.Err()
	}
}
