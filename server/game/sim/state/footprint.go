package state

import "slices"

// Footprint is the rectangles that cover all of a thing (an entity, an effect), and may cover a
// little more: whoever sees a part of one of them sees the thing (docs/sight.md). It is for sight
// alone: what a skill hits is worked out on its true shape by the skill.
type Footprint []Rect

// Clone returns a copy that shares nothing with the footprint.
func (footprint Footprint) Clone() Footprint { return slices.Clone(footprint) }

// Footprinted is an entity whose footprint is not only its bounding box: a thing of a skill whose
// shape is a ring, a band or a line that bends.
type Footprinted interface {
	Footprint() []Rect
}

// FootprintOf is the footprint of the entity: its bounding box, or what the entity says it is.
func FootprintOf(entity Entity) Footprint {
	if footprinted, ok := entity.(Footprinted); ok {
		return footprinted.Footprint()
	}
	return Footprint{entity.BoundingBox()}
}
