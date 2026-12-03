package world_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

func TestItemsFillTheCellsOfACharacterInOrderAndWhatDoesNotFitIsReturned(t *testing.T) {
	worldState := world.NewState()
	add := func(char state.CharacterID, item state.ItemID, count uint32) uint32 {
		return worldState.AddItemToCharacter(char, item, count, 3, 10)
	}
	if left := add(1, 7, 4); left != 0 {
		t.Fatalf("left = %d, want 0", left)
	}
	// 4 more of the same kind go to the slot that already holds it, up to 10; the rest to a new
	// slot.
	if left := add(1, 7, 9); left != 0 {
		t.Fatalf("left = %d, want 0", left)
	}
	slots := worldState.InventorySlots(1)
	want := [][2]uint32{{7, 10}, {7, 3}, {0, 0}} // the kind and the count of each slot
	if len(slots) != len(want) {
		t.Fatalf("%d slots, want %d", len(slots), len(want))
	}
	for index, slot := range slots {
		if uint32(slot.ItemID()) != want[index][0] || slot.Count() != want[index][1] {
			t.Fatalf("slot %d holds %d of %d, want %d of %d",
				index, slot.Count(), slot.ItemID(), want[index][1], want[index][0])
		}
	}
	if left := add(1, 8, 1); left != 0 {
		t.Fatalf("left = %d, want 0", left)
	}
	// The three slots are full of kinds, so another kind does not fit, and 8 more of kind 7 fit in
	// the slot that has 3 up to 10 (7 of them), with 1 left.
	if left := add(1, 9, 5); left != 5 {
		t.Fatalf("a kind with no slot left: left = %d, want 5", left)
	}
	if left := add(1, 7, 8); left != 1 {
		t.Fatalf("left = %d, want 1", left)
	}
	if got := worldState.ItemsHeld(1, 7); got != 20 {
		t.Fatalf("character 1 has %d of item 7, want 20", got)
	}
	if got := worldState.ItemsHeld(2, 7); got != 0 {
		t.Fatalf("character 2 has %d of item 7, want 0", got)
	}
	if left := add(2, 7, 1); left != 0 || worldState.ItemsHeld(2, 7) != 1 {
		t.Fatal("the inventory of character 2 is not its own")
	}
}

func TestOnlyWhatWasAddedIsTold(t *testing.T) {
	worldState := world.NewState()
	worldState.AddItemToCharacter(1, 7, 15, 1, 10) // 10 fit, 5 do not
	events := worldState.TakeEvents()
	added, ok := events[0].(event.CharacterItemAdded)
	if len(events) != 1 || !ok || added.Count != 10 {
		t.Fatalf("events = %+v, want one with a count of 10", events)
	}
	worldState.AddItemToCharacter(1, 7, 3, 1, 10) // nothing fits
	if got := worldState.TakeEvents(); len(got) != 0 {
		t.Fatalf("an addition that added nothing told %+v", got)
	}
}

// R13: nothing in a state is shared with its clone.
func TestAChangeAfterCloneDoesNotChangeTheCopyAndTheOtherWayRound(t *testing.T) {
	worldState := world.NewState()
	worldState.AddItemToCharacter(1, 7, 1, 3, 10)
	before := worldState.Hash()
	copied := worldState.Clone().(*world.State)

	worldState.AddItemToCharacter(1, 7, 5, 3, 10)
	if copied.Hash() != before || copied.ItemsHeld(1, 7) != 1 {
		t.Fatal("a change of the state changed its copy")
	}
	copied.AddItemToCharacter(2, 8, 1, 3, 10)
	if worldState.ItemsHeld(2, 8) != 0 {
		t.Fatal("a change of the copy changed the state")
	}
}

func TestAClonedWorldStateSharesNoMemoryWithTheState(t *testing.T) {
	worldState := world.NewState()
	worldState.AddItemToCharacter(1, 7, 1, 3, 10)
	worldState.SendPrivateMessage(world.NewPrivateChatMessage(1, 2, "hi", 0))
	if err := aliasing.Disjoint(worldState, worldState.Clone()); err != nil {
		t.Fatal(err)
	}
}

func TestTheTypesOfTheWorldStateObeyTheRuleOfData(t *testing.T) {
	if err := aliasing.CheckCloneable(
		reflect.TypeFor[world.State](), aliasing.Rules{Skip: []string{"world.State.events"}},
	); err != nil {
		t.Fatal(err)
	}
}

func TestAViewHoldsTheItemsOfTheViewersCharacterAndNothingOfAnother(t *testing.T) {
	worldState := world.NewState()
	worldState.AddItemToCharacter(7, 4, 3, 10, 99)
	worldState.AddItemToCharacter(8, 5, 6, 10, 99)

	view := worldState.View(state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 7}))

	if len(view.Items) != 1 || view.Items[0].ItemID != 4 || view.Items[0].Count != 3 {
		t.Fatalf("the items are %+v, want 3 of the item 4 and none of the character 8", view.Items)
	}
	if got := worldState.View(state.Tags{}); len(got.Items) != 0 {
		t.Fatalf("a viewer with no character was given items: %+v", got.Items)
	}
}

