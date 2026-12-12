package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// theKillerOfAReward is a person of the first step of the ladder of the test configuration
// (mortal, none to go up; qi_refining, early 2,000 to go up and late with no step after it), with
// 10,000 most health, in a zonelayer.
func theKillerOfAReward(t *testing.T) *zonelayerstate.State {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	character, err := zonelayerstate.NewCharacterOfTemplate(1, state.CharacterTemplate{
		Name: "An",
		Stats: state.CharacterStats{
			MaxHealth: 10_000, WalkSpeedPerSecond: 250, Radius: 256,
		},
		QiFromMajorRealm: 1,
	}, state.Group{}, 0)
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

func TestAMortalIsGivenNoQiByAKill(t *testing.T) {
	zoneLayerState := theKillerOfAReward(t)

	grantReward(t, zoneLayerState, 5_000, 0)

	character, _ := zoneLayerState.CharacterByID(1)
	if progress := character.Progress(); progress.SpiritualQi != 0 || progress.MajorRealm != 0 {
		t.Fatalf("the progress is %+v, want a mortal with no qi", progress)
	}
}

func TestThePersonThatIsNotAMortalKeepsTheQiOfAKillAndGoesUpByNothing(t *testing.T) {
	for _, test := range []struct {
		name        string
		spiritualQi uint32
		wantQi      uint32
	}{
		{"short of the step", 900, 900},
		{"more than the step asks", 3_500, 3_500},
	} {
		t.Run(test.name, func(t *testing.T) {
			zoneLayerState := theKillerOfAReward(t)
			zoneLayerState.SetCharacterProgress(1, state.CharacterProgress{MajorRealm: 1})

			grantReward(t, zoneLayerState, test.spiritualQi, 0)

			character, _ := zoneLayerState.CharacterByID(1)
			progress := character.Progress()
			if progress.MajorRealm != 1 || progress.MinorRealm != 0 ||
				progress.SpiritualQi != test.wantQi {
				t.Fatalf("the progress is %+v, want realm 1.0 with %d qi", progress, test.wantQi)
			}
		})
	}
}

func TestTheExperienceOfAKillTakesTheLevelsAndGivesPointsForEach(t *testing.T) {
	zoneLayerState := theKillerOfAReward(t)
	zoneLayerState.TakeEvents()
	grantReward(t, zoneLayerState, 0, 350)
	levelUps := 0
	for _, raised := range zoneLayerState.TakeEvents() {
		if effect, isEffect := raised.(zonelayerevent.CharacterEffectShown); isEffect &&
			effect.Kind == state.EffectLevelUp {
			levelUps++
		}
	}
	if levelUps != 1 {
		t.Fatalf("%d level up effects were shown, want one for the two levels at once", levelUps)
	}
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
