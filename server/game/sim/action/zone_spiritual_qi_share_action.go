package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneSpiritualQiShareAction is what a zone does every Every ticks: it makes the spiritual qi of
// the period, up to its capacity, shares what it holds among the zonelayers that asked for it since
// the last time, and sets itself again. Each zonelayer is told what it is given
// (ZoneLayerSpiritualQiGrantShareAction); a grant that is lost is lost, and the pool makes more.
type ZoneSpiritualQiShareAction struct {
	Every uint64
}

// decodeZoneSpiritualQiShareAction reads what Encode wrote.
func decodeZoneSpiritualQiShareAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneSpiritualQiShareAction, error) {
	action := ZoneSpiritualQiShareAction{Every: reader.Uvarint()}
	return action, reader.Err()
}

func (action ZoneSpiritualQiShareAction) ID() sim.ActionID { return ZoneSpiritualQiShareActionID }

func (action ZoneSpiritualQiShareAction) Priority() int16 { return PrioritySystem }

func (action ZoneSpiritualQiShareAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneSpiritualQiShareAction) Clone() sim.Action[*zonestate.State] { return action }

// Apply makes the qi, shares it, and sets the action again.
func (action ZoneSpiritualQiShareAction) Apply(
	context *sim.Context, zoneState *zonestate.State,
	registry *sim.ActionRegistry[*zonestate.State], _ *sim.Plan[*zonestate.State],
) {
	zoneState.MakeSpiritualQi(uint64(state.LengthMs(zoneState.TickMs())) * action.Every)
	for _, grant := range zoneState.ShareSpiritualQi() {
		registry.Send(
			grant.ZoneLayerID, onfail.Drop{},
			ZoneLayerSpiritualQiGrantShareAction{Amount: grant.Amount},
		)
	}
	if action.Every > 0 {
		registry.ToSelfAt(context.Tick+action.Every, action)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneSpiritualQiShareAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.Every)
}
