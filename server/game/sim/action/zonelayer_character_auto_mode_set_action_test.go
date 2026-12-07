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
		CharacterID: autoSetPerson, On: kinds != 0, TargetKinds: kinds,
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

	scheduled := setAuto(zoneLayerState, reg, 5, state.TargetMonsters|state.TargetOtherGroupPlayers)

	auto := autoOf(zoneLayerState)
	if !auto.Enabled || auto.Home != (state.Vec{X: 500, Y: 500}) || auto.Round != 1 ||
		auto.TargetKinds != monstersAndOthers || auto.PatrolRange != 0 {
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
	setAuto(zoneLayerState, reg, 5, state.TargetMonsters)

	scheduled := setAuto(zoneLayerState, reg, 8, state.TargetMonsters|anyPeople)

	if auto := autoOf(
		zoneLayerState,
	); auto.TargetKinds != state.TargetMonsters|anyPeople || auto.Round != 1 {
		t.Fatalf("the mode is %+v", auto)
	}
	if len(scheduled) != 0 {
		t.Fatalf("scheduled %+v, want nothing", scheduled)
	}
}

func TestTurningAutoModeOffDropsTheFocusAndTurningItOnAgainBeginsANewRound(t *testing.T) {
	zoneLayerState, reg := aPersonThatCanAuto(t)
	setAuto(zoneLayerState, reg, 5, state.TargetMonsters|state.TargetOtherGroupPlayers)
	zoneLayerState.SetAutoFocus(autoSetPerson, 1)

	if scheduled := setAuto(zoneLayerState, reg, 7, 0); len(scheduled) != 0 {
		t.Fatalf("turning it off scheduled %+v", scheduled)
	}
	if auto := autoOf(zoneLayerState); auto.Enabled || auto.Focus != 0 {
		t.Fatalf("the mode is %+v", auto)
	}
	scheduled := setAuto(zoneLayerState, reg, 9, state.TargetMonsters)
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
	setAuto(zoneLayerState, reg, 5, state.TargetMonsters)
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

func TestTheChoicesOfWhatTheAutoPicksUpAreSetAndChangedInPlaceWhileItIsOn(t *testing.T) {
	zoneLayerState, reg := aPersonThatCanAuto(t)
	apply := func(tick uint64, set action.ZoneLayerCharacterAutoModeSetAction) {
		set.CharacterID = autoSetPerson
		plan := sim.NewPlan[*zonelayerstate.State]()
		set.Apply(&sim.Context{Tick: tick}, zoneLayerState, reg, plan)
		reg.TakeSelf()
	}
	apply(5, action.ZoneLayerCharacterAutoModeSetAction{
		On: true, TargetKinds: state.TargetMonsters, PickupGroups: state.PickupEquipment,
		SkipOwnedSkillBooks: true,
	})
	apply(8, action.ZoneLayerCharacterAutoModeSetAction{
		On: true, TargetKinds: state.TargetMonsters,
		PickupGroups: state.PickupUsable | state.PickupMaterial, ItemsFirst: true,
	})

	auto := autoOf(zoneLayerState)
	if auto.PickupGroups != state.PickupUsable|state.PickupMaterial || auto.SkipOwnedSkillBooks ||
		!auto.ItemsFirst || auto.Round != 1 || auto.Home != (state.Vec{X: 500, Y: 500}) {
		t.Fatalf("the mode is %+v", auto)
	}
}

func TestAPersonIsATargetByTheKindThatItIsToTheCharacterThatLooks(t *testing.T) {
	cases := []struct {
		name    string
		kinds   state.AutoTargetKinds
		species state.Species
		group   state.GroupID
		want    bool
	}{
		{"a monster", state.TargetMonsters, state.SpeciesRabbit, 0, true},
		{"a monster, people chosen", state.TargetOtherGroupPlayers, state.SpeciesRabbit, 0, false},
		{"own group", state.TargetOwnGroupPlayers, state.SpeciesPerson, 4, true},
		{"other group", state.TargetOwnGroupPlayers, state.SpeciesPerson, 5, false},
		{"other group, chosen", state.TargetOtherGroupPlayers, state.SpeciesPerson, 5, true},
		{"no group is no one's", state.TargetOwnGroupPlayers, state.SpeciesPerson, 0, false},
		{"no group, others chosen", state.TargetOtherGroupPlayers, state.SpeciesPerson, 0, true},
	}
	for _, test := range cases {
		if got := test.kinds.IsTarget(test.species, test.group, 4); got != test.want {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
}
