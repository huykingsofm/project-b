package tilemap

import "github.com/huykingsofm/project-b/server/game/sim/state"

// seeStep is how many units apart Sees looks at a line: less than a cell.
const seeStep int32 = 8

// Sees reports whether a body of the radius can go in a straight line from one position to another:
// it looks at the line every 8 units, so no wall is jumped over. It uses integers only, and the
// client holds the same rule (Collision.sees).
func (m *TileMap) Sees(from, to state.Vec, radius int32) bool {
	if !m.FreeForBody(from, radius) {
		return false
	}
	dx, dy := int64(to.X)-int64(from.X), int64(to.Y)-int64(from.Y)
	steps := (max(abs64(dx), abs64(dy)) + int64(seeStep) - 1) / int64(seeStep)
	previous := from
	for k := int64(1); k <= steps; k++ {
		next := state.Vec{
			X: from.X + int32(dx*k/steps),
			Y: from.Y + int32(dy*k/steps),
		}
		if !m.canMove(previous, next, radius) {
			return false
		}
		previous = next
	}
	return true
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
