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

// anAttackWorld is a zonelayer with a target at (900, 800) and attackers whose normal attack
// reaches the range that each of them is given, standing 80 units from it, which is 56 from the
// nearest unit of its body (the radius is 24).
func anAttackWorld(
	t *testing.T, ranges map[state.CharacterID]int32,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	st := zonelayerstate.NewState(1, 9).WithTickMs(50)
	st.AddCharacterEntity(
		aFighter(9, state.Stats{MaxHealth: 100}, nil), state.Vec{X: 900, Y: 800},
	)
	for id, reach := range ranges {
		var skills state.Skills
		if reach >= 0 {
			skills = state.Skills{{
				ID: state.NormalAttackSkillID, RangeUnits: reach,
				DamageScaleBasisPoints: state.BasisPointsPerWhole,
			}}
		}
		st.AddCharacterEntity(
			aFighter(id, state.Stats{MaxHealth: 100, Attack: 5}, skills), state.Vec{X: 820, Y: 800},
		)
	}
	st.TakeEvents()
	return st, &sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
}

// attackBy runs the normal attack of the character on the target 9 and says what was told of it
// and whether a damage was put in the plan.
func attackBy(
	st *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State], id state.CharacterID,
) (told []zonelayerevent.AttackStarted, planned int) {
	plan := sim.NewPlan[*zonelayerstate.State]()
	action.ZoneLayerCharacterNormalAttackTriggerAction{CharacterID: id, TargetID: 9}.Apply(
		&sim.Context{Tick: 5}, st, reg, plan,
	)
	for _, e := range st.TakeEvents() {
		if started, ok := e.(zonelayerevent.AttackStarted); ok {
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

func TestTheNormalAttackReachesAsFarAsTheSkillOfTheCharacterThatUsesIt(t *testing.T) {
	st, reg := anAttackWorld(t, map[state.CharacterID]int32{1: 64, 2: 48})
	if told, planned := attackBy(st, reg, 1); len(told) != 1 || !told[0].Hit || planned != 1 {
		t.Fatalf("a reach of 64 at 56 units: told %+v, %d damages, want a hit", told, planned)
	}
	if told, planned := attackBy(st, reg, 2); len(told) != 1 || told[0].Hit || planned != 0 {
		t.Fatalf("a reach of 48 at 56 units: told %+v, %d damages, want a miss", told, planned)
	}
}

func TestACharacterThatDoesNotOwnTheNormalAttackCannotUseItAndIsNotGivenAnOrder(t *testing.T) {
	st, reg := anAttackWorld(t, map[state.CharacterID]int32{1: -1})
	told, planned := attackBy(st, reg, 1)
	after := st.GiveOrder(1)
	if len(told) != 0 || planned != 0 || after != 1 {
		t.Fatalf("a character with no skill: told %+v, %d damages, next order %d; want nothing, "+
			"and the order 1 still to come", told, planned, after)
	}
}
