package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/errs"
)

// Register registers every action of the game with the codecs, with the type of state it is for:
// an action that is read back is an action of that state and of no other. A number or a type that
// two actions share is an error.
func Register(codecs *sim.Codecs) error {
	return errs.Join(
		codecs.RegisterAction(decodeWorldChatPrivateSendAction),
		codecs.RegisterAction(decodeZoneChatSendAction),
		codecs.RegisterAction(decodeZoneCharacterEnterAction),
		codecs.RegisterAction(decodeZoneLayerChatSendAction),
		codecs.RegisterAction(decodeZoneLayerCharacterEnterAction),
		codecs.RegisterAction(decodeZoneLayerCharacterMoveToAction),
		codecs.RegisterAction(decodeZoneLayerCharacterSkillCastAction),
		codecs.RegisterAction(decodeZoneLayerCharacterDamageAction),
		codecs.RegisterAction(decodeZoneLayerCharacterShieldGrantAction),
		codecs.RegisterAction(decodeZoneLayerCharacterRegenAction),
		codecs.RegisterAction(decodeZoneLayerCharacterExitToAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemPickupAction),
		codecs.RegisterAction(decodeZoneLayerItemEntityAddAction),
		codecs.RegisterAction(decodeZoneLayerItemEntityRemoveAction),
		codecs.RegisterAction(decodeWorldZoneAddAction),
		codecs.RegisterAction(decodeZoneLayerPopulateAction),
		codecs.RegisterAction(decodeZoneExitAddAction),
		codecs.RegisterAction(decodeWorldZoneExitAddAction),
		codecs.RegisterAction(decodeZoneLayerCharactersRemoveAction),
		codecs.RegisterAction(decodeWorldCharacterForgetAction),
		codecs.RegisterAction(decodeWorldPlayerCharacterCreateAction),
		codecs.RegisterAction(decodeZoneLayerCharacterMoveToReplaceAction),
		codecs.RegisterAction(decodeWorldCharacterCreateAction),
		codecs.RegisterAction(decodeZoneLayerCharacterAutoModeRunAction),
		codecs.RegisterAction(decodeZoneLayerCharacterAutoModeSetAction),
		codecs.RegisterAction(decodeZoneLayerSpawnerAddAction),
		codecs.RegisterAction(decodeZoneLayerSpawnerSpawnAction),
		codecs.RegisterAction(decodeZoneLayerCorpseEntityRemoveAction),
		codecs.RegisterAction(decodeZoneLayerCharacterCorpseLayAction),
		codecs.RegisterAction(decodeZoneLayerCharacterNormalAttackTriggerAction),
		codecs.RegisterAction(decodeWorldZoneSpawnerAddAction),
		codecs.RegisterAction(decodeZoneSpawnerAddAction),
		codecs.RegisterAction(decodeZoneZoneLayerCreateAction),
		codecs.RegisterAction(decodeZoneLayerSpawnersRequestAction),
		codecs.RegisterAction(decodeZoneSpawnersSendAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemDeleteAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemSplitAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemMoveAction),
		codecs.RegisterAction(decodeZoneLayerCharacterLootDropAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemEquipAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemUnequipAction),
		codecs.RegisterAction(decodeZoneLayerCharacterModifierExpireAction),
		codecs.RegisterAction(decodeZoneLayerCharacterSkillLearnAction),
		codecs.RegisterAction(decodeZoneLayerCharacterSkillUnlearnAction),
		codecs.RegisterAction(decodeZoneLayerCharacterSkillSlotMoveAction),
		codecs.RegisterAction(decodeZoneLayerCharacterUsableItemSlotSetAction),
		codecs.RegisterAction(decodeZoneLayerCharacterItemUseAction),
		codecs.RegisterAction(decodeZoneLayerCharacterDragonFlightTriggerAction),
		codecs.RegisterAction(decodeZoneLayerSkillEntityDragonFlightMoveAction),
		codecs.RegisterAction(decodeWorldClockSyncAction),
		codecs.RegisterAction(decodeZoneClockSyncAction),
		codecs.RegisterAction(decodeZoneLayerClockSyncAction),
		codecs.RegisterAction(decodeWorldHiddenAddAction),
		codecs.RegisterAction(decodeHiddenClockSyncAction),
		codecs.RegisterAction(decodeZoneLayerCharacterHideAction),
		codecs.RegisterAction(decodeHiddenCharacterAddAction),
		codecs.RegisterAction(decodeHiddenCharacterShowAction),
		codecs.RegisterAction(decodeWorldPlayerJoinAction),
		codecs.RegisterAction(decodeHiddenCharacterRemoveAction),
		codecs.RegisterAction(decodeZoneLayerCharacterDragonFlightChargeExpireAction),
	)
}
