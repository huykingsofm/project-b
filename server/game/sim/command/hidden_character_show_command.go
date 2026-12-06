package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenCharacterShowCommand brings a hidden character back to the world. The game of the delivery
// sends it when a connection holds its player again.
type HiddenCharacterShowCommand struct {
	CharacterID state.CharacterID
}

// decodeHiddenCharacterShowCommand reads what Encode wrote.
func decodeHiddenCharacterShowCommand(
	reader *binary.Reader, _ codec.Version,
) (HiddenCharacterShowCommand, error) {
	command := HiddenCharacterShowCommand{CharacterID: reader.Uint[state.CharacterID]()}
	return command, reader.Err()
}

func (HiddenCharacterShowCommand) ID() sim.CommandID { return HiddenCharacterShowCommandID }

func (command HiddenCharacterShowCommand) Translate() []sim.Action[*hiddenstate.State] {
	return []sim.Action[*hiddenstate.State]{
		action.HiddenCharacterShowAction{CharacterID: command.CharacterID},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command HiddenCharacterShowCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	return nil
}
