package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneClockSyncAction sets the clock of the zone: at the tick it runs in, it is UnixMs
// milliseconds since 1970. What is outside the game sends it (a command) when the server starts,
// when it starts again, and every hour; the times that a client is told are worked out from it
// (R9).
type ZoneClockSyncAction struct {
	UnixMs uint64
}

// decodeZoneClockSyncAction reads what Encode wrote.
func decodeZoneClockSyncAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneClockSyncAction, error) {
	return ZoneClockSyncAction{UnixMs: reader.Uvarint()}, reader.Err()
}

func (action ZoneClockSyncAction) ID() sim.ActionID { return ZoneClockSyncActionID }

func (action ZoneClockSyncAction) Priority() int16 { return PrioritySystem }

// Actor is nil: what is outside the game does it.
func (action ZoneClockSyncAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneClockSyncAction) Clone() sim.Action[*zonestate.State] { return action }

// Apply sets the clock.
func (action ZoneClockSyncAction) Apply(
	_ *sim.Context, zoneState *zonestate.State, _ *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	zoneState.SyncClock(action.UnixMs)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneClockSyncAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.UnixMs)
}
