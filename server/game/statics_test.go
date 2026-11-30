package game_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

func TestEveryZonelayerOfAZoneStartsWithTheStaticEntitiesOfItsZoneAndTheCellsTheyBlock(
	t *testing.T,
) {
	tree := state.StaticSpec{
		TypeID: 1, Origin: state.Vec{X: 320, Y: 160}, Width: 2, Height: 2, Scale: 1000,
		Collision: tilemaptest.Offsets(2, 2),
	}
	rock := state.StaticSpec{
		TypeID: 2, Origin: state.Vec{X: 480, Y: 96}, Width: 1, Height: 1, Scale: 1000,
		Collision: tilemaptest.Offsets(1, 1),
	}
	c := testkit.Make(t, testkit.Options(t, 7), nil, testkit.ZoneSpec{
		Tiles:   tilemaptest.New(t, 40, 20, state.Vec{X: 32, Y: 32}, nil),
		Statics: []state.StaticSpec{tree, rock},
		Layers:  []testkit.LayerSpec{{Capacity: 1}, {Capacity: 1}},
	})
	testkit.Steps(t, c, 3)

	first := c.ZoneLayer(testkit.Layer1).State()
	second := c.ZoneLayer(testkit.Layer2).State()
	for name, layer := range map[string]*zonelayerstate.State{"first": first, "second": second} {
		if got := len(layer.EntityIDsOfKind(state.StaticKindID)); got != 2 {
			t.Fatalf("the %s zonelayer has %d static entities, want 2", name, got)
		}
		if !layer.CellBlocked(tilemap.Cell{X: 20, Y: 10}) ||
			!layer.CellBlocked(tilemap.Cell{X: 30, Y: 6}) ||
			layer.CellBlocked(tilemap.Cell{X: 22, Y: 10}) {
			t.Fatalf("the %s zonelayer does not block the cells of its entities", name)
		}
	}

	// what happens to the entities of one zonelayer is not seen in the other
	id := first.EntityIDsOfKind(state.StaticKindID)[0]
	first.RemoveStaticEntity(id)
	if len(second.EntityIDsOfKind(state.StaticKindID)) != 2 {
		t.Fatal("removing an entity of the first zonelayer took it from the second")
	}
}
