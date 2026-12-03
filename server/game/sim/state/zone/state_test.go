package zone_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/table"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// otherZone is the ID of another zone.
var otherZone = sim.NewStateID(state.ZoneType, 2)

// eastEdge is the last column of tiles of the map of newState, the whole height.
var eastEdge = tilemap.AreaOf(tilemap.Cell{X: 36, Y: 0}, tilemap.Cell{X: 39, Y: 19})

// newState is a zone on a map of 10 by 5 tiles that has an exit on its east edge.
func newState(t *testing.T) *zone.State {
	zoneState := zone.NewState(9, tilemaptest.New(t, 40, 20, state.Vec{X: 32, Y: 32}, nil))
	if _, ok := zoneState.AddExit(eastEdge, otherZone, state.Vec{X: 96, Y: 160}); !ok {
		t.Fatal("the exit was not added")
	}
	return zoneState
}

func TestAnExitThatIsAddedStandsInTheZoneAsAnEntityAndTheClientsAreTold(t *testing.T) {
	zoneState := newState(t)
	first := state.EntityID(1)
	exit, ok := zoneState.ExitEntityByID(first)
	if !ok || exit.ToZoneID() != otherZone || exit.ID() != first || exit.Area() != eastEdge {
		t.Fatalf("ExitEntityByID(%d) = %+v, %v", first, exit, ok)
	}
	if _, ok := zoneState.ExitEntityByID(state.EntityID(2)); ok {
		t.Fatal("found an exit that does not exist")
	}
	events := zoneState.TakeEvents()
	want := event.ExitAdded{
		EntityID: first, Area: eastEdge, ToZoneID: otherZone,
		Arrival: state.Vec{X: 96, Y: 160},
	}
	if len(events) != 1 || events[0] != want {
		t.Fatalf("the clients are told %+v, want %+v", events, want)
	}
	second, ok := zoneState.AddExit(eastEdge, otherZone, state.Vec{})
	if !ok || second != 2 {
		t.Fatalf("the second exit is %v, %v: the zone counts them", second, ok)
	}
}

func TestAnExitThatIsNotInTheMapOrNotToAZoneIsRefusedAndChangesNothing(t *testing.T) {
	zoneState := newState(t)
	zoneState.TakeEvents()
	before := zoneState.Hash()
	inside := tilemap.AreaOf(tilemap.Cell{X: 4, Y: 4}, tilemap.Cell{X: 11, Y: 11})
	for name, testCase := range map[string]struct {
		area state.Rect
		to   sim.StateID
	}{
		"reversed": {state.Rect{Min: inside.Max, Max: inside.Min}, otherZone},
		"past the east edge": {
			tilemap.AreaOf(tilemap.Cell{X: 36, Y: 0}, tilemap.Cell{X: 43, Y: 19}), otherZone,
		},
		"before the map": {state.Rect{Min: state.Vec{X: -1}, Max: inside.Max}, otherZone},
		"to no zone":     {inside, 0},
		"to a world":     {inside, sim.NewStateID(state.WorldType, 1)},
	} {
		if id, ok := zoneState.AddExit(testCase.area, testCase.to, state.Vec{}); ok || id != 0 {
			t.Errorf("%s: an exit was added (%v)", name, id)
		}
	}
	if zoneState.Hash() != before || len(zoneState.TakeEvents()) != 0 {
		t.Fatal("a refused exit changed the state or told the clients")
	}
}

// R13: nothing in a state is shared with its clone, except the map, which never changes.
func TestAChangeAfterCloneDoesNotChangeTheCopyAndTheOtherWayRound(t *testing.T) {
	zoneState := newState(t)
	zoneState.AddZoneLayer(1, 4)
	before := zoneState.Hash()
	copied := zoneState.Clone().(*zone.State)

	zoneState.AddZoneLayer(2, 4)
	zoneState.AddZoneLayer(1, 9)
	exits := len(copied.View(state.Tags{}).Exits)
	if copied.Hash() != before || copied.ZoneLayerCount() != 1 || exits != 1 {
		t.Fatal("a change of the state changed its copy")
	}
	copied.RemoveZoneLayer(1)
	if zoneState.ZoneLayerCount() != 2 {
		t.Fatal("a change of the copy changed the state")
	}
}

// columnsOf names the field of the columns of a table, as the rules name a field to leave out.
func columnsOf[K comparable, V any]() string {
	return reflect.TypeFor[table.Table[K, V]]().String() + ".cols"
}

func TestTheTypesOfTheZoneStateObeyTheRuleOfData(t *testing.T) {
	rules := aliasing.Rules{
		Interfaces: []reflect.Type{reflect.TypeFor[state.Entity]()},
		Shared:     []reflect.Type{reflect.TypeFor[*tilemap.TileMap]()},
		// the columns of a table are copied by its Clone, and Disjoint checks that on a real value
		Skip: []string{"zone.State.events", columnsOf[state.EntityID, state.Entity]()},
	}
	if err := aliasing.CheckCloneable(reflect.TypeFor[zone.State](), rules); err != nil {
		t.Fatal(err)
	}
}

