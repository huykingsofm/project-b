package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneZoneLayerCreateAction asks the cluster for a zonelayer of the zone, with room for Capacity
// characters, that heals them every RegenEvery ticks (0: never). It ticks as the zone does. The
// zone lists the zonelayer when the cluster answers (zonestate.State.HandleDirective): the request
// only makes the engine (R12). The zonelayer asks the zone for its spawners when it starts
// (ZoneLayerSpawnersRequestAction).
type ZoneZoneLayerCreateAction struct {
	Capacity   int32
	RegenEvery uint64 // in ticks of the zone
}

// decodeZoneZoneLayerCreateAction reads what Encode wrote.
func decodeZoneZoneLayerCreateAction(
	r *binary.Reader, version codec.Version,
) (ZoneZoneLayerCreateAction, error) {
	a := ZoneZoneLayerCreateAction{Capacity: r.Int[int32](), RegenEvery: r.Uvarint()}
	return a, r.Err()
}

func (a ZoneZoneLayerCreateAction) ID() sim.ActionID { return ZoneZoneLayerCreateActionID }

func (a ZoneZoneLayerCreateAction) Priority() int16 { return PriorityResolve }

func (a ZoneZoneLayerCreateAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (a ZoneZoneLayerCreateAction) Clone() sim.Action[*zonestate.State] { return a }

// Apply asks for the zonelayer, which puts the static entities of the zone on its map and asks for
// its spawners at its first tick, and heals at its first tick and every RegenEvery ticks after
// (the action sets itself again).
func (a ZoneZoneLayerCreateAction) Apply(
	c *sim.Context, s *zonestate.State, r *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	start := []sim.Action[*zonelayerstate.State]{
		ZoneLayerPopulateAction{}, ZoneLayerSpawnersRequestAction{},
	}
	if a.RegenEvery > 0 {
		start = append(start, ZoneLayerCharacterRegenAction{Every: a.RegenEvery})
	}
	r.RequestCreateEngine(
		zonestate.ZoneLayerTag(a.Capacity),
		zonelayerstate.NewState(c.Self, s.WorldID()).WithTickMs(s.TickMs()), start...,
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneZoneLayerCreateAction) Encode(w *binary.Writer) {
	w.Varint(int64(a.Capacity))
	w.Uvarint(a.RegenEvery)
}
