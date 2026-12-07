package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSpiritualQiDemandSendAction is what a zonelayer does every Every ticks: it tells its
// zone how much spiritual qi its absorbers could take in the period, by their enlightenment (a
// point of it absorbs a whole point a second), and sets itself again. A zonelayer with no absorber
// tells nothing, and a demand that is lost is told again in the next period.
type ZoneLayerSpiritualQiDemandSendAction struct {
	Every uint64
}

// decodeZoneLayerSpiritualQiDemandSendAction reads what Encode wrote.
func decodeZoneLayerSpiritualQiDemandSendAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerSpiritualQiDemandSendAction, error) {
	action := ZoneLayerSpiritualQiDemandSendAction{Every: reader.Uvarint()}
	return action, reader.Err()
}

func (action ZoneLayerSpiritualQiDemandSendAction) ID() sim.ActionID {
	return ZoneLayerSpiritualQiDemandSendActionID
}

func (action ZoneLayerSpiritualQiDemandSendAction) Priority() int16 { return PrioritySystem }

func (action ZoneLayerSpiritualQiDemandSendAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerSpiritualQiDemandSendAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply tells the zone what the absorbers could take, and sets the action again.
func (action ZoneLayerSpiritualQiDemandSendAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	var units uint64
	for _, absorbing := range absorbersOf(zoneLayerState, registry.Config(), context.Tick) {
		units += spiritualQiAbsorbedInPeriod(
			absorbing.enlightenment, action.Every, zoneLayerState.TickMs(),
		)
	}
	if units > 0 {
		registry.Send(
			zoneLayerState.ZoneID(), onfail.Drop{},
			ZoneSpiritualQiDemandRecordAction{ZoneLayerID: context.Self, Units: units},
		)
	}
	if action.Every > 0 {
		registry.ToSelfAt(context.Tick+action.Every, action)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerSpiritualQiDemandSendAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.Every)
}
