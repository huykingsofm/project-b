package state

import "math"

// PointAlong is the position `distance` units from `from` on the line toward `toward`, each
// coordinate rounded to the nearest unit with a half rounded up. It takes one square root and
// otherwise adds, multiplies and divides, which every machine and the client do the same way (R9).
// It is `from` when the two positions are the same, since such a line has no direction.
func PointAlong(from, toward Vec, distance int32) Vec {
	deltaX, deltaY := float64(toward.X)-float64(from.X), float64(toward.Y)-float64(from.Y)
	// each product is converted before the sum, so no machine fuses them (R9)
	length := math.Sqrt(float64(deltaX*deltaX) + float64(deltaY*deltaY))
	if length == 0 {
		return from
	}
	return Vec{
		X: from.X + int32(math.Floor(deltaX*float64(distance)/length+0.5)),
		Y: from.Y + int32(math.Floor(deltaY*float64(distance)/length+0.5)),
	}
}

// ProjectileFlight is what a viewer is told of how a projectile flies: the line, from Origin toward
// Toward, where it starts and ends on it and how far it is now, as distances from the origin, and
// its speed in units a second (in time, not in ticks, R9), and the skill that threw it. The client
// works out where it is from it as the server does (PointAlong).
type ProjectileFlight struct {
	Origin, Toward                        Vec
	StartUnits, RangeUnits, DistanceUnits int32
	SpeedPerSecond                        int32
	SkillID                               SkillID
}
