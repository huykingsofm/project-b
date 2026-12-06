package entity

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ExitEntity is an exit of a zone: an area of its map that leads to another zone. It stands in
// every zonelayer of the zone at once, so it belongs to the zone and not to one of its zonelayers.
type ExitEntity struct {
	entityID state.EntityID
	area     state.Rect // the tiles of the exit, both ends included
	toZoneID sim.StateID
	arrival  state.Vec // where a character comes out in the other zone
}

// NewExitEntity makes an exit: the area that leads to the zone toZoneID, and where a character
// comes out there.
func NewExitEntity(
	id state.EntityID, area state.Rect, toZoneID sim.StateID, arrival state.Vec,
) ExitEntity {
	return ExitEntity{entityID: id, area: area, toZoneID: toZoneID, arrival: arrival}
}

// ID returns the ID of the exit.
func (exitEntity ExitEntity) ID() state.EntityID { return exitEntity.entityID }

// KindID is the kind of an exit.
func (ExitEntity) KindID() state.KindID { return state.ExitKindID }

// Position is the middle of the area.
func (exitEntity ExitEntity) Position() state.Vec {
	return state.Vec{
		X: exitEntity.area.Min.X + (exitEntity.area.Max.X-exitEntity.area.Min.X)/2,
		Y: exitEntity.area.Min.Y + (exitEntity.area.Max.Y-exitEntity.area.Min.Y)/2,
	}
}

// BoundingBox is the area.
func (exitEntity ExitEntity) BoundingBox() state.Rect { return exitEntity.area }

// Contains reports whether the point is in the area.
func (exitEntity ExitEntity) Contains(
	vector state.Vec,
) bool {
	return exitEntity.area.Contains(vector)
}

// Hash adds what the exit is made of to the hash.
func (exitEntity ExitEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, exitEntity)
	hasher.U64(uint64(exitEntity.toZoneID))
	hasher.U64(uint64(uint32(exitEntity.arrival.X)))
	hasher.U64(uint64(uint32(exitEntity.arrival.Y)))
}

// MovedTo returns the exit with its whole area moved so that its position is pos; the arrival
// stays.
func (exitEntity ExitEntity) MovedTo(pos state.Vec) state.Entity {
	at := exitEntity.Position()
	vector := state.Vec{X: pos.X - at.X, Y: pos.Y - at.Y}
	exitEntity.area = state.Rect{
		Min: exitEntity.area.Min.Add(vector), Max: exitEntity.area.Max.Add(vector),
	}
	return exitEntity
}

// Encode writes the exit.
func (exitEntity ExitEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(exitEntity.entityID))
	exitEntity.area.Min.Encode(writer)
	exitEntity.area.Max.Encode(writer)
	writer.Uvarint(uint64(exitEntity.toZoneID))
	exitEntity.arrival.Encode(writer)
}

// Area is the exit, both ends included, in units.
func (exitEntity ExitEntity) Area() state.Rect { return exitEntity.area }

// ToZoneID is the ID of the zone the exit leads to.
func (exitEntity ExitEntity) ToZoneID() sim.StateID { return exitEntity.toZoneID }

// Arrival is where a character comes out in that zone, in units.
func (exitEntity ExitEntity) Arrival() state.Vec { return exitEntity.arrival }

// decodeExitEntity reads what Encode wrote, of the data version given.
func decodeExitEntity(
	reader *binary.Reader, version codec.Version, _ state.SkillEntityDetailDecoder,
) (state.Entity, error) {
	exitEntity := ExitEntity{entityID: state.EntityID(reader.Uvarint())}
	exitEntity.area.Min = state.DecodeVec(reader, version)
	exitEntity.area.Max = state.DecodeVec(reader, version)
	exitEntity.toZoneID = reader.Uint[sim.StateID]()
	exitEntity.arrival = state.DecodeVec(reader, version)
	return exitEntity, reader.Err()
}
