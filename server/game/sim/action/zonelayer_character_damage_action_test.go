package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// aFighter is a character with the stats and the skills given, a body of radius 24.
func aFighter(
	id state.CharacterID, stats state.CharacterStats, skills state.Skills,
) zonelayerstate.Character {
	stats.SpeedPerSecond, stats.Radius = 200, 24
	character, err := zonelayerstate.NewCharacter(id, "fighter", stats)
	if err != nil {
		panic(err)
	}
	character.SetSkills(skills)
	return character
}

// aFightWorld is a zonelayer with the character 1, who attacks with the normal attack at 80
// percent of an attack of 10, and the character 2, who has 100 health and a defense of 3.
func aFightWorld() (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	skills := state.Skills{action.NewNormalAttackSkill(64, 8_000, 16_000)}
	zoneLayerState.AddCharacterEntity(
		aFighter(1, state.CharacterStats{MaxHealth: 100, PhysicalAttack: 10}, skills),
		state.Vec{X: 800, Y: 800},
	)
	zoneLayerState.AddCharacterEntity(
		aFighter(2, state.CharacterStats{MaxHealth: 100, PhysicalDefense: 3}, nil),
		state.Vec{X: 830, Y: 800},
	)
	return zoneLayerState, &sim.ActionRegistry[*zonelayerstate.State]{}
}

func damageOf(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	action action.ZoneLayerCharacterDamageAction,
) int32 {
	before, _ := zoneLayerState.CharacterByID(2)
	action.Apply(&sim.Context{Tick: 5}, zoneLayerState, reg, sim.NewPlan[*zonelayerstate.State]())
	after, _ := zoneLayerState.CharacterByID(2)
	return before.Health() - after.Health()
}

func TestADamageIsTheAttackByTheScaleAskedForLessTheDefenseOfTheTarget(t *testing.T) {
	zoneLayerState, reg := aFightWorld()
	hit := action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 1, TargetCharacterID: 2, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: 8_000,
	}
	// 10 * 80 percent = 8, less the defense of 3
	if got := damageOf(zoneLayerState, reg, hit); got != 5 {
		t.Fatalf("the damage is %d, want 5", got)
	}
}

func TestWhoeverSeesTheTargetIsToldTheSkillWhoseHitItWas(t *testing.T) {
	zoneLayerState, reg := aFightWorld()
	damageOf(zoneLayerState, reg, action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 1, TargetCharacterID: 2, SkillID: action.NormalAttackSkillID,
		Kind: action.PhysicalDamage, DamageScaleBasisPoints: 8_000,
	})
	for _, told := range zoneLayerState.TakeEvents() {
		if changed, ok := told.(zonelayerevent.EntityHealthChanged); ok {
			if changed.SkillID != action.NormalAttackSkillID || changed.Change != -5 {
				t.Fatalf("the hit is told as %+v, want 5 by the normal attack", changed)
			}
			return
		}
	}
	t.Fatal("the hit was not told")
}

func TestADamageDoesNothingForACasterOrATargetThatIsNotThere(t *testing.T) {
	zoneLayerState, reg := aFightWorld()
	for name, hit := range map[string]action.ZoneLayerCharacterDamageAction{
		"a caster that is not there": {
			CasterCharacterID: 7, TargetCharacterID: 2, Kind: action.PhysicalDamage,
			DamageScaleBasisPoints: 8_000,
		},
		"a target that is not there": {
			CasterCharacterID: 1, TargetCharacterID: 7, Kind: action.PhysicalDamage,
			DamageScaleBasisPoints: 8_000,
		},
	} {
		if got := damageOf(zoneLayerState, reg, hit); got != 0 {
			t.Errorf("%s: the damage is %d, want none", name, got)
		}
	}
	// the two that entered, each with what it tells of itself
	if events := zoneLayerState.TakeEvents(); len(events) > 4 {
		t.Fatalf("the events of a damage that did not happen: %+v", events[4:])
	}
}

func TestADefenseAsLargeAsTheDamageLeavesTheTargetUntouchedAndMakesNoEvent(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	skills := state.Skills{action.NewNormalAttackSkill(64, state.BasisPointsPerWhole, 16_000)}
	zoneLayerState.AddCharacterEntity(
		aFighter(1, state.CharacterStats{MaxHealth: 100, PhysicalAttack: 5}, skills),
		state.Vec{X: 800, Y: 800},
	)
	zoneLayerState.AddCharacterEntity(
		aFighter(2, state.CharacterStats{MaxHealth: 100, PhysicalDefense: 5}, nil),
		state.Vec{X: 830, Y: 800},
	)
	zoneLayerState.TakeEvents()
	reg := &sim.ActionRegistry[*zonelayerstate.State]{}
	hit := action.ZoneLayerCharacterDamageAction{
		CasterCharacterID: 1, TargetCharacterID: 2, Kind: action.PhysicalDamage,
		DamageScaleBasisPoints: state.BasisPointsPerWhole,
	}
	if got := damageOf(zoneLayerState, reg, hit); got != 0 ||
		len(zoneLayerState.TakeEvents()) != 0 {
		t.Fatalf("a defense of 5 against an attack of 5: damage %d, want 0 and no event", got)
	}
}
