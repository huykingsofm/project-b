package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// HiddenClockSyncAction sets the clock of the hidden engine: at the tick it runs in, it is UnixMs
// milliseconds since 1970. What is outside the game sends it (a command) when the server starts,
// when it starts again, and every hour; the real time that passes while a character is hidden is
// worked out from it (R9).
type HiddenClockSyncAction struct {
	UnixMs uint64
}

// decodeHiddenClockSyncAction reads what Encode wrote.
func decodeHiddenClockSyncAction(
	reader *binary.Reader, _ codec.Version,
) (HiddenClockSyncAction, error) {
	return HiddenClockSyncAction{UnixMs: reader.Uvarint()}, reader.Err()
}

func (action HiddenClockSyncAction) ID() sim.ActionID { return HiddenClockSyncActionID }

func (action HiddenClockSyncAction) Priority() int16 { return PrioritySystem }

// Actor is nil: what is outside the game does it.
func (action HiddenClockSyncAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action HiddenClockSyncAction) Clone() sim.Action[*hiddenstate.State] { return action }

// Apply sets the clock.
func (action HiddenClockSyncAction) Apply(
	_ *sim.Context, hiddenState *hiddenstate.State, _ *sim.ActionRegistry[*hiddenstate.State],
	_ *sim.Plan[*hiddenstate.State],
) {
	hiddenState.SyncClock(action.UnixMs)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action HiddenClockSyncAction) Encode(writer *binary.Writer) {
	writer.Uvarint(action.UnixMs)
}
