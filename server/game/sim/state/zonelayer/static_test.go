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
	zoneLayerState := newState()
	zoneLayerState.PrepareOccupancy(40, 20)
	id := zoneLayerState.AddStaticEntity(aTreeSpec)
	return zoneLayerState, id
}

func TestAStaticEntityBlocksTheCellsOfItsCollisionAndTheEventsSayIt(t *testing.T) {
	zoneLayerState, id := populated()
	for _, cell := range []tilemap.Cell{{X: 10, Y: 6}, {X: 11, Y: 6}, {X: 10, Y: 7},
		{X: 11, Y: 7}} {
		if !zoneLayerState.CellBlocked(cell) {
			t.Errorf("the cell %+v is not blocked", cell)
		}
	}
	if zoneLayerState.CellBlocked(
		tilemap.Cell{X: 12, Y: 6},
	) || zoneLayerState.CellBlocked(tilemap.Cell{X: 9, Y: 6}) {
		t.Error("a cell beside the tree is blocked")
	}
	if entity, ok := zoneLayerState.StaticEntityByID(id); !ok || entity.TypeID() != 2 {
		t.Fatalf("StaticEntityByID = %+v, %v", entity, ok)
	}
	events := zoneLayerState.TakeEvents()
	if len(events) != 1 || events[0].(event.Event).ID() != event.StaticEntityAppearedID {
		t.Fatalf("events = %+v, want the static entity appeared", events)
	}
}

func TestMovingAStaticEntityMovesTheCellsItBlocks(t *testing.T) {
	zoneLayerState, id := populated()
	zoneLayerState.TakeEvents()
	if !zoneLayerState.MoveStaticEntity(id, state.Vec{X: 320, Y: 96}) {
		t.Fatal("the entity did not move")
	}
	if zoneLayerState.CellBlocked(
		tilemap.Cell{X: 10, Y: 6},
	) || !zoneLayerState.CellBlocked(tilemap.Cell{X: 20, Y: 6}) {
		t.Fatal("the cells did not follow the entity")
	}
	if zoneLayerState.MoveStaticEntity(id, state.Vec{X: 320, Y: 96}) {
		t.Fatal("an entity moved to where it is")
	}
	events := zoneLayerState.TakeEvents()
	if len(events) != 1 || events[0].(event.Event).ID() != event.EntityMovedID {
		t.Fatalf("events = %+v, want one move", events)
	}
}

func TestChangingTheCollisionOfAStaticEntityFreesTheCellsItNoLongerBlocks(t *testing.T) {
	zoneLayerState, id := populated()
	if !zoneLayerState.ChangeStaticCollision(id, []state.CellOffset{{DX: 0, DY: 0}}) {
		t.Fatal("the collision did not change")
	}
	if !zoneLayerState.CellBlocked(
		tilemap.Cell{X: 10, Y: 6},
	) || zoneLayerState.CellBlocked(tilemap.Cell{X: 11, Y: 7}) {
		t.Fatal("the cells are not those of the new collision")
	}
}

func TestTwoStaticEntitiesOnACellFreeItOnlyWhenBothAreGone(t *testing.T) {
	zoneLayerState, first := populated()
	second := zoneLayerState.AddStaticEntity(aTreeSpec)
	if !zoneLayerState.RemoveStaticEntity(first) || !zoneLayerState.CellBlocked(
		tilemap.Cell{X: 10, Y: 6},
	) {
		t.Fatal("a cell is free while an entity still blocks it")
	}
	if !zoneLayerState.RemoveStaticEntity(second) ||
		zoneLayerState.CellBlocked(tilemap.Cell{X: 10, Y: 6}) {
		t.Fatal("a cell is blocked with nothing on it")
	}
	if zoneLayerState.RemoveStaticEntity(second) {
		t.Fatal("an entity was removed twice")
	}
}

