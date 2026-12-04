package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemMoveCommand moves a stack of the inventory of the character to the slot
// ToSlotIndex, and what that slot holds to the slot that the stack left.
type ZoneLayerCharacterItemMoveCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
	ToSlotIndex     uint32
}

// decodeZoneLayerCharacterItemMoveCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemMoveCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemMoveCommand, error) {
	command := ZoneLayerCharacterItemMoveCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
		ToSlotIndex:     reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterItemMoveCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemMoveCommandID
}

func (command ZoneLayerCharacterItemMoveCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterItemMoveAction{
			CharacterID:     command.CharacterID,
			InventoryItemID: command.InventoryItemID,
			ToSlotIndex:     command.ToSlotIndex,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemMoveCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	writer.Uvarint(uint64(command.ToSlotIndex))
	return nil
}
