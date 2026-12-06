package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

func TestRegenHealsEveryoneAndSetsItselfAgainEveryPeriodUnlessThePeriodIsZero(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	character, err := zonelayerstate.NewCharacter(
		1, "An", state.CharacterStats{MaxHealth: 10_000, WalkSpeedPerSecond: 250, Radius: 256},
	)
	if err != nil {
		t.Fatal(err)
	}
	body := zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2048, Y: 2048})
	zoneLayerState.DamageEntity(body, 3_000, 0)
	health := func() int32 {
		character,
			_ := zoneLayerState.CharacterByID(1)
		return character.Health()
	}

	reg := sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	reg.Begin(10)
	regen := action.ZoneLayerCharacterRegenAction{Every: 10}
	regen.Apply(&sim.Context{Tick: 10}, zoneLayerState, &reg, sim.NewPlan[*zonelayerstate.State]())
	// 100 units in 5000 ms, and 10 ticks of 50 ms are 500 ms of them
	if health() != 7_010 {
		t.Fatalf("health %d after the heal, want 7010", health())
	}
	later := reg.TakeSelf()
	if len(later) != 1 || later[0].At != 20 ||
		later[0].Action != sim.Action[*zonelayerstate.State](regen) {
		t.Fatalf("it set %v, want itself at 20", later)
	}

	once := action.ZoneLayerCharacterRegenAction{}
	once.Apply(&sim.Context{Tick: 20}, zoneLayerState, &reg, sim.NewPlan[*zonelayerstate.State]())
	if later := reg.TakeSelf(); health() != 7_110 || len(later) != 0 {
		t.Fatalf("a period of 0 healed to %d (the units of a whole period) and set %d again",
			health(), len(later))
	}
}
