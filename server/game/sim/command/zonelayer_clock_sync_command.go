package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerClockSyncCommand tells the engine the real time now, in milliseconds since 1970.
type ZoneLayerClockSyncCommand struct {
	UnixMs uint64
}

// decodeZoneLayerClockSyncCommand reads what Encode wrote.
func decodeZoneLayerClockSyncCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerClockSyncCommand, error) {
	return ZoneLayerClockSyncCommand{UnixMs: reader.Uvarint()}, reader.Err()
}

func (ZoneLayerClockSyncCommand) ID() sim.CommandID { return ZoneLayerClockSyncCommandID }

func (command ZoneLayerClockSyncCommand) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerClockSyncAction{UnixMs: command.UnixMs},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerClockSyncCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(command.UnixMs)
	return nil
}
