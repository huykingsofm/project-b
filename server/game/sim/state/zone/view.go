package zone

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ExitView is what a viewer is told of an exit.
type ExitView struct {
	ID       state.EntityID
	Area     state.Rect
	ToZoneID sim.StateID
	Arrival  state.Vec
}

// ZoneView is what a viewer is told of a zone: its map, with the walls as one bit for each cell,
// and its exits. It is a value that shares nothing with the state it was made from.
type ZoneView struct {
	TickMs      uint32 // how long a tick of the zone is, in milliseconds (0: not told)
	WidthCells  int32
	HeightCells int32
	Walls       []byte
	// Terrain is the cells of each kind of ground that the map has, in the order of the kinds
	Terrain []TerrainView
	Exits   []ExitView
}

// TerrainView is the cells of the map that are of a kind of ground: one bit for each cell, row by
// row, the first cell in the lowest bit of the first byte.
type TerrainView struct {
	Kind state.TerrainKind
	Bits []byte
}
