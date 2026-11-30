package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerPopulateAction puts on the map of the zonelayer the static entities that its zone starts
// with, each with an ID of its own, and builds the cells that they block. It is set when the
// zonelayer is made, for its first tick, and tries again on the next when the zone is not there to
// read yet.
type ZoneLayerPopulateAction struct{}

// decodeZoneLayerPopulateAction reads what Encode wrote: nothing.
func decodeZoneLayerPopulateAction(
	_ *binary.Reader, _ codec.Version,
) (ZoneLayerPopulateAction, error) {
	return ZoneLayerPopulateAction{}, nil
}

func (a ZoneLayerPopulateAction) ID() sim.ActionID { return ZoneLayerPopulateActionID }

func (a ZoneLayerPopulateAction) Priority() int16 { return PriorityResolve }

func (a ZoneLayerPopulateAction) Actor() any { return nil }

// Clone returns the action itself: it holds nothing.
func (a ZoneLayerPopulateAction) Clone() sim.Action[*zonelayerstate.State] { return a }

// Apply adds the static entities of the zone.
func (a ZoneLayerPopulateAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if s.OccupancyReady() {
		return
	}
	zone, err := r.Get[zonestate.ReadOnlyZoneState](s.ZoneID())
	if err != nil {
		r.ToSelf(a)
		return
	}
	s.PrepareOccupancy(zone.TileMap().WidthCells(), zone.TileMap().HeightCells())
	for _, spec := range zone.Statics() {
		s.AddStaticEntity(spec.TypeID, spec.Origin, spec.Width, spec.Height, spec.Collision)
	}
}

// Encode writes nothing: the action has no fields.
func (a ZoneLayerPopulateAction) Encode(_ *binary.Writer) {}
