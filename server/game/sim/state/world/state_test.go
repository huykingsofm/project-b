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
	worldState.JoinPlayer(1, "An")
	before := worldState.Hash()
	copied := worldState.Clone().(*world.State)

	worldState.JoinPlayer(2, "Binh")
	if _, joined := copied.CharacterOfPlayer(2); copied.Hash() != before || joined {
		t.Fatal("a change of the state changed its copy")
	}
	copied.JoinPlayer(3, "Cuong")
	if _, joined := worldState.CharacterOfPlayer(3); joined {
		t.Fatal("a change of the copy changed the state")
	}
}

func TestAClonedWorldStateSharesNoMemoryWithTheState(t *testing.T) {
	worldState := world.NewState()
	worldState.JoinPlayer(1, "An")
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
	characterID := worldState.NewCharacterID()

	worldState.ForgetCharacter(characterID)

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
