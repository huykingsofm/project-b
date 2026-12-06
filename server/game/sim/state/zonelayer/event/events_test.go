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
	event.SkillEntityAppeared{},
	event.SkillEntityDisappeared{},
	event.CharacterSkillCooldownStarted{},
	event.ActivityStarted{},
	event.ActivityEnded{},
	event.CharacterInventoryFull{},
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
	here := state.Rect{Min: state.Vec{X: 900, Y: 1900}, Max: state.Vec{X: 1100, Y: 2100}}
	there := state.Rect{Min: state.Vec{X: 2900, Y: 900}, Max: state.Vec{X: 3100, Y: 1100}}
	t.Run("what is seen is its footprint, where it was and where it is", func(t *testing.T) {
		got := event.EntityMoved{
			FromFootprint: []state.Rect{here}, Footprint: []state.Rect{there},
		}.Audience().Areas
		if !slices.Equal(got, []state.Rect{here, there}) {
			t.Fatalf("the areas are %+v, want where it was and where it is", got)
		}
		for _, event := range []event.Event{
			event.CharacterEntered{Footprint: []state.Rect{here}},
			event.EntityDied{Footprint: []state.Rect{here}},
			event.EntityHealthChanged{Footprint: []state.Rect{here}},
			event.SkillEntityAppeared{Footprint: []state.Rect{here}},
		} {
			if got := event.Audience().Areas; !slices.Equal(got, []state.Rect{here}) {
				t.Fatalf("%T has the areas %+v, want its footprint", event, got)
			}
		}
	})
	for _, testCase := range []struct {
		event event.Event
		want  state.Audience
	}{
		{event.CharacterEntered{Footprint: []state.Rect{here}}, state.AudienceInSightOf(here)},
		{event.CharacterLeft{}, state.AudienceSightOwners()},
		{event.CharacterLeft{Visibility: state.VisibleToAll}, state.AudienceEveryone()},
		{event.ChatMessageSent{}, state.AudienceEveryone()},
		{event.EntityDied{Footprint: []state.Rect{here}}, state.AudienceInSightOf(here)},
		{event.ItemAppeared{Footprint: []state.Rect{here}}, state.AudienceInSightOf(here)},
		{event.ItemDisappeared{Footprint: []state.Rect{here}}, state.AudienceInSightOf(here)},
		{
			event.SkillEntityDisappeared{Footprint: []state.Rect{here, there}},
			state.AudienceInSightOf(here, there),
		},
	} {
		got := testCase.event.Audience()
		if got.Kind == 0 || got.Kind != testCase.want.Kind ||
			!slices.Equal(got.Areas, testCase.want.Areas) ||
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
			Boundary: true, Interfaces: []reflect.Type{
				reflect.TypeFor[state.Activity](), reflect.TypeFor[state.SkillEntityDetail](),
			},
		}
		if err := aliasing.CheckCloneable(reflect.TypeOf(event), rules); err != nil {
			t.Errorf("%T: %v", event, err)
		}
	}
}
