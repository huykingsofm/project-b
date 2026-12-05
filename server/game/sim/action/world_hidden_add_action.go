package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldHiddenAddAction asks the cluster for the hidden engine of the world, which holds the
// characters that no connection holds, ticking at hidden.tick_milliseconds. The world keeps it
// when the cluster answers (worldstate.State.HandleDirective), not here (R12). A world that has
// one already asks for none.
type WorldHiddenAddAction struct{}

// decodeWorldHiddenAddAction reads what Encode wrote: nothing.
func decodeWorldHiddenAddAction(
	reader *binary.Reader, _ codec.Version,
) (WorldHiddenAddAction, error) {
	return WorldHiddenAddAction{}, reader.Err()
}

func (action WorldHiddenAddAction) ID() sim.ActionID { return WorldHiddenAddActionID }

func (action WorldHiddenAddAction) Priority() int16 { return PriorityResolve }

func (action WorldHiddenAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds nothing.
func (action WorldHiddenAddAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply asks for the hidden engine, which is of this world.
func (action WorldHiddenAddAction) Apply(
	context *sim.Context, worldState *worldstate.State,
	registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	if worldState.HiddenID() != 0 {
		return
	}
	hidden := hiddenstate.NewState(context.Self).WithTickMs(
		uint32(hiddenTickMilliseconds.Get(registry.Config())),
	).WithClock(state.Clock{UnixMs: worldState.UnixMsAt(context.Tick)})
	registry.RequestCreateEngine([]byte{worldstate.TagHidden}, hidden)
}

// Encode writes the fields of the action, not its ID: it has none.
func (action WorldHiddenAddAction) Encode(_ *binary.Writer) {}
