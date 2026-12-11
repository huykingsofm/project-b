package action_test

import (
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// saidAt says a line of the kind as the character 1 at the tick, and tells how many lines were
// told.
func saidAt(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64, kind state.BubbleKind,
) int {
	action.ZoneLayerCharacterSayAction{CharacterID: 1, Kind: kind, Variant: 3}.Apply(
		&sim.Context{Tick: tick, Rand: rand.New(rand.NewPCG(1, 2))},
		zoneLayerState, registry, sim.NewPlan[*zonelayerstate.State](),
	)
	told := 0
	for _, raised := range zoneLayerState.TakeEvents() {
		if _, isLine := raised.(zonelayerevent.CharacterSaid); isLine {
			told++
		}
	}
	return told
}

func TestACharacterSaysAgainOnlyAfterTheIntervalOfTheConfiguration(t *testing.T) {
	// 50 ms a tick and 1,500 ms in the test configuration: 30 ticks
	zoneLayerState, registry, _ := aBreakthroughWorld(
		t, map[string]string{"player.say.min_interval_milliseconds": "1500"},
		state.CharacterProgress{},
	)
	registry.Begin(100)

	first := saidAt(zoneLayerState, registry, 100, state.BubbleIdle)
	tooSoon := saidAt(zoneLayerState, registry, 129, state.BubbleIdle)
	later := saidAt(zoneLayerState, registry, 130, state.BubbleIdle)
	noKind := saidAt(zoneLayerState, registry, 500, 0)

	if first != 1 || tooSoon != 0 || later != 1 || noKind != 0 {
		t.Fatalf("lines told: %d %d %d %d, want 1 0 1 0", first, tooSoon, later, noKind)
	}
}
