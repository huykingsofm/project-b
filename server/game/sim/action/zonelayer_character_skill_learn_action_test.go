package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// newSkillActionTestLayer is a zonelayer with the character 1, which holds the item that teaches
// the passive skill, the one that teaches dragon flight, and a sword, in that order.
func newSkillActionTestLayer(t *testing.T) (
	*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State], []state.InventoryItemID,
) {
	zoneLayerState, reg := newMoveTestWorld(t, false)
	for _, itemID := range []state.ItemID{
		action.MagicFocusItemID, action.DragonFlightItemID, action.SwordItemID,
	} {
		zoneLayerState.AddItemToCharacter(1, itemID, 1, 1)
	}
	character, _ := zoneLayerState.CharacterByID(1)
	var ids []state.InventoryItemID
	for _, slot := range character.Inventory().Slots()[:3] {
		ids = append(ids, slot.InventoryItemID())
	}
	return zoneLayerState, reg, ids
}

// learnedBy is the kind of skill in each slot of the skills of the character 1 that holds one, by
// the index of the slot.
func learnedBy(zoneLayerState *zonelayerstate.State) map[int]state.SkillID {
	character, _ := zoneLayerState.CharacterByID(1)
	learned := map[int]state.SkillID{}
	for index, slot := range character.SkillSlots() {
		if !slot.IsEmpty() {
			learned[index] = slot.SkillID()
		}
	}
	return learned
}

// magicOf is the final magic attack of the character 1.
func magicOf(zoneLayerState *zonelayerstate.State) int32 {
	character, _ := zoneLayerState.CharacterByID(1)
	return character.FinalStats(zoneLayerState.Tick()).MagicAttack
}

func TestThePassiveSkillIsLearnedWithTheModifiersOfItsItem(t *testing.T) {
	zoneLayerState, reg, ids := newSkillActionTestLayer(t)

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterSkillLearnAction{CharacterID: 1, InventoryItemID: ids[0]})

	if learned := learnedBy(zoneLayerState); len(learned) != 1 ||
		learned[0] != action.MagicFocusSkillID {
		t.Fatalf("the slots hold %v, want the passive skill in the first", learned)
	}
	if magic := magicOf(zoneLayerState); magic != 1000 {
		t.Fatalf("the final magic attack is %d, want the 1000 of the skill", magic)
	}
	if held := slotsHeld(zoneLayerState); len(held) != 3 {
		t.Fatalf("the character holds %v, want the item kept", held)
	}
}

func TestAnItemThatTeachesNoSkillTeachesNothing(t *testing.T) {
	zoneLayerState, reg, ids := newSkillActionTestLayer(t)

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterSkillLearnAction{CharacterID: 1, InventoryItemID: ids[2]})

	if learned := learnedBy(zoneLayerState); len(learned) != 0 {
		t.Fatalf("the slots hold %v", learned)
	}
}

func TestDragonFlightIsLearnedFromItsItem(t *testing.T) {
	zoneLayerState, reg, ids := newSkillActionTestLayer(t)

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterSkillLearnAction{CharacterID: 1, InventoryItemID: ids[1]})

	if learned := learnedBy(zoneLayerState); learned[0] != action.DragonFlightSkillID ||
		len(learned) != 1 {
		t.Fatalf("the slots hold %v, want dragon flight in the first", learned)
	}
}

func TestAMovedSkillIsUnlearnedFromItsNewSlot(t *testing.T) {
	zoneLayerState, reg, ids := newSkillActionTestLayer(t)
	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterSkillLearnAction{CharacterID: 1, InventoryItemID: ids[0]})

	runTick(zoneLayerState, reg, 11, action.ZoneLayerCharacterSkillSlotMoveAction{
		CharacterID: 1, InventoryItemID: ids[0], ToSlotIndex: 4,
	})
	if learned := learnedBy(zoneLayerState); learned[4] != action.MagicFocusSkillID {
		t.Fatalf("the slots hold %v, want the skill in the fifth", learned)
	}
	runTick(zoneLayerState, reg, 12,
		action.ZoneLayerCharacterSkillUnlearnAction{CharacterID: 1, InventoryItemID: ids[0]})

	if learned := learnedBy(zoneLayerState); len(learned) != 0 || magicOf(zoneLayerState) != 0 {
		t.Fatalf("the slots hold %v with a magic attack of %d", learned, magicOf(zoneLayerState))
	}
}

func TestAPassiveSkillIsNotCast(t *testing.T) {
	zoneLayerState, reg := aCastWorld(t, state.Skills{state.Skill{ID: action.MagicFocusSkillID}})

	plan := castBy(zoneLayerState, reg, action.MagicFocusSkillID)

	if plan.Len() != 0 {
		t.Fatalf("the plan has %d actions, want none", plan.Len())
	}
	if running := zoneLayerState.CharacterActivities(1); len(running) != 0 {
		t.Fatalf("the character does %v, want nothing", running)
	}
}
