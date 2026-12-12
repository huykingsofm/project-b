package zonelayer_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// aDeadMemberWithItsGroup is a group of two that shares its sight, the first of which died where
// a stranger stands in its sight alone.
func aDeadMemberWithItsGroup(t *testing.T) (*zonelayer.State, state.EntityID, state.EntityID) {
	t.Helper()
	zoneLayerState := newState()
	dead := zoneLayerState.AddCharacterEntity(
		memberOf(1, testGroup, true, 500), state.Vec{X: 1000, Y: 1000},
	)
	zoneLayerState.AddCharacterEntity(
		memberOf(2, testGroup, true, 500), state.Vec{X: 5000, Y: 1000},
	)
	stranger := zoneLayerState.AddCharacterEntity(
		newCharacter(3, "stranger", 10, 1000, 0), state.Vec{X: 1200, Y: 1000},
	)
	zoneLayerState.DamageEntity(dead, 1_000_000, 0)
	zoneLayerState.TakeEvents()
	return zoneLayerState, dead, stranger
}

func TestAHiddenBodyIsToldAsLeftToWhoSawItAndIsNotInAnyView(t *testing.T) {
	zoneLayerState, dead, _ := aDeadMemberWithItsGroup(t)

	if !zoneLayerState.HideDeadBody(1) {
		t.Fatal("the body of a dead character was not hidden")
	}

	_, left := sightEvents(zoneLayerState, dead)
	if len(left) != 1 || !slices.Contains(left[0], state.SightOwnerOfGroup(testGroup)) {
		t.Fatalf("who was told that the body left: %v, want the group of the dead member", left)
	}
	for _, viewer := range []state.CharacterID{1, 2, 3} {
		for _, seen := range zoneLayerState.View(viewedBy(viewer)).Entities {
			if seen.ID == dead {
				t.Fatalf("the view of character %d holds the hidden body", viewer)
			}
		}
	}
}

func TestADeadMemberLosesItsOwnSightAndSeesWhatItsGroupSees(t *testing.T) {
	zoneLayerState, _, strangerByTheDead := aDeadMemberWithItsGroup(t)
	strangerByTheLiving := zoneLayerState.AddCharacterEntity(
		newCharacter(4, "stranger", 10, 1000, 0), state.Vec{X: 5200, Y: 1000},
	)
	zoneLayerState.HideDeadBody(1)
	sees := func(viewer state.CharacterID, id state.EntityID) bool {
		for _, entity := range zoneLayerState.View(viewedBy(viewer)).Entities {
			if entity.ID == id {
				return true
			}
		}
		return false
	}

	if sees(2, strangerByTheDead) {
		t.Error("the group still sees from where its member fell")
	}
	if sees(1, strangerByTheDead) {
		t.Error("the dead member still sees from where it fell")
	}
	if !sees(1, strangerByTheLiving) {
		t.Error("the dead member does not see what its group sees")
	}
	if !sees(2, strangerByTheLiving) {
		t.Error("the group lost what the living member sees")
	}
}

func TestABodyThatWasHiddenIsToldWholeToWhoSeesItWhereItComesBack(t *testing.T) {
	zoneLayerState, dead, _ := aDeadMemberWithItsGroup(t)
	zoneLayerState.HideDeadBody(1)
	zoneLayerState.TakeEvents()

	zoneLayerState.RespawnCharacter(1, state.Vec{X: 1100, Y: 1000})

	entered, _ := sightEvents(zoneLayerState, dead)
	if len(entered) == 0 {
		t.Fatal("nobody was told that the body is back")
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Health() != body.MaxHealth() {
		t.Fatalf("the body came back with %d health", body.Health())
	}
	if zoneLayerState.HideDeadBody(1) {
		t.Fatal("a body that lives was hidden")
	}
}
