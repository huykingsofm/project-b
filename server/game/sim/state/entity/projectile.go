package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ProjectileEntity is a thing that a skill throws: it flies from its origin on the line toward a
// point, starting StartUnits from the origin, UnitsPerTick a tick, until it is RangeUnits from the
// origin. Where it is follows from how far it has flown (state.PointAlong), so the client works out
// the same positions. It is a value: what it has hit is kept by the action that moves it.
type ProjectileEntity struct {
	entityID state.EntityID
	pos      state.Vec
	rad      int32

	// the skill that threw it
	skillID state.SkillID

	// the line it flies on, from where it starts to where it ends, as distances from the origin
	origin, toward         state.Vec
	startUnits, rangeUnits int32

	// how fast it flies: in units a second, which the client is told, and in units a tick of the
	// zonelayer that it was thrown in, worked out from it (state.RoundedPerTick)
	speedPerSecond, unitsPerTick int32

	// how far it has flown from where it started
	travelledUnits int32
}

// NewProjectileEntity makes a projectile that starts startUnits from the origin on the line toward
// the point, and flies unitsPerTick a tick until it is rangeUnits from the origin.
func NewProjectileEntity(
	id state.EntityID, skillID state.SkillID, origin, toward state.Vec,
	radius, startUnits, rangeUnits, speedPerSecond, unitsPerTick int32,
) ProjectileEntity {
	return ProjectileEntity{
		entityID: id, pos: state.PointAlong(origin, toward, startUnits), rad: radius,
		skillID: skillID,
		origin:  origin, toward: toward, startUnits: startUnits, rangeUnits: rangeUnits,
		speedPerSecond: speedPerSecond, unitsPerTick: unitsPerTick,
	}
}

func (projectile ProjectileEntity) ID() state.EntityID { return projectile.entityID }

func (projectile ProjectileEntity) KindID() state.KindID { return state.ProjectileKindID }

func (projectile ProjectileEntity) Position() state.Vec { return projectile.pos }

// Radius is how far from its middle it hits a body.
func (projectile ProjectileEntity) Radius() int32 { return projectile.rad }

func (projectile ProjectileEntity) BoundingBox() state.Rect {
	return state.BoundingBoxAround(projectile.pos, projectile.rad)
}

// MovedTo is the projectile at another position, on its line or not: a projectile is moved by
// Advanced, and this is for what moves any entity.
func (projectile ProjectileEntity) MovedTo(pos state.Vec) state.Entity {
	projectile.pos = pos
	return projectile
}

// Flight is what a viewer is told of how it flies.
func (projectile ProjectileEntity) Flight() state.ProjectileFlight {
	return state.ProjectileFlight{
		Origin: projectile.origin, Toward: projectile.toward,
		StartUnits: projectile.startUnits, RangeUnits: projectile.rangeUnits,
		DistanceUnits: projectile.DistanceUnits(), SpeedPerSecond: projectile.speedPerSecond,
		SkillID: projectile.skillID,
	}
}

// Origin and Toward are the two positions of the line that it flies on.
func (projectile ProjectileEntity) Origin() state.Vec { return projectile.origin }

func (projectile ProjectileEntity) Toward() state.Vec { return projectile.toward }

// DistanceUnits is how far it is from the origin.
func (projectile ProjectileEntity) DistanceUnits() int32 {
	return projectile.startUnits + projectile.travelledUnits
}

// Spent reports whether it has reached the end of its range.
func (projectile ProjectileEntity) Spent() bool {
	return projectile.DistanceUnits() >= projectile.rangeUnits
}

// Advanced is the projectile after a tick of flight: UnitsPerTick further, and no further than the
// end of its range.
func (projectile ProjectileEntity) Advanced() ProjectileEntity {
	left := max(projectile.rangeUnits-projectile.DistanceUnits(), 0)
	projectile.travelledUnits += min(projectile.unitsPerTick, left)
	projectile.pos = state.PointAlong(
		projectile.origin, projectile.toward, projectile.DistanceUnits(),
	)
	return projectile
}

func (projectile ProjectileEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, projectile)
	hasher.U64(uint64(projectile.skillID))
	hasher.U64(uint64(uint32(projectile.origin.X)))
	hasher.U64(uint64(uint32(projectile.origin.Y)))
	hasher.U64(uint64(uint32(projectile.toward.X)))
	hasher.U64(uint64(uint32(projectile.toward.Y)))
	hasher.U64(uint64(uint32(projectile.startUnits)))
	hasher.U64(uint64(uint32(projectile.rangeUnits)))
	hasher.U64(uint64(uint32(projectile.speedPerSecond)))
	hasher.U64(uint64(uint32(projectile.unitsPerTick)))
	hasher.U64(uint64(uint32(projectile.travelledUnits)))
}

func (projectile ProjectileEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(projectile.entityID))
	projectile.pos.Encode(writer)
	writer.Varint(int64(projectile.rad))
	writer.Uvarint(uint64(projectile.skillID))
	projectile.origin.Encode(writer)
	projectile.toward.Encode(writer)
	writer.Varint(int64(projectile.startUnits))
	writer.Varint(int64(projectile.rangeUnits))
	writer.Varint(int64(projectile.speedPerSecond))
	writer.Varint(int64(projectile.unitsPerTick))
	writer.Varint(int64(projectile.travelledUnits))
}

func decodeProjectileEntity(
	reader *binary.Reader, version codec.Version, _ state.SkillDecoder,
) (state.Entity, error) {
	projectile := ProjectileEntity{
		entityID:       state.EntityID(reader.Uvarint()),
		pos:            state.DecodeVec(reader, version),
		rad:            reader.Int[int32](),
		skillID:        reader.Uint[state.SkillID](),
		origin:         state.DecodeVec(reader, version),
		toward:         state.DecodeVec(reader, version),
		startUnits:     reader.Int[int32](),
		rangeUnits:     reader.Int[int32](),
		speedPerSecond: reader.Int[int32](),
		unitsPerTick:   reader.Int[int32](),
		travelledUnits: reader.Int[int32](),
	}
	return projectile, reader.Err()
}
