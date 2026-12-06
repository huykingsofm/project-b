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

// R13: nothing in a state is shared with its clone.
func TestAChangeAfterCloneDoesNotChangeTheCopyAndTheOtherWayRound(t *testing.T) {
	worldState := world.NewState()
	worldState.CreateCharacterOfPlayer(1, "An")
	before := worldState.Hash()
	copied := worldState.Clone().(*world.State)

	worldState.CreateCharacterOfPlayer(2, "Binh")
	if _, joined := copied.CharacterOfPlayer(2); copied.Hash() != before || joined {
		t.Fatal("a change of the state changed its copy")
	}
	copied.CreateCharacterOfPlayer(3, "Cuong")
	if _, joined := worldState.CharacterOfPlayer(3); joined {
		t.Fatal("a change of the copy changed the state")
	}
}

func TestAClonedWorldStateSharesNoMemoryWithTheState(t *testing.T) {
	worldState := world.NewState()
	worldState.CreateCharacterOfPlayer(1, "An")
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

func TestAPlayerGetsTheNextIDOnceAndNoSecondCharacter(t *testing.T) {
	worldState := world.NewState()

	first, isNew := worldState.CreateCharacterOfPlayer(5, "An")
	second, _ := worldState.CreateCharacterOfPlayer(6, "Binh")
	again, isNewAgain := worldState.CreateCharacterOfPlayer(5, "another name")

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
		event.PlayerCharacterCreated{PlayerID: 5, CharacterID: 1, Name: "An"},
		event.PlayerCharacterCreated{PlayerID: 6, CharacterID: 2, Name: "Binh"},
	}
	if got := worldState.TakeEvents(); !slices.Equal(got, want) {
		t.Fatalf("the events are %v, want %v: no event for a player that has a character",
			got, want)
	}
}

func TestAForgottenCharacterFreesItsPlayerAndItsIDIsNeverGivenAgain(t *testing.T) {
	worldState := world.NewState()
	worldState.CreateCharacterOfPlayer(5, "An")
	worldState.TakeEvents()

	worldState.ForgetCharacter(1)
	worldState.ForgetCharacter(1)
	rejoined, isNew := worldState.CreateCharacterOfPlayer(5, "An")

	if _, ok := worldState.PlayerOfCharacter(1); ok {
		t.Fatal("the character 1 is still played")
	}
	if rejoined != 2 || !isNew {
		t.Fatalf("the player got %d (%v) when it made one after it left, want a new character, 2",
			rejoined, isNew)
	}
	want := []sim.Event{
		event.PlayerLeft{PlayerID: 5, CharacterID: 1},
		event.PlayerCharacterCreated{PlayerID: 5, CharacterID: 2, Name: "An"},
	}
	if got := worldState.TakeEvents(); !slices.Equal(got, want) {
		t.Fatalf("the events are %v, want %v: the player is told once that it left", got, want)
	}
}

func TestTheViewOfAPlayerTellsTheCharacterThatItPlays(t *testing.T) {
	worldState := world.NewState()
	worldState.CreateCharacterOfPlayer(5, "An")
	player := func(id uint64) state.Tags {
		return state.Tags{}.WithTag(state.Tag{Kind: state.PlayerTagKind, ID: id})
	}

	for _, test := range []struct {
		name string
		tags state.Tags
		want state.CharacterID
	}{
		{name: "a player that plays the character 1", tags: player(5), want: 1},
		{name: "a player with no character", tags: player(6), want: 0},
		{name: "a viewer that is no player", tags: state.Tags{}, want: 0},
	} {
		if got := worldState.View(test.tags).OwnCharacterID; got != test.want {
			t.Fatalf("%s is told the character %d, want %d", test.name, got, test.want)
		}
	}
}

func TestACharacterThatNoPlayerPlaysIsForgottenWithNoEvent(t *testing.T) {
	worldState := world.NewState()
	characterID := worldState.NewCharacterID()

	worldState.ForgetCharacter(characterID)

	if events := worldState.TakeEvents(); len(events) != 0 {
		t.Fatalf("the events are %v, want none", events)
	}
}

func TestPlayerIDsAreThePlayersThatHaveACharacterInTheOrderOfTheTable(t *testing.T) {
	worldState := world.NewState()
	worldState.CreateCharacterOfPlayer(5, "An")
	worldState.CreateCharacterOfPlayer(6, "Binh")
	worldState.CreateCharacterOfPlayer(7, "Cuong")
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
