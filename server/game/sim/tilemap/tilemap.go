// Package tilemap holds the map of a zone: its size, the places that cannot be walked on, and
// where characters appear. A map is laid out and walked on in cells (CellSize units), the grain
// that a wall is told at. It never changes while it is played, so the state of the zone holds it
// and every copy of that state shares it. A zonelayer that wants to look at it reads it from the
// state of its zone.
package tilemap

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/bitset"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CellSize is how many units a cell is wide and high: one of the roots of the game, which the
// server and the client both hold, and the grain of the walls, so a body is stopped within this
// many units of what it cannot stand on. A unit is a pixel of the art. It must not be changed once
// the game is in production: every position, radius and distance is in units, and what was written
// (logs, checkpoints, maps) and what the client holds would mean something else. A step of a body
// is always shorter than a cell.
const CellSize int32 = 16

// The root of the game, told to the clients when they log in and never changed after the first
// configuration: the document must give the value that this program is built with.
var _ = config.NewVar[int32](
	"world.cell_unit", config.Fixed, config.Public, mustBe[int32](CellSize),
)

// The largest map: positions are int32 units, so a side of 2^22 cells (2^26 units) fits; a map of
// 2^28 cells in all takes 32 MiB of bits.
const (
	maxSide  = 1 << 22
	maxCells = 1 << 28
)

// ErrInvalid is wrapped by the error of New when a map is not well formed.
var ErrInvalid = errors.New("tilemap: the map is not well formed")

// AreaOf returns the area, in units, of the cells from min to max, both included.
func AreaOf(min, max Cell) state.Rect {
	return state.Rect{
		Min: state.Vec{X: min.X * CellSize, Y: min.Y * CellSize},
		Max: state.Vec{X: (max.X+1)*CellSize - 1, Y: (max.Y+1)*CellSize - 1},
	}
}

// Cell is a coordinate of the map in cells: which cell, not where inside it.
type Cell struct{ X, Y int32 }

// CellOf returns the cell that the position is in.
func CellOf(vec state.Vec) Cell { return cellAt(int64(vec.X), int64(vec.Y)) }

func cellOf(vec state.Vec) Cell { return CellOf(vec) }

// cellAt returns the cell of a position given in 64 bits, so that a position plus a radius never
// wraps around.
func cellAt(x, y int64) Cell {
	return Cell{X: int32(floorDiv(x, int64(CellSize))), Y: int32(floorDiv(y, int64(CellSize)))}
}

// TileMap is the map of a zone. It never changes after it is made, and every copy of a zone state
// shares it, so everything in it is private and read through methods.
type TileMap struct {
	cols, rows int32 // in cells
	spawn      state.Vec
	blocked    *bitset.Array // one bit for each cell, row by row
	// terrain is the kinds of ground that cells are, besides the walls: one set of cells for each
	// kind, in the order of the numbers of the kinds, with no kind twice
	terrain []terrainLayer
	// occupancy, when it is not nil, says which cells are also taken, by things that stand on the
	// map and may change: it is set on a copy of the map that a body walks on (WithOccupancy)
	occupancy *Occupancy
}

// terrainLayer is the cells that are of one kind of ground: one bit for each cell, row by row.
type terrainLayer struct {
	kind state.TerrainKind
	bits *bitset.Array
}

// Clone returns a copy that shares nothing with the layer.
func (layer terrainLayer) Clone() terrainLayer {
	return terrainLayer{kind: layer.kind, bits: layer.bits.Clone()}
}

// Terrain is the cells of a map that are of a kind of ground: the cells may be of other kinds as
// well, and may be walls.
type Terrain struct {
	Kind  state.TerrainKind
	Cells []Cell
}

// WithOccupancy returns a map that is the same as this one and also has the cells that the
// occupancy says are taken as walls. It shares the walls, so it costs one small value, and it
// changes nothing of the map that it is made from: the map of a zone never changes, and what
// stands on the map is held by the zonelayer.
func (tileMap *TileMap) WithOccupancy(occupancy *Occupancy) ReadOnlyTileMap {
	c := *tileMap
	c.occupancy = occupancy
	return &c
}

