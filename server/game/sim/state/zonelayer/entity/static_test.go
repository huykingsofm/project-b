package entity_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/entity"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// aGate is a gate of 6 by 2 cells with two pillars and a gap between them.
func aGate(origin state.Vec) entity.StaticEntity {
	return entity.NewStaticEntity(aLayerEntityID(1), state.StaticSpec{
		TypeID: 3, Origin: origin, Width: 6, Height: 2, Scale: 1000,
		Collision: []state.CellOffset{
			{DX: 0, DY: 0}, {DX: 0, DY: 1}, {DX: 5, DY: 0}, {DX: 5, DY: 1},
		},
	})
}

func TestAStaticEntityIsARectangleFromItsOriginAndBlocksTheCellsOfItsCollision(t *testing.T) {
	gate := aGate(state.Vec{X: 160, Y: 96})
	want := state.Rect{Min: state.Vec{X: 160, Y: 96}, Max: state.Vec{X: 255, Y: 127}}
	if got := gate.BoundingBox(); got != want {
		t.Fatalf("BoundingBox = %+v, want %+v", got, want)
	}
	if got := state.ReachOf(gate); got != 95 {
		t.Fatalf("ReachOf = %d, want the whole width, 95", got)
	}
	var cells []tilemap.Cell
	for c := range gate.Cells() {
		cells = append(cells, c)
	}
	wantCells := []tilemap.Cell{{X: 10, Y: 6}, {X: 10, Y: 7}, {X: 15, Y: 6}, {X: 15, Y: 7}}
	if !slices.Equal(cells, wantCells) {
		t.Fatalf("Cells = %+v, want %+v", cells, wantCells)
	}
}

func TestAnOriginThatIsNotOnTheGridPutsTheCollisionOnTheCellItIsIn(t *testing.T) {
	gate := aGate(state.Vec{X: 175, Y: 111}) // still the cell (10, 6)
	for c := range gate.Cells() {
		if c.X < 10 || c.Y < 6 {
			t.Fatalf("a cell %+v is before the cell of the origin", c)
		}
		break
	}
}

func TestMovingAStaticEntityKeepsItsShapeAndDoesNotChangeTheOriginal(t *testing.T) {
	gate := aGate(state.Vec{X: 160, Y: 96})
	moved := gate.MovedTo(state.Vec{X: 320, Y: 96}).(entity.StaticEntity)
	east, west := state.Vec{X: 320, Y: 96}, state.Vec{X: 160, Y: 96}
	if moved.Position() != east || gate.Position() != west {
		t.Fatalf("moved to %+v and the original at %+v", moved.Position(), gate.Position())
	}
	if !slices.Equal(moved.Collision(), gate.Collision()) || moved.TypeID() != 3 {
		t.Fatal("moving changed the shape or the type")
	}
	opened := gate.WithCollision([]state.CellOffset{{DX: 0, DY: 0}})
	if len(opened.Collision()) != 1 || len(gate.Collision()) != 4 {
		t.Fatal("a new collision changed the original")
	}
}
