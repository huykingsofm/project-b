package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldClockSyncAction sets the clock of the world: at the tick it runs in, it is UnixMs
// milliseconds since 1970. What is outside the game sends it (a command) when the server starts,
// when it starts again, and every hour; the times that a client is told are worked out from it
// (R9).
type WorldClockSyncAction struct {
	UnixMs uint64
}

// decodeWorldClockSyncAction reads what Encode wrote.
func decodeWorldClockSyncAction(
	reader *binary.Reader, _ codec.Version,
) (WorldClockSyncAction, error) {
	return WorldClockSyncAction{UnixMs: reader.Uvarint()}, reader.Err()
}

func (action WorldClockSyncAction) ID() sim.ActionID { return WorldClockSyncActionID }

func (action WorldClockSyncAction) Priority() int16 { return PrioritySystem }

// Actor is nil: what is outside the game does it.
func (action WorldClockSyncAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action WorldClockSyncAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply sets the clock.
func (action WorldClockSyncAction) Apply(
	_ *sim.Context, worldState *worldstate.State, _ *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	worldState.SyncClock(action.UnixMs)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldClockSyncAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.UnixMs)
}
