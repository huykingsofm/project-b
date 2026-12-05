package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldClockSyncCommand tells the engine the real time now, in milliseconds since 1970.
type WorldClockSyncCommand struct {
	UnixMs uint64
}

// decodeWorldClockSyncCommand reads what Encode wrote.
func decodeWorldClockSyncCommand(
	reader *binary.Reader, _ codec.Version,
) (WorldClockSyncCommand, error) {
	return WorldClockSyncCommand{UnixMs: reader.Uvarint()}, reader.Err()
}

func (WorldClockSyncCommand) ID() sim.CommandID { return WorldClockSyncCommandID }

func (command WorldClockSyncCommand) Translate() []sim.Action[*worldstate.State] {
	return []sim.Action[*worldstate.State]{action.WorldClockSyncAction{UnixMs: command.UnixMs}}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command WorldClockSyncCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(command.UnixMs)
	return nil
}
