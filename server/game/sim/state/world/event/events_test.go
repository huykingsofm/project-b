package event_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// allEvents has an event of every kind of the package, for the tests that look at all of them.
var allEvents = []event.Event{
	event.PrivateChatMessageSent{}, event.CharacterItemAdded{}, event.PlayerJoined{},
	event.PlayerLeft{},
}

func TestEveryEventHasItsOwnIDAndNoneIsZero(t *testing.T) {
	all := allEvents
	seen := map[event.ID]event.Event{}
	for _, event := range all {
		if event.ID() == 0 {
			t.Fatalf("%T has the ID 0", event)
		}
		if other, ok := seen[event.ID()]; ok {
			t.Fatalf("%T and %T have the same ID %d", event, other, event.ID())
		}
		seen[event.ID()] = event
	}
}

func TestPrivateEventsGoOnlyToTheOnesTheyAreAbout(t *testing.T) {
	chat := event.PrivateChatMessageSent{FromID: 1, ToID: 2}.Audience()
	if chat.Kind != state.PlayersKind || !slices.Equal(chat.Players, []state.PlayerID{1, 2}) {
		t.Fatalf("a private message has the audience %+v, want players 1 and 2", chat)
	}
	item := event.CharacterItemAdded{CharacterID: 5}.Audience()
	if item.Kind != state.CharactersKind || !slices.Equal(item.Characters, []state.CharacterID{5}) {
		t.Fatalf("an item added has the audience %+v, want character 5", item)
	}
	about := []event.Event{event.PlayerJoined{PlayerID: 9}, event.PlayerLeft{PlayerID: 9}}
	for _, event := range about {
		if got := event.Audience(); got.Kind != state.PlayersKind ||
			!slices.Equal(got.Players, []state.PlayerID{9}) {
			t.Fatalf("%T has the audience %+v, want player 9", event, got)
		}
	}
}

// Events leave the engine to the emitter, which reads them on another goroutine, so they are values
// (R13).
func TestEveryEventIsAValue(t *testing.T) {
	for _, event := range allEvents {
		if err := aliasing.CheckCloneable(reflect.TypeOf(event), aliasing.Rules{}); err != nil {
			t.Errorf("%T: %v", event, err)
		}
	}
}
