package event_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// allEvents has an event of every kind of the package, for the tests that look at all of them.
var allEvents = []event.Event{
	event.CharacterEntered{},
	event.CharacterLeft{},
	event.ChatMessageSent{},
	event.EntityDied{},
	event.EntityHealthChanged{},
	event.EntityMoved{},
	event.ItemAppeared{},
	event.ItemDisappeared{},
	event.CharacterInventorySlotChanged{},
	event.CharacterEquipmentSlotChanged{},
	event.CharacterModifierAdded{},
	event.CharacterModifierRemoved{},
	event.CharacterSkillSlotChanged{},
	event.CharacterUsableItemSlotChanged{},
	event.CharacterItemCooldownStarted{},
	event.ProjectileAppeared{},
	event.ProjectileDisappeared{},
	event.CharacterSkillCooldownStarted{},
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

func TestEveryEventSaysWhoReceivesItAndWhatIsPrivateIsNotPublic(t *testing.T) {
	at, to := state.Vec{X: 1000, Y: 2000}, state.Vec{X: 3000, Y: 1000}
	t.Run("only the position of what is seen counts, however large it is", func(t *testing.T) {
		got := event.EntityMoved{From: at, Path: []state.Vec{to}}.Audience().Points
		if !slices.Equal(got, []state.Vec{at, to}) {
			t.Fatalf("the points are %+v, want where it was and where it is", got)
		}
		bent := event.EntityMoved{
			From: at, Path: []state.Vec{{X: 5000, Y: 2000}, to},
		}.Audience().Points
		if !slices.Equal(bent, []state.Vec{at, to}) {
			t.Fatalf("the points of a path that goes round a point are %+v, want the ends", bent)
		}
		for _, event := range []event.Event{
			event.CharacterEntered{Pos: at, Radius: 500},
			event.EntityDied{At: at},
			event.EntityHealthChanged{At: at},
		} {
			if got := event.Audience().Points; !slices.Equal(got, []state.Vec{at}) {
				t.Fatalf("%T has the points %+v, want its position", event, got)
			}
		}
	})
	for _, testCase := range []struct {
		event event.Event
		want  state.Audience
	}{
		{event.CharacterEntered{Pos: at}, state.AudienceInSightOf(at)},
		{event.CharacterLeft{At: at}, state.AudienceSightOwners()},
		{event.CharacterLeft{Visibility: state.VisibleToAll}, state.AudienceEveryone()},
		{event.ChatMessageSent{}, state.AudienceEveryone()},
		{event.EntityDied{At: at}, state.AudienceInSightOf(at)},
		{event.EntityHealthChanged{At: at}, state.AudienceInSightOf(at)},
		{
			event.EntityMoved{From: at, Path: []state.Vec{to}},
			state.AudienceInSightOf(at, to),
		},
		{event.ItemAppeared{Pos: at}, state.AudienceInSightOf(at)},
		{event.ItemDisappeared{At: at}, state.AudienceInSightOf(at)},
	} {
		got := testCase.event.Audience()
		if got.Kind == 0 || got.Kind != testCase.want.Kind || !slices.Equal(
			got.Points, testCase.want.Points,
		) ||
			!slices.Equal(got.Characters, testCase.want.Characters) {
			t.Errorf("%T has the audience %+v, want %+v", testCase.event, got, testCase.want)
		}
	}
}

// Events leave the engine to the emitter, which reads them on another goroutine, so they are values
// (R13).
func TestEveryEventIsAValue(t *testing.T) {
	for _, event := range allEvents {
		rules := aliasing.Rules{
			Boundary: true, Interfaces: []reflect.Type{reflect.TypeFor[state.Skill]()},
		}
		if err := aliasing.CheckCloneable(reflect.TypeOf(event), rules); err != nil {
			t.Errorf("%T: %v", event, err)
		}
	}
}
