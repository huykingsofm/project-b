package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterUsableItemSlotSetCommand names a kind of item that the character uses in a
// slot of those items, or none.
type ZoneLayerCharacterUsableItemSlotSetCommand struct {
	CharacterID state.CharacterID
	SlotIndex   uint32
	ItemID      state.ItemID
}

// decodeZoneLayerCharacterUsableItemSlotSetCommand reads what Encode wrote.
func decodeZoneLayerCharacterUsableItemSlotSetCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterUsableItemSlotSetCommand, error) {
	command := ZoneLayerCharacterUsableItemSlotSetCommand{
		CharacterID: reader.Uint[state.CharacterID](),
		SlotIndex:   reader.Uint[uint32](),
		ItemID:      reader.Uint[state.ItemID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterUsableItemSlotSetCommand) ID() sim.CommandID {
	return ZoneLayerCharacterUsableItemSlotSetCommandID
}

func (
	command ZoneLayerCharacterUsableItemSlotSetCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterUsableItemSlotSetAction{
			CharacterID: command.CharacterID,
			SlotIndex:   command.SlotIndex,
			ItemID:      command.ItemID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterUsableItemSlotSetCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.SlotIndex))
	writer.Uvarint(uint64(command.ItemID))
	return nil
}
