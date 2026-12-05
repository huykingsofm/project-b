package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneClockSyncCommand tells the engine the real time now, in milliseconds since 1970.
type ZoneClockSyncCommand struct {
	UnixMs uint64
}

// decodeZoneClockSyncCommand reads what Encode wrote.
func decodeZoneClockSyncCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneClockSyncCommand, error) {
	return ZoneClockSyncCommand{UnixMs: reader.Uvarint()}, reader.Err()
}

func (ZoneClockSyncCommand) ID() sim.CommandID { return ZoneClockSyncCommandID }

func (command ZoneClockSyncCommand) Translate() []sim.Action[*zonestate.State] {
	return []sim.Action[*zonestate.State]{action.ZoneClockSyncAction{UnixMs: command.UnixMs}}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneClockSyncCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(command.UnixMs)
	return nil
}
