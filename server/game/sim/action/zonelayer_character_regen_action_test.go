package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

func TestRegenHealsEveryoneAndSetsItselfAgainEveryPeriodUnlessThePeriodIsZero(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	character, err := zonelayerstate.NewCharacter(
		1, "An", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256},
	)
	if err != nil {
		t.Fatal(err)
	}
	body := zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2048, Y: 2048})
	zoneLayerState.DamageEntity(body, 30, 0)
	health := func() int32 {
		character,
			_ := zoneLayerState.CharacterByID(1)
		return character.Health()
	}

	var reg sim.ActionRegistry[*zonelayerstate.State]
	reg.Begin(10)
	regen := action.ZoneLayerCharacterRegenAction{Every: 7}
	regen.Apply(&sim.Context{Tick: 10}, zoneLayerState, &reg, sim.NewPlan[*zonelayerstate.State]())
	if health() != 71 {
		t.Fatalf("health %d after the heal, want 71", health())
	}
	later := reg.TakeSelf()
	if len(later) != 1 || later[0].At != 17 ||
		later[0].Action != sim.Action[*zonelayerstate.State](regen) {
		t.Fatalf("it set %v, want itself at 17", later)
	}

	once := action.ZoneLayerCharacterRegenAction{}
	once.Apply(&sim.Context{Tick: 17}, zoneLayerState, &reg, sim.NewPlan[*zonelayerstate.State]())
	if later := reg.TakeSelf(); health() != 72 || len(later) != 0 {
		t.Fatalf("a period of 0 healed to %d and set %d again", health(), len(later))
	}
}
