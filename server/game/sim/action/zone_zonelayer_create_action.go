package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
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
	reader *binary.Reader, version codec.Version,
) (ZoneZoneLayerCreateAction, error) {
	action := ZoneZoneLayerCreateAction{Capacity: reader.Int[int32](), RegenEvery: reader.Uvarint()}
	return action, reader.Err()
}

func (action ZoneZoneLayerCreateAction) ID() sim.ActionID { return ZoneZoneLayerCreateActionID }

func (action ZoneZoneLayerCreateAction) Priority() int16 { return PriorityResolve }

func (action ZoneZoneLayerCreateAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneZoneLayerCreateAction) Clone() sim.Action[*zonestate.State] { return action }

// Apply asks for the zonelayer, which puts the static entities of the zone on its map and asks for
// its spawners at its first tick, asks its zone for spiritual qi every period from its first tick
// (ZoneLayerSpiritualQiDemandSendAction), and heals at its first tick and every RegenEvery ticks
// after (the action sets itself again).
func (action ZoneZoneLayerCreateAction) Apply(
	context *sim.Context, zoneState *zonestate.State,
	registry *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	start := []sim.Action[*zonelayerstate.State]{
		ZoneLayerPopulateAction{}, ZoneLayerSpawnersRequestAction{},
		ZoneLayerSpiritualQiDemandSendAction{
			Every: spiritualQiPeriodTicks(registry.Config(), zoneState.TickMs()),
		},
	}
	if action.RegenEvery > 0 {
		start = append(start, ZoneLayerCharacterRegenAction{Every: action.RegenEvery})
	}
	registry.RequestCreateEngine(
		zonestate.ZoneLayerTag(action.Capacity),
		zonelayerstate.NewState(
			context.Self, zoneState.WorldID(),
		).WithTickMs(zoneState.TickMs()).WithClock(state.Clock{
			UnixMs: zoneState.UnixMsAt(context.Tick),
		}), start...,
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneZoneLayerCreateAction) Encode(writer *binary.Writer) {
	writer.Varint(int64(action.Capacity))
	writer.Uvarint(action.RegenEvery)
}
