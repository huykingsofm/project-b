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

func TestACastAddsTheActionThatTheSkillAsksFor(t *testing.T) {
	zoneLayerState, reg := aCastWorld(t, state.Skills{
		state.Skill{ID: action.NormalAttackSkillID},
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
}

func TestACastOfASkillThatTheCharacterDoesNotOwnDoesNothing(t *testing.T) {
	zoneLayerState, reg := aCastWorld(t, nil)
	plan := castBy(zoneLayerState, reg, action.NormalAttackSkillID)
	for range plan.FindByID[action.ZoneLayerCharacterNormalAttackTriggerAction](
		action.ZoneLayerCharacterNormalAttackTriggerActionID,
	) {
		t.Fatal("an action was added for a skill that the character does not own")
	}
}

func TestEveryCastWithANumberIsToldOnceWhatItMadeWhateverTheSkill(t *testing.T) {
	made := 0
	for _, name := range action.SkillNames() {
		for _, ready := range []bool{true, false} {
			skill, _ := action.NewSkill(name)
			if !ready {
				skill = state.Skill{ID: skill.ID, ReadyAtTick: 1_000}
			}
			zoneLayerState, reg := aCastWorld(t, state.Skills{skill})
			zoneLayerState.TakeEvents()
			plan := sim.NewPlan[*zonelayerstate.State]()
			plan.Build([]sim.Action[*zonelayerstate.State]{action.ZoneLayerCharacterSkillCastAction{
				CharacterID: 1, SkillID: skill.ID, TargetCharacterID: 9,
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
			put := len(zoneLayerState.EntityIDsOfKind(state.SkillEntityKindID))
			made += put
			if len(told) != 1 || told[0].Seq != 7 || told[0].CharacterID != 1 ||
				len(told[0].EntityIDs) != put {
				t.Errorf("a cast of %s (ready %v) was told %+v, want once, with the %d "+
					"things it put in the world", name, ready, told, put)
			}
		}
	}
	// dragon flight starts to charge, and puts its dragons in the world only when it is released
	if made != 0 {
		t.Fatalf("%d things of skills were put in the world, want none", made)
	}
}
