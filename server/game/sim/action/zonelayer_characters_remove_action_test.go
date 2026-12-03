package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func TestCharactersThatStandInTheZonelayerLeaveTheWorldAndTheWorldIsToldToForgetTheirItems(
	t *testing.T,
) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	moveTestWorld.AddCharacterEntity(newCharacter(2, "b", 100, 1000, 0),
		state.Vec{X: 9500, Y: 2500})
	moveTestWorld.AddCharacterEntity(newCharacter(3, "c", 100, 1000, 0),
		state.Vec{X: 5500, Y: 2500})
	moveTestWorld.TakeEvents()

	// the character 7 is not here: it may be on its way to another zonelayer
	remove := action.ZoneLayerCharactersRemoveAction{CharacterIDs: []state.CharacterID{1, 2, 7}}
	remove.Apply(&sim.Context{Tick: 10}, moveTestWorld, reg, sim.NewPlan[*zonelayerstate.State]())

	if moveTestWorld.CharacterCount() != 1 {
		t.Fatalf("%d characters stand in the zonelayer, want the character 3 alone",
			moveTestWorld.CharacterCount())
	}
	if _, ok := moveTestWorld.CharacterByID(3); !ok {
		t.Fatal("the character 3 was taken out")
	}
	var left []state.CharacterID
	for _, raised := range moveTestWorld.TakeEvents() {
		gone := raised.(event.CharacterLeft)
		if !gone.LeftTheWorld {
			t.Fatalf("%+v does not say that the character left the world", gone)
		}
		left = append(left, gone.CharacterID)
	}
	if len(left) != 2 || left[0] != 1 || left[1] != 2 {
		t.Fatalf("the characters that left are %v, want 1 and 2", left)
	}
	messages := reg.Take()
	if len(messages) != 2 {
		t.Fatalf("%d messages were sent, want one to the world for each character that left",
			len(messages))
	}
	for characterID, id := range []state.CharacterID{1, 2} {
		message := messages[characterID].(*sim.ActionMessage[*worldstate.State])
		if message.To != 9 || message.Actions[0] != (action.WorldCharacterForgetAction{
			CharacterID: id,
		}) {
			t.Fatalf("message %d is %+v, want the world 9 to forget the items of %d",
				characterID, message, id)
		}
	}
}

func TestTheWorldForgetsTheItemsOfACharacterThatLeft(t *testing.T) {
	zoneLayerState := worldstate.NewState()
	zoneLayerState.AddItemToCharacter(1, 7, 4, 3, 10)
	clear := action.WorldCharacterForgetAction{CharacterID: 1}

	clear.Apply(&sim.Context{Tick: 10}, zoneLayerState, &sim.ActionRegistry[*worldstate.State]{},
		sim.NewPlan[*worldstate.State]())

	if got := zoneLayerState.ItemsHeld(1, 7); got != 0 {
		t.Fatalf("the character still holds %d items", got)
	}
}
