package command

import (
	"errors"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterBreakthroughCommand is the player trying a breakthrough with the pills in the
// stacks of its inventory that it names (a stack named twice gives two pills).
type ZoneLayerCharacterBreakthroughCommand struct {
	CharacterID state.CharacterID
	Pills       []state.InventoryItemID
}

// decodeZoneLayerCharacterBreakthroughCommand reads what Encode wrote.
func decodeZoneLayerCharacterBreakthroughCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterBreakthroughCommand, error) {
	command := ZoneLayerCharacterBreakthroughCommand{CharacterID: reader.Uint[state.CharacterID]()}
	count := reader.Uvarint()
	if reader.Err() != nil {
		return ZoneLayerCharacterBreakthroughCommand{}, reader.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return ZoneLayerCharacterBreakthroughCommand{}, errors.New("command: more pills than bytes")
	}
	for range count {
		command.Pills = append(command.Pills, reader.Uint[state.InventoryItemID]())
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterBreakthroughCommand) ID() sim.CommandID {
	return ZoneLayerCharacterBreakthroughCommandID
}

func (command ZoneLayerCharacterBreakthroughCommand) Translate() (
	actions []sim.Action[*zonelayerstate.State],
) {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterBreakthroughAction{
			CharacterID: command.CharacterID, Pills: slices.Clone(command.Pills),
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterBreakthroughCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(len(command.Pills)))
	for _, pill := range command.Pills {
		writer.Uvarint(uint64(pill))
	}
	return nil
}
