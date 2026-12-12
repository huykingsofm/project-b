package zonelayer_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// saidEvents is the lines that were said in the events taken.
func saidEvents(zoneLayerState *zonelayer.State) []event.CharacterSaid {
	var said []event.CharacterSaid
	for _, raised := range zoneLayerState.TakeEvents() {
		if line, isLine := raised.(event.CharacterSaid); isLine {
			said = append(said, line)
		}
	}
	return said
}

func TestALineIsToldToWhoSeesTheCharacterAndNotToWhoDoesNot(t *testing.T) {
	zoneLayerState := newState()
	speaker := zoneLayerState.AddCharacterEntity(
		memberOf(1, 0, false, 500), state.Vec{X: 1000, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		memberOf(2, 0, false, 500), state.Vec{X: 1200, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		memberOf(3, 0, false, 500), state.Vec{X: 90_000, Y: 1000},
	)
	zoneLayerState.TakeEvents()

	if !zoneLayerState.Say(1, state.BubbleHurt, 7, 10, 20) {
		t.Fatal("the line was refused")
	}

	said := saidEvents(zoneLayerState)
	if len(said) != 1 || said[0].EntityID != speaker || said[0].Kind != state.BubbleHurt ||
		said[0].Variant != 7 {
		t.Fatalf("the lines told are %+v, want one hurt line, variant 7, of the speaker", said)
	}
	owners := said[0].Owners
	for _, want := range []state.CharacterID{1, 2} {
		if !slices.Contains(owners, state.SightOwnerOfCharacter(want)) {
			t.Errorf("character %d, who sees the speaker, is not told: %v", want, owners)
		}
	}
	if slices.Contains(owners, state.SightOwnerOfCharacter(3)) {
		t.Errorf("character 3, who does not see the speaker, is told: %v", owners)
	}
}

func TestACharacterSaysAgainOnlyOnceItsWaitIsOver(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(
		newCharacter(1, "speaker", 10, 1000, 0), state.Vec{X: 1000, Y: 1000},
	)

	first := zoneLayerState.Say(1, state.BubbleIdle, 0, 10, 20)
	tooSoon := zoneLayerState.Say(1, state.BubbleIdle, 0, 19, 29)
	later := zoneLayerState.Say(1, state.BubbleIdle, 0, 20, 30)

	if !first || tooSoon || !later {
		t.Fatalf("first, too soon, later: %v %v %v, want true false true", first, tooSoon, later)
	}
}

func TestAKindThatIsNoneAndACharacterWithNoBodyAreRefused(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(
		newCharacter(1, "speaker", 10, 1000, 0), state.Vec{X: 1000, Y: 1000},
	)

	if zoneLayerState.Say(1, 0, 0, 10, 20) || zoneLayerState.Say(1, 200, 0, 10, 20) {
		t.Error("a line of a kind that is not in the register was taken")
	}
	if zoneLayerState.Say(9, state.BubbleIdle, 0, 10, 20) {
		t.Error("a character that is not here said a line")
	}
}

func TestADeadCharacterSaysAndItsGroupAndItselfAreTold(t *testing.T) {
	zoneLayerState, dead, _ := aDeadMemberWithItsGroup(t)

	if !zoneLayerState.Say(1, state.BubbleDeath, 2, 10, 20) {
		t.Fatal("a dead character could not say a line")
	}

	said := saidEvents(zoneLayerState)
	if len(said) != 1 || said[0].EntityID != dead ||
		!slices.Contains(said[0].Owners, state.SightOwnerOfGroup(testGroup)) {
		t.Fatalf("the lines told are %+v, want one told to the group of the dead member", said)
	}
}

func TestALineOfABodyOffTheGroundIsToldOnlyToItsCharacter(t *testing.T) {
	zoneLayerState, _, _ := aDeadMemberWithItsGroup(t)
	zoneLayerState.HideDeadBody(1)
	zoneLayerState.TakeEvents()

	zoneLayerState.Say(1, state.BubbleDeath, 2, 10, 20)

	said := saidEvents(zoneLayerState)
	if len(said) != 1 || len(said[0].Owners) != 0 {
		t.Fatalf("the lines told are %+v, want one with no owner of sight", said)
	}
	audience := said[0].Audience()
	if audience.Kind != state.CharactersKind ||
		!slices.Equal(audience.Characters, []state.CharacterID{1}) {
		t.Fatalf("the audience is %+v, want the character alone", audience)
	}
}

func TestAnEffectIsToldToWhoSeesTheCharacterAndNotForAKindThatIsNone(t *testing.T) {
	zoneLayerState := newState()
	speaker := zoneLayerState.AddCharacterEntity(
		memberOf(1, 0, false, 500), state.Vec{X: 1000, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(memberOf(2, 0, false, 500), state.Vec{X: 1200, Y: 1000})
	zoneLayerState.AddCharacterEntity(memberOf(3, 0, false, 500), state.Vec{X: 90_000, Y: 1000})
	zoneLayerState.TakeEvents()

	zoneLayerState.ShowCharacterEffect(1, 0)
	zoneLayerState.ShowCharacterEffect(9, state.EffectLevelUp)
	zoneLayerState.ShowCharacterEffect(1, state.EffectLevelUp)

	var shown []event.CharacterEffectShown
	for _, raised := range zoneLayerState.TakeEvents() {
		if effect, isEffect := raised.(event.CharacterEffectShown); isEffect {
			shown = append(shown, effect)
		}
	}
	if len(shown) != 1 || shown[0].EntityID != speaker || shown[0].Kind != state.EffectLevelUp {
		t.Fatalf("the effects told are %+v, want one level up of the character", shown)
	}
	owners := shown[0].Owners
	if !slices.Contains(owners, state.SightOwnerOfCharacter(2)) ||
		slices.Contains(owners, state.SightOwnerOfCharacter(3)) {
		t.Fatalf("it is told to %v, want who sees the character and not who is far", owners)
	}
}
