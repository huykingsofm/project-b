package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
)

// The IDs of the actions: the register of the kinds of action. The numbers count up from 1 and 0 is
// no action. A new action takes the next number, at the end of the list, and a number is never
// changed or reused, because the event log writes it. Each action returns its own from its method
// ID().
const (
	WorldChatPrivateSendActionID sim.ActionID = iota + 1
	ZoneChatSendActionID
	ZoneCharacterEnterActionID
	ZoneLayerChatSendActionID
	ZoneLayerCharacterEnterActionID
	ZoneLayerCharacterMoveToActionID
	ZoneLayerCharacterSkillCastActionID
	ZoneLayerCharacterDamageActionID
	ZoneLayerCharacterShieldGrantActionID
	ZoneLayerCharacterRegenActionID
	ZoneLayerCharacterExitToActionID
	ZoneLayerCharacterItemPickupActionID
	ZoneLayerItemEntityAddActionID
	ZoneLayerItemEntityRemoveActionID
	WorldZoneAddActionID
	ZoneExitAddActionID
	WorldZoneExitAddActionID
	ZoneLayerCharactersRemoveActionID
	WorldCharacterForgetActionID
	WorldPlayerJoinActionID
	ZoneLayerCharacterMoveToReplaceActionID
	ZoneLayerCharacterCommandResolveActionID
	ZoneLayerPopulateActionID
	WorldCharacterCreateActionID
	ZoneLayerCharacterAutoModeRunActionID
	ZoneLayerSpawnerAddActionID
	ZoneLayerSpawnerSpawnActionID
	ZoneLayerCorpseEntityRemoveActionID
	ZoneLayerCharacterNormalAttackTriggerActionID
	WorldZoneSpawnerAddActionID
	ZoneSpawnerAddActionID
	ZoneZoneLayerCreateActionID
	ZoneLayerSpawnersRequestActionID
	ZoneSpawnersSendActionID
	ZoneLayerCharacterAutoModeSetActionID
	ZoneLayerCharacterItemDeleteActionID
	ZoneLayerCharacterItemSplitActionID
	ZoneLayerCharacterItemMoveActionID
	ZoneLayerCharacterLootDropActionID
	ZoneLayerCharacterItemEquipActionID
	ZoneLayerCharacterItemUnequipActionID
	ZoneLayerCharacterModifierExpireActionID
	ZoneLayerCharacterSkillLearnActionID
	ZoneLayerCharacterSkillUnlearnActionID
	ZoneLayerCharacterSkillSlotMoveActionID
	ZoneLayerCharacterUsableItemSlotSetActionID
	ZoneLayerCharacterItemUseActionID
	ZoneLayerCharacterDragonFlightTriggerActionID
	ZoneLayerProjectileEntityMoveActionID
	WorldClockSyncActionID
	ZoneClockSyncActionID
	ZoneLayerClockSyncActionID
)
