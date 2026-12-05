package action_test

import (
	"maps"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
)

func TestAMoveToASlotThatHoldsAStackSwapsThem(t *testing.T) {
	zoneLayerState, reg, furs, _ := newInventoryActionTestLayer(t)

	runTick(zoneLayerState, reg, 10, action.ZoneLayerCharacterItemMoveAction{
		CharacterID: 1, InventoryItemID: furs, ToSlotIndex: 1,
	})

	want := map[int][2]uint32{
		0: {uint32(action.SwordItemID), 1}, 1: {uint32(action.RabbitFurItemID), 8},
	}
	if held := slotsHeld(zoneLayerState); !maps.Equal(held, want) {
		t.Fatalf("the character holds %v, want %v", held, want)
	}
}
