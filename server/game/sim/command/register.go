package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/errs"
)

// Register registers every command of the game with the codecs, with the type of state it is for:
// a command that is read back is a command of that state and of no other. A number or a type that
// two commands share is an error.
func Register(c *sim.Codecs) error {
	return errs.Join(
		c.RegisterCommand(decodeWorldChatPrivateSendCommand),
		c.RegisterCommand(decodeZoneCharacterEnterCommand),
		c.RegisterCommand(decodeZoneChatSendCommand),
		c.RegisterCommand(decodeZoneLayerCharacterMoveToCommand),
		c.RegisterCommand(decodeZoneLayerCharacterSkillCastCommand),
		c.RegisterCommand(decodeZoneLayerChatSendCommand),
		c.RegisterCommand(decodeZoneLayerCharacterExitToCommand),
		c.RegisterCommand(decodeZoneLayerCharacterItemPickupCommand),
		c.RegisterCommand(decodeZoneLayerCharacterShieldGrantCommand),
		c.RegisterCommand(decodeWorldZoneAddCommand),
		c.RegisterCommand(decodeWorldZoneExitAddCommand),
		c.RegisterCommand(decodeWorldZoneSpawnerAddCommand),
		c.RegisterCommand(decodeZoneZoneLayerCreateCommand),
		c.RegisterCommand(decodeZoneLayerCharactersRemoveCommand),
		c.RegisterCommand(decodeWorldPlayerJoinCommand),
	)
}
