package worldfile

import (
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// MapFile is the file of a map: where the walls are, where characters appear, where they may leave,
// which entities stand on it when a zonelayer is made, and what the ground looks like.
type MapFile struct {
	// WidthCells and HeightCells are the size of the map in cells.
	WidthCells  int32 `json:"widthCells"`
	HeightCells int32 `json:"heightCells"`
	// Spawn is where characters appear, in units.
	Spawn Point `json:"spawn"`
	// WallRows has one string for each row of cells, from the top, one character for each cell:
	// WallRowCell is a wall and any other character is free. A row that is left out is free. Only
	// the ground has walls here: the things that stand on it block by their own collision.
	WallRows []string `json:"wallRows"`
	// Exits are the areas where a character leaves the map, which the world joins to the exits
	// of other maps with its tunnels.
	Exits []MapExit `json:"exits"`
	// Placements are the entities that stand on the map when a zonelayer is made.
	Placements []Placement `json:"placements"`
	// Spawners are the places where monsters appear when a zonelayer is made.
	Spawners []MapSpawner `json:"spawners"`
	// Art is what the ground looks like, for the clients; a map without it is drawn as nothing.
	Art *MapArt `json:"art"`
}

// MapExit is an area of a map, in cells (both ends included), that leads away, and where a
// character comes out, in units, when it arrives by a tunnel that ends here.
type MapExit struct {
	ID      string `json:"id"`
	Min     Point  `json:"min"`
	Max     Point  `json:"max"`
	Arrival Point  `json:"arrival"`
}

// Placement is an entity of a type, put on the map with the top left corner of its rectangle at
// Origin, in units, and drawn at a Scale (1 when it is left out).
type Placement struct {
	Type   string  `json:"type"`
	Origin Point   `json:"origin"`
	Scale  float64 `json:"scale"`
}

// MapArt is the ground of a map: layers of tiles, from the lowest to the top one.
type MapArt struct {
	Layers []ArtLayer `json:"layers"`
}

// ArtLayer is a layer of the ground: the tiles of a tileset, each as the cell it is put in and its
// number in the picture. A cell that is not listed has no tile in this layer.
type ArtLayer struct {
	Name    string   `json:"name"`
	Tileset string   `json:"tileset"`
	Cells   [][3]int `json:"cells"`
}

// MapSpawner is a place where monsters of a species appear: a circle of units round a center. How
// many of them live at once, how often one that is missing appears and what a monster of the
// species is are in the configuration, since a map holds places and nothing else.
type MapSpawner struct {
	Species string `json:"species"`
	Center  Point  `json:"center"`
	Radius  int32  `json:"radius"`
}

func (m *MapFile) exit(id string) *MapExit {
	for i := range m.Exits {
		if m.Exits[i].ID == id {
			return &m.Exits[i]
		}
	}
	return nil
}

// wallCells is the cells that WallRows say are walls. The rows are no more than the height of the
// map, and each is as long as its width.
func (m MapFile) wallCells() ([]tilemap.Cell, error) {
	if int32(len(m.WallRows)) > m.HeightCells {
		return nil, fmt.Errorf(
			"%d rows of walls, the map is %d cells high", len(m.WallRows), m.HeightCells,
		)
	}
	var cells []tilemap.Cell
	for y, row := range m.WallRows {
		if int32(len(row)) != m.WidthCells {
			return nil, fmt.Errorf(
				"the row %d of walls has %d cells, want %d (the width in cells)",
				y, len(row), m.WidthCells,
			)
		}
		for x := range len(row) {
			if row[x] == WallRowCell {
				cells = append(cells, tilemap.Cell{X: int32(x), Y: int32(y)})
			}
		}
	}
	return cells, nil
}
