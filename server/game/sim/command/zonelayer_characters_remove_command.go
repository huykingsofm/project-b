package command

import (
	"errors"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharactersRemoveCommand asks to take characters out of the world for good, the ones of
// them that stand in this zonelayer. It is sent for the characters of guests that no connection
// holds.
type ZoneLayerCharactersRemoveCommand struct {
	CharacterIDs []state.CharacterID
}

// decodeZoneLayerCharactersRemoveCommand reads what Encode wrote.
func decodeZoneLayerCharactersRemoveCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharactersRemoveCommand, error) {
	count := reader.Uvarint()
	if reader.Err() != nil {
		return ZoneLayerCharactersRemoveCommand{}, reader.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return ZoneLayerCharactersRemoveCommand{}, errors.New("command: more characters than bytes")
	}
	var ids []state.CharacterID
	for range count {
		ids = append(ids, reader.Uint[state.CharacterID]())
	}
	return ZoneLayerCharactersRemoveCommand{CharacterIDs: ids}, reader.Err()
}

func (ZoneLayerCharactersRemoveCommand) ID() sim.CommandID {
	return ZoneLayerCharactersRemoveCommandID
}

func (command ZoneLayerCharactersRemoveCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharactersRemoveAction{CharacterIDs: command.CharacterIDs},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharactersRemoveCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(len(command.CharacterIDs)))
	for _, id := range command.CharacterIDs {
		writer.Uvarint(uint64(id))
	}
	return nil
}
