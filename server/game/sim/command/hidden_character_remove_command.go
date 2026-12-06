package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenCharacterRemoveCommand takes a hidden character out of the world for good. The game of the
// delivery sends it for the character of a temporary account that never joined.
type HiddenCharacterRemoveCommand struct {
	CharacterID state.CharacterID
}

// decodeHiddenCharacterRemoveCommand reads what Encode wrote.
func decodeHiddenCharacterRemoveCommand(
	reader *binary.Reader, _ codec.Version,
) (HiddenCharacterRemoveCommand, error) {
	command := HiddenCharacterRemoveCommand{CharacterID: reader.Uint[state.CharacterID]()}
	return command, reader.Err()
}

func (HiddenCharacterRemoveCommand) ID() sim.CommandID { return HiddenCharacterRemoveCommandID }

func (command HiddenCharacterRemoveCommand) Translate() []sim.Action[*hiddenstate.State] {
	return []sim.Action[*hiddenstate.State]{
		action.HiddenCharacterRemoveAction{CharacterID: command.CharacterID},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command HiddenCharacterRemoveCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	return nil
}
