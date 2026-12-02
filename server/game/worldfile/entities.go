package worldfile

import (
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntitiesFile is the file of the types of entity that worlds share: what a tree, a rock, a house
// or a gate is, and what it looks like. A world says which file it uses, and its maps put the
// entities of these types where they stand.
type EntitiesFile struct {
	Static []StaticType `json:"static"`
}

// StaticType is a type of static entity.
type StaticType struct {
	// ID is the number that the state and the protocol tell the type by. It is never changed or
	// reused, because checkpoints and the event log write it.
	ID uint16 `json:"id"`
	// Name is what the maps call the type by.
	Name string `json:"name"`
	// Art is the ID of the sprite, in the art file, that draws it.
	Art string `json:"art"`
	// Ground says that characters walk over it (a bridge) rather than behind or in front of it.
	Ground bool `json:"ground"`
	// Foot is where the picture stands on the map, counted from the top left corner of the
	// rectangle of the entity, in units, at the size of the picture: by default the middle of
	// the rectangle.
	Foot *Point `json:"foot"`
	// Collision is what the type blocks.
	Collision Collision `json:"collision"`
	// Visibility says who is told of an entity of the type: "all" (everyone who watches the zone,
	// wherever they are; what is left out is this) or "sight" (only the ones whose sight reaches
	// it).
	Visibility string `json:"visibility"`
}

// The values of the visibility of a type.
const (
	visibleToAll   = "all"
	visibleInSight = "sight"
)

// visibility is how the entities of the type are seen, and an error for a word that is neither.
func (t StaticType) visibility() (state.Visibility, error) {
	switch t.Visibility {
	case "", visibleToAll:
		return state.VisibleToAll, nil
	case visibleInSight:
		return state.VisibleInSight, nil
	}
	return 0, fmt.Errorf(
		"the visibility %q is neither %q nor %q", t.Visibility, visibleToAll, visibleInSight,
	)
}

// Collision is what a type blocks, in one of two ways. A shape, a rectangle or an ellipse of Width
// by Depth units at the size of its picture (or "none": a rectangle of that size that blocks
// nothing), is worked out into the cells that it touches for each place it is put at, whatever its
// scale. Cells are the cells of a rectangle of WidthCells by
// HeightCells cells that are blocked, counted from the top left one: any shape, and the same
// wherever it is put.
type Collision struct {
	Shape string `json:"shape"`
	Width int32  `json:"width"`
	Depth int32  `json:"depth"`

	WidthCells  uint16      `json:"widthCells"`
	HeightCells uint16      `json:"heightCells"`
	Cells       [][2]uint16 `json:"cells"`
}

// isShape says whether the collision is a shape, and not cells.
func (c Collision) isShape() bool { return c.Shape != "" }

// check says what is wrong with the collision of the type, or nothing.
func (c Collision) check() error {
	if c.isShape() {
		if c.Shape != shapeRect && c.Shape != shapeEllipse && c.Shape != shapeNone {
			return fmt.Errorf(
				"the shape %q is none of %s, %s and %s",
				c.Shape, shapeRect, shapeEllipse, shapeNone,
			)
		}
		if c.Width < 1 || c.Depth < 1 {
			return fmt.Errorf("a shape of %d by %d units", c.Width, c.Depth)
		}
		return nil
	}
	if c.WidthCells < 1 || c.HeightCells < 1 {
		return fmt.Errorf("a rectangle of %d by %d cells", c.WidthCells, c.HeightCells)
	}
	for _, cell := range c.Cells {
		if cell[0] >= c.WidthCells || cell[1] >= c.HeightCells {
			return fmt.Errorf("the cell %v is outside the rectangle of the collision", cell)
		}
	}
	return nil
}

// staticSpec is the static entity of the type put with its origin at a place, drawn at a scale in
// thousandths (1000: its size).
func (t StaticType) staticSpec(origin state.Vec, scale int32) (state.StaticSpec, error) {
	visibility, err := t.visibility()
	if err != nil {
		return state.StaticSpec{}, err
	}
	spec := state.StaticSpec{
		TypeID: state.StaticTypeID(t.ID), Origin: origin, Scale: uint16(scale),
		Visibility: visibility,
	}
	if t.Collision.isShape() {
		width, height, offsets, err := footprintCells(
			t.Collision.Shape, t.Collision.Width, t.Collision.Depth, scale, origin,
		)
		if err != nil {
			return state.StaticSpec{}, err
		}
		spec.Width, spec.Height, spec.Collision = width, height, offsets
		return spec, nil
	}
	if scale != 1000 {
		return state.StaticSpec{}, fmt.Errorf(
			"a type whose collision is cells has one size: it cannot be put at the scale %d", scale,
		)
	}
	spec.Width, spec.Height = t.Collision.WidthCells, t.Collision.HeightCells
	for _, cell := range t.Collision.Cells {
		spec.Collision = append(spec.Collision, state.CellOffset{DX: cell[0], DY: cell[1]})
	}
	return spec, nil
}

// footPoint is where the picture of the type stands on its rectangle, in units at its size: the
// foot that the type says, or the middle of the rectangle.
func (t StaticType) footPoint() (int32, int32) {
	if t.Foot != nil {
		return t.Foot.X, t.Foot.Y
	}
	if t.Collision.isShape() {
		return t.Collision.Width / 2, t.Collision.Depth / 2
	}
	return int32(t.Collision.WidthCells) * 8, int32(t.Collision.HeightCells) * 8
}
