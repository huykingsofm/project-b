package zonelayer_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func TestAProjectileIsToldWhenItIsThrownMovesAndIsGone(t *testing.T) {
	zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(50)
	origin, toward := state.Vec{X: 100, Y: 100}, state.Vec{X: 200, Y: 100}

	id := zoneLayerState.AddProjectileEntity(3, origin, toward, 42, 42, 82, 406)
	appeared := zoneLayerState.TakeEvents()
	first, _ := zoneLayerState.AdvanceProjectileEntity(id)
	second, _ := zoneLayerState.AdvanceProjectileEntity(id)
	third, _ := zoneLayerState.AdvanceProjectileEntity(id)
	moved := zoneLayerState.TakeEvents()
	removed := zoneLayerState.RemoveProjectileEntity(id)
	gone := zoneLayerState.TakeEvents()

	flight := state.ProjectileFlight{
		Origin: origin, Toward: toward, StartUnits: 42, RangeUnits: 82, DistanceUnits: 42,
		SpeedPerSecond: 406, SkillID: 3,
	}
	want := []sim.Event{event.ProjectileAppeared{
		EntityID: id, Pos: state.Vec{X: 142, Y: 100}, Radius: 42, Flight: flight,
	}}
	if !reflect.DeepEqual(appeared, want) {
		t.Fatalf("thrown: %+v, want %+v", appeared, want)
	}
	// 20 units a tick, the last stretch cut to the end of the range, and nothing past it
	if first.Position().X != 162 || second.Position().X != 182 || !second.Spent() ||
		third.Position() != second.Position() || len(moved) != 2 {
		t.Fatalf("at %v, %v, %v with %d moves", first.Position(), second.Position(),
			third.Position(), len(moved))
	}
	if !removed || len(gone) != 1 || zoneLayerState.EntityCount() != 0 {
		t.Fatalf("removed %v, told %+v, %d entities left", removed, gone,
			zoneLayerState.EntityCount())
	}
}
