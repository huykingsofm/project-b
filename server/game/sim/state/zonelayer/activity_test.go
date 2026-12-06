package zonelayer_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func TestTheActivitiesOfACharacterAreNumberedFrom1AndTold(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 3, 12), state.Vec{X: tile, Y: tile})
	zoneLayerState.TakeEvents()
	point := state.Vec{X: tile, Y: 5 * tile}

	walk := zoneLayerState.StartCharacterActivity(1, action.WalkActivity{}, state.Vec{})
	charge := zoneLayerState.StartCharacterActivity(1, action.DragonFlightChargeActivity{
		Toward: point, StartTick: 0, HoldEndTick: 30,
	}, point)

	if walk != 1 || charge != 2 {
		t.Fatalf("the numbers are %d and %d, want 1 and 2", walk, charge)
	}
	if zoneLayerState.StartCharacterActivity(99, action.WalkActivity{}, point) != 0 {
		t.Fatal("a character that is not here started an activity")
	}
	events := zoneLayerState.TakeEvents()
	started, ok := events[1].(event.ActivityStarted)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if len(events) != 2 || !ok || started.Number != 2 ||
		started.Activity != (action.DragonFlightChargeActivity{Toward: point, HoldEndTick: 30}) ||
		started.Facing != 4 || body.Facing() != 4 || started.Milliseconds == 0 {
		t.Fatalf("events = %+v, the body looks %d: want the charge told, facing south (4)",
			events, body.Facing())
	}
	if running := zoneLayerState.CharacterActivities(1); len(running) != 2 ||
		running[0].Number != 1 || running[1].Number != 2 {
		t.Fatalf("the character does %+v, want the walk and the charge in order", running)
	}
}

func TestAnActivityIsKeptChangedAndEndedByItsNumber(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 3, 12), state.Vec{X: tile, Y: tile})
	number := zoneLayerState.StartCharacterActivity(1, action.DragonFlightChargeActivity{
		Toward: state.Vec{X: 5 * tile, Y: tile}, StartTick: 10, HoldEndTick: 60,
	}, state.Vec{X: 5 * tile, Y: tile})
	zoneLayerState.TakeEvents()

	if !zoneLayerState.SetCharacterActivity(1, number, action.DragonFlightChargeActivity{
		Toward: state.Vec{X: 5 * tile, Y: tile}, StartTick: 10, HoldEndTick: 50,
	}) {
		t.Fatal("the activity that runs was not kept")
	}
	kept, runs := zoneLayerState.CharacterActivity(1, number)
	if charge, _ := kept.(action.DragonFlightChargeActivity); !runs || charge.HoldEndTick != 50 {
		t.Fatalf("the activity is %+v, %v, want the hold ending in tick 50", kept, runs)
	}
	if _, ended := zoneLayerState.EndCharacterActivity(
		1, number, state.ActivityFinished,
	); !ended {
		t.Fatal("the activity did not end")
	}
	if _, runs := zoneLayerState.CharacterActivity(1, number); runs {
		t.Fatal("the activity that ended still runs")
	}
	if _, ended := zoneLayerState.EndCharacterActivity(1, number, state.ActivityBroken); ended {
		t.Fatal("an activity ended twice")
	}
	events := zoneLayerState.TakeEvents()
	ended, ok := events[0].(event.ActivityEnded)
	if len(events) != 1 || !ok || ended.Number != number ||
		ended.Reason != state.ActivityFinished ||
		ended.Kind != action.DragonFlightChargeActivityKindID {
		t.Fatalf("events = %+v, want the end of the charge, finished", events)
	}
}

func TestAViewTellsHowLongEachActivityHasRun(t *testing.T) {
	zoneLayerState := newState().WithTickMs(50)
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 3, 12), state.Vec{X: tile, Y: tile})
	zoneLayerState.StartCharacterActivity(
		1, action.DragonFlightChargeActivity{HoldEndTick: 40}, state.Vec{})
	for range 10 {
		zoneLayerState.AdvanceTick()
	}

	view := zoneLayerState.View(viewedByCharacter(1))
	if len(view.Entities) != 1 || len(view.Entities[0].Activities) != 1 ||
		view.Entities[0].Activities[0].MillisecondsRun != 500 ||
		view.Entities[0].Activities[0].MillisecondsLeft != 1_500 {
		t.Fatalf("the view tells %+v, want 10 ticks of 50 ms run and 30 left", view.Entities)
	}
}

func TestACharacterThatDiesOrLeavesStopsWhatItDoes(t *testing.T) {
	for name, leave := range map[string]func(*zonelayer.State){
		"dies": func(zoneLayerState *zonelayer.State) {
			body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
			zoneLayerState.DamageEntity(body.ID(), 100, 0)
		},
		"leaves": func(zoneLayerState *zonelayer.State) {
			zoneLayerState.RemoveCharacterEntityToMove(1)
		},
	} {
		zoneLayerState := newState()
		zoneLayerState.AddCharacterEntity(
			newCharacter(1, "a", 10, 3, 12), state.Vec{X: tile, Y: tile},
		)
		number := zoneLayerState.StartCharacterActivity(1, action.WalkActivity{}, state.Vec{})

		leave(zoneLayerState)

		if _, runs := zoneLayerState.CharacterActivity(1, number); runs {
			t.Errorf("a character that %s still walks", name)
		}
	}
}

func TestACopyOfTheStateSharesNoActivity(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 3, 12), state.Vec{X: tile, Y: tile})
	number := zoneLayerState.StartCharacterActivity(
		1, action.DragonFlightChargeActivity{HoldEndTick: 6}, state.Vec{},
	)
	copied := zoneLayerState.Clone().(*zonelayer.State)

	zoneLayerState.SetCharacterActivity(
		1, number, action.DragonFlightChargeActivity{HoldEndTick: 1})

	kept, _ := copied.CharacterActivity(1, number)
	if charge, _ := kept.(action.DragonFlightChargeActivity); charge.HoldEndTick != 6 {
		t.Fatalf("the copy holds %+v, want the hold ending in tick 6", kept)
	}
	if copied.Hash() == zoneLayerState.Hash() {
		t.Fatal("two states that do different things have the same hash")
	}
}
