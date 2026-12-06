package zonelayer_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func TestAThingOfASkillIsToldWhenItIsPutChangedAndTakenAway(t *testing.T) {
	zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(50)
	at := state.Vec{X: 1000, Y: 1000}
	ring := action.DragonFlightEntityDetail{
		Origin: at, Toward: state.Vec{X: 2000, Y: 1000}, StartUnits: 0, RangeUnits: 400,
		RadiusUnits: 64, SpeedPerSecond: 406, UnitsPerTick: 20,
	}

	id := zoneLayerState.AddSkillEntity(action.DragonFlightSkillID, 7, at, 192, ring)
	put := zoneLayerState.TakeEvents()
	grown := ring
	grown.RadiusUnits = 128
	changed := zoneLayerState.ChangeSkillEntity(id, at, 192, grown)
	kept, found := zoneLayerState.SkillEntityByID(id)
	removed := zoneLayerState.RemoveSkillEntity(id)
	gone := zoneLayerState.TakeEvents()

	square := state.BoundingBoxAround(at, 64)
	want := []sim.Event{event.SkillEntityAppeared{
		Entity: state.EntityView{
			ID: id, Kind: state.SkillEntityKindID, Pos: at, Radius: 192,
			SkillID: action.DragonFlightSkillID, SkillEntityDetail: ring,
		},
		Footprint: state.Footprint{square},
	}}
	if !reflect.DeepEqual(put, want) {
		t.Fatalf("put: %+v, want %+v", put, want)
	}
	if !changed || !found || kept.Detail() != grown || kept.CasterID() != 7 {
		t.Fatalf("changed %v, the thing is %+v, %v: want the dragons grown", changed, kept, found)
	}
	disappeared, isGone := gone[len(gone)-1].(event.SkillEntityDisappeared)
	if !removed || !isGone || disappeared.EntityID != id ||
		!reflect.DeepEqual(
			disappeared.Footprint, state.Footprint{state.BoundingBoxAround(at, 128)},
		) ||
		zoneLayerState.EntityCount() != 0 {
		t.Fatalf("removed %v, told %+v, %d entities left", removed, gone,
			zoneLayerState.EntityCount())
	}
	if zoneLayerState.ChangeSkillEntity(id, at, 192, ring) || zoneLayerState.RemoveSkillEntity(id) {
		t.Fatal("a thing that was taken away was changed or taken away again")
	}
}

// A footprint is what is seen: a character sees a thing of a skill when its sight touches any box
// of it, the middle of the thing far outside, and is told when the thing grows into its sight and
// out of it.
func TestAThingOfASkillIsSeenByItsFootprintAndToldWhenItGrowsInAndOut(t *testing.T) {
	zoneLayerState := zonelayer.NewState(1, 9).WithTickMs(50)
	viewer, err := zonelayer.NewCharacter(1, "viewer", state.CharacterStats{
		MaxHealth: 10, SightUnits: 999,
	})
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState.AddCharacterEntity(viewer, state.Vec{X: 2000, Y: 1000})
	at := state.Vec{X: 900, Y: 1000} // 1,100 units away; the sight reaches x = 1,001
	small := action.DragonFlightEntityDetail{
		Origin: at, Toward: state.Vec{X: 2000, Y: 1000}, RangeUnits: 400, RadiusUnits: 10,
	}
	id := zoneLayerState.AddSkillEntity(action.DragonFlightSkillID, 9, at, 200, small)
	zoneLayerState.TakeEvents()
	if view := zoneLayerState.View(viewedByCharacter(1)); len(view.Entities) != 1 {
		t.Fatalf("the viewer sees %d entities, want only itself", len(view.Entities))
	}

	grown := small
	grown.RadiusUnits = 120 // to x = 1,020
	zoneLayerState.ChangeSkillEntity(id, at, 200, grown)
	entered := zoneLayerState.TakeEvents()
	zoneLayerState.ChangeSkillEntity(id, at, 200, small)
	left := zoneLayerState.TakeEvents()

	if len(entered) != 1 || entered[0].(event.EntityEnteredSight).Entity.ID != id {
		t.Fatalf("grown into the sight, told %+v, want the thing that entered it", entered)
	}
	if view := zoneLayerState.View(viewedByCharacter(1)); len(view.Entities) != 1 {
		t.Fatalf("shrunk out of the sight, the viewer sees %d entities", len(view.Entities))
	}
	if len(left) != 1 || left[0].(event.EntityLeftSight).EntityID != id {
		t.Fatalf("shrunk out of the sight, told %+v, want the thing that left it", left)
	}
}