// Decode reads what Encode wrote, of the data version given.
func Decode(reader *binary.Reader, version codec.Version) (*TileMap, error) {
	m := &TileMap{cols: reader.Int[int32](), rows: reader.Int[int32]()}
	if m.cols < 1 || m.rows < 1 || int64(m.cols)*int64(m.rows) > maxCells {
		if err := reader.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: a map of %d by %d cells", ErrInvalid, m.cols, m.rows)
	}
	m.spawn = state.DecodeVec(reader, version)
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if n > uint64(reader.Left())/8 {
		return nil, fmt.Errorf("%w: %d words of tiles", binary.ErrShort, n)
	}
	words := make([]uint64, 0, n)
	for range n {
		words = append(words, reader.Fixed64())
	}
	var err error
	if m.blocked, err = bitset.FromWords(int(m.cols)*int(m.rows), words); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	layers := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if layers > uint64(state.MaxTerrainKind) {
		return nil, fmt.Errorf("%w: %d kinds of terrain", ErrInvalid, layers)
	}
	for range layers {
		layer, err := decodeTerrainLayer(reader, int(m.cols)*int(m.rows), m.terrain)
		if err != nil {
			return nil, err
		}
		m.terrain = append(m.terrain, layer)
	}
	return m, reader.Err()
}

