package zonelayer_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// aTree is the cells of a tree: a block of 2 by 2 cells.
var aTree = []state.CellOffset{{DX: 0, DY: 0}, {DX: 1, DY: 0}, {DX: 0, DY: 1}, {DX: 1, DY: 1}}

// aTreeSpec is a tree of 2 by 2 cells with its origin on the cell (10, 6).
var aTreeSpec = state.StaticSpec{
	TypeID: 2, Origin: state.Vec{X: 160, Y: 96}, Width: 2, Height: 2, Scale: 1000, Collision: aTree,
	Visibility: state.VisibleToAll,
}

func populated() (*zonelayer.State, state.EntityID) {
	st := newState()
	st.PrepareOccupancy(40, 20)
	id := st.AddStaticEntity(aTreeSpec)
	return st, id
}

func TestAStaticEntityBlocksTheCellsOfItsCollisionAndTheEventsSayIt(t *testing.T) {
	st, id := populated()
	for _, c := range []tilemap.Cell{{X: 10, Y: 6}, {X: 11, Y: 6}, {X: 10, Y: 7}, {X: 11, Y: 7}} {
		if !st.CellBlocked(c) {
			t.Errorf("the cell %+v is not blocked", c)
		}
	}
	if st.CellBlocked(tilemap.Cell{X: 12, Y: 6}) || st.CellBlocked(tilemap.Cell{X: 9, Y: 6}) {
		t.Error("a cell beside the tree is blocked")
	}
	if e, ok := st.StaticEntityByID(id); !ok || e.TypeID() != 2 {
		t.Fatalf("StaticEntityByID = %+v, %v", e, ok)
	}
	events := st.TakeEvents()
	if len(events) != 1 || events[0].(event.Event).ID() != event.StaticEntityAppearedID {
		t.Fatalf("events = %+v, want the static entity appeared", events)
	}
}

func TestMovingAStaticEntityMovesTheCellsItBlocks(t *testing.T) {
	st, id := populated()
	st.TakeEvents()
	if !st.MoveStaticEntity(id, state.Vec{X: 320, Y: 96}) {
		t.Fatal("the entity did not move")
	}
	if st.CellBlocked(tilemap.Cell{X: 10, Y: 6}) || !st.CellBlocked(tilemap.Cell{X: 20, Y: 6}) {
		t.Fatal("the cells did not follow the entity")
	}
	if st.MoveStaticEntity(id, state.Vec{X: 320, Y: 96}) {
		t.Fatal("an entity moved to where it is")
	}
	events := st.TakeEvents()
	if len(events) != 1 || events[0].(event.Event).ID() != event.EntityMovedID {
		t.Fatalf("events = %+v, want one move", events)
	}
}

func TestChangingTheCollisionOfAStaticEntityFreesTheCellsItNoLongerBlocks(t *testing.T) {
	st, id := populated()
	if !st.ChangeStaticCollision(id, []state.CellOffset{{DX: 0, DY: 0}}) {
		t.Fatal("the collision did not change")
	}
	if !st.CellBlocked(tilemap.Cell{X: 10, Y: 6}) || st.CellBlocked(tilemap.Cell{X: 11, Y: 7}) {
		t.Fatal("the cells are not those of the new collision")
	}
}

func TestTwoStaticEntitiesOnACellFreeItOnlyWhenBothAreGone(t *testing.T) {
	st, first := populated()
	second := st.AddStaticEntity(aTreeSpec)
	if !st.RemoveStaticEntity(first) || !st.CellBlocked(tilemap.Cell{X: 10, Y: 6}) {
		t.Fatal("a cell is free while an entity still blocks it")
	}
	if !st.RemoveStaticEntity(second) || st.CellBlocked(tilemap.Cell{X: 10, Y: 6}) {
		t.Fatal("a cell is blocked with nothing on it")
	}
	if st.RemoveStaticEntity(second) {
		t.Fatal("an entity was removed twice")
	}
}

func TestAZonelayerWithStaticEntitiesComesBackFromItsBytesWithTheCellsTheyBlock(t *testing.T) {
	st, _ := populated()
	var w binary.Writer
	if err := st.Encode(&w); err != nil {
		t.Fatal(err)
	}
	got, err := zonelayer.DecodeState(binary.NewReader(w.B), 1, action.SkillDecoder{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Hash() != st.Hash() {
		t.Fatal("the state that came back has another hash")
	}
	if !got.CellBlocked(tilemap.Cell{X: 11, Y: 7}) || got.CellBlocked(tilemap.Cell{X: 12, Y: 7}) {
		t.Fatal("the cells that the entities block did not come back")
	}
}

func TestACloneOfAZonelayerHasItsOwnCellsBlocked(t *testing.T) {
	st, id := populated()
	clone := st.Clone().(*zonelayer.State)
	st.RemoveStaticEntity(id)
	if st.CellBlocked(tilemap.Cell{X: 10, Y: 6}) || !clone.CellBlocked(tilemap.Cell{X: 10, Y: 6}) {
		t.Fatal("the clone shares its cells with the state")
	}
	if reflect.DeepEqual(st.Occupancy(), clone.Occupancy()) {
		t.Fatal("the occupancies are the same after a change")
	}
}

func TestTheSpeedOfACharacterInATickIsWhatItGoesInASecondOverTheTicksInASecond(t *testing.T) {
	// 200 units a second
	c, err := zonelayer.NewCharacter(1, "a", state.CharacterStats{MaxHealth: 100}, 200, 12)
	if err != nil {
		t.Fatal(err)
	}
	for ms, want := range map[uint32]int32{0: 200, 1000: 200, 50: 10, 25: 5, 40: 8} {
		st := zonelayer.NewState(1, 9).WithTickMs(ms)
		if got := st.SpeedPerTick(c); got != want {
			t.Errorf("in a tick of %d ms the character goes %d units, want %d", ms, got, want)
		}
	}
}
