package zonelayer_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

const testGroup = state.GroupID(5)

// memberOf is a character that sees `sight` units and is in the group, which shares its sight or
// not.
func memberOf(
	id state.CharacterID, group state.GroupID, shares bool, sight int32,
) zonelayer.Character {
	character := newCharacter(id, "member", 10, 1000, 0)
	stats := character.Stats()
	stats.SightUnits = sight
	character.SetStats(stats)
	character.SetGroup(state.Group{ID: group, ShareSight: shares})
	return character
}

// seeingFar sets how far a character that is in the zonelayer sees, and keeps its other stats.
func seeingFar(
	zoneLayerState *zonelayer.State, characterID state.CharacterID, sight int32,
) {
	character, _ := zoneLayerState.CharacterByID(characterID)
	stats := character.Stats()
	stats.SightUnits = sight
	zoneLayerState.SetCharacterStats(characterID, stats)
}

// sightEvents takes the events of the state and returns the owners that were told that the entity
// came into sight, and the ones that were told that it left, in the order of the events.
func sightEvents(
	zoneLayerState *zonelayer.State, entityID state.EntityID,
) (entered, left [][]state.SightOwner) {
	for _, raised := range zoneLayerState.TakeEvents() {
		switch got := raised.(type) {
		case event.EntityEnteredSight:
			if got.Entity.ID == entityID {
				entered = append(entered, got.Owners)
			}
		case event.EntityLeftSight:
			if got.EntityID == entityID {
				left = append(left, got.Owners)
			}
		}
	}
	return entered, left
}

func TestAGroupSeesWhatAnyCharacterOfItSeesAndIsToldOnceOfWhatItGainsOrLoses(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(memberOf(1, testGroup, true, 500),
		state.Vec{X: 1000, Y: 1000})
	zoneLayerState.AddCharacterEntity(memberOf(2, testGroup, true, 500),
		state.Vec{X: 5000, Y: 1000})
	other := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "other", 10, 1000, 0), state.Vec{X: 3000, Y: 1000},
	)
	zoneLayerState.TakeEvents()
	group := []state.SightOwner{state.SightOwnerOfGroup(testGroup)}

	// it walks to where the second character sees it: the group did not, and does
	zoneLayerState.MoveEntityAlong(other, []state.Vec{{X: 4600, Y: 1000}}, 0)
	entered, left := sightEvents(zoneLayerState, other)
	if len(entered) != 1 || !slices.Equal(entered[0], group) || len(left) != 0 {
		t.Fatalf("walking into the sight of one character: entered %v, left %v", entered, left)
	}
	// and on, to where the first one sees it and the second does not: the group saw it all the time
	zoneLayerState.MoveEntityAlong(other, []state.Vec{{X: 1200, Y: 1000}}, 0)
	entered, left = sightEvents(zoneLayerState, other)
	if len(entered) != 0 || len(left) != 0 {
		t.Fatalf("going from the sight of one to the sight of the other: %v, %v", entered, left)
	}
	// out of the sight of both
	zoneLayerState.MoveEntityAlong(other, []state.Vec{{X: 3000, Y: 1000}}, 0)
	entered, left = sightEvents(zoneLayerState, other)
	if len(entered) != 0 || len(left) != 1 || !slices.Equal(left[0], group) {
		t.Fatalf("walking out of the sight of both: entered %v, left %v", entered, left)
	}
}

func TestAGroupDoesNotLoseWhatAnotherCharacterOfItStillSeesWhenOneWalksAway(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(memberOf(1, testGroup, true, 500),
		state.Vec{X: 1000, Y: 1000})
	walker := zoneLayerState.AddCharacterEntity(memberOf(2, testGroup, true, 500),
		state.Vec{X: 1800, Y: 1000})
	other := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "other", 10, 1000, 0), state.Vec{X: 1400, Y: 1000},
	)
	zoneLayerState.TakeEvents()

	// both see the other; the second goes away, and the first still sees it
	zoneLayerState.MoveEntityAlong(walker, []state.Vec{{X: 4000, Y: 1000}}, 0)
	if entered, left := sightEvents(zoneLayerState, other); len(entered) != 0 || len(left) != 0 {
		t.Fatalf("the group was told %v and %v of what the first still sees", entered, left)
	}
}

