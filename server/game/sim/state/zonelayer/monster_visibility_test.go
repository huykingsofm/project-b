package zonelayer_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// aRabbitSeen is a rabbit of the species that has the visibility, made from a template.
func aRabbitSeen(id state.CharacterID, visibility state.Visibility) zonelayer.Character {
	character, err := zonelayer.NewCharacterOfTemplate(id, state.CharacterTemplate{
		Species: state.SpeciesRabbit, Name: "Thỏ", CorpseTicks: 40,
		Stats: state.CharacterStats{
			MaxHealth: 10, SpeedPerSecond: 120, Radius: 16, Visibility: visibility,
		},
	}, state.Group{}, 0)
	if err != nil {
		panic(err)
	}
	return character
}

func TestARabbitThatAllSeeIsInTheViewOfACharacterFarFromItAndItsMovesAreToldToAll(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(memberOf(1, testGroup, false, 100),
		state.Vec{X: 1000, Y: 1000})
	rabbit := zoneLayerState.AddCharacterEntity(
		aRabbitSeen(2, state.VisibleToAll), state.Vec{X: 9000, Y: 9000},
	)
	hidden := zoneLayerState.AddCharacterEntity(
		aRabbitSeen(3, state.VisibleInSight), state.Vec{X: 9100, Y: 9000},
	)
	zoneLayerState.TakeEvents()

	var seen []state.EntityID
	for _, entity := range zoneLayerState.View(viewedBy(1)).Entities {
		seen = append(seen, entity.ID)
	}
	if !slices.Contains(seen, rabbit) || slices.Contains(seen, hidden) {
		t.Fatalf("the view holds %v: want the rabbit %d and not the one in sight only %d",
			seen, rabbit, hidden)
	}
	zoneLayerState.MoveEntityAlong(rabbit, []state.Vec{{X: 9050, Y: 9000}}, 0)
	for _, raised := range zoneLayerState.TakeEvents() {
		if moved, ok := raised.(event.EntityMoved); ok &&
			moved.Audience().Kind != state.EveryoneKind {
			t.Fatalf("the move of the rabbit is told to %+v, want everyone", moved.Audience())
		}
	}
}

func TestTheCorpseOfARabbitThatEveryoneSeesIsSeenByAllToo(t *testing.T) {
	zoneLayerState := newState()
	body := zoneLayerState.AddCharacterEntity(
		aRabbitSeen(2, state.VisibleToAll), state.Vec{X: 9000, Y: 9000},
	)
	corpseID, _, laid, ok := zoneLayerState.ReplaceMonsterWithCorpse(body, 5)
	if !ok || !laid {
		t.Fatalf("ReplaceMonsterWithCorpse = laid %v, ok %v", laid, ok)
	}
	for _, raised := range zoneLayerState.TakeEvents() {
		if appeared, isCorpse := raised.(event.CorpseAppeared); isCorpse &&
			(appeared.EntityID != corpseID || appeared.Visibility != state.VisibleToAll) {
			t.Fatalf("the corpse appeared as %+v, want one that all see", appeared)
		}
	}
}

func TestTheWordOfAVisibilityIsReadAndAnotherWordIsRefused(t *testing.T) {
	for word, want := range map[string]state.Visibility{
		"all": state.VisibleToAll, "sight": state.VisibleInSight,
	} {
		if got, err := state.ParseVisibility(word); err != nil || got != want {
			t.Errorf("ParseVisibility(%q) = %v, %v; want %v", word, got, err, want)
		}
	}
	if _, err := state.ParseVisibility("far"); err == nil {
		t.Error("the word far was read as a visibility")
	}
}
