package tilemap

import "github.com/huykingsofm/project-b/server/game/sim/state"

// seeStep is how many units apart Sees looks at a line: less than a cell.
const seeStep int32 = 8

// seesInLine is Sees.
func seesInLine(
	tileMap *TileMap, from, to state.Vec, radius int32) bool {
	if !tileMap.FreeForBody(from, radius) {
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
		if !tileMap.canMove(previous, next, radius) {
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
