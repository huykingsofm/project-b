package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemDeleteCommand deletes a whole stack of the inventory of the character: the
// items are lost.
type ZoneLayerCharacterItemDeleteCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterItemDeleteCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemDeleteCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemDeleteCommand, error) {
	command := ZoneLayerCharacterItemDeleteCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterItemDeleteCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemDeleteCommandID
}

func (command ZoneLayerCharacterItemDeleteCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterItemDeleteAction{
			CharacterID:     command.CharacterID,
			InventoryItemID: command.InventoryItemID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemDeleteCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	return nil
}