// decodeTerrainLayer reads one kind of ground of a map of k cells that has the layers before it.
func decodeTerrainLayer(
	reader *binary.Reader, k int, before []terrainLayer,
) (terrainLayer, error) {
	kind := state.TerrainKind(reader.Uvarint())
	n := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return terrainLayer{}, err
	}
	if kind == 0 || kind > state.MaxTerrainKind ||
		len(before) > 0 && kind <= before[len(before)-1].kind {
		return terrainLayer{}, fmt.Errorf("%w: the kind of terrain %d", ErrInvalid, kind)
	}
	if n > uint64(reader.Left())/8 {
		return terrainLayer{}, fmt.Errorf("%w: %d words of terrain", binary.ErrShort, n)
	}
	words := make([]uint64, 0, n)
	for range n {
		words = append(words, reader.Fixed64())
	}
	bits, err := bitset.FromWords(k, words)
	if err != nil {
		return terrainLayer{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return terrainLayer{kind: kind, bits: bits}, nil
}

// New makes a map of cols by rows cells with the given spawn position and walls. It returns an
// error that wraps ErrInvalid and says what is wrong when the map is not well formed: the size is
// at least one cell each way and no larger than the limits above, the walls are inside the map, and
// the spawn is inside the map and not a wall, and each kind of terrain is given once, with its
// cells inside the map. A map has no exit: the world joins two zones with
// exits while the game runs.
func New(
	cols, rows int32, spawn state.Vec, walls []Cell, terrain ...Terrain,
) (*TileMap, error) {
	if cols < 1 || rows < 1 {
		return nil, fmt.Errorf(
			"%w: a map is at least one cell each way, got %d by %d", ErrInvalid, cols, rows,
		)
	}
	if cols > maxSide || rows > maxSide || int64(cols)*int64(rows) > maxCells {
		return nil, fmt.Errorf(
			"%w: a map is at most %d cells on a side and %d cells in all, got %d by %d",
			ErrInvalid, maxSide, maxCells, cols, rows,
		)
	}
	blocked, err := bitset.New(int(cols) * int(rows))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	m := &TileMap{cols: cols, rows: rows, blocked: blocked}
	for _, c := range walls {
		if !m.inside(c) {
			return nil, fmt.Errorf(
				"%w: the wall cell %+v is outside the map of %d by %d cells",
				ErrInvalid, c, m.cols, m.rows,
			)
		}
		m.blocked.Set(int(c.Y)*int(m.cols) + int(c.X))
	}
	if err := m.addTerrain(terrain); err != nil {
		return nil, err
	}
	if !m.free(cellOf(spawn)) {
		return nil, fmt.Errorf("%w: the spawn %+v is outside the map or a wall", ErrInvalid, spawn)
	}
	m.spawn = spawn
	return m, nil
}

// addTerrain puts the kinds of ground in the map, in the order of their numbers.
func (tileMap *TileMap) addTerrain(terrain []Terrain) error {
	sorted := slices.Clone(terrain)
	slices.SortFunc(sorted, func(a, b Terrain) int { return int(a.Kind) - int(b.Kind) })
	for i, ground := range sorted {
		if ground.Kind == 0 || ground.Kind > state.MaxTerrainKind {
			return fmt.Errorf("%w: the kind of terrain %d", ErrInvalid, ground.Kind)
		}
		if i > 0 && sorted[i-1].Kind == ground.Kind {
			return fmt.Errorf("%w: the kind of terrain %d is given twice", ErrInvalid, ground.Kind)
		}
		bits, err := bitset.New(int(tileMap.cols) * int(tileMap.rows))
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		for _, c := range ground.Cells {
			if !tileMap.inside(c) {
				return fmt.Errorf(
					"%w: the cell %+v of the terrain %d is outside the map of %d by %d cells",
					ErrInvalid, c, ground.Kind, tileMap.cols, tileMap.rows,
				)
			}
			bits.Set(int(c.Y)*int(tileMap.cols) + int(c.X))
		}
		tileMap.terrain = append(tileMap.terrain, terrainLayer{kind: ground.Kind, bits: bits})
	}
	return nil
}

// SpawnPosition is where characters appear, which is never a wall.
func (tileMap *TileMap) SpawnPosition() state.Vec { return tileMap.spawn }

// Free reports whether a point can be stood on.
func (tileMap *TileMap) Free(vec state.Vec) bool { return tileMap.free(cellOf(vec)) }

// FreeForBody reports whether a body of the radius, a square that reaches radius units from its
// position on every side (the bounding box of an entity, of any size, a boss may cover many tiles),
// fits at the position: every tile it touches can be stood on. A radius of 0 is a point, and a
// radius below 0 fits nowhere.
func (tileMap *TileMap) FreeForBody(position state.Vec, radius int32) bool {
	if radius < 0 {
		return false
	}
	x, y, r := int64(position.X), int64(position.Y), int64(radius)
	return tileMap.freeCells(cellAt(x-r, y-r), cellAt(x+r, y+r))
}

// CanGo reports whether a body of the radius can go from one position to another that is a step
// away: less than a cell on each axis, which is how far a body goes in a tick. A body that does not
// fit where it is, or that would touch a cell that is a wall or outside the map, cannot. It uses
// integers only, so the client that runs the same rule gets the same answer.
func (tileMap *TileMap) CanGo(from, to state.Vec, radius int32) bool {
	return tileMap.FreeForBody(from, radius) && tileMap.canMove(from, to, radius)
}

// Holds reports whether the area is not empty (its Min is not after its Max) and is in the map: an
// exit is an area of the map.
func (tileMap *TileMap) Holds(area state.Rect) bool {
	return area.Min.X <= area.Max.X && area.Min.Y <= area.Max.Y &&
		area.Min.X >= 0 && area.Min.Y >= 0 &&
		int64(area.Max.X) < int64(tileMap.cols)*int64(CellSize) &&
		int64(area.Max.Y) < int64(tileMap.rows)*int64(CellSize)
}

// Encode writes the map: its size, its spawn, the cells that cannot be walked on, and the cells of
// each kind of terrain.
func (tileMap *TileMap) Encode(writer *binary.Writer) {
	writer.Varint(int64(tileMap.cols))
	writer.Varint(int64(tileMap.rows))
	tileMap.spawn.Encode(writer)
	words := tileMap.blocked.Words()
	writer.Uvarint(uint64(len(words)))
	for _, word := range words {
		writer.Fixed64(word)
	}
	writer.Uvarint(uint64(len(tileMap.terrain)))
	for _, layer := range tileMap.terrain {
		writer.Uvarint(uint64(layer.kind))
		words := layer.bits.Words()
		writer.Uvarint(uint64(len(words)))
		for _, word := range words {
			writer.Fixed64(word)
		}
	}
}

// Clone returns a copy that shares nothing with the map. The map never changes, so the engines
// share one; a command or an action that holds a map is copied with its Clone like anything else
// that holds a reference (R13).
func (tileMap *TileMap) Clone() *TileMap {
	cloned := &TileMap{
		cols: tileMap.cols, rows: tileMap.rows, spawn: tileMap.spawn,
		blocked: tileMap.blocked.Clone(),
	}
	for _, layer := range tileMap.terrain {
		cloned.terrain = append(cloned.terrain, layer.Clone())
	}
	return cloned
}

// FindPath returns the points to go through from a position to a point, the last of which is where
// the move ends: the point itself when it can be stood on and reached, else the place nearest to it
// where the body fits. It returns no point when the body is already there or when there is no way
// that the search finds.
func (tileMap *TileMap) FindPath(
	from, target state.Vec, radius, speed int32, pathOptions PathOptions,
) []state.Vec {
	return findPath(tileMap, from, target, radius, speed, pathOptions)
}

// Sees reports whether a body of the radius can go in a straight line from one position to another:
// it looks at the line every 8 units, so no wall is jumped over. It uses integers only, and the
// client holds the same rule (Collision.sees).
func (tileMap *TileMap) Sees(from, to state.Vec, radius int32) bool {
	return seesInLine(tileMap, from, to, radius)
}

// RandomNearbyPlace is a place near a body, for a body that walks about by itself. It does not
// choose a place: it spreads from the body over the places a cell apart where the body fits, one
// ring of places after another (breadth first), within the limit, and stops after a ring by chance,
// the more likely the nearer the ring is to the end that the limit allows, or at that end; the
// place is one of the last ring. The way to it is the work of FindPath. It says no when the body
// has no place to go to within the limit.
func (tileMap *TileMap) RandomNearbyPlace(
	from state.Vec, radius int32, limit PlaceLimit, random Random,
) (state.Vec, bool) {
	return randomNearbyPlace(tileMap, from, radius, limit, random)
}

// StepWalk is one tick of a walk, for a body of the radius at a position that goes `speed` units a
// tick (never as far as a cell, which is what the rule of the walls needs). It returns the walk
// after the tick and the positions that the body went through in it, a position for each point
// that it reached and the one it is at the end, with the facing of the stretch it ended on. It
// returns no position when the body went nowhere.
func (tileMap *TileMap) StepWalk(
	walk Walk, at state.Vec, speed, radius int32,
) (Walk, []state.Vec, state.Facing) {
	return stepWalk(tileMap, walk, at, speed, radius)
}

func (tileMap *TileMap) inside(cell Cell) bool {
	return cell.X >= 0 && cell.Y >= 0 && cell.X < tileMap.cols && cell.Y < tileMap.rows
}

func (tileMap *TileMap) isWall(cell Cell) bool {
	return tileMap.blocked.Get(int(cell.Y)*int(tileMap.cols)+int(cell.X)) ||
		tileMap.occupancy.Blocked(cell)
}

// free reports whether a character can stand in the cell: it is in the map and not a wall.
func (tileMap *TileMap) free(cell Cell) bool {
	return tileMap.inside(cell) && !tileMap.isWall(cell)
}

// freeCells reports whether every cell from min to max, both included, can be stood on.
func (tileMap *TileMap) freeCells(min, max Cell) bool {
	// A rectangle that is not inside the map has a cell outside it; and one inside is no bigger
	// than the map.
	if !tileMap.inside(min) || !tileMap.inside(max) {
		return false
	}
	run := int(max.X-min.X) + 1
	if tileMap.occupancy != nil {
		run = 1 // the things that stand on the map are told cell by cell
	}
	// A row of cells is bits next to each other, which AnyInRange looks at in a read or two; for a
	// run of a few cells, and for a column (its cells are a width apart), a read of each cell costs
	// less.
	if run < 4 {
		for y := min.Y; y <= max.Y; y++ {
			for x := min.X; x <= max.X; x++ {
				if tileMap.isWall(Cell{X: x, Y: y}) {
					return false
				}
			}
		}
		return true
	}
	for y := min.Y; y <= max.Y; y++ {
		if tileMap.blocked.AnyInRange(int(y)*int(tileMap.cols)+int(min.X), run) {
			return false
		}
	}
	return true
}

// canMove reports whether a body of the radius, at the first position, can be at the second, which
// is no farther than the next row or column of cells on each axis. The cells it touched before are
// free, so it looks only at the new ones: the column and the row that its front enters, as long as
// the body is wide. When it enters a cell in a new row and a new column at once, the two cells
// beside that corner must be free as well, so a body of any size does not slip between two walls.
func (tileMap *TileMap) canMove(from, to state.Vec, radius int32) bool {
	dx, dy := int64(signOf(to.X-from.X)), int64(signOf(to.Y-from.Y))
	r := int64(radius)
	lo := cellAt(int64(to.X)-r, int64(to.Y)-r)
	hi := cellAt(int64(to.X)+r, int64(to.Y)+r)
	before := cellAt(int64(from.X)+dx*r, int64(from.Y)+dy*r)
	after := cellAt(int64(to.X)+dx*r, int64(to.Y)+dy*r)
	if before.X != after.X &&
		!tileMap.freeCells(Cell{X: after.X, Y: lo.Y}, Cell{X: after.X, Y: hi.Y}) {
		return false
	}
	if before.Y != after.Y &&
		!tileMap.freeCells(Cell{X: lo.X, Y: after.Y}, Cell{X: hi.X, Y: after.Y}) {
		return false
	}
	if before.X != after.X && before.Y != after.Y {
		return tileMap.free(Cell{X: after.X, Y: before.Y}) &&
			tileMap.free(Cell{X: before.X, Y: after.Y})
	}
	return true
}

var _ ReadOnlyTileMap = (*TileMap)(nil)

// WidthCells is the width of the map, in cells.
func (tileMap *TileMap) WidthCells() int32 { return tileMap.cols }

// HeightCells is the height of the map, in cells.
func (tileMap *TileMap) HeightCells() int32 { return tileMap.rows }

// WallBits is the walls of the map as one bit for each cell, row by row, the first cell in the
// lowest bit of the first byte: a copy that nothing changes.
func (tileMap *TileMap) WallBits() []byte {
	return tileMap.bytesOf(tileMap.blocked)
}

// bytesOf is the bits of a set of cells as bytes, the first cell in the lowest bit of the first
// byte.
func (tileMap *TileMap) bytesOf(bits *bitset.Array) []byte {
	words := bits.Words()
	bytes := make([]byte, 0, len(words)*8)
	for _, word := range words {
		for shift := 0; shift < 64; shift += 8 {
			bytes = append(bytes, byte(word>>shift))
		}
	}
	return bytes[:(int(tileMap.cols)*int(tileMap.rows)+7)/8]
}

// TerrainKinds are the kinds of ground that the map has cells of, in the order of their numbers.
func (tileMap *TileMap) TerrainKinds() []state.TerrainKind {
	kinds := make([]state.TerrainKind, 0, len(tileMap.terrain))
	for _, layer := range tileMap.terrain {
		kinds = append(kinds, layer.kind)
	}
	return kinds
}

// TerrainBits is the cells of a kind of ground as one bit for each cell, row by row, the first
// cell in the lowest bit of the first byte: a copy that nothing changes, and nothing for a kind
// that the map has none of.
func (tileMap *TileMap) TerrainBits(kind state.TerrainKind) []byte {
	for _, layer := range tileMap.terrain {
		if layer.kind == kind {
			return tileMap.bytesOf(layer.bits)
		}
	}
	return nil
}

// TerrainAt is the kinds of ground that the cell with the position is of: none for a position
// outside the map.
func (tileMap *TileMap) TerrainAt(vec state.Vec) state.Terrains {
	cell := cellOf(vec)
	if !tileMap.inside(cell) {
		return 0
	}
	index := int(cell.Y)*int(tileMap.cols) + int(cell.X)
	var terrains state.Terrains
	for _, layer := range tileMap.terrain {
		if layer.bits.Get(index) {
			terrains = terrains.With(layer.kind)
		}
	}
	return terrains
}

// ReadOnlyTileMap is the read methods of a TileMap, which is what an action may use of the map of a
// zone it reads from the stable view. The map never changes after it is made, and this says so.
type ReadOnlyTileMap interface {
	WidthCells() int32
	HeightCells() int32
	WallBits() []byte
	TerrainKinds() []state.TerrainKind
	TerrainBits(kind state.TerrainKind) []byte
	TerrainAt(v state.Vec) state.Terrains
	SpawnPosition() state.Vec
	Free(v state.Vec) bool
	FreeForBody(position state.Vec, radius int32) bool
	Go(from, to state.Vec, radius int32) (state.Vec, bool)
	WithOccupancy(occupancy *Occupancy) ReadOnlyTileMap
	StepWalk(w Walk, at state.Vec, speed, radius int32) (Walk, []state.Vec, state.Facing)
	Sees(from, to state.Vec, radius int32) bool
	FindPath(from, target state.Vec, radius, speed int32, options PathOptions) []state.Vec
	RandomNearbyPlace(
		from state.Vec, radius int32, limit PlaceLimit, random Random,
	) (state.Vec, bool)
}

// mustBe is the limit that allows one value alone: the one that the constant has.
func mustBe[T comparable](want T) config.Option[T] {
	return config.Check(func(got T) error {
		if got != want {
			return fmt.Errorf("%v is not %v, the value this program is built with", got, want)
		}
		return nil
	})
}

// floorDiv divides and rounds down, so that the tiles at negative positions are numbered the same
// way.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// signOf is -1, 0 or 1 for the sign of n.
func signOf(n int32) int32 {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}

// Go is where a body of the radius is after it goes from one position toward another that is a step
// away, and whether it moved: the position itself when it can go there; else the part of the step
// along x alone, then the part along y alone, so a body that grazes a corner slides along it and
// does not stop; else it stays. It uses integers only, so the client that runs the same rule gets
// the same position.
func (tileMap *TileMap) Go(from, to state.Vec, radius int32) (state.Vec, bool) {
	// a body that was held up is behind the point it is going along to: its step is never a cell
	to = state.Vec{
		X: from.X + max(-(CellSize-1), min(CellSize-1, to.X-from.X)),
		Y: from.Y + max(-(CellSize-1), min(CellSize-1, to.Y-from.Y)),
	}
	for _, step := range [...]state.Vec{to, {X: to.X, Y: from.Y}, {X: from.X, Y: to.Y}} {
		if step != from && tileMap.CanGo(from, step, radius) {
			return step, true
		}
	}
	return from, false
}

// PointAlong is the position at the distance, in units, from a position along the line to a point:
// the nearest whole position on the line, and the point itself when the distance reaches it. A
// move that takes each position from the start of its line, and not from the position before,
// keeps to the line, which a step from step does not: the rounding of each step would bend it.
func PointAlong(from, toward state.Vec, distance int32) state.Vec {
	dx, dy := int64(toward.X)-int64(from.X), int64(toward.Y)-int64(from.Y)
	length := stretchLength(from, toward)
	if length <= int64(distance) {
		return toward
	}
	return state.Vec{
		X: from.X + int32(roundDiv(dx*int64(distance), length)),
		Y: from.Y + int32(roundDiv(dy*int64(distance), length)),
	}
}

// stretchLength is the length of the line from a position to a point, in whole units (rounded
// down), which is what PointAlong compares a distance with.
func stretchLength(from, toward state.Vec) int64 {
	dx, dy := int64(toward.X)-int64(from.X), int64(toward.Y)-int64(from.Y)
	return isqrt(uint64(dx*dx + dy*dy))
}

// isqrt is the whole part of the square root.
func isqrt(n uint64) int64 {
	root := int64(math.Sqrt(float64(n)))
	for root*root > int64(n) {
		root--
	}
	for (root+1)*(root+1) <= int64(n) {
		root++
	}
	return root
}

// roundDiv divides and rounds to the nearest whole number, halves away from zero.
func roundDiv(a, b int64) int64 {
	if a < 0 {
		return -((-a + b/2) / b)
	}
	return (a + b/2) / b
}
