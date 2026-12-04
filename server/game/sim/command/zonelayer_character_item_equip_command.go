package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemEquipCommand puts on a stack of the inventory of the character, in the slot
// of equipment of its kind.
type ZoneLayerCharacterItemEquipCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterItemEquipCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemEquipCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemEquipCommand, error) {
	command := ZoneLayerCharacterItemEquipCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterItemEquipCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemEquipCommandID
}

func (command ZoneLayerCharacterItemEquipCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterItemEquipAction{
			CharacterID: command.CharacterID, InventoryItemID: command.InventoryItemID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemEquipCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	return nil
}
