package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aCastWorld is a zonelayer with the character 1, who owns the skills given, and the target 9.
func aCastWorld(
	t *testing.T, skills state.Skills,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	st := zonelayerstate.NewState(1, 9).WithTickMs(50)
	st.AddCharacterEntity(
		aFighter(9, state.CharacterStats{MaxHealth: 100}, nil), state.Vec{X: 900, Y: 800},
	)
	st.AddCharacterEntity(
		aFighter(1, state.CharacterStats{MaxHealth: 100, Attack: 5}, skills),
		state.Vec{X: 820, Y: 800},
	)
	return st, &sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
}

// castBy casts the skill of the kind, by the character 1 on the target 9, and returns the plan.
func castBy(
	st *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State], skillID state.SkillID,
) *sim.Plan[*zonelayerstate.State] {
	plan := sim.NewPlan[*zonelayerstate.State]()
	action.ZoneLayerCharacterSkillCastAction{CharacterID: 1, TargetID: 9, SkillID: skillID}.Apply(
		&sim.Context{Tick: 5}, st, reg, plan,
	)
	return plan
}

func TestACastGivesAnOrderAndAddsTheActionThatTheSkillAsksFor(t *testing.T) {
	st, reg := aCastWorld(t, state.Skills{
		action.NewNormalAttackSkill(64, state.BasisPointsPerWhole, 1_000),
	})
	plan := castBy(st, reg, action.NormalAttackSkillID)
	added := 0
	for _, trigger := range plan.FindByID[action.ZoneLayerCharacterNormalAttackTriggerAction](
		action.ZoneLayerCharacterNormalAttackTriggerActionID,
	) {
		added++
		if trigger.CharacterID != 1 || trigger.TargetID != 9 {
			t.Errorf("the action of the skill is %+v, want character 1 on target 9", trigger)
		}
	}
	if added != 1 {
		t.Fatalf("%d actions of the skill were added, want 1", added)
	}
	if order := st.GiveOrder(1); order != 2 {
		t.Fatalf("the next order is %d, want 2: the cast was the first", order)
	}
}

func TestACastOfASkillThatTheCharacterDoesNotOwnDoesNothingAndGivesNoOrder(t *testing.T) {
	st, reg := aCastWorld(t, nil)
	plan := castBy(st, reg, action.NormalAttackSkillID)
	for range plan.FindByID[action.ZoneLayerCharacterNormalAttackTriggerAction](
		action.ZoneLayerCharacterNormalAttackTriggerActionID,
	) {
		t.Fatal("an action was added for a skill that the character does not own")
	}
	if order := st.GiveOrder(1); order != 1 {
		t.Fatalf("the next order is %d, want 1: no order was given", order)
	}
}
