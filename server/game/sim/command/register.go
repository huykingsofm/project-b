package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/errs"
)

// Register registers every command of the game with the codecs, with the type of state it is for:
// a command that is read back is a command of that state and of no other. A number or a type that
// two commands share is an error.
func Register(codecs *sim.Codecs) error {
	return errs.Join(
		codecs.RegisterCommand(decodeWorldChatPrivateSendCommand),
		codecs.RegisterCommand(decodeZoneCharacterEnterCommand),
		codecs.RegisterCommand(decodeZoneChatSendCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterMoveToCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterSkillCastCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterAutoModeSetCommand),
		codecs.RegisterCommand(decodeZoneLayerChatSendCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterExitToCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemPickupCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterShieldGrantCommand),
		codecs.RegisterCommand(decodeWorldZoneAddCommand),
		codecs.RegisterCommand(decodeWorldZoneExitAddCommand),
		codecs.RegisterCommand(decodeWorldZoneSpawnerAddCommand),
		codecs.RegisterCommand(decodeZoneZoneLayerCreateCommand),
		codecs.RegisterCommand(decodeZoneLayerCharactersRemoveCommand),
		codecs.RegisterCommand(decodeWorldPlayerCharacterCreateCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemDeleteCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemSplitCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemMoveCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemEquipCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemUnequipCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterSkillLearnCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterSkillUnlearnCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterSkillSlotMoveCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterUsableItemSlotSetCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterItemUseCommand),
		codecs.RegisterCommand(decodeWorldClockSyncCommand),
		codecs.RegisterCommand(decodeZoneClockSyncCommand),
		codecs.RegisterCommand(decodeZoneLayerClockSyncCommand),
		codecs.RegisterCommand(decodeWorldHiddenAddCommand),
		codecs.RegisterCommand(decodeHiddenClockSyncCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterHideCommand),
		codecs.RegisterCommand(decodeHiddenCharacterShowCommand),
		codecs.RegisterCommand(decodeWorldPlayerJoinCommand),
		codecs.RegisterCommand(decodeHiddenCharacterRemoveCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterRunSetCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterSeclusionSetCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterPotentialSpendCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterBreakthroughCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterSayCommand),
		codecs.RegisterCommand(decodeZoneLayerCharacterPotentialResetCommand),
	)
}
