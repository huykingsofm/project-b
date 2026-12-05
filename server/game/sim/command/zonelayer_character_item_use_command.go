package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemUseCommand uses one item of a stack of the inventory of the character.
type ZoneLayerCharacterItemUseCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterItemUseCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemUseCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemUseCommand, error) {
	command := ZoneLayerCharacterItemUseCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterItemUseCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemUseCommandID
}

func (command ZoneLayerCharacterItemUseCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterItemUseAction{
			CharacterID:     command.CharacterID,
			InventoryItemID: command.InventoryItemID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemUseCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	return nil
}