func TestAZonelayerWithStaticEntitiesComesBackFromItsBytesWithTheCellsTheyBlock(t *testing.T) {
	zoneLayerState, _ := populated()
	var writer binary.Writer
	if err := zoneLayerState.Encode(&writer); err != nil {
		t.Fatal(err)
	}
	got, err := zonelayer.DecodeState(
		binary.NewReader(writer.B), 1, action.ActivityDecoder{}, action.SkillEntityDetailDecoder{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hash() != zoneLayerState.Hash() {
		t.Fatal("the state that came back has another hash")
	}
	if !got.CellBlocked(tilemap.Cell{X: 11, Y: 7}) || got.CellBlocked(tilemap.Cell{X: 12, Y: 7}) {
		t.Fatal("the cells that the entities block did not come back")
	}
}

func TestACloneOfAZonelayerHasItsOwnCellsBlocked(t *testing.T) {
	zoneLayerState, id := populated()
	clone := zoneLayerState.Clone().(*zonelayer.State)
	zoneLayerState.RemoveStaticEntity(id)
	if zoneLayerState.CellBlocked(tilemap.Cell{X: 10, Y: 6}) ||
		!clone.CellBlocked(tilemap.Cell{X: 10, Y: 6}) {
		t.Fatal("the clone shares its cells with the state")
	}
	if reflect.DeepEqual(zoneLayerState.Occupancy(), clone.Occupancy()) {
		t.Fatal("the occupancies are the same after a change")
	}
}

func TestTheSpeedOfACharacterInATickIsRoundedToTheNearestUnitAndAHalfGoesUp(t *testing.T) {
	for _, c := range []struct {
		perSecond, tickMs uint32
		perRoad           int32
		wantOnFoot        int32
		wantOnRoad        int32
	}{
		{190, 30, 20, 6, 6},    // 5.7 and 6.3
		{205, 50, 0, 10, 10},   // 10.25
		{195, 50, 0, 10, 10},   // 9.75
		{10, 50, 0, 1, 1},      // 0.5 goes up
		{30, 50, 0, 2, 2},      // 1.5 goes up
		{10, 50, 40, 1, 3},     // 0.5 goes up, and 2.5 goes up on the road
		{200, 33, 0, 7, 7},     // 6.6
		{64000, 50, 0, 15, 15}, // a step is never as far as a cell
	} {
		character, err := zonelayer.NewCharacter(
			1, "a", state.CharacterStats{WalkSpeedPerSecond: int32(c.perSecond), Radius: 12},
		)
		if err != nil {
			t.Fatal(err)
		}
		zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(c.tickMs)
		if got := zoneLayerState.SpeedPerTickWith(character, 100, 0); got != c.wantOnFoot {
			t.Errorf("%d a second in %d ms goes %d, want %d", c.perSecond, c.tickMs, got,
				c.wantOnFoot)
		}
		if got := zoneLayerState.SpeedPerTickWith(character, 100, c.perRoad); got != c.wantOnRoad {
			t.Errorf("%d a second and %d on a road in %d ms goes %d, want %d", c.perSecond,
				c.perRoad, c.tickMs, got, c.wantOnRoad)
		}
	}
}

func TestTheSpeedOfACharacterInATickIsWhatItGoesInASecondOverTheTicksInASecond(t *testing.T) {
	// 200 units a second
	character, err := zonelayer.NewCharacter(
		1, "a", state.CharacterStats{MaxHealth: 100, WalkSpeedPerSecond: 200, Radius: 12},
	)
	if err != nil {
		t.Fatal(err)
	}
	for elapsed, want := range map[uint32]int32{0: 200, 1000: 200, 50: 10, 25: 5, 40: 8, 33: 7} {
		zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(elapsed)
		if got := zoneLayerState.SpeedPerTick(character); got != want {
			t.Errorf("in a tick of %d ms the character goes %d units, want %d", elapsed, got, want)
		}
	}
}

func TestAnActivityThatCutsTheSpeedToAPercentCutsItBeforeTheGroundAdds(t *testing.T) {
	character, err := zonelayer.NewCharacter(
		1, "a", state.CharacterStats{WalkSpeedPerSecond: 200, Radius: 12},
	)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(50)

	// half of 200 a second is 100 a second: 5 units in 50 ms, and 20 a second more on a road is 6
	for _, c := range []struct{ percent, extra, want int32 }{{50, 0, 5}, {50, 20, 6}, {33, 0, 3}} {
		got := zoneLayerState.SpeedPerTickWith(character, c.percent, c.extra)
		if got != c.want {
			t.Errorf("%d percent, %d more: %d a tick, want %d", c.percent, c.extra, got, c.want)
		}
	}
}
