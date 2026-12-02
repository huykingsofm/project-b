package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerEntity is a place where monsters of a species appear. It belongs to a zone, which makes it
// when the world asks (the world reads the configuration and registers the group of its monsters)
// and sends a copy to every zonelayer it has, once each; the zonelayer keeps its own count of the
// monsters that it made. It is not in the grid, so no client is told of it.
//
// The template holds a list of skills that is never changed in place, in the zone and in each
// zonelayer: a spawner is replaced, not edited (R13).
type SpawnerEntity struct {
	entityID state.EntityID
	spec     state.SpawnerSpec
	template state.CharacterTemplate
	group    state.Group
}

// NewSpawnerEntity makes the spawner of the spec, with the template of its monsters and the group
// that they are in.
func NewSpawnerEntity(
	id state.EntityID, spec state.SpawnerSpec, template state.CharacterTemplate,
	group state.Group,
) SpawnerEntity {
	return SpawnerEntity{entityID: id, spec: spec, template: template, group: group}
}

// Clone returns a spawner that shares nothing with this one: its template holds a list of skills.
func (e SpawnerEntity) Clone() SpawnerEntity {
	e.template = e.template.Clone()
	return e
}

// ID is the ID of the spawner in its zone.
func (e SpawnerEntity) ID() state.EntityID { return e.entityID }

// KindID is the kind of a spawner.
func (SpawnerEntity) KindID() state.KindID { return state.SpawnerKindID }

// Position is the center of the place.
func (e SpawnerEntity) Position() state.Vec { return e.spec.Center }

// BoundingBox is the smallest rectangle that holds the place.
func (e SpawnerEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(e.spec.Center, e.spec.Radius)
}

// MovedTo returns the spawner with its center at pos.
func (e SpawnerEntity) MovedTo(pos state.Vec) state.Entity {
	e.spec.Center = pos
	return e
}

// Spec is where, how many and how often.
func (e SpawnerEntity) Spec() state.SpawnerSpec { return e.spec }

// Template is what each monster of the spawner is made from.
func (e SpawnerEntity) Template() state.CharacterTemplate { return e.template }

// Group is the group that the monsters of the spawner are in.
func (e SpawnerEntity) Group() state.Group { return e.group }

// Hash adds what the spawner is made of to the hash: what Encode writes.
func (e SpawnerEntity) Hash(h *sim.Hasher) {
	state.HashEntity(h, e)
	var w binary.Writer
	e.Encode(&w)
	h.Bytes(w.B)
}

// Encode writes the spawner.
func (e SpawnerEntity) Encode(w *binary.Writer) {
	w.Uvarint(uint64(e.entityID))
	e.spec.Encode(w)
	e.template.Encode(w)
	e.group.Encode(w)
}

// DecodeSpawnerEntity reads what Encode wrote, with the decoder for the skills of the template.
func DecodeSpawnerEntity(
	r *binary.Reader, version codec.Version, skills state.SkillDecoder,
) (SpawnerEntity, error) {
	e := SpawnerEntity{entityID: state.EntityID(r.Uvarint())}
	var err error
	if e.spec, err = state.DecodeSpawnerSpec(r, version); err != nil {
		return SpawnerEntity{}, err
	}
	if e.template, err = state.DecodeCharacterTemplate(r, version, skills); err != nil {
		return SpawnerEntity{}, err
	}
	if e.group, err = state.DecodeGroup(r); err != nil {
		return SpawnerEntity{}, err
	}
	return e, r.Err()
}

func decodeSpawnerEntity(
	r *binary.Reader, version codec.Version, skills state.SkillDecoder,
) (state.Entity, error) {
	return DecodeSpawnerEntity(r, version, skills)
}
