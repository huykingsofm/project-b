package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneZoneLayerCreateCommand asks a zone to have a zonelayer made.
type ZoneZoneLayerCreateCommand struct {
	Capacity   int32
	RegenEvery uint64 // in ticks of the zone
}

// decodeZoneZoneLayerCreateCommand reads what Encode wrote.
func decodeZoneZoneLayerCreateCommand(
	reader *binary.Reader, version codec.Version,
) (ZoneZoneLayerCreateCommand, error) {
	command := ZoneZoneLayerCreateCommand{
		Capacity: reader.Int[int32](), RegenEvery: reader.Uvarint(),
	}
	return command, reader.Err()
}

func (ZoneZoneLayerCreateCommand) ID() sim.CommandID { return ZoneZoneLayerCreateCommandID }

func (command ZoneZoneLayerCreateCommand) Translate() []sim.Action[*zonestate.State] {
	return []sim.Action[*zonestate.State]{action.ZoneZoneLayerCreateAction(command)}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneZoneLayerCreateCommand) Encode(writer *binary.Writer) error {
	writer.Varint(int64(command.Capacity))
	writer.Uvarint(command.RegenEvery)
	return nil
}