func TestAGroupIsToldWhatANewCharacterOfItSeesAndWhatALeavingOneAloneSaw(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(memberOf(1, testGroup, true, 500),
		state.Vec{X: 1000, Y: 1000})
	near := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "near", 10, 1000, 0), state.Vec{X: 5100, Y: 1000},
	)
	zoneLayerState.TakeEvents()
	group := []state.SightOwner{state.SightOwnerOfGroup(testGroup)}

	zoneLayerState.AddCharacterEntity(memberOf(2, testGroup, true, 500),
		state.Vec{X: 5000, Y: 1000})
	entered, left := sightEvents(zoneLayerState, near)
	if len(entered) != 1 || !slices.Equal(entered[0], group) || len(left) != 0 {
		t.Fatalf("a character that joined the group: entered %v, left %v", entered, left)
	}
	if _, ok := zoneLayerState.RemoveCharacterEntityToMove(2); !ok {
		t.Fatal("the character was not in the zonelayer")
	}
	entered, left = sightEvents(zoneLayerState, near)
	if len(entered) != 0 || len(left) != 1 || !slices.Equal(left[0], group) {
		t.Fatalf("a character that left the group: entered %v, left %v", entered, left)
	}
}

func TestACharacterThatSeesByItselfIsNotToldWhenItEntersAndIsToldByItsOwnOwner(t *testing.T) {
	zoneLayerState := newState()
	near := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "near", 10, 1000, 0), state.Vec{X: 1100, Y: 1000},
	)
	zoneLayerState.TakeEvents()
	alone := newCharacter(1, "alone", 10, 1000, 0)
	aloneStats := alone.Stats()
	aloneStats.SightUnits = 500
	alone.SetStats(aloneStats)
	zoneLayerState.AddCharacterEntity(alone, state.Vec{X: 1000, Y: 1000})
	if entered, left := sightEvents(zoneLayerState, near); len(entered) != 0 || len(left) != 0 {
		t.Fatalf("a character in no group was told %v, %v when it entered", entered, left)
	}
	zoneLayerState.MoveEntityAlong(near, []state.Vec{{X: 3000, Y: 1000}}, 0)
	_, left := sightEvents(zoneLayerState, near)
	byTheFirst := []state.SightOwner{state.SightOwnerOfCharacter(1)}
	if len(left) != 1 || !slices.Equal(left[0], byTheFirst) {
		t.Fatalf("the owner of a character that sees by itself is the character: %v", left)
	}
}

func TestAGroupThatDoesNotShareIsToldByCharacterAndNotAsAGroup(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(
		memberOf(1, testGroup, false, 500), state.Vec{X: 1000, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		memberOf(2, testGroup, false, 500), state.Vec{X: 5000, Y: 1000},
	)
	other := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "other", 10, 1000, 0), state.Vec{X: 3000, Y: 1000},
	)
	zoneLayerState.TakeEvents()

	zoneLayerState.MoveEntityAlong(other, []state.Vec{{X: 4600, Y: 1000}}, 0)
	entered, _ := sightEvents(zoneLayerState, other)
	byTheSecond := []state.SightOwner{state.SightOwnerOfCharacter(2)}
	if len(entered) != 1 || !slices.Equal(entered[0], byTheSecond) {
		t.Fatalf("a group that does not share: %v", entered)
	}
}

func TestTheViewOfACharacterOfAGroupHoldsWhatTheOthersOfItSee(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(memberOf(1, testGroup, true, 500),
		state.Vec{X: 1000, Y: 1000})
	zoneLayerState.AddCharacterEntity(
		memberOf(2, testGroup, true, 500), state.Vec{X: 5000, Y: 1000})
	far := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "far", 10, 1000, 0), state.Vec{X: 5100, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		newCharacter(4, "lost", 10, 1000, 0), state.Vec{X: 3000, Y: 3000},
	)

	seen := func(id state.CharacterID) []state.EntityID {
		var ids []state.EntityID
		for _, entity := range zoneLayerState.View(viewedBy(id)).Entities {
			ids = append(ids, entity.ID)
		}
		return ids
	}
	if got := seen(1); !slices.Contains(got, far) || len(got) != 3 {
		t.Fatalf("the first of the group sees %v, want its body, the second and %d", got, far)
	}
}

