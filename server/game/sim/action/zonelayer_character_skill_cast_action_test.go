package action_test

import (
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aCastWorld is a zonelayer with the character 1, who owns the skills given, and the target 9.
func aCastWorld(
	t *testing.T, skills state.Skills,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(
		aFighter(9, state.CharacterStats{MaxHealth: 100}, nil), state.Vec{X: 900, Y: 800},
	)
	zoneLayerState.AddCharacterEntity(
		aFighter(1, state.CharacterStats{MaxHealth: 100, PhysicalAttack: 5}, skills),
		state.Vec{X: 820, Y: 800},
	)
	return zoneLayerState, &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
	}
}

// castBy casts the skill of the kind, by the character 1 on the target 9, and returns the plan.
func castBy(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	skillID state.SkillID,
) *sim.Plan[*zonelayerstate.State] {
	plan := sim.NewPlan[*zonelayerstate.State]()
	cast := action.ZoneLayerCharacterSkillCastAction{
		CharacterID: 1, SkillID: skillID, TargetCharacterID: 9,
	}
	cast.Apply(&sim.Context{Tick: 5}, zoneLayerState, reg, plan)
	return plan
}

func TestACastGivesAnOrderAndAddsTheActionThatTheSkillAsksFor(t *testing.T) {
	zoneLayerState, reg := aCastWorld(t, state.Skills{
		action.NewNormalAttackSkill(64, state.BasisPointsPerWhole, 1_000),
	})
	plan := castBy(zoneLayerState, reg, action.NormalAttackSkillID)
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
	if order := zoneLayerState.GiveOrder(1); order != 2 {
		t.Fatalf("the next order is %d, want 2: the cast was the first", order)
	}
}

func TestACastOfASkillThatTheCharacterDoesNotOwnDoesNothingAndGivesNoOrder(t *testing.T) {
	zoneLayerState, reg := aCastWorld(t, nil)
	plan := castBy(zoneLayerState, reg, action.NormalAttackSkillID)
	for range plan.FindByID[action.ZoneLayerCharacterNormalAttackTriggerAction](
		action.ZoneLayerCharacterNormalAttackTriggerActionID,
	) {
		t.Fatal("an action was added for a skill that the character does not own")
	}
	if order := zoneLayerState.GiveOrder(1); order != 1 {
		t.Fatalf("the next order is %d, want 1: no order was given", order)
	}
}

func TestEveryCastWithANumberIsToldOnceWhatItMadeWhateverTheSkill(t *testing.T) {
	thrown := 0
	for _, name := range action.SkillNames() {
		for _, ready := range []bool{true, false} {
			skill, _ := action.NewSkill(name, "player", testkit.ConfigSnapshot(t))
			if !ready {
				skill = skill.WithReadyAtTick(1_000)
			}
			zoneLayerState, reg := aCastWorld(t, state.Skills{skill})
			zoneLayerState.TakeEvents()
			plan := sim.NewPlan[*zonelayerstate.State]()
			plan.Build([]sim.Action[*zonelayerstate.State]{action.ZoneLayerCharacterSkillCastAction{
				CharacterID: 1, SkillID: skill.ID(), TargetCharacterID: 9,
				TargetPoint: state.Vec{X: 1_000, Y: 800}, Seq: 7,
			}})
			context := &sim.Context{Tick: 5, Rand: rand.New(rand.NewPCG(1, 2))}
			for {
				entry, ok := plan.Next(8)
				if !ok {
					break
				}
				entry.Action().Apply(context, zoneLayerState, reg, plan)
			}
			var told []event.CommandResolved
			for _, happened := range zoneLayerState.TakeEvents() {
				if resolved, ok := happened.(event.CommandResolved); ok {
					told = append(told, resolved)
				}
			}
			made := len(zoneLayerState.EntityIDsOfKind(state.ProjectileKindID))
			thrown += made
			if len(told) != 1 || told[0].Seq != 7 || told[0].CharacterID != 1 ||
				len(told[0].EntityIDs) != made {
				t.Errorf("a cast of %s (ready %v) was told %+v, want once, with the %d "+
					"projectiles it made", name, ready, told, made)
			}
		}
	}
	if thrown != 1 {
		t.Fatalf("%d projectiles were thrown, want 1: dragon flight when it is ready", thrown)
	}
}
