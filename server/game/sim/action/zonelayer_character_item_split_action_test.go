package action_test

import (
	"maps"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
)

func TestASplitTakesItsCountToTheEmptySlot(t *testing.T) {
	zoneLayerState, reg, furs, _ := newInventoryActionTestLayer(t)

	runTick(zoneLayerState, reg, 10, action.ZoneLayerCharacterItemSplitAction{
		CharacterID: 1, InventoryItemID: furs, Count: 3, ToSlotIndex: 5,
	})

	fur := uint32(action.RabbitFurItemID)
	want := map[int][2]uint32{0: {fur, 5}, 1: {uint32(action.SwordItemID), 1}, 5: {fur, 3}}
	if held := slotsHeld(zoneLayerState); !maps.Equal(held, want) {
		t.Fatalf("the character holds %v, want %v", held, want)
	}
}
