// Package clockgamecluster tells the engines of the cluster of the game the real time: an engine
// has no clock of its own, and works out the time that a client is told from the one it was sent.
package clockgamecluster

import (
	"context"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/logging"
)

// ClockSyncer sends every world, zone, zonelayer and hidden engine of a cluster the real time, as a
// command, so that the time is in the event log and a replay reads the same one. An engine that is
// made between two syncs takes the clock of the engine that asked for it.
type ClockSyncer struct {
	cluster *cluster.Cluster
	now     func() time.Time
}

// NewClockSyncer makes a syncer of the cluster that reads the real time from now.
func NewClockSyncer(c *cluster.Cluster, now func() time.Time) *ClockSyncer {
	return &ClockSyncer{cluster: c, now: now}
}

// SyncAll sends each engine the time now. It reports how many engines did not take it: their queue
// of commands was full, and they are sent it again at the next sync.
func (syncer *ClockSyncer) SyncAll() int {
	unixMs := uint64(max(syncer.now().UnixMilli(), 0))
	missed := 0
	for _, engine := range syncer.cluster.AllOfType[*worldstate.State]() {
		if !engine.SendCommand(command.WorldClockSyncCommand{UnixMs: unixMs}) {
			missed++
		}
	}
	for _, engine := range syncer.cluster.AllOfType[*zonestate.State]() {
		if !engine.SendCommand(command.ZoneClockSyncCommand{UnixMs: unixMs}) {
			missed++
		}
	}
	for _, engine := range syncer.cluster.AllOfType[*zonelayerstate.State]() {
		if !engine.SendCommand(command.ZoneLayerClockSyncCommand{UnixMs: unixMs}) {
			missed++
		}
	}
	for _, engine := range syncer.cluster.AllOfType[*hiddenstate.State]() {
		if !engine.SendCommand(command.HiddenClockSyncCommand{UnixMs: unixMs}) {
			missed++
		}
	}
	return missed
}

// Run syncs at once, when the server starts or starts again, and then at each period, until the
// context ends.
func (syncer *ClockSyncer) Run(ctx context.Context, period time.Duration) {
	syncer.syncAndLog()
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			syncer.syncAndLog()
		}
	}
}

func (syncer *ClockSyncer) syncAndLog() {
	if missed := syncer.SyncAll(); missed > 0 {
		logging.Warn("clock: engines did not take the real time", "engines", missed)
	}
}
