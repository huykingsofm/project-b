package action_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestAPillHealsUpToTheMostHealthAndWaitsItsCooldown(t *testing.T) {
	zoneLayerState, reg := newMoveTestWorld(t, false)
	zoneLayerState.WithTickMs(50)
	zoneLayerState.AddItemToCharacter(1, action.HealingPillItemID, 3, 20)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	zoneLayerState.DamageEntity(body.ID(), 30, 0)
	character, _ := zoneLayerState.CharacterByID(1)
	pills := character.Inventory().Slots()[0].InventoryItemID()
	use := action.ZoneLayerCharacterItemUseAction{CharacterID: 1, InventoryItemID: pills}

	// 5,000 ms at 50 ms a tick, from the tick 0 of the state: ready again at the tick 100
	runTick(zoneLayerState, reg, 10, use)
	zoneLayerState.DamageEntity(body.ID(), 30, 0)
	runTick(zoneLayerState, reg, 11, use)

	healed, _ := zoneLayerState.CharacterByID(1)
	if most := healed.Stats().MaxHealth; healed.Health() != most-30 {
		t.Fatalf("the health is %d of %d, want 30 less: the second pill waits", healed.Health(),
			most)
	}
	pillsLeft := [2]uint32{uint32(action.HealingPillItemID), 2}
	if held := slotsHeld(zoneLayerState); held[0] != pillsLeft {
		t.Fatalf("the character holds %v, want one pill used", held)
	}
	if ready := healed.ItemReadyAtTick(action.HealingPillItemID); ready != 100 {
		t.Fatalf("the pill is ready at %d, want 100", ready)
	}
}

func TestWhatIsNotUsedOrByTheDeadIsNotUsed(t *testing.T) {
	zoneLayerState, reg, furs, _ := newInventoryActionTestLayer(t)
	zoneLayerState.AddItemToCharacter(1, action.HealingPillItemID, 1, 20)
	character, _ := zoneLayerState.CharacterByID(1)
	pill := character.Inventory().Slots()[2].InventoryItemID()
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	before := slotsHeld(zoneLayerState)

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterItemUseAction{CharacterID: 1, InventoryItemID: furs})
	zoneLayerState.DamageEntity(body.ID(), character.Health(), 0)
	runTick(zoneLayerState, reg, 11,
		action.ZoneLayerCharacterItemUseAction{CharacterID: 1, InventoryItemID: pill})

	if held := slotsHeld(zoneLayerState); len(held) != len(before) || held[0] != before[0] ||
		held[2] != before[2] {
		t.Fatalf("the character holds %v, want %v", held, before)
	}
}

func TestASlotOfTheItemsUsedNamesOnlyAKindThatIsUsed(t *testing.T) {
	zoneLayerState, reg := newMoveTestWorld(t, false)
	set := func(slot uint32, itemID state.ItemID) action.ZoneLayerCharacterUsableItemSlotSetAction {
		return action.ZoneLayerCharacterUsableItemSlotSetAction{
			CharacterID: 1, SlotIndex: slot, ItemID: itemID,
		}
	}

	runTick(zoneLayerState, reg, 10, set(0, action.HealingPillItemID),
		set(1, action.RabbitFurItemID), set(2, action.HealingPillItemID), set(2, 0))

	character, _ := zoneLayerState.CharacterByID(1)
	want := []state.ItemID{action.HealingPillItemID, 0, 0, 0, 0, 0}
	if got := character.UsableItemSlots(); !slices.Equal(got, want) {
		t.Fatalf("the slots are %v, want %v", got, want)
	}
}
