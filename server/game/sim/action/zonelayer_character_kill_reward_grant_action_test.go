package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// theKillerOfAReward is a person of the first step of the ladder of the test configuration
// (mortal, 1,000 to go up; qi_refining, early 2,000 to go up and late with no step after it), with
// 10,000 most health, in a zonelayer.
func theKillerOfAReward(t *testing.T) *zonelayerstate.State {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	character, err := zonelayerstate.NewCharacter(
		1, "An", state.CharacterStats{MaxHealth: 10_000, WalkSpeedPerSecond: 250, Radius: 256},
	)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2048, Y: 2048})
	return zoneLayerState
}

func grantReward(
	t *testing.T, zoneLayerState *zonelayerstate.State, spiritualQi, experience uint32,
) {
	t.Helper()
	reg := sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	reg.Begin(10)
	reward := action.ZoneLayerCharacterKillRewardGrantAction{
		KillerCharacterID: 1, SpiritualQi: spiritualQi, Experience: experience,
	}
	reward.Apply(
		&sim.Context{Tick: 10}, zoneLayerState, &reg, sim.NewPlan[*zonelayerstate.State](),
	)
}

func TestTheQiOfAKillTakesTheStepsThatItPaysForAndKeepsTheRest(t *testing.T) {
	for _, test := range []struct {
		name           string
		spiritualQi    uint32
		major, minor   uint8
		wantQi         uint32
		wantMostHealth int32
	}{
		{"short of the first step", 900, 0, 0, 900, 10_000},
		{"the first step, with 300 left", 1_300, 1, 0, 300, 11_000},
		{"two steps at once", 3_000, 1, 1, 0, 11_500},
		{"the last step goes on adding up", 3_500, 1, 1, 500, 11_500},
	} {
		t.Run(test.name, func(t *testing.T) {
			zoneLayerState := theKillerOfAReward(t)
			grantReward(t, zoneLayerState, test.spiritualQi, 0)
			character, _ := zoneLayerState.CharacterByID(1)
			progress := character.Progress()
			if progress.MajorRealm != test.major || progress.MinorRealm != test.minor ||
				progress.SpiritualQi != test.wantQi {
				t.Fatalf("the progress is %+v, want realm %d.%d and %d qi",
					progress, test.major, test.minor, test.wantQi)
			}
			if got := character.Stats().MaxHealth; got != test.wantMostHealth {
				t.Fatalf("the most health is %d, want %d", got, test.wantMostHealth)
			}
		})
	}
}

func TestTheExperienceOfAKillTakesTheLevelsAndGivesPointsForEach(t *testing.T) {
	zoneLayerState := theKillerOfAReward(t)
	grantReward(t, zoneLayerState, 0, 350)
	character, _ := zoneLayerState.CharacterByID(1)
	progress := character.Progress()
	// 100 and 200 are paid, 50 is left, and each level gave 5 points
	if progress.Level != 2 || progress.Experience != 50 || progress.PotentialPoints != 10 {
		t.Fatalf("the progress is %+v, want level 2, 50 experience and 10 points", progress)
	}
	grantReward(t, zoneLayerState, 0, 1_000)
	character, _ = zoneLayerState.CharacterByID(1)
	if got := character.Progress(); got.Level != 2 || got.PotentialPoints != 10 {
		t.Fatalf("the progress is %+v, want no level past the greatest", got)
	}
}
