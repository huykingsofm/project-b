package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerPopulateAction puts on the map of the zonelayer the static entities that its zone starts
// with, each with an ID of its own, and builds the cells that they block; and asks the world for
// each townsfolk of the zone (WorldCharacterCreateAction), at the first point of its way. It is set
// when the
// zonelayer is made, for its first tick, and tries again on the next when the zone is not there to
// read yet.
type ZoneLayerPopulateAction struct{}

// decodeZoneLayerPopulateAction reads what Encode wrote: nothing.
func decodeZoneLayerPopulateAction(
	_ *binary.Reader, _ codec.Version,
) (ZoneLayerPopulateAction, error) {
	return ZoneLayerPopulateAction{}, nil
}

func (action ZoneLayerPopulateAction) ID() sim.ActionID { return ZoneLayerPopulateActionID }

func (action ZoneLayerPopulateAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerPopulateAction) Actor() any { return nil }

// Clone returns the action itself: it holds nothing.
func (action ZoneLayerPopulateAction) Clone() sim.Action[*zonelayerstate.State] { return action }

// Apply adds the static entities of the zone.
func (action ZoneLayerPopulateAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	if zoneLayerState.OccupancyReady() {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		registry.ToSelf(action)
		return
	}
	zoneLayerState.PrepareOccupancy(zone.TileMap().WidthCells(), zone.TileMap().HeightCells())
	for _, spec := range zone.Statics() {
		zoneLayerState.AddStaticEntity(spec)
	}
	for _, townsfolk := range zone.Townsfolk() {
		if len(townsfolk.Way.Points) == 0 {
			continue
		}
		registry.Send(zoneLayerState.WorldID(), onfail.Drop{}, WorldCharacterCreateAction{
			Template: TownsfolkTemplateOf(
				registry.Config(), townsfolk.Name, townsfolk.LookID, townsfolk.Way,
			),
			ZoneLayerID: context.Self, At: townsfolk.Way.Points[0],
		})
	}
}

// Encode writes nothing: the action has no fields.
func (action ZoneLayerPopulateAction) Encode(_ *binary.Writer) {}
