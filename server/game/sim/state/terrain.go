package state

// TerrainKind is a kind of ground that a cell of the map may be, besides the walls: a road. The
// kinds do not exclude one another, a cell may be of any of them, so the map keeps one set of
// cells for each kind. The number of a kind is written (the map is in a checkpoint and in the
// log) and told to the clients, so a kind is only added, with the next number, and never changed
// or reused (R11).
type TerrainKind uint8

const (
	// TerrainRoad is a road: a character is faster on it (`terrain.road.speed_delta_per_second`)
	TerrainRoad TerrainKind = 1
)

// MaxTerrainKind is the highest number that a kind may have: a set of kinds holds one bit for
// each.
const MaxTerrainKind TerrainKind = 63

// Terrains is the set of the kinds that a cell is of.
type Terrains uint64

// Has says whether the kind is in the set.
func (terrains Terrains) Has(kind TerrainKind) bool { return terrains&(1<<kind) != 0 }

// With returns the set with the kind added.
func (terrains Terrains) With(kind TerrainKind) Terrains { return terrains | 1<<kind }
