package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerClockSyncAction sets the clock of the zonelayer: at the tick it runs in, it is UnixMs
// milliseconds since 1970. What is outside the game sends it (a command) when the server starts,
// when it starts again, and every hour; the times that a client is told are worked out from it
// (R9).
type ZoneLayerClockSyncAction struct {
	UnixMs uint64
}

// decodeZoneLayerClockSyncAction reads what Encode wrote.
func decodeZoneLayerClockSyncAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerClockSyncAction, error) {
	return ZoneLayerClockSyncAction{UnixMs: reader.Uvarint()}, reader.Err()
}

func (action ZoneLayerClockSyncAction) ID() sim.ActionID { return ZoneLayerClockSyncActionID }

func (action ZoneLayerClockSyncAction) Priority() int16 { return PrioritySystem }

// Actor is nil: what is outside the game does it.
func (action ZoneLayerClockSyncAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerClockSyncAction) Clone() sim.Action[*zonelayerstate.State] { return action }

// Apply sets the clock.
func (action ZoneLayerClockSyncAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.SyncClock(action.UnixMs)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerClockSyncAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.UnixMs)
}
