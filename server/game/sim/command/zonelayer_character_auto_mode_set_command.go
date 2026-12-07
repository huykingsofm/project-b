package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterAutoModeSetCommand asks to turn the auto mode of the character on or off, with
// the choices of whom it goes after and what it picks up.
type ZoneLayerCharacterAutoModeSetCommand struct {
	CharacterID state.CharacterID
	On          bool
	TargetKinds state.AutoTargetKinds
	// PickupGroups, SkipOwnedSkillBooks and ItemsFirst are what the auto picks up and what comes
	// first.
	PickupGroups        state.AutoPickupGroups
	SkipOwnedSkillBooks bool
	ItemsFirst          bool
}

// decodeZoneLayerCharacterAutoModeSetCommand reads what Encode wrote.
func decodeZoneLayerCharacterAutoModeSetCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterAutoModeSetCommand, error) {
	command := ZoneLayerCharacterAutoModeSetCommand{
		CharacterID:         reader.Uint[state.CharacterID](),
		On:                  reader.Bool(),
		TargetKinds:         state.AutoTargetKinds(reader.Uint[uint8]()),
		PickupGroups:        state.AutoPickupGroups(reader.Uint8()),
		SkipOwnedSkillBooks: reader.Bool(),
		ItemsFirst:          reader.Bool(),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterAutoModeSetCommand) ID() sim.CommandID {
	return ZoneLayerCharacterAutoModeSetCommandID
}

func (
	command ZoneLayerCharacterAutoModeSetCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{action.ZoneLayerCharacterAutoModeSetAction{
		CharacterID: command.CharacterID, On: command.On, TargetKinds: command.TargetKinds,
		PickupGroups: command.PickupGroups, SkipOwnedSkillBooks: command.SkipOwnedSkillBooks,
		ItemsFirst: command.ItemsFirst,
	}}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterAutoModeSetCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Bool(command.On)
	writer.Uvarint(uint64(command.TargetKinds))
	writer.Uint8(uint8(command.PickupGroups))
	writer.Bool(command.SkipOwnedSkillBooks)
	writer.Bool(command.ItemsFirst)
	return nil
}
