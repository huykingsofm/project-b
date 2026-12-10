package worldfile

import (
	"fmt"
	"slices"

	"github.com/huykingsofm/project-b/server/game/sim/state"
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
	// Terrain has the cells of each kind of ground, by the name of the kind (`road`), as rows in
	// the form of WallRows: WallRowCell is a cell of the kind and any other character is not. The
	// kinds do not exclude one another or the walls: a cell may be of several. A kind that is left
	// out has no cell. What a kind does is in the configuration, not here.
	Terrain map[string][]string `json:"terrain"`
	// Exits are the areas where a character leaves the map, which the world joins to the exits
	// of other maps with its tunnels.
	Exits []MapExit `json:"exits"`
	// Placements are the entities that stand on the map when a zonelayer is made.
	Placements []Placement `json:"placements"`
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

// MapArt is the ground of a map: layers of tiles, from the lowest to the top one, and the picture
// of the whole map.
type MapArt struct {
	Layers []ArtLayer `json:"layers"`
	// Minimap is the path of the picture of the whole map, counted from the cwd of the world, that
	// a client draws as the map of the zone (left out for a map with none): the north is up and
	// the picture is square when the map is.
	Minimap string `json:"minimap"`
}

// ArtLayer is a layer of the ground: the tiles of a tileset, each as the cell it is put in and its
// number in the picture. A cell that is not listed has no tile in this layer.
type ArtLayer struct {
	Name    string   `json:"name"`
	Tileset string   `json:"tileset"`
	Cells   [][3]int `json:"cells"`
}

func (mapFile *MapFile) exit(id string) *MapExit {
	for i := range mapFile.Exits {
		if mapFile.Exits[i].ID == id {
			return &mapFile.Exits[i]
		}
	}
	return nil
}

// wallCells is the cells that WallRows say are walls. The rows are no more than the height of the
// map, and each is as long as its width.
func (mapFile MapFile) wallCells() ([]tilemap.Cell, error) {
	return mapFile.cellsOf(mapFile.WallRows, "walls")
}

// terrain is the cells of each kind of ground that Terrain says, by the number of the kind, in the
// order of the numbers. A name that is not a kind of ground is an error.
func (mapFile MapFile) terrain() ([]tilemap.Terrain, error) {
	names := make([]string, 0, len(mapFile.Terrain))
	for name := range mapFile.Terrain {
		names = append(names, name)
	}
	slices.Sort(names)
	var terrain []tilemap.Terrain
	for _, name := range names {
		kind, ok := terrainKindByName[name]
		if !ok {
			return nil, fmt.Errorf("%q is not a kind of terrain", name)
		}
		cells, err := mapFile.cellsOf(mapFile.Terrain[name], "the terrain "+name)
		if err != nil {
			return nil, err
		}
		terrain = append(terrain, tilemap.Terrain{Kind: kind, Cells: cells})
	}
	return terrain, nil
}

// terrainKindByName is the kind of ground that the maps call each name.
var terrainKindByName = map[string]state.TerrainKind{"road": state.TerrainRoad}

// cellsOf is the cells that the rows mark, with `what` the rows hold, for the errors: no more rows
// than the height of the map, each as long as its width.
func (mapFile MapFile) cellsOf(rows []string, what string) ([]tilemap.Cell, error) {
	if int32(len(rows)) > mapFile.HeightCells {
		return nil, fmt.Errorf(
			"%d rows of %s, the map is %d cells high", len(rows), what, mapFile.HeightCells,
		)
	}
	var cells []tilemap.Cell
	for y, row := range rows {
		if int32(len(row)) != mapFile.WidthCells {
			return nil, fmt.Errorf(
				"the row %d of %s has %d cells, want %d (the width in cells)",
				y, what, len(row), mapFile.WidthCells,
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
