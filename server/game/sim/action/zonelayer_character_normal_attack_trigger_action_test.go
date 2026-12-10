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

// anAttackWorld is a zonelayer with a target at (900, 800) and attackers standing 80 units from
// it, which is 56 from the nearest unit of its body (the radius is 24), each armed as it is given:
// with the normal attack and a sword, which adds 16 units to its least range of 48, with the normal
// attack alone, or with no skill.
func anAttackWorld(
	t *testing.T, arms map[state.CharacterID]string,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(
		aFighter(9, state.CharacterStats{MaxHealth: 100}, nil), state.Vec{X: 900, Y: 800},
	)
	for id, arm := range arms {
		attacker, err := zonelayerstate.NewCharacterOfTemplate(id, state.CharacterTemplate{
			Name: "fighter", InventorySlotCount: 4, EquipmentSlotCount: 8,
			Stats: state.CharacterStats{
				MaxHealth: 100, PhysicalAttack: 5, WalkSpeedPerSecond: 200, Radius: 24,
			},
		}, state.Group{}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if arm != "nothing" {
			attacker.SetSkills(state.Skills{{ID: action.NormalAttackSkillID}})
		}
		zoneLayerState.AddCharacterEntity(attacker, state.Vec{X: 820, Y: 800})
		if arm == "a sword" {
			zoneLayerState.AddItemToCharacter(id, action.SwordItemID, 1, 1)
			attacker, _ = zoneLayerState.CharacterByID(id)
			sword, _ := attacker.Inventory().Slot(0)
			zoneLayerState.EquipCharacterItem(id, sword.InventoryItemID(), 0, nil)
		}
	}
	zoneLayerState.TakeEvents()
	return zoneLayerState, &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshotWith(t, map[string]string{
			"skills.normal_attack.min_range_units": "48",
		}),
	}
}

// attackBy runs the normal attack of the character on the target 9 and says what was told of it
// and whether a damage was put in the plan.
func attackBy(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	id state.CharacterID,
) (told []zonelayerevent.AttackStarted, planned int) {
	plan := sim.NewPlan[*zonelayerstate.State]()
	action.ZoneLayerCharacterNormalAttackTriggerAction{CharacterID: id, TargetID: 9}.Apply(
		&sim.Context{Tick: 5}, zoneLayerState, reg, plan,
	)
	for _, event := range zoneLayerState.TakeEvents() {
		if started, ok := event.(zonelayerevent.AttackStarted); ok {
			told = append(told, started)
		}
	}
	for range plan.FindByID[action.ZoneLayerCharacterDamageAction](
		action.ZoneLayerCharacterDamageActionID,
	) {
		planned++
	}
	return told, planned
}

func TestTheNormalAttackReachesItsLeastRangeAndTheRangeOfTheWeaponWorn(t *testing.T) {
	zoneLayerState, reg := anAttackWorld(t, map[state.CharacterID]string{
		1: "a sword", 2: "the normal attack",
	})
	if told, planned := attackBy(zoneLayerState, reg, 1); len(told) != 1 || !told[0].Hit ||
		planned != 1 {
		t.Fatalf("a reach of 48 + 16 at 56 units: told %+v, %d damages, want a hit", told,
			planned)
	}
	if told, planned := attackBy(zoneLayerState, reg, 2); len(told) != 1 || told[0].Hit ||
		planned != 0 {
		t.Fatalf("a reach of 48 at 56 units: told %+v, %d damages, want a miss", told, planned)
	}
}

func TestAMissOutOfReachLeavesTheWalkOfTheAttackerOnAndAHitEndsIt(t *testing.T) {
	zoneLayerState, reg := anAttackWorld(t, map[state.CharacterID]string{
		1: "a sword", 2: "the normal attack",
	})
	walks := func(id state.CharacterID) bool {
		for _, running := range zoneLayerState.CharacterActivities(id) {
			if running.Activity.Kind() == action.WalkActivityKindID {
				return true
			}
		}
		return false
	}
	for _, id := range []state.CharacterID{1, 2} {
		body, _ := zoneLayerState.CharacterEntityByCharacterID(id)
		zoneLayerState.StartCharacterActivity(id, action.WalkActivity{}, body.Position())
	}
	attackBy(zoneLayerState, reg, 2)
	if !walks(2) {
		t.Fatal("a miss out of reach ended the walk, and the attacker stops short of the target")
	}
	attackBy(zoneLayerState, reg, 1)
	if walks(1) {
		t.Fatal("a hit left the walk of the attacker on")
	}
}

func TestACharacterThatDoesNotOwnTheNormalAttackHitsNothing(t *testing.T) {
	zoneLayerState, reg := anAttackWorld(t, map[state.CharacterID]string{1: "nothing"})
	told, planned := attackBy(zoneLayerState, reg, 1)
	if len(told) != 0 || planned != 0 {
		t.Fatalf("a character with no skill: told %+v, %d damages; want nothing", told, planned)
	}
}

// castAt casts the normal attack of the character 1 on the target 9 at the tick, and says whether
// the zonelayer told of an attack that hit.
func castAt(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) bool {
	action.ZoneLayerCharacterNormalAttackTriggerAction{CharacterID: 1, TargetID: 9}.Apply(
		&sim.Context{Tick: tick}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State](),
	)
	for _, event := range zoneLayerState.TakeEvents() {
		if started, ok := event.(zonelayerevent.AttackStarted); ok && started.Hit {
			return true
		}
	}
	return false
}

func TestTheSkillThatWasUsedIsReadyAgainAfterItsCooldownInTicksRoundedUp(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(
		aFighter(9, state.CharacterStats{MaxHealth: 100}, nil), state.Vec{X: 900, Y: 800},
	)
	// 120 ms is 2.4 ticks of 50 ms, which is 3
	zoneLayerState.AddCharacterEntity(aFighter(
		1, state.CharacterStats{MaxHealth: 100, PhysicalAttack: 5},
		state.Skills{state.Skill{ID: action.NormalAttackSkillID}},
	), state.Vec{X: 820, Y: 800})
	zoneLayerState.TakeEvents()
	reg := &sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshotWith(
		t, map[string]string{"skills.normal_attack.cooldown_milliseconds": "120"},
	)}

	for _, testCase := range []struct {
		tick uint64
		want bool
	}{{5, true}, {6, false}, {7, false}, {8, true}, {9, false}} {
		if got := castAt(zoneLayerState, reg, testCase.tick); got != testCase.want {
			t.Errorf("a cast at tick %d hit: %v, want %v", testCase.tick, got, testCase.want)
		}
	}
	character, _ := zoneLayerState.CharacterByID(1)
	used, _ := character.SkillByID(action.NormalAttackSkillID)
	if ready := used.ReadyAtTick; ready != 11 {
		t.Fatalf("the skill is ready at tick %d, want 11 (the last hit was at 8)", ready)
	}
}
