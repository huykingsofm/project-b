package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// aFighter is a character with the stats and the skills given, a body of radius 24.
func aFighter(
	id state.CharacterID, stats state.Stats, skills state.Skills,
) zonelayerstate.Character {
	c, err := zonelayerstate.NewCharacter(id, "fighter", stats, 200, 24)
	if err != nil {
		panic(err)
	}
	c.SetSkills(skills)
	return c
}

// aFightWorld is a zonelayer with the character 1, who attacks with the normal attack at 80
// percent of an attack of 10, and the character 2, who has 100 health and a defense of 3.
func aFightWorld() (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	st := zonelayerstate.NewState(1, 9)
	skills := state.Skills{{
		ID: state.NormalAttackSkillID, RangeUnits: 64, DamageScaleBasisPoints: 8_000,
	}}
	st.AddCharacterEntity(
		aFighter(1, state.Stats{MaxHealth: 100, Attack: 10}, skills), state.Vec{X: 800, Y: 800},
	)
	st.AddCharacterEntity(
		aFighter(2, state.Stats{MaxHealth: 100, Defense: 3}, nil), state.Vec{X: 830, Y: 800},
	)
	return st, &sim.ActionRegistry[*zonelayerstate.State]{}
}

func damageOf(
	st *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	a action.ZoneLayerCharacterDamageAction,
) int32 {
	before, _ := st.CharacterByID(2)
	a.Apply(&sim.Context{Tick: 5}, st, reg, sim.NewPlan[*zonelayerstate.State]())
	after, _ := st.CharacterByID(2)
	return before.Health() - after.Health()
}

func TestADamageIsTheAttackByTheScaleOfTheSkillLessTheDefenseOfTheTarget(t *testing.T) {
	st, reg := aFightWorld()
	hit := action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 1, TargetCharacterID: 2, SkillID: state.NormalAttackSkillID,
	}
	// 10 * 80 percent = 8, less the defense of 3
	if got := damageOf(st, reg, hit); got != 5 {
		t.Fatalf("the damage is %d, want 5", got)
	}
}

func TestADamageDoesNothingForACasterThatDoesNotOwnTheSkillOrIsNotThere(t *testing.T) {
	st, reg := aFightWorld()
	for name, hit := range map[string]action.ZoneLayerCharacterDamageAction{
		"a caster with no skill": {
			CasterCharacterID: 2, TargetCharacterID: 1, SkillID: state.NormalAttackSkillID,
		},
		"a skill that the caster does not own": {
			CasterCharacterID: 1, TargetCharacterID: 2, SkillID: 9,
		},
		"a caster that is not there": {
			CasterCharacterID: 7, TargetCharacterID: 2, SkillID: state.NormalAttackSkillID,
		},
		"a target that is not there": {
			CasterCharacterID: 1, TargetCharacterID: 7, SkillID: state.NormalAttackSkillID,
		},
	} {
		if got := damageOf(st, reg, hit); got != 0 {
			t.Errorf("%s: the damage is %d, want none", name, got)
		}
	}
	if events := st.TakeEvents(); len(events) > 2 { // the two that entered
		t.Fatalf("the events of a damage that did not happen: %+v", events[2:])
	}
}

func TestADefenseAsLargeAsTheDamageLeavesTheTargetUntouchedAndMakesNoEvent(t *testing.T) {
	st := zonelayerstate.NewState(1, 9)
	skills := state.Skills{{
		ID: state.NormalAttackSkillID, RangeUnits: 64,
		DamageScaleBasisPoints: state.BasisPointsPerWhole,
	}}
	st.AddCharacterEntity(
		aFighter(1, state.Stats{MaxHealth: 100, Attack: 5}, skills), state.Vec{X: 800, Y: 800},
	)
	st.AddCharacterEntity(
		aFighter(2, state.Stats{MaxHealth: 100, Defense: 5}, nil), state.Vec{X: 830, Y: 800},
	)
	st.TakeEvents()
	reg := &sim.ActionRegistry[*zonelayerstate.State]{}
	hit := action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 1, TargetCharacterID: 2, SkillID: state.NormalAttackSkillID,
	}
	if got := damageOf(st, reg, hit); got != 0 || len(st.TakeEvents()) != 0 {
		t.Fatalf("a defense of 5 against an attack of 5: damage %d, want 0 and no event", got)
	}
}
