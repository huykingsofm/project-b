package sample_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game"
	"github.com/huykingsofm/project-b/server/game/sample"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

func TestTheSampleWorldHasTwoZonesThreeZonelayersAndAnExitEachWay(t *testing.T) {
	codecs, engines, err := game.NewCodecsAndEngines()
	if err != nil {
		t.Fatal(err)
	}
	options := engine.Options{Seed: 1, QueueSize: 256, Codecs: codecs, Engines: engines}
	orchestrator, err := cluster.NewOrchestrator(t.TempDir(), config.NewStore())
	if err != nil {
		t.Fatal(err)
	}
	c, err := cluster.NewCluster(engine.NewEnvironment(options), orchestrator, nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := sample.Make(c); err != nil {
		t.Fatal(err)
	}

	world, ok := c.FindOfType[*worldstate.State](sample.WorldID)
	if !ok || len(world.State().ZoneIDs()) != 2 || len(world.State().ZoneLayerIDs()) != 3 {
		t.Fatalf("the world is %v, %v; want 2 zones and 3 zonelayers", world, ok)
	}
	for zoneID, wantLayers := range map[sim.StateID]int{sample.Zone1: 2, sample.Zone2: 1} {
		zone, _ := c.FindOfType[*zonestate.State](zoneID)
		if got := zone.State().ZoneLayerCount(); got != wantLayers {
			t.Fatalf("the zone %v has %d zonelayers, want %d", zoneID, got, wantLayers)
		}
		if got := zone.State().ExitEntityCount(); got != 1 {
			t.Fatalf("the zone %v has %d exits, want 1", zoneID, got)
		}
	}
	if got := len(c.AllOfType[*zonelayerstate.State]()); got != 3 {
		t.Fatalf("%d zonelayers run, want 3", got)
	}
}
