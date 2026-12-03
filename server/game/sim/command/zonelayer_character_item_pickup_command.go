package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemPickupCommand asks to pick up an item that lies on the ground.
type ZoneLayerCharacterItemPickupCommand struct {
	CharacterID  state.CharacterID
	ItemEntityID state.EntityID
}

// decodeZoneLayerCharacterItemPickupCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemPickupCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterItemPickupCommand, error) {
	characterID := reader.Uint[state.CharacterID]()
	itemEntityID, err := state.DecodeEntityID(reader)
	if err != nil {
		return ZoneLayerCharacterItemPickupCommand{}, err
	}
	return ZoneLayerCharacterItemPickupCommand{
		CharacterID: characterID, ItemEntityID: itemEntityID,
	}, reader.Err()
}

func (ZoneLayerCharacterItemPickupCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemPickupCommandID
}

func (command ZoneLayerCharacterItemPickupCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterAutoModeSetAction{CharacterID: command.CharacterID},
		action.ZoneLayerCharacterItemPickupAction{
			CharacterID: command.CharacterID, ItemEntityID: command.ItemEntityID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemPickupCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	command.ItemEntityID.Encode(writer)
	return nil
}
