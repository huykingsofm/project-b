package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
)

// The IDs of the commands: the register of the kinds of command. The numbers count up from 1 and 0
// is no command. A new command takes the next number, at the end of the list, and a number is never
// changed or reused, because the event log writes it. Each command returns its own from its method
// ID().
const (
	WorldChatPrivateSendCommandID sim.CommandID = iota + 1
	ZoneCharacterEnterCommandID
	ZoneChatSendCommandID
	ZoneLayerCharacterMoveToCommandID
	ZoneLayerCharacterSkillCastCommandID
	ZoneLayerChatSendCommandID
	ZoneLayerCharacterExitToCommandID
	ZoneLayerCharacterItemPickupCommandID
	ZoneLayerCharacterShieldGrantCommandID
	WorldZoneAddCommandID
	WorldZoneExitAddCommandID
	ZoneLayerCharactersRemoveCommandID
	WorldPlayerCharacterCreateCommandID
	WorldZoneSpawnerAddCommandID
	ZoneZoneLayerCreateCommandID
	ZoneLayerCharacterAutoModeSetCommandID
	ZoneLayerCharacterItemDeleteCommandID
	ZoneLayerCharacterItemSplitCommandID
	ZoneLayerCharacterItemMoveCommandID
	ZoneLayerCharacterItemEquipCommandID
	ZoneLayerCharacterItemUnequipCommandID
	ZoneLayerCharacterSkillLearnCommandID
	ZoneLayerCharacterSkillUnlearnCommandID
	ZoneLayerCharacterSkillSlotMoveCommandID
	ZoneLayerCharacterUsableItemSlotSetCommandID
	ZoneLayerCharacterItemUseCommandID
	WorldClockSyncCommandID
	ZoneClockSyncCommandID
	ZoneLayerClockSyncCommandID
	WorldHiddenAddCommandID
	HiddenClockSyncCommandID
	ZoneLayerCharacterHideCommandID
	HiddenCharacterShowCommandID
	WorldPlayerJoinCommandID
	HiddenCharacterRemoveCommandID
	ZoneLayerCharacterRunSetCommandID
	ZoneLayerCharacterSeclusionSetCommandID
	ZoneLayerCharacterPotentialSpendCommandID
	ZoneLayerCharacterPotentialResetCommandID
	ZoneLayerCharacterBreakthroughCommandID
	ZoneLayerCharacterSayCommandID
)
