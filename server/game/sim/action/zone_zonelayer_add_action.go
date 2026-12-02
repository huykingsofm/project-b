package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneZoneLayerAddAction makes the zone know a zonelayer, with room for Capacity characters, and
// tells it the spawners that the zone has (ZoneLayerSpawnerAddAction): it is the message that the
// zonelayer sends its zone when it starts.
type ZoneZoneLayerAddAction struct {
	ZoneLayerID sim.StateID
	Capacity    int32
}

// decodeZoneZoneLayerAddAction reads what Encode wrote.
func decodeZoneZoneLayerAddAction(
	r *binary.Reader, version codec.Version,
) (ZoneZoneLayerAddAction, error) {
	a := ZoneZoneLayerAddAction{ZoneLayerID: r.Uint[sim.StateID](), Capacity: r.Int[int32]()}
	return a, r.Err()
}

func (a ZoneZoneLayerAddAction) ID() sim.ActionID { return ZoneZoneLayerAddActionID }

func (a ZoneZoneLayerAddAction) Priority() int16 { return PriorityResolve }

func (a ZoneZoneLayerAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a ZoneZoneLayerAddAction) Clone() sim.Action[*zonestate.State] { return a }

// Apply adds the zonelayer and sends it the spawners that the zone has: the ones that the zone gets
// from now on are sent to it as they come (ZoneSpawnerAddAction).
func (a ZoneZoneLayerAddAction) Apply(
	_ *sim.Context, s *zonestate.State, r *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	s.AddZoneLayer(a.ZoneLayerID, a.Capacity)
	for spawner := range s.SpawnerEntities() {
		r.Send(a.ZoneLayerID, onfail.Retry{}, ZoneLayerSpawnerAddAction{Spawner: spawner})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneZoneLayerAddAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.ZoneLayerID))
	w.Varint(int64(a.Capacity))
}
