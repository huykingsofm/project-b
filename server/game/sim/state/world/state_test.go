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
	st := world.NewState()
	add := func(char state.CharacterID, item state.ItemID, count uint32) uint32 {
		return st.AddItemToCharacter(char, item, count, 3, 10)
	}
	if left := add(1, 7, 4); left != 0 {
		t.Fatalf("left = %d, want 0", left)
	}
	// 4 more of the same kind go to the slot that already holds it, up to 10; the rest to a new
	// slot.
	if left := add(1, 7, 9); left != 0 {
		t.Fatalf("left = %d, want 0", left)
	}
	slots := st.InventorySlots(1)
	want := [][2]uint32{{7, 10}, {7, 3}, {0, 0}} // the kind and the count of each slot
	if len(slots) != len(want) {
		t.Fatalf("%d slots, want %d", len(slots), len(want))
	}
	for i, slot := range slots {
		if uint32(slot.ItemID()) != want[i][0] || slot.Count() != want[i][1] {
			t.Fatalf("slot %d holds %d of %d, want %d of %d",
				i, slot.Count(), slot.ItemID(), want[i][1], want[i][0])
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
	if got := st.ItemsHeld(1, 7); got != 20 {
		t.Fatalf("character 1 has %d of item 7, want 20", got)
	}
	if got := st.ItemsHeld(2, 7); got != 0 {
		t.Fatalf("character 2 has %d of item 7, want 0", got)
	}
	if left := add(2, 7, 1); left != 0 || st.ItemsHeld(2, 7) != 1 {
		t.Fatal("the inventory of character 2 is not its own")
	}
}

func TestOnlyWhatWasAddedIsTold(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(1, 7, 15, 1, 10) // 10 fit, 5 do not
	events := st.TakeEvents()
	added, ok := events[0].(event.CharacterItemAdded)
	if len(events) != 1 || !ok || added.Count != 10 {
		t.Fatalf("events = %+v, want one with a count of 10", events)
	}
	st.AddItemToCharacter(1, 7, 3, 1, 10) // nothing fits
	if got := st.TakeEvents(); len(got) != 0 {
		t.Fatalf("an addition that added nothing told %+v", got)
	}
}

// R13: nothing in a state is shared with its clone.
func TestAChangeAfterCloneDoesNotChangeTheCopyAndTheOtherWayRound(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(1, 7, 1, 3, 10)
	before := st.Hash()
	copied := st.Clone().(*world.State)

	st.AddItemToCharacter(1, 7, 5, 3, 10)
	if copied.Hash() != before || copied.ItemsHeld(1, 7) != 1 {
		t.Fatal("a change of the state changed its copy")
	}
	copied.AddItemToCharacter(2, 8, 1, 3, 10)
	if st.ItemsHeld(2, 8) != 0 {
		t.Fatal("a change of the copy changed the state")
	}
}

func TestAClonedWorldStateSharesNoMemoryWithTheState(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(1, 7, 1, 3, 10)
	st.SendPrivateMessage(world.NewPrivateChatMessage(1, 2, "hi", 0))
	if err := aliasing.Disjoint(st, st.Clone()); err != nil {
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

func TestAZoneLayerThatTheClusterGaveAnIDIsKnownByTheWorldOnceAndOnlyIfOfItsType(t *testing.T) {
	st := world.NewState()
	first, second := sim.NewStateID(state.ZoneLayerType, 1), sim.NewStateID(state.ZoneLayerType, 2)
	if !st.AddZoneLayer(first) || !st.AddZoneLayer(second) {
		t.Fatal("a zonelayer was refused")
	}
	if got := st.ZoneLayerIDs(); len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("the world knows %v", got)
	}
	for name, id := range map[string]sim.StateID{
		"a zonelayer it knows": first,
		"a zone":               sim.NewStateID(state.ZoneType, 1),
		"the number 0":         sim.NewStateID(state.ZoneLayerType, 0),
	} {
		if st.AddZoneLayer(id) {
			t.Errorf("%s was added", name)
		}
	}
	if got := st.ZoneLayerIDs(); len(got) != 2 {
		t.Fatalf("the world knows %v", got)
	}
}

func TestAZoneLayerThatWasRemovedIsForgotten(t *testing.T) {
	st := world.NewState()
	first := sim.NewStateID(state.ZoneLayerType, 1)
	st.AddZoneLayer(first)
	if !st.RemoveZoneLayer(first) {
		t.Fatal("a zonelayer of the world was not removed")
	}
	if got := st.ZoneLayerIDs(); len(got) != 0 {
		t.Fatalf("the world still knows %v", got)
	}
}

func TestOnlyAZoneLayerOfTheWorldCanBeRemoved(t *testing.T) {
	st := world.NewState()
	st.AddZoneLayer(sim.NewStateID(state.ZoneLayerType, 1))
	for name, id := range map[string]sim.StateID{
		"a zonelayer it never gave": sim.NewStateID(state.ZoneLayerType, 9),
		"a zone":                    sim.NewStateID(state.ZoneType, 1),
	} {
		if st.RemoveZoneLayer(id) {
			t.Errorf("%s was removed", name)
		}
	}
}

func TestAViewHoldsTheItemsOfTheViewersCharacterAndNothingOfAnother(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(7, 4, 3, 10, 99)
	st.AddItemToCharacter(8, 5, 6, 10, 99)

	view := st.View(state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 7}))

	if len(view.Items) != 1 || view.Items[0].ItemID != 4 || view.Items[0].Count != 3 {
		t.Fatalf("the items are %+v, want 3 of the item 4 and none of the character 8", view.Items)
	}
	if got := st.View(state.Tags{}); len(got.Items) != 0 {
		t.Fatalf("a viewer with no character was given items: %+v", got.Items)
	}
}