func TestRemovingTheInventoryOfACharacterLeavesTheOthersAndIsDoneTwiceWithNoHarm(t *testing.T) {
	worldState := world.NewState()
	worldState.AddItemToCharacter(1, 7, 4, 3, 10)
	worldState.AddItemToCharacter(2, 7, 5, 3, 10)

	worldState.ForgetCharacter(1)
	worldState.ForgetCharacter(1)
	worldState.ForgetCharacter(99)

	if got := worldState.ItemsHeld(1, 7); got != 0 {
		t.Fatalf("the character 1 still holds %d", got)
	}
	if got := worldState.ItemsHeld(2, 7); got != 5 {
		t.Fatalf("the character 2 holds %d, want 5", got)
	}
}

func TestAPlayerGetsTheNextIDOnceAndTheSameCharacterWhenItJoinsAgain(t *testing.T) {
	worldState := world.NewState()

	first, isNew := worldState.JoinPlayer(5, "An")
	second, _ := worldState.JoinPlayer(6, "Binh")
	again, isNewAgain := worldState.JoinPlayer(5, "another name")

	if first != 1 || !isNew || second != 2 || again != 1 || isNewAgain {
		t.Fatalf("the characters are %d (%v), %d and %d (%v); want 1, 2 and 1 again",
			first, isNew, second, again, isNewAgain)
	}
	if got, ok := worldState.CharacterOfPlayer(6); !ok || got != 2 {
		t.Fatalf("the player 6 plays %d, %v; want 2", got, ok)
	}
	if got, ok := worldState.PlayerOfCharacter(1); !ok || got != 5 {
		t.Fatalf("the character 1 is played by %d, %v; want 5", got, ok)
	}
	want := []sim.Event{
		event.PlayerJoined{PlayerID: 5, CharacterID: 1, Name: "An"},
		event.PlayerJoined{PlayerID: 6, CharacterID: 2, Name: "Binh"},
		event.PlayerJoined{PlayerID: 5, CharacterID: 1, Name: "An"},
	}
	if got := worldState.TakeEvents(); !slices.Equal(got, want) {
		t.Fatalf("the events are %v, want %v: a player that joins again keeps its name", got, want)
	}
}

func TestAForgottenCharacterFreesItsPlayerAndItsIDIsNeverGivenAgain(t *testing.T) {
	worldState := world.NewState()
	worldState.JoinPlayer(5, "An")
	worldState.TakeEvents()

	worldState.ForgetCharacter(1)
	worldState.ForgetCharacter(1)
	rejoined, isNew := worldState.JoinPlayer(5, "An")

	if _, ok := worldState.PlayerOfCharacter(1); ok {
		t.Fatal("the character 1 is still played")
	}
	if rejoined != 2 || !isNew {
		t.Fatalf("the player got %d (%v) when it joined after it left, want a new character, 2",
			rejoined, isNew)
	}
	want := []sim.Event{
		event.PlayerLeft{PlayerID: 5, CharacterID: 1},
		event.PlayerJoined{PlayerID: 5, CharacterID: 2, Name: "An"},
	}
	if got := worldState.TakeEvents(); !slices.Equal(got, want) {
		t.Fatalf("the events are %v, want %v: the player is told once that it left", got, want)
	}
}

func TestACharacterThatNoPlayerPlaysIsForgottenWithNoEvent(t *testing.T) {
	worldState := world.NewState()
	worldState.AddItemToCharacter(7, 1, 3, 4, 10)
	worldState.TakeEvents()

	worldState.ForgetCharacter(7)

	if events := worldState.TakeEvents(); len(events) != 0 {
		t.Fatalf("the events are %v, want none", events)
	}
}

func TestPlayerIDsAreThePlayersThatHaveACharacterInTheOrderOfTheTable(t *testing.T) {
	worldState := world.NewState()
	worldState.JoinPlayer(5, "An")
	worldState.JoinPlayer(6, "Binh")
	worldState.JoinPlayer(7, "Cuong")
	// the player 5 leaves, and the player 7 takes its place in the table
	worldState.ForgetCharacter(1)

	got := worldState.PlayerIDs()

	if want := []state.PlayerID{7, 6}; !slices.Equal(got, want) {
		t.Fatalf("the players are %v, want %v", got, want)
	}
	got[0] = 99 // the slice is the caller's
	if again := worldState.PlayerIDs(); again[0] != 7 {
		t.Fatalf("a change of the slice changed the world: %v", again)
	}
}
