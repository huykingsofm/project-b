package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/errs"
)

// Register registers every action of the game with the codecs, with the type of state it is for:
// an action that is read back is an action of that state and of no other. A number or a type that
// two actions share is an error.
func Register(c *sim.Codecs) error {
	return errs.Join(
		c.RegisterAction(decodeWorldChatPrivateSendAction),
		c.RegisterAction(decodeWorldCharacterItemAddAction),
		c.RegisterAction(decodeZoneChatSendAction),
		c.RegisterAction(decodeZoneCharacterEnterAction),
		c.RegisterAction(decodeZoneLayerChatSendAction),
		c.RegisterAction(decodeZoneLayerCharacterEnterAction),
		c.RegisterAction(decodeZoneLayerCharacterMoveToAction),
		c.RegisterAction(decodeZoneLayerCharacterSkillCastAction),
		c.RegisterAction(decodeZoneLayerCharacterDamageAction),
		c.RegisterAction(decodeZoneLayerCharacterShieldGrantAction),
		c.RegisterAction(decodeZoneLayerCharacterRegenAction),
		c.RegisterAction(decodeZoneLayerCharacterExitToAction),
		c.RegisterAction(decodeZoneLayerCharacterItemPickupAction),
		c.RegisterAction(decodeZoneLayerItemEntityAddAction),
		c.RegisterAction(decodeZoneLayerItemEntityRemoveAction),
		c.RegisterAction(decodeWorldZoneAddAction),
		c.RegisterAction(decodeZoneLayerPopulateAction),
		c.RegisterAction(decodeZoneExitAddAction),
		c.RegisterAction(decodeWorldZoneExitAddAction),
		c.RegisterAction(decodeZoneLayerCharactersRemoveAction),
		c.RegisterAction(decodeWorldCharacterForgetAction),
		c.RegisterAction(decodeWorldPlayerJoinAction),
		c.RegisterAction(decodeZoneLayerCharacterMoveToReplaceAction),
		c.RegisterAction(decodeZoneLayerCharacterCommandResolveAction),
		c.RegisterAction(decodeWorldCharacterCreateAction),
		c.RegisterAction(decodeZoneLayerCharacterAutoModeRunAction),
		c.RegisterAction(decodeZoneLayerSpawnerAddAction),
		c.RegisterAction(decodeZoneLayerSpawnerSpawnAction),
		c.RegisterAction(decodeZoneLayerCorpseEntityRemoveAction),
		c.RegisterAction(decodeZoneLayerCharacterNormalAttackTriggerAction),
		c.RegisterAction(decodeWorldZoneSpawnerAddAction),
		c.RegisterAction(decodeZoneSpawnerAddAction),
		c.RegisterAction(decodeZoneZoneLayerCreateAction),
		c.RegisterAction(decodeZoneLayerSpawnersRequestAction),
		c.RegisterAction(decodeZoneSpawnersSendAction),
	)
}
