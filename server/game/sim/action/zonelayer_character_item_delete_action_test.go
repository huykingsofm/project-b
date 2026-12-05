package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// newInventoryActionTestLayer is a zonelayer with the character 1, which holds 8 furs in its first
// slot, a sword in its second and nothing else, and the ID of each of the two stacks.
func newInventoryActionTestLayer(
	t *testing.T,
) (
	*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State],
	state.InventoryItemID, state.InventoryItemID,
) {
	zoneLayerState, reg := newMoveTestWorld(t, false)
	zoneLayerState.AddItemToCharacter(1, action.RabbitFurItemID, 8, 99)
	zoneLayerState.AddItemToCharacter(1, action.SwordItemID, 1, 1)
	character, _ := zoneLayerState.CharacterByID(1)
	slots := character.Inventory().Slots()
	return zoneLayerState, reg, slots[0].InventoryItemID(), slots[1].InventoryItemID()
}

// slotsHeld is the kind and the count of each slot of the character 1 that holds something, by
// the index of the slot.
func slotsHeld(zoneLayerState *zonelayerstate.State) map[int][2]uint32 {
	character, _ := zoneLayerState.CharacterByID(1)
	held := map[int][2]uint32{}
	for index, slot := range character.Inventory().Slots() {
		if !slot.IsEmpty() {
			held[index] = [2]uint32{uint32(slot.ItemID()), slot.Count()}
		}
	}
	return held
}

func TestADeletedStackIsLostAndNotPutOnTheGround(t *testing.T) {
	zoneLayerState, reg, furs, _ := newInventoryActionTestLayer(t)
	entities := zoneLayerState.EntityCount()

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterItemDeleteAction{CharacterID: 1, InventoryItemID: furs})

	if held := slotsHeld(zoneLayerState); len(held) != 1 ||
		held[1] != [2]uint32{uint32(action.SwordItemID), 1} {
		t.Fatalf("the character holds %v, want only the sword", held)
	}
	if zoneLayerState.EntityCount() != entities {
		t.Fatal("a deleted stack was put on the ground")
	}
}
