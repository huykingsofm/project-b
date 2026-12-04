package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemSplitCommand takes Count items off a stack of the inventory of the
// character to the empty slot ToSlotIndex.
type ZoneLayerCharacterItemSplitCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
	Count           uint32
	ToSlotIndex     uint32
}

// decodeZoneLayerCharacterItemSplitCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemSplitCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemSplitCommand, error) {
	command := ZoneLayerCharacterItemSplitCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
		Count:           reader.Uint[uint32](),
		ToSlotIndex:     reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterItemSplitCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemSplitCommandID
}

func (command ZoneLayerCharacterItemSplitCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterItemSplitAction{
			CharacterID:     command.CharacterID,
			InventoryItemID: command.InventoryItemID,
			Count:           command.Count,
			ToSlotIndex:     command.ToSlotIndex,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemSplitCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	writer.Uvarint(uint64(command.Count))
	writer.Uvarint(uint64(command.ToSlotIndex))
	return nil
}
