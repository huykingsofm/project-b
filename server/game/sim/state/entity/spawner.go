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
func (spawnerEntity SpawnerEntity) Clone() SpawnerEntity {
	spawnerEntity.template = spawnerEntity.template.Clone()
	return spawnerEntity
}

// ID is the ID of the spawner in its zone.
func (spawnerEntity SpawnerEntity) ID() state.EntityID { return spawnerEntity.entityID }

// KindID is the kind of a spawner.
func (SpawnerEntity) KindID() state.KindID { return state.SpawnerKindID }

// Position is the center of the place.
func (spawnerEntity SpawnerEntity) Position() state.Vec { return spawnerEntity.spec.Center }

// BoundingBox is the smallest rectangle that holds the place.
func (spawnerEntity SpawnerEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(spawnerEntity.spec.Center, spawnerEntity.spec.Radius)
}

// MovedTo returns the spawner with its center at pos.
func (spawnerEntity SpawnerEntity) MovedTo(pos state.Vec) state.Entity {
	spawnerEntity.spec.Center = pos
	return spawnerEntity
}

// Spec is where, how many and how often.
func (spawnerEntity SpawnerEntity) Spec() state.SpawnerSpec { return spawnerEntity.spec }

// Template is what each monster of the spawner is made from.
func (
	spawnerEntity SpawnerEntity,
) Template() state.CharacterTemplate {
	return spawnerEntity.template
}

// Group is the group that the monsters of the spawner are in.
func (spawnerEntity SpawnerEntity) Group() state.Group { return spawnerEntity.group }

// Hash adds what the spawner is made of to the hash: what Encode writes.
func (spawnerEntity SpawnerEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, spawnerEntity)
	var writer binary.Writer
	spawnerEntity.Encode(&writer)
	hasher.Bytes(writer.B)
}

// Encode writes the spawner.
func (spawnerEntity SpawnerEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(spawnerEntity.entityID))
	spawnerEntity.spec.Encode(writer)
	spawnerEntity.template.Encode(writer)
	spawnerEntity.group.Encode(writer)
}

// DecodeSpawnerEntity reads what Encode wrote, with the decoder for the skills of the template.
func DecodeSpawnerEntity(
	reader *binary.Reader, version codec.Version, skills state.SkillDecoder,
) (SpawnerEntity, error) {
	spawnerEntity := SpawnerEntity{entityID: state.EntityID(reader.Uvarint())}
	var err error
	if spawnerEntity.spec, err = state.DecodeSpawnerSpec(reader, version); err != nil {
		return SpawnerEntity{}, err
	}
	if spawnerEntity.template, err = state.DecodeCharacterTemplate(
		reader, version, skills,
	); err != nil {
		return SpawnerEntity{}, err
	}
	if spawnerEntity.group, err = state.DecodeGroup(reader); err != nil {
		return SpawnerEntity{}, err
	}
	return spawnerEntity, reader.Err()
}

func decodeSpawnerEntity(
	reader *binary.Reader, version codec.Version, skills state.SkillDecoder,
) (state.Entity, error) {
	return DecodeSpawnerEntity(reader, version, skills)
}
