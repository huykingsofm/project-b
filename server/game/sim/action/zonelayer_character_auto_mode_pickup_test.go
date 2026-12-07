package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aPickingWorld is a zonelayer with a person in auto mode at (800, 800) that picks up what the
// mode says, with room for ten stacks and no patrol, and the registry that its actions run with.
func aPickingWorld(
	t *testing.T, targets state.AutoTargetKinds, mode state.AutoMode,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State]) {
	mode.Enabled, mode.TargetKinds = true, targets
	mode.ActivityRange, mode.EngageRange, mode.ChaseRange = 512, 256, 384
	mode.ReactionTicks = autoReaction
	template := state.CharacterTemplate{
		Species: state.SpeciesPerson, Name: "picker",
		Stats: state.CharacterStats{
			MaxHealth: 100, PhysicalAttack: 6, WalkSpeedPerSecond: 120, Radius: 16, SightUnits: 512,
		},
		Skills:             state.Skills{state.Skill{ID: action.NormalAttackSkillID}},
		InventorySlotCount: 10, Auto: mode,
	}
	picker, err := zonelayerstate.NewCharacterOfTemplate(autoMonster, template, state.Group{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	picker.SetAutoHome(state.Vec{X: 800, Y: 800})
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	zoneLayerState.AddCharacterEntity(picker, state.Vec{X: 800, Y: 800})
	tiles := tilemaptest.New(t, 100, 100, state.Vec{X: 96, Y: 96}, nil)
	reg := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	return zoneLayerState, reg
}

func pickupsOf(plan *sim.Plan[*zonelayerstate.State]) []action.ZoneLayerCharacterItemPickupAction {
	var pickups []action.ZoneLayerCharacterItemPickupAction
	for _, pickup := range plan.FindByID[action.ZoneLayerCharacterItemPickupAction](
		action.ZoneLayerCharacterItemPickupActionID,
	) {
		pickups = append(pickups, pickup)
	}
	return pickups
}

func dropItem(
	zoneLayerState *zonelayerstate.State, itemID state.ItemID, at state.Vec,
) state.EntityID {
	return zoneLayerState.AddItemEntity(itemID, 1, at, at, 0)
}

func TestAnAutoCharacterWalksToAnItemOfAChosenGroupAndPicksItUpWhenNear(t *testing.T) {
	zoneLayerState, reg := aPickingWorld(
		t, state.TargetMonsters, state.AutoMode{PickupGroups: state.PickupEquipment},
	)
	sword := dropItem(zoneLayerState, action.SwordItemID, state.Vec{X: 1100, Y: 800})

	plan, moves := runAuto(zoneLayerState, reg, 100)

	if len(moves) != 1 || len(pickupsOf(plan)) != 0 {
		t.Fatalf("a walk toward the item was expected, got %d moves", len(moves))
	}
	points := moves[0].Walk.Points()
	if end := points[len(points)-1]; distance(end, state.Vec{X: 1100, Y: 800}) > 128 {
		t.Fatalf("the walk ends at %v, want within the pickup radius of the item", end)
	}

	zoneLayerState.RemoveItemEntity(sword)
	near := dropItem(zoneLayerState, action.SwordItemID, state.Vec{X: 810, Y: 800})
	plan, moves = runAuto(zoneLayerState, reg, 200)
	found := 0
	for _, pickup := range pickupsOf(plan) {
		found++
		if pickup.ItemEntityID != near || pickup.CharacterID != autoMonster {
			t.Fatalf("the pick-up is %+v", pickup)
		}
	}
	if found != 1 || len(moves) != 0 {
		t.Fatalf("%d pick-ups and %d moves, want one pick-up and no move", found, len(moves))
	}
}

func TestAnAutoCharacterLeavesAnItemOfAGroupThatIsNotChosenOrThatHasNoRoom(t *testing.T) {
	zoneLayerState, reg := aPickingWorld(
		t, state.TargetMonsters, state.AutoMode{PickupGroups: state.PickupEquipment},
	)
	dropItem(zoneLayerState, action.RabbitFurItemID, state.Vec{X: 810, Y: 800})
	plan, moves := runAuto(zoneLayerState, reg, 100)
	if len(pickupsOf(plan)) != 0 || len(moves) != 0 {
		t.Fatalf("a material is picked up when only equipment is chosen")
	}

	full, fullReg := aPickingWorld(
		t, state.TargetMonsters, state.AutoMode{PickupGroups: state.PickupEquipment},
	)
	for range 10 {
		full.AddItemToCharacter(autoMonster, action.SwordItemID, 1, 1)
	}
	dropItem(full, action.SwordItemID, state.Vec{X: 810, Y: 800})
	plan, moves = runAuto(full, fullReg, 100)
	if len(pickupsOf(plan)) != 0 || len(moves) != 0 {
		t.Fatalf("an item is gone after with no room for it")
	}
}

func TestAnAutoCharacterSkipsASkillBookItHasOnlyWhenTheModeSaysSo(t *testing.T) {
	for name, testCase := range map[string]struct {
		skip   bool
		picked int
	}{
		"skipping":     {skip: true, picked: 0},
		"not skipping": {skip: false, picked: 1},
	} {
		zoneLayerState, reg := aPickingWorld(t, state.TargetMonsters, state.AutoMode{
			PickupGroups: state.PickupSkillBooks, SkipOwnedSkillBooks: testCase.skip,
		})
		zoneLayerState.AddItemToCharacter(autoMonster, action.MagicFocusItemID, 1, 1)
		dropItem(zoneLayerState, action.MagicFocusItemID, state.Vec{X: 810, Y: 800})
		plan, _ := runAuto(zoneLayerState, reg, 100)
		got := len(pickupsOf(plan))
		if got != testCase.picked {
			t.Errorf("%s: %d pick-ups, want %d", name, got, testCase.picked)
		}
	}
}

func TestAnAutoCharacterGoesAfterATargetBeforeAnItemUnlessItemsComeFirst(t *testing.T) {
	for name, itemsFirst := range map[string]bool{"target first": false, "items first": true} {
		zoneLayerState, reg := aPickingWorld(t, state.TargetMonsters, state.AutoMode{
			PickupGroups: state.PickupEquipment, ItemsFirst: itemsFirst,
		})
		rabbit, err := zonelayerstate.NewCharacterOfTemplate(5, state.CharacterTemplate{
			Species: state.SpeciesRabbit, Name: "rabbit",
			Stats: state.CharacterStats{MaxHealth: 10, Radius: 16},
		}, state.Group{ID: 3}, 1)
		if err != nil {
			t.Fatal(err)
		}
		zoneLayerState.AddCharacterEntity(rabbit, state.Vec{X: 1000, Y: 800})
		dropItem(zoneLayerState, action.SwordItemID, state.Vec{X: 500, Y: 800})

		_, moves := runAuto(zoneLayerState, reg, 100)

		if len(moves) != 1 {
			t.Fatalf("%s: %d moves, want one", name, len(moves))
		}
		points := moves[0].Walk.Points()
		goesToItem := points[len(points)-1].X < 800
		if goesToItem != itemsFirst {
			t.Errorf("%s: the walk ends at %v", name, points[len(points)-1])
		}
	}
}