func TestAViewHoldsTheMapAndTheExits(t *testing.T) {
	zoneState := newState(t) // 40 by 20 cells, an exit on the east edge
	view := zoneState.View(state.Tags{})
	if view.WidthCells != 40 || view.HeightCells != 20 || len(view.Walls) != (40*20+7)/8 {
		t.Fatalf("the map is %d by %d cells, with %d bytes of walls",
			view.WidthCells, view.HeightCells, len(view.Walls))
	}
	exits := view.Exits
	if len(exits) != 1 || exits[0].ToZoneID != otherZone || exits[0].Area != eastEdge ||
		exits[0].ID != 1 {
		t.Fatalf("the exits are %+v, want the one on the east edge", view.Exits)
	}
}

func TestTheWallsOfAViewAreOneBitForEachCellRowByRow(t *testing.T) {
	walls := tilemaptest.Join(tilemaptest.Block(12, 0, 4, 4), tilemaptest.Block(4, 8, 4, 4))
	zoneState := zone.NewState(9, tilemaptest.New(t, 40, 20, state.Vec{X: 32, Y: 32}, walls))
	bits := zoneState.View(state.Tags{}).Walls
	bitOf := func(column,
		row int) bool {
		cell := row*40 + column
		return bits[cell/8]&(1<<(cell%8)) != 0
	}
	for row := range 20 {
		for column := range 40 {
			// a wall tile is four by four cells
			tileX, tileY := column/4, row/4
			want := (tileX == 3 && tileY == 0) || (tileX == 1 && tileY == 2)
			if bitOf(column, row) != want {
				t.Fatalf("the cell (%d,%d) is a wall: %v, want %v", column, row, bitOf(column, row),
					want)
			}
		}
	}
}

func TestAViewHoldsTheCellsOfEachKindOfGroundTheMapHas(t *testing.T) {
	road := tilemap.Terrain{
		Kind: state.TerrainRoad, Cells: []tilemap.Cell{{X: 2, Y: 0}, {X: 9, Y: 1}},
	}
	tiles, err := tilemap.New(40, 20, state.Vec{X: 32, Y: 32}, nil, road)
	if err != nil {
		t.Fatal(err)
	}
	view := zone.NewState(9, tiles).View(state.Tags{})
	if len(view.Terrain) != 1 || view.Terrain[0].Kind != state.TerrainRoad {
		t.Fatalf("the view has the ground %+v, want the road alone", view.Terrain)
	}
	bits := view.Terrain[0].Bits
	// the cells (2, 0) and (9, 1) are the bits 2 and 49
	if len(bits) != (40*20+7)/8 || bits[0] != 1<<2 || bits[6] != 1<<1 {
		t.Fatalf("the bits of the road are %08b", bits)
	}
	if got := zone.NewState(9, tilemaptest.New(t, 40, 20, state.Vec{X: 32, Y: 32}, nil)).
		View(state.Tags{}).Terrain; len(got) != 0 {
		t.Fatalf("a map with no ground has %+v in its view", got)
	}
}

func TestTheZoneListsTheZoneLayerThatTheClusterAnswersWithAndNoOther(t *testing.T) {
	zoneState := newState(t)
	layer := sim.NewStateID(state.ZoneLayerType, 8)
	answer := func(kind sim.DirectiveKind, tag []byte, engine sim.StateID, failure string) {
		zoneState.HandleDirective(nil, nil, sim.DirectiveResponse{
			ID: 1, Kind: kind, Tag: tag, Engine: engine, Failure: failure,
		})
	}
	answer(sim.DirectiveCreateEngine, zone.ZoneLayerTag(20), layer, "")
	var capacity int32
	for id, slot := range zoneState.ZoneLayerSlots() {
		if id == layer {
			capacity = slot.Capacity()
		}
	}
	if capacity != 20 {
		t.Fatalf("the zone lists the zonelayer with room for %d, want 20", capacity)
	}
	// an engine that was not made is not listed, nor is the answer to something else, nor an engine
	// that is not a zonelayer
	other := func(local uint64) sim.StateID { return sim.NewStateID(state.ZoneLayerType, local) }
	answer(sim.DirectiveCreateEngine, zone.ZoneLayerTag(5), other(9), "full")
	answer(sim.DirectiveRetireEngine, zone.ZoneLayerTag(5), other(10), "")
	answer(sim.DirectiveCreateEngine, zone.ZoneLayerTag(5), sim.NewStateID(state.ZoneType, 11), "")
	answer(sim.DirectiveCreateEngine, []byte{9}, other(12), "")
	answer(sim.DirectiveCreateEngine, nil, other(13), "")
	if zoneState.ZoneLayerCount() != 1 {
		t.Fatalf("the zone lists %d zonelayers, want 1", zoneState.ZoneLayerCount())
	}
}
