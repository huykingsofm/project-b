package gatewaygame

import (
	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// castSkillCommandOf is the command of a CastSkill: on the character, or on the point, that it
// names, with the number that the client gave it.
func castSkillCommandOf(
	characterID state.CharacterID, seq uint32, cast *gamev1.CastSkill,
) command.ZoneLayerCharacterSkillCastCommand {
	point := cast.GetTargetPoint()
	return command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: characterID, SkillID: state.SkillID(cast.GetSkillId()),
		TargetCharacterID: state.CharacterID(cast.GetTargetCharacterId()),
		TargetPoint:       state.Vec{X: point.GetX(), Y: point.GetY()},
		Seq:               seq,
	}
}

// itemCommandOf is the command of a message that changes the items, the equipment or the skills of
// the character, and false for a message of another kind.
func itemCommandOf(
	characterID state.CharacterID, clientMessage *gamev1.ClientMessage,
) (sim.Command[*zonelayerstate.State], bool) {
	switch body := clientMessage.GetBody().(type) {
	case *gamev1.ClientMessage_DeleteItem:
		return command.ZoneLayerCharacterItemDeleteCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.DeleteItem.GetInventoryItemId()),
		}, true
	case *gamev1.ClientMessage_SplitItem:
		return command.ZoneLayerCharacterItemSplitCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.SplitItem.GetInventoryItemId()),
			Count:           body.SplitItem.GetCount(),
			ToSlotIndex:     body.SplitItem.GetToSlotIndex(),
		}, true
	case *gamev1.ClientMessage_MoveItem:
		return command.ZoneLayerCharacterItemMoveCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.MoveItem.GetInventoryItemId()),
			ToSlotIndex:     body.MoveItem.GetToSlotIndex(),
		}, true
	case *gamev1.ClientMessage_EquipItem:
		return command.ZoneLayerCharacterItemEquipCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.EquipItem.GetInventoryItemId()),
		}, true
	case *gamev1.ClientMessage_UnequipItem:
		return command.ZoneLayerCharacterItemUnequipCommand{
			CharacterID: characterID, SlotIndex: body.UnequipItem.GetSlotIndex(),
		}, true
	case *gamev1.ClientMessage_UseItem:
		return command.ZoneLayerCharacterItemUseCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.UseItem.GetInventoryItemId()),
		}, true
	case *gamev1.ClientMessage_SetUsableItemSlot:
		return command.ZoneLayerCharacterUsableItemSlotSetCommand{
			CharacterID: characterID, SlotIndex: body.SetUsableItemSlot.GetSlotIndex(),
			ItemID: state.ItemID(body.SetUsableItemSlot.GetItemId()),
		}, true
	}
	return skillSlotCommandOf(characterID, clientMessage)
}

// skillSlotCommandOf is the command of a message that changes the slots of the skills of the
// character, and false for a message of another kind.
func skillSlotCommandOf(
	characterID state.CharacterID, clientMessage *gamev1.ClientMessage,
) (sim.Command[*zonelayerstate.State], bool) {
	switch body := clientMessage.GetBody().(type) {
	case *gamev1.ClientMessage_LearnSkill:
		return command.ZoneLayerCharacterSkillLearnCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.LearnSkill.GetInventoryItemId()),
		}, true
	case *gamev1.ClientMessage_UnlearnSkill:
		return command.ZoneLayerCharacterSkillUnlearnCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.UnlearnSkill.GetInventoryItemId()),
		}, true
	case *gamev1.ClientMessage_MoveSkillSlot:
		return command.ZoneLayerCharacterSkillSlotMoveCommand{
			CharacterID:     characterID,
			InventoryItemID: state.InventoryItemID(body.MoveSkillSlot.GetInventoryItemId()),
			ToSlotIndex:     body.MoveSkillSlot.GetToSlotIndex(),
		}, true
	}
	return nil, false
}
