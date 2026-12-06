package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// runTick runs the actions as the plan of one tick runs them: sorted by priority, and by arrival
// among equal priorities.
func runTick(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
	actions ...sim.Action[*zonelayerstate.State],
) {
	plan := sim.NewPlan[*zonelayerstate.State]()
	plan.Build(actions)
	for {
		entry, ok := plan.Next(8)
		if !ok {
			return
		}
		entry.Action().Apply(&sim.Context{Tick: tick}, zoneLayerState, reg, plan)
	}
}

func moveTo(walkNumber uint64, points ...state.Vec) action.ZoneLayerCharacterMoveToAction {
	return action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk(points), ActivityNumber: walkNumber,
	}
}

func TestAMoveGivenWhileTheCharacterWalksIsTheOnlyOneThatStepsInTheTickItComes(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	// the move that the character is on began in an earlier tick and sets itself again for this one
	runTick(moveTestWorld, reg, 10, moveTo(0, state.Vec{X: 300, Y: start.Position().Y}))
	old := reg.TakeSelf()[0].Action
	before, _ := moveTestWorld.CharacterEntityByCharacterID(1)

	north := state.Vec{X: before.Position().X, Y: 60}
	runTick(moveTestWorld, reg, 11, old,
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1}, moveTo(0, north))

	after, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	if after.Position().X != before.Position().X {
		t.Fatalf("the replaced move took a step: the character went from %+v to %+v",
			before.Position(), after.Position())
	}
	if got := before.Position().Y - after.Position().Y; got != 3 {
		t.Fatalf("the new move went %d units in the tick, want one step of 3", got)
	}
}

func TestOfTwoMovesThatComeInOneTickTheLastIsTheOneThatSteps(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	east := state.Vec{X: 300, Y: start.Position().Y}
	north := state.Vec{X: start.Position().X, Y: 60}

	runTick(moveTestWorld, reg, 10,
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1}, moveTo(0, east),
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1}, moveTo(0, north))

	after, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	if after.Position().X != start.Position().X || start.Position().Y-after.Position().Y != 3 {
		t.Fatalf("the character went from %+v to %+v, want one step of 3 north",
			start.Position(), after.Position())
	}
	if self := reg.TakeSelf(); len(self) != 1 {
		t.Fatalf("%d moves set themselves for the next tick, want only the last", len(self))
	}
}

func TestAReplaceOfOneCharacterLeavesTheMovesOfOthersAlone(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	moveTestWorld.AddCharacterEntity(newCharacter(2, "b", 100, 3, 12), state.Vec{X: 96, Y: 100})
	other := action.ZoneLayerCharacterMoveToAction{
		CharacterID: 2, Walk: tilemap.NewWalk([]state.Vec{{X: 300, Y: 100}}),
	}
	before, _ := moveTestWorld.CharacterEntityByCharacterID(2)

	runTick(moveTestWorld, reg, 10, action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1},
		other)

	after, _ := moveTestWorld.CharacterEntityByCharacterID(2)
	if after.Position().X-before.Position().X != 3 {
		t.Fatalf("the move of another character was replaced: %+v to %+v",
			before.Position(), after.Position())
	}
}

func TestAMoveThatIsNotInThePlanOfTheTickEndsWhenTheNewMoveEndsItsWalk(t *testing.T) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	start, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	runTick(moveTestWorld, reg, 10, moveTo(0, state.Vec{X: 300, Y: start.Position().Y}))
	old := reg.TakeSelf()[0].Action
	// the new move runs alone in its tick and ends the walk of the old one, which comes after it
	runTick(moveTestWorld, reg, 11, action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1},
		moveTo(0, state.Vec{X: start.Position().X, Y: 60}))
	before, _ := moveTestWorld.CharacterEntityByCharacterID(1)

	runTick(moveTestWorld, reg, 12, old)

	after, _ := moveTestWorld.CharacterEntityByCharacterID(1)
	if after.Position() != before.Position() {
		t.Fatalf("the old move went on after the new one ended its walk: %+v to %+v",
			before.Position(), after.Position())
	}
}
