package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aPersonThatCanAuto is a person made with the ranges of an auto mode that is not on.
func aPersonThatCanAuto(
	t *testing.T,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState,
		reg := anAutoWorld(t, state.Group{}, 0, state.Vec{X: 960, Y: 800}, state.Group{})
	template := state.CharacterTemplate{
		Species: state.SpeciesPerson, Name: "person",
		Stats: state.CharacterStats{
			MaxHealth: 100, PhysicalAttack: 5, WalkSpeedPerSecond: 200, Radius: 24, SightUnits: 512,
		},
		Skills: state.Skills{state.Skill{ID: action.NormalAttackSkillID}},
		Auto: state.AutoMode{
			ActivityRange: 1024, EngageRange: 512, ChaseRange: 768, ReactionTicks: 10,
		},
	}
	person, err := zonelayerstate.NewCharacterOfTemplate(3, template, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState.AddCharacterEntity(person, state.Vec{X: 500, Y: 500})
	reg.StartConfig = testkit.ConfigSnapshot(t)
	return zoneLayerState, reg
}

const autoSetPerson = state.CharacterID(3)

func setAuto(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
	kinds state.AutoTargetKinds,
) []sim.ScheduledAction[*zonelayerstate.State] {
	set := action.ZoneLayerCharacterAutoModeSetAction{
		CharacterID: autoSetPerson, TargetKinds: kinds,
	}
	set.Apply(&sim.Context{Tick: tick}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State]())
	return reg.TakeSelf()
}

func autoOf(zoneLayerState *zonelayerstate.State) state.AutoMode {
	character, _ := zoneLayerState.CharacterByID(autoSetPerson)
	return character.Auto()
}

func TestTurningAutoModeOnPutsHomeWhereTheCharacterIsAndRunsItFromTheNextTick(t *testing.T) {
	zoneLayerState, reg := aPersonThatCanAuto(t)

	scheduled := setAuto(zoneLayerState, reg, 5, state.AutoTargetsCombat)

	auto := autoOf(zoneLayerState)
	if !auto.Enabled || auto.Home != (state.Vec{X: 500, Y: 500}) || auto.Round != 1 ||
		auto.TargetKinds != state.AutoTargetsCombat || auto.PatrolRange != 0 {
		t.Fatalf("the mode is %+v", auto)
	}
	if len(scheduled) != 1 || scheduled[0].At != 6 {
		t.Fatalf("scheduled %+v, want one run at tick 6", scheduled)
	}
	run, ok := scheduled[0].Action.(action.ZoneLayerCharacterAutoModeRunAction)
	if !ok || run.CharacterID != autoSetPerson || run.Round != 1 {
		t.Fatalf("the action is %+v", scheduled[0].Action)
	}
}

func TestChangingTheKindOfAutoModeThatIsOnSchedulesNothingNew(t *testing.T) {
	zoneLayerState, reg := aPersonThatCanAuto(t)
	setAuto(zoneLayerState, reg, 5, state.AutoTargetsNormal)

	scheduled := setAuto(zoneLayerState, reg, 8, state.AutoTargetsAggressive)

	if auto := autoOf(
		zoneLayerState,
	); auto.TargetKinds != state.AutoTargetsAggressive || auto.Round != 1 {
		t.Fatalf("the mode is %+v", auto)
	}
	if len(scheduled) != 0 {
		t.Fatalf("scheduled %+v, want nothing", scheduled)
	}
}

func TestTurningAutoModeOffDropsTheFocusAndTurningItOnAgainBeginsANewRound(t *testing.T) {
	zoneLayerState, reg := aPersonThatCanAuto(t)
	setAuto(zoneLayerState, reg, 5, state.AutoTargetsCombat)
	zoneLayerState.SetAutoFocus(autoSetPerson, 1)

	if scheduled := setAuto(zoneLayerState, reg, 7, 0); len(scheduled) != 0 {
		t.Fatalf("turning it off scheduled %+v", scheduled)
	}
	if auto := autoOf(zoneLayerState); auto.Enabled || auto.Focus != 0 {
		t.Fatalf("the mode is %+v", auto)
	}
	scheduled := setAuto(zoneLayerState, reg, 9, state.AutoTargetsNormal)
	if autoOf(zoneLayerState).Round != 2 || len(scheduled) != 1 {
		t.Fatalf("round %d, scheduled %+v", autoOf(zoneLayerState).Round, scheduled)
	}

	// the run that was set for the first round ends, and does not set itself again
	action.ZoneLayerCharacterAutoModeRunAction{CharacterID: autoSetPerson, Round: 1}.Apply(
		&sim.Context{Tick: 10}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	if stale := reg.TakeSelf(); len(stale) != 0 {
		t.Fatalf("a run of an old round scheduled %+v", stale)
	}
}

func TestAPersonInAutoModeStaysAtHomeAndGoesAfterWhatItSeesOnly(t *testing.T) {
	zoneLayerState, reg := aPersonThatCanAuto(t)
	setAuto(zoneLayerState, reg, 5, state.AutoTargetsNormal)
	// the rabbit of the world is at (800, 800), 424 units from the person
	seeingFar(zoneLayerState, autoSetPerson, 300)
	runPerson := func(tick uint64) state.CharacterID {
		action.ZoneLayerCharacterAutoModeRunAction{CharacterID: autoSetPerson, Round: 1}.Apply(
			&sim.Context{Tick: tick, Self: 1, Rand: nil}, zoneLayerState, reg,
			sim.NewPlan[*zonelayerstate.State](),
		)
		reg.TakeSelf()
		return autoOf(zoneLayerState).Focus
	}
	if focus := runPerson(10); focus != 0 {
		t.Fatalf("the person goes after %d, which it does not see", focus)
	}
	seeingFar(zoneLayerState, autoSetPerson, 512)
	if focus := runPerson(20); focus != autoMonster {
		t.Fatalf("the person goes after %d, want the rabbit that it sees", focus)
	}
	seeingFar(zoneLayerState, autoSetPerson, 100)
	if focus := runPerson(30); focus != 0 {
		t.Fatalf("the person still goes after %d, which is out of its sight", focus)
	}
}

// seeingFar sets how far a character that is in the zonelayer sees, and keeps its other stats.
func seeingFar(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, sight int32,
) {
	character, _ := zoneLayerState.CharacterByID(characterID)
	stats := character.Stats()
	stats.SightUnits = sight
	zoneLayerState.SetCharacterStats(characterID, stats)
}
