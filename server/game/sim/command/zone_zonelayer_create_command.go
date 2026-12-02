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
	r *binary.Reader, version codec.Version,
) (ZoneZoneLayerCreateCommand, error) {
	c := ZoneZoneLayerCreateCommand{Capacity: r.Int[int32](), RegenEvery: r.Uvarint()}
	return c, r.Err()
}

func (ZoneZoneLayerCreateCommand) ID() sim.CommandID { return ZoneZoneLayerCreateCommandID }

func (c ZoneZoneLayerCreateCommand) Translate() []sim.Action[*zonestate.State] {
	return []sim.Action[*zonestate.State]{action.ZoneZoneLayerCreateAction(c)}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (c ZoneZoneLayerCreateCommand) Encode(w *binary.Writer) error {
	w.Varint(int64(c.Capacity))
	w.Uvarint(c.RegenEvery)
	return nil
}
