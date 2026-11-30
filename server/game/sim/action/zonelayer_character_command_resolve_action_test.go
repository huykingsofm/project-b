package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func TestACommandWithANumberTellsItsCharacterThatItTookEffectBeforeTheMoveSteps(t *testing.T) {
	st, reg := newMoveTestWorld(t, true)
	start, _ := st.CharacterEntityByCharacterID(1)
	st.TakeEvents()
	to := state.Vec{X: 300, Y: start.Position().Y}

	runTick(st, reg, 10,
		action.ZoneLayerCharacterCommandResolveAction{CharacterID: 1, Seq: 7},
		action.ZoneLayerCharacterMoveToReplaceAction{CharacterID: 1},
		moveTo(0, to))

	events := st.TakeEvents()
	if len(events) != 2 {
		t.Fatalf("%d events, want the resolution and the move", len(events))
	}
	resolved, ok := events[0].(event.CommandResolved)
	if !ok || resolved.CharacterID != 1 || resolved.Seq != 7 {
		t.Fatalf("the first event is %+v, want command 7 of character 1 resolved", events[0])
	}
	if events[1].(event.Event).ID() != event.EntityMovedID {
		t.Fatalf("the second event is %+v, want the move", events[1])
	}
	if resolved.Audience().Kind != state.CharactersKind {
		t.Fatalf("the audience is %+v, want the character alone", resolved.Audience())
	}
}

func TestACharacterThatIsNotInTheZonelayerIsToldNothing(t *testing.T) {
	st, reg := newMoveTestWorld(t, true)
	st.TakeEvents()

	runTick(st, reg, 10, action.ZoneLayerCharacterCommandResolveAction{CharacterID: 99, Seq: 1})

	if events := st.TakeEvents(); len(events) != 0 {
		t.Fatalf("%d events for a character that is not there, want none", len(events))
	}
}
