package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneSpawnersSendAction sends a zonelayer the spawners that the zone has
// (ZoneLayerSpawnerAddAction) once the zone lists it, which is when the cluster has answered the
// request for it: a spawner that the zone gets from then on is sent to the zonelayer as it comes
// (ZoneSpawnerAddAction), so every pair of a zonelayer and a spawner is told at least once, and a
// zonelayer takes one once.
type ZoneSpawnersSendAction struct {
	ZoneLayerID sim.StateID
}

// decodeZoneSpawnersSendAction reads what Encode wrote.
func decodeZoneSpawnersSendAction(
	r *binary.Reader, version codec.Version,
) (ZoneSpawnersSendAction, error) {
	a := ZoneSpawnersSendAction{ZoneLayerID: r.Uint[sim.StateID]()}
	return a, r.Err()
}

func (a ZoneSpawnersSendAction) ID() sim.ActionID { return ZoneSpawnersSendActionID }

func (a ZoneSpawnersSendAction) Priority() int16 { return PriorityResolve }

func (a ZoneSpawnersSendAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a ZoneSpawnersSendAction) Clone() sim.Action[*zonestate.State] { return a }

// Apply sends the spawners, or waits for the next tick when the zone does not list the zonelayer
// yet.
func (a ZoneSpawnersSendAction) Apply(
	_ *sim.Context, s *zonestate.State, r *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	if !s.HasZoneLayer(a.ZoneLayerID) {
		r.ToSelf(a)
		return
	}
	for spawner := range s.SpawnerEntities() {
		r.Send(a.ZoneLayerID, onfail.Retry{}, ZoneLayerSpawnerAddAction{Spawner: spawner})
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneSpawnersSendAction) Encode(w *binary.Writer) { w.Uvarint(uint64(a.ZoneLayerID)) }