func TestRemovingTheInventoryOfACharacterLeavesTheOthersAndIsDoneTwiceWithNoHarm(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(1, 7, 4, 3, 10)
	st.AddItemToCharacter(2, 7, 5, 3, 10)

	st.ForgetCharacter(1)
	st.ForgetCharacter(1)
	st.ForgetCharacter(99)

	if got := st.ItemsHeld(1, 7); got != 0 {
		t.Fatalf("the character 1 still holds %d", got)
	}
	if got := st.ItemsHeld(2, 7); got != 5 {
		t.Fatalf("the character 2 holds %d, want 5", got)
	}
}

func TestAPlayerGetsTheNextIDOnceAndTheSameCharacterWhenItJoinsAgain(t *testing.T) {
	st := world.NewState()

	first, isNew := st.JoinPlayer(5, "An")
	second, _ := st.JoinPlayer(6, "Binh")
	again, isNewAgain := st.JoinPlayer(5, "another name")

	if first != 1 || !isNew || second != 2 || again != 1 || isNewAgain {
		t.Fatalf("the characters are %d (%v), %d and %d (%v); want 1, 2 and 1 again",
			first, isNew, second, again, isNewAgain)
	}
	if got, ok := st.CharacterOfPlayer(6); !ok || got != 2 {
		t.Fatalf("the player 6 plays %d, %v; want 2", got, ok)
	}
	if got, ok := st.PlayerOfCharacter(1); !ok || got != 5 {
		t.Fatalf("the character 1 is played by %d, %v; want 5", got, ok)
	}
	want := []sim.Event{
		event.PlayerJoined{PlayerID: 5, CharacterID: 1, Name: "An"},
		event.PlayerJoined{PlayerID: 6, CharacterID: 2, Name: "Binh"},
		event.PlayerJoined{PlayerID: 5, CharacterID: 1, Name: "An"},
	}
	if got := st.TakeEvents(); !slices.Equal(got, want) {
		t.Fatalf("the events are %v, want %v: a player that joins again keeps its name", got, want)
	}
}

func TestAForgottenCharacterFreesItsPlayerAndItsIDIsNeverGivenAgain(t *testing.T) {
	st := world.NewState()
	st.JoinPlayer(5, "An")
	st.TakeEvents()

	st.ForgetCharacter(1)
	st.ForgetCharacter(1)
	rejoined, isNew := st.JoinPlayer(5, "An")

	if _, ok := st.PlayerOfCharacter(1); ok {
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
	if got := st.TakeEvents(); !slices.Equal(got, want) {
		t.Fatalf("the events are %v, want %v: the player is told once that it left", got, want)
	}
}

func TestACharacterThatNoPlayerPlaysIsForgottenWithNoEvent(t *testing.T) {
	st := world.NewState()
	st.AddItemToCharacter(7, 1, 3, 4, 10)
	st.TakeEvents()

	st.ForgetCharacter(7)

	if events := st.TakeEvents(); len(events) != 0 {
		t.Fatalf("the events are %v, want none", events)
	}
}

func TestPlayerIDsAreThePlayersThatHaveACharacterInTheOrderOfTheTable(t *testing.T) {
	st := world.NewState()
	st.JoinPlayer(5, "An")
	st.JoinPlayer(6, "Binh")
	st.JoinPlayer(7, "Cuong")
	st.ForgetCharacter(1) // the player 5 leaves, and the player 7 takes its place in the table

	got := st.PlayerIDs()

	if want := []state.PlayerID{7, 6}; !slices.Equal(got, want) {
		t.Fatalf("the players are %v, want %v", got, want)
	}
	got[0] = 99 // the slice is the caller's
	if again := st.PlayerIDs(); again[0] != 7 {
		t.Fatalf("a change of the slice changed the world: %v", again)
	}
}
