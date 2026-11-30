package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityEnteredCells says an entity that is seen only by the ones in sight is now in these cells of
// the grid, which are all it touches: it tells the whole entity, so that a viewer that sees one of
// the cells and did not know it comes to know it, and one that knew it takes it as it is. It is
// told after the EntityMoved that brought the entity there, and after the EntityLeftCells.
type EntityEnteredCells struct {
	Entity state.EntityView
	Cells  []state.CellRef
}

func (EntityEnteredCells) ID() ID { return EntityEnteredCellsID }

// Audience is whoever is told of the cells that the entity is in.
func (e EntityEnteredCells) Audience() state.Audience {
	return state.AudienceInCells(e.Cells...)
}

// EntityLeftCells says an entity that is seen only by the ones in sight is out of these cells of
// the grid, which it touched before: a viewer that sees none of the others takes it off its screen.
// A viewer that sees one of the cells that the entity is still in knows it from the
// EntityEnteredCells that follows.
type EntityLeftCells struct {
	EntityID state.EntityID
	Cells    []state.CellRef
}

func (EntityLeftCells) ID() ID { return EntityLeftCellsID }

// Audience is whoever is told of the cells that the entity left.
func (e EntityLeftCells) Audience() state.Audience { return state.AudienceInCells(e.Cells...) }
