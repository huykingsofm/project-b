package world_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
)

func TestTheWorldListsTheZoneThatTheClusterAnswersWithAndNoOther(t *testing.T) {
	worldState := world.NewState()
	zone := sim.NewStateID(state.ZoneType, 3)
	layer := sim.NewStateID(state.ZoneLayerType, 8)
	answer := func(tag byte, engine sim.StateID, failure string) {
		worldState.HandleDirective(nil, nil, sim.DirectiveResponse{
			ID: 1, Kind: sim.DirectiveCreateEngine, Tag: []byte{tag}, Engine: engine,
			Failure: failure,
		})
	}
	answer(world.TagZone, zone, "")
	if got := worldState.ZoneIDs(); len(got) != 1 || got[0] != zone {
		t.Fatalf("the world lists the zones %v, want %v", got, zone)
	}
	// an engine that was not made is not listed, and nor is the answer to something else
	answer(world.TagZone, sim.NewStateID(state.ZoneType, 4), "full")
	worldState.HandleDirective(nil, nil, sim.DirectiveResponse{
		Kind: sim.DirectiveRetireEngine, Tag: []byte{world.TagZone}, Engine: layer,
	})
	worldState.HandleDirective(nil, nil, sim.DirectiveResponse{Kind: sim.DirectiveCreateEngine})
	if len(worldState.ZoneIDs()) != 1 {
		t.Fatalf("the world lists %v", worldState.ZoneIDs())
	}
}
