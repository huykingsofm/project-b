package game_test

import (
	"testing"
	"time"

	"github.com/huykingsofm/project-b/server/adapters/clockgamecluster"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

func TestEveryEngineTakesTheRealTimeThatItIsSent(t *testing.T) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	sent := time.UnixMilli(1_800_000_000_000)
	syncer := clockgamecluster.NewClockSyncer(c.Cluster, func() time.Time { return sent })

	if missed := syncer.SyncAll(); missed != 0 {
		t.Fatalf("%d engines did not take the time", missed)
	}
	testkit.Steps(t, c, 1)

	world, zone := c.World.State(), c.Zone(testkit.Zone1).State()
	layer := c.ZoneLayer(testkit.Layer1).State()
	for name, unixMs := range map[string]uint64{
		"world": world.UnixMsAt(world.Tick()), "zone": zone.UnixMsAt(zone.Tick()),
		"zonelayer": layer.UnixMsAt(layer.Tick()),
	} {
		if unixMs < 1_800_000_000_000 || unixMs > 1_800_000_010_000 {
			t.Errorf("the %s is at %d, want the time sent and a tick or so", name, unixMs)
		}
	}
}
