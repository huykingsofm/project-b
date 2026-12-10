package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aPlayerWithPoints is a player's character with the points of potential, in a zonelayer.
func aPlayerWithPoints(t *testing.T, points uint32) *zonelayerstate.State {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	character, err := zonelayerstate.NewCharacterOfTemplate(1, state.CharacterTemplate{
		Name: "An",
		Stats: state.CharacterStats{
			MaxHealth: 10_000, PhysicalAttack: 500, SightUnits: 1_000, WalkSpeedPerSecond: 250,
			Radius: 256,
		},
		QiFromMajorRealm: 1,
	}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	character.SetPlayerID(1)
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2048, Y: 2048})
	zoneLayerState.SetCharacterProgress(1, state.CharacterProgress{PotentialPoints: points})
	return zoneLayerState
}

func applyAction(
	t *testing.T, zoneLayerState *zonelayerstate.State,
	applied sim.Action[*zonelayerstate.State],
) {
	t.Helper()
	reg := sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	reg.Begin(10)
	plan := sim.NewPlan[*zonelayerstate.State]()
	applied.Apply(&sim.Context{Tick: 10}, zoneLayerState, &reg, plan)
}

func spendPoints(t *testing.T, zoneLayerState *zonelayerstate.State, group string, points uint32) {
	t.Helper()
	applyAction(t, zoneLayerState, action.ZoneLayerCharacterPotentialSpendAction{
		CharacterID: 1, GroupName: group, Points: points,
	})
}

func TestSpendingPointsAddsWhatTheGroupSaysInTheUnitsOfEachStat(t *testing.T) {
	zoneLayerState := aPlayerWithPoints(t, 5)
	spendPoints(t, zoneLayerState, "strength", 3)
	character, _ := zoneLayerState.CharacterByID(1)
	stats, progress := character.Stats(), character.Progress()
	// per point: 10 whole points of health and 2 of attack, counted in hundredths
	if stats.MaxHealth != 10_000+3*10*state.PointUnits ||
		stats.PhysicalAttack != 500+3*2*state.PointUnits {
		t.Fatalf("the stats are %+v", stats)
	}
	if progress.PotentialPoints != 2 || progress.PotentialSpentPoints != 3 {
		t.Fatalf("the progress is %+v, want 2 points left and 3 spent", progress)
	}
}

func TestSpendingMorePointsThanTheCharacterHasOrOnAnUnknownGroupDoesNothing(t *testing.T) {
	zoneLayerState := aPlayerWithPoints(t, 2)
	spendPoints(t, zoneLayerState, "strength", 3)
	spendPoints(t, zoneLayerState, "nobody", 1)
	spendPoints(t, zoneLayerState, "strength", 0)
	character, _ := zoneLayerState.CharacterByID(1)
	if character.Progress().PotentialPoints != 2 || character.Stats().MaxHealth != 10_000 {
		t.Fatalf("the character changed: %+v %+v", character.Progress(), character.Stats())
	}
}

func TestSpendingPointsThatWouldPutTheSightPastTheFarthestDoesNothing(t *testing.T) {
	zoneLayerState := aPlayerWithPoints(t, 1_000)
	spendPoints(t, zoneLayerState, "agility", 1_000)
	character, _ := zoneLayerState.CharacterByID(1)
	if character.Progress().PotentialPoints != 1_000 || character.Stats().SightUnits != 1_000 {
		t.Fatalf("the character changed: %+v %+v", character.Progress(), character.Stats())
	}
}

func TestAResetTakesOffExactlyWhatWasAddedAndGivesTheSpentPointsBack(t *testing.T) {
	zoneLayerState := aPlayerWithPoints(t, 7)
	before, _ := zoneLayerState.CharacterByID(1)
	stats := before.Stats()
	spendPoints(t, zoneLayerState, "strength", 3)
	spendPoints(t, zoneLayerState, "agility", 2)
	applyAction(t, zoneLayerState, action.ZoneLayerCharacterPotentialResetAction{CharacterID: 1})
	character, _ := zoneLayerState.CharacterByID(1)
	progress := character.Progress()
	if character.Stats() != stats {
		t.Fatalf("the stats are %+v, want %+v", character.Stats(), stats)
	}
	if progress.PotentialPoints != 7 || progress.PotentialSpentPoints != 0 ||
		progress.PotentialAdded != (state.CharacterStats{}) {
		t.Fatalf("the progress is %+v, want the 7 points back and nothing added", progress)
	}
}

func setSeclusion(t *testing.T, zoneLayerState *zonelayerstate.State, on bool) {
	t.Helper()
	applyAction(t, zoneLayerState, action.ZoneLayerCharacterSeclusionSetAction{
		CharacterID: 1, On: on,
	})
}

func inSeclusion(zoneLayerState *zonelayerstate.State) bool {
	for _, running := range zoneLayerState.CharacterActivities(1) {
		if running.Activity.Kind() == action.SeclusionActivityKindID {
			return true
		}
	}
	return false
}

// aPlayerOfTheFirstRealm is a player's character that is not a mortal, so it can go into seclusion.
func aPlayerOfTheFirstRealm(t *testing.T) *zonelayerstate.State {
	t.Helper()
	zoneLayerState := aPlayerWithPoints(t, 0)
	zoneLayerState.SetCharacterProgress(1, state.CharacterProgress{MajorRealm: 1})
	return zoneLayerState
}

func TestAMortalCannotGoIntoSeclusion(t *testing.T) {
	zoneLayerState := aPlayerWithPoints(t, 0)
	setSeclusion(t, zoneLayerState, true)
	if inSeclusion(zoneLayerState) {
		t.Fatal("a mortal is in seclusion")
	}
}

func TestSeclusionStartsAndEndsOnRequest(t *testing.T) {
	zoneLayerState := aPlayerOfTheFirstRealm(t)
	setSeclusion(t, zoneLayerState, true)
	if !inSeclusion(zoneLayerState) {
		t.Fatal("the character is not in seclusion")
	}
	setSeclusion(t, zoneLayerState, true)
	if got := len(zoneLayerState.CharacterActivities(1)); got != 1 {
		t.Fatalf("%d activities after a second start, want 1", got)
	}
	setSeclusion(t, zoneLayerState, false)
	if inSeclusion(zoneLayerState) {
		t.Fatal("the character is still in seclusion")
	}
}

func TestAHitEndsSeclusion(t *testing.T) {
	zoneLayerState := aPlayerOfTheFirstRealm(t)
	setSeclusion(t, zoneLayerState, true)
	applyAction(t, zoneLayerState, action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 1, TargetCharacterID: 1, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: 10_000,
	})
	if inSeclusion(zoneLayerState) {
		t.Fatal("the character is still in seclusion")
	}
}

func TestSeclusionKeepsTheWayTheBodyLooks(t *testing.T) {
	zoneLayerState := aPlayerOfTheFirstRealm(t)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	before := body.Facing()
	setSeclusion(t, zoneLayerState, true)
	body, _ = zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Facing() != before {
		t.Fatalf("the body looks %d after the seclusion began, want %d as before: it turned "+
			"toward the corner of the map", body.Facing(), before)
	}
}
