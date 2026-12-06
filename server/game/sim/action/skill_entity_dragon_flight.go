package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// DragonFlightEntityDetail is how the dragons of dragon flight fly: on the line from Origin toward
// Toward, from StartUnits to RangeUnits from the origin, SpeedPerSecond (UnitsPerTick in the
// zonelayer, state.RoundedPerTick), TravelledUnits so far, hitting what is within RadiusUnits of
// their middle, and trailing BodyUnits behind it. Where they are follows from how far they flew
// (state.PointAlong), so their clients work out the same positions from the speed. A value (R13).
type DragonFlightEntityDetail struct {
	Origin, Toward                      state.Vec
	StartUnits, RangeUnits, RadiusUnits int32
	SpeedPerSecond, UnitsPerTick        int32
	TravelledUnits, BodyUnits           int32
}

func decodeDragonFlightEntityDetail(
	reader *binary.Reader, version codec.Version,
) (state.SkillEntityDetail, error) {
	detail := DragonFlightEntityDetail{
		Origin: state.DecodeVec(reader, version), Toward: state.DecodeVec(reader, version),
		StartUnits: reader.Int[int32](), RangeUnits: reader.Int[int32](),
		RadiusUnits: reader.Int[int32](), SpeedPerSecond: reader.Int[int32](),
		UnitsPerTick: reader.Int[int32](), TravelledUnits: reader.Int[int32](),
		BodyUnits: reader.Int[int32](),
	}
	return detail, reader.Err()
}

// footprintStepUnits is how far apart the squares of the footprint of the dragons are along their
// body.
const footprintStepUnits = 64

// Footprint is what covers the dragons from their head to the end of their body, a square of
// RadiusUnits around a point of every footprintStepUnits of the line, from where they are back to
// BodyUnits behind (no farther back than the origin): whoever sees a part of the body sees them.
func (detail DragonFlightEntityDetail) Footprint(at state.Vec) []state.Rect {
	distance := detail.DistanceUnits()
	rects := []state.Rect{state.BoundingBoxAround(at, detail.RadiusUnits)}
	squares := (detail.BodyUnits + footprintStepUnits - 1) / footprintStepUnits
	for square := int32(1); square <= squares; square++ {
		back := min(square*footprintStepUnits, detail.BodyUnits)
		if distance-back <= 0 {
			break
		}
		point := state.PointAlong(detail.Origin, detail.Toward, distance-back)
		rects = append(rects, state.BoundingBoxAround(point, detail.RadiusUnits))
	}
	return rects
}

// Encode writes the fields of the detail.
func (detail DragonFlightEntityDetail) Encode(writer *binary.Writer) {
	detail.Origin.Encode(writer)
	detail.Toward.Encode(writer)
	for _, number := range [...]int32{
		detail.StartUnits, detail.RangeUnits, detail.RadiusUnits, detail.SpeedPerSecond,
		detail.UnitsPerTick, detail.TravelledUnits, detail.BodyUnits,
	} {
		writer.Varint(int64(number))
	}
}

// Hash adds the fields of the detail to the hash.
func (detail DragonFlightEntityDetail) Hash(hasher *sim.Hasher) {
	for _, number := range [...]int32{
		detail.Origin.X, detail.Origin.Y, detail.Toward.X, detail.Toward.Y, detail.StartUnits,
		detail.RangeUnits, detail.RadiusUnits, detail.SpeedPerSecond, detail.UnitsPerTick,
		detail.TravelledUnits,
	} {
		hasher.U64(uint64(uint32(number)))
	}
}

// DistanceUnits is how far from the origin the dragons are.
func (detail DragonFlightEntityDetail) DistanceUnits() int32 {
	return detail.StartUnits + detail.TravelledUnits
}

// Spent reports whether the dragons reached the end of their range.
func (detail DragonFlightEntityDetail) Spent() bool {
	return detail.DistanceUnits() >= detail.RangeUnits
}

// Position is where the dragons are.
func (detail DragonFlightEntityDetail) Position() state.Vec {
	return state.PointAlong(detail.Origin, detail.Toward, detail.DistanceUnits())
}

// Advanced is the detail after a tick of flight: UnitsPerTick further, and no further than the end
// of the range.
func (detail DragonFlightEntityDetail) Advanced() DragonFlightEntityDetail {
	left := max(detail.RangeUnits-detail.DistanceUnits(), 0)
	detail.TravelledUnits += min(detail.UnitsPerTick, left)
	return detail
}