func TestTheViewTellsHowFarACharacterSeesAndWhetherItsGroupSharesIt(t *testing.T) {
	zoneLayerState := newState()
	sharing := zoneLayerState.AddCharacterEntity(
		memberOf(1, testGroup, true, 500), state.Vec{X: 1000, Y: 1000})
	keeping := zoneLayerState.AddCharacterEntity(
		memberOf(2, 6, false, 300), state.Vec{X: 1100, Y: 1000})

	byID := map[state.EntityID]state.EntityView{}
	for _, view := range zoneLayerState.View(viewedBy(1)).Entities {
		byID[view.ID] = view
	}
	// the sight is not what everyone knows of a character: only whether its group shares it
	if view := byID[sharing]; view.Stats.SightUnits != 0 || !view.SharesSight {
		t.Fatalf("the first tells sight %d and sharing %v", view.Stats.SightUnits, view.SharesSight)
	}
	if view := byID[keeping]; view.Stats.SightUnits != 0 || view.SharesSight {
		t.Fatalf(
			"the second tells sight %d and sharing %v", view.Stats.SightUnits, view.SharesSight,
		)
	}
	if own := zoneLayerState.View(viewedBy(1)).OwnStats; own.SightUnits != 500 {
		t.Fatalf("the viewer knows it sees %d units, want 500", own.SightUnits)
	}
}

func TestTheNearestCharacterIsTheNearestBodyThatIsAcceptedAndTheLowerIDOfTwoAtTheSameDistance(
	t *testing.T,
) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(
		newCharacter(5, "far", 10, 1000, 0), state.Vec{X: 1500, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		newCharacter(7, "near", 10, 1000, 0), state.Vec{X: 1100, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(newCharacter(6, "nearer", 10, 1000, 0),
		state.Vec{X: 900, Y: 1000})
	zoneLayerState.AddCharacterEntity(
		newCharacter(3, "outside", 10, 1000, 0), state.Vec{X: 1000, Y: 3000},
	)
	at := state.Vec{X: 1000, Y: 1000}
	all := func(zonelayer.Character, state.Vec) bool { return true }

	if id, ok := zoneLayerState.NearestCharacter(at, 600, all); !ok || id != 6 {
		t.Fatalf("the nearest is %d (%v), want 6: as near as 7 and with the lower ID", id, ok)
	}
	notSix := func(
		character zonelayer.Character, _ state.Vec,
	) bool {
		return character.CharacterID() != 6
	}
	if id, ok := zoneLayerState.NearestCharacter(at, 600, notSix); !ok || id != 7 {
		t.Fatalf("the nearest that is accepted is %d (%v), want 7", id, ok)
	}
	if _, ok := zoneLayerState.NearestCharacter(at, 50, all); ok {
		t.Fatal("a character was found within 50 units of an empty place")
	}
	if id, ok := zoneLayerState.NearestCharacter(at, 3000, all); !ok || id != 6 {
		t.Fatalf("within 3000 the nearest is %d (%v), want 6", id, ok)
	}
}

func TestACharacterThatLeavesIsToldToTheGroupThatSawItByItAloneAndToTheOnesThatSawItNear(
	t *testing.T,
) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(
		memberOf(1, testGroup, true, 500), state.Vec{X: 1000, Y: 1000})
	zoneLayerState.AddCharacterEntity(
		memberOf(2, testGroup, true, 500), state.Vec{X: 5000, Y: 1000})
	zoneLayerState.AddCharacterEntity(
		newCharacter(3, "near", 10, 1000, 0), state.Vec{X: 1200, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		newCharacter(4, "far", 10, 1000, 0), state.Vec{X: 9000, Y: 1000},
	)
	seeingFar(zoneLayerState, 3, 500)
	seeingFar(zoneLayerState, 4, 500)
	zoneLayerState.TakeEvents()

	if _, ok := zoneLayerState.RemoveCharacterEntityFromWorld(1); !ok {
		t.Fatal("the first character is not there")
	}
	var left []event.CharacterLeft
	for _, raised := range zoneLayerState.TakeEvents() {
		if got, ok := raised.(event.CharacterLeft); ok {
			left = append(left, got)
		}
	}
	want := []state.SightOwner{
		state.SightOwnerOfCharacter(3), state.SightOwnerOfGroup(testGroup),
	}
	if len(left) != 1 || !slices.Equal(left[0].SeenBy, want) {
		t.Fatalf("the events of the leaving: %+v, want it seen by %v (the group saw it by the "+
			"leaving character alone, which does not see any more)", left, want)
	}
	if got := left[0].Audience(); !slices.Equal(got.Owners, want) {
		t.Fatalf("the audience is %+v, want %v", got, want)
	}
}
