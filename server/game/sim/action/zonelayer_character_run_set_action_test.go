package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aRunner is the world of a move test with a player's character in it, that has 10,000 units of
// stamina (100 points) less what the stamina is lowered to, a walk speed of 3 and a run speed bonus
// of 4.
func aRunner(
	t *testing.T, stamina int32,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	zoneLayerState := zonelayerstate.NewState(1, 9)
	character, err := zonelayerstate.NewCharacter(1, "a", state.CharacterStats{
		MaxHealth: 100, WalkSpeedPerSecond: 3, RunSpeedBonusPerSecond: 4, Radius: 12,
		MaxStamina: 10_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	character.SetPlayerID(1)
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 96, Y: 160})
	zoneLayerState.SpendCharacterRunStamina(1, 10_000-stamina)
	tiles := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
	return zoneLayerState, &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t), Stable: testStable{zone: zonestate.NewState(9,
			tiles)},
	}
}

func TestAPersonRunsWhileShiftIsHeldAndWalksWhenItIsLetGo(t *testing.T) {
	zoneLayerState, registry := aRunner(t, 10_000)
	runTick(zoneLayerState, registry, 10, action.ZoneLayerCharacterRunSetAction{CharacterID: 1,
		Run: true})
	if character, _ := zoneLayerState.CharacterByID(1); character.Gait() != state.GaitRun ||
		zoneLayerState.SpeedPerTick(character) != 7 {
		t.Fatalf("the person goes in the gait %d at a speed of %d, want the run, 7",
			character.Gait(), zoneLayerState.SpeedPerTick(character))
	}
	runTick(zoneLayerState, registry, 11, action.ZoneLayerCharacterRunSetAction{CharacterID: 1})
	if character, _ := zoneLayerState.CharacterByID(1); character.Gait() != state.GaitWalk {
		t.Fatalf("the person goes in the gait %d, want the walk", character.Gait())
	}
}

func TestARunNeedsAThousandUnitsOfStaminaToStartAndEndsWithNone(t *testing.T) {
	zoneLayerState, registry := aRunner(t, 900)
	runTick(zoneLayerState, registry, 10, action.ZoneLayerCharacterRunSetAction{CharacterID: 1,
		Run: true})
	if character, _ := zoneLayerState.CharacterByID(1); character.Gait() != state.GaitWalk {
		t.Fatalf("the person with 900 units goes in the gait %d, want the walk", character.Gait())
	}

	zoneLayerState, registry = aRunner(t, 1_000)
	runTick(zoneLayerState, registry, 10, action.ZoneLayerCharacterRunSetAction{CharacterID: 1,
		Run: true})
	zoneLayerState.SpendCharacterRunStamina(1, 985)
	move := action.ZoneLayerCharacterMoveToAction{
		CharacterID: 1, Walk: tilemap.NewWalk([]state.Vec{{X: 300, Y: 160}}),
	}
	runTick(zoneLayerState, registry, 11, move)
	character, _ := zoneLayerState.CharacterByID(1)
	if character.Gait() != state.GaitRun || character.Stamina() != 5 {
		t.Fatalf("after a tick the person has %d units in the gait %d, want 5 and the run",
			character.Stamina(), character.Gait())
	}
	for _, scheduled := range registry.TakeSelf() {
		scheduled.Action.Apply(
			&sim.Context{Tick: 12}, zoneLayerState, registry, sim.NewPlan[*zonelayerstate.State](),
		)
	}
	if character, _ = zoneLayerState.CharacterByID(1); character.Gait() != state.GaitWalk ||
		character.Stamina() != 0 {
		t.Fatalf("with none left the person has %d units in the gait %d, want 0 and the walk",
			character.Stamina(), character.Gait())
	}
}

func TestAStandingPersonDoesNotPayForARunAndAWalkingOneGetsItsStaminaBack(t *testing.T) {
	zoneLayerState, registry := aRunner(t, 5_000)
	runTick(zoneLayerState, registry, 10, action.ZoneLayerCharacterRegenAction{Every: 1})
	if character, _ := zoneLayerState.CharacterByID(1); character.Stamina() <= 5_000 {
		t.Fatalf("a walking person has %d units after a tick of regen, want more than 5,000",
			character.Stamina())
	}
}

func TestARunSetWithANumberIsToldOnceInTheTickItTookEffectIn(t *testing.T) {
	zoneLayerState, registry := aRunner(t, 10_000)
	runTick(zoneLayerState, registry, 10, action.ZoneLayerCharacterRunSetAction{
		CharacterID: 1, Run: true, Seq: 5,
	})
	var told []event.CommandResolved
	for _, happened := range zoneLayerState.TakeEvents() {
		if resolved, ok := happened.(event.CommandResolved); ok {
			told = append(told, resolved)
		}
	}
	if len(told) != 1 || told[0].Seq != 5 || told[0].CharacterID != 1 || told[0].RefusedBy != 0 {
		t.Fatalf("the run was told as %+v, want once, as dealt with, with the number 5", told)
	}
}
