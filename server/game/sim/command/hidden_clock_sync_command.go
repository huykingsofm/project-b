package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenClockSyncCommand tells the hidden engine the real time now, in milliseconds since 1970.
type HiddenClockSyncCommand struct {
	UnixMs uint64
}

// decodeHiddenClockSyncCommand reads what Encode wrote.
func decodeHiddenClockSyncCommand(
	reader *binary.Reader, _ codec.Version,
) (HiddenClockSyncCommand, error) {
	return HiddenClockSyncCommand{UnixMs: reader.Uvarint()}, reader.Err()
}

func (HiddenClockSyncCommand) ID() sim.CommandID { return HiddenClockSyncCommandID }

func (command HiddenClockSyncCommand) Translate() []sim.Action[*hiddenstate.State] {
	return []sim.Action[*hiddenstate.State]{action.HiddenClockSyncAction{UnixMs: command.UnixMs}}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command HiddenClockSyncCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(command.UnixMs)
	return nil
}
