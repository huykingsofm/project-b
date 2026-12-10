package testkit

import (
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/sim"
)

var ClusterEngines = []sim.StateID{World, Zone1, Zone2, Layer1, Layer2, Layer3}

// NewTeeWorld is NewWorld with a event log that writes the records both in memory and to files.
func NewTeeWorld(
	t *testing.T, dir string,
) (*Cluster, *eventlog.MemLog, *eventlog.FileLog) {
	t.Helper()
	mem := &eventlog.MemLog{}
	file := eventlog.NewFileLog(
		dir, eventlog.FileLogOptions{
			Seed: 7, SegmentBytes: 2048, SyncEvery: time.Hour, BacklogWarnAt: 8,
		},
	)
	o := Options(t, 7)
	o.EventLog = teeLog{mem, file}
	return NewCluster(t, o, 10), mem, file
}

// teeLog gives every record to two event logs.
type teeLog struct{ a, b eventlog.Log }

func (teeLog teeLog) Append(stateID sim.StateID, tick uint64, body eventlog.Body) {
	teeLog.a.Append(stateID, tick, body)
	teeLog.b.Append(stateID, tick, body)
}

// Dir is the directory of the second log, which writes files: the orchestrator of the cluster
// stores its file there.
func (teeLog teeLog) Dir() string {
	if directory, ok := teeLog.b.(interface{ Dir() string }); ok {
		return directory.Dir()
	}
	return ""
}

// Safe is the tick that both logs say is safe.
func (teeLog teeLog) Safe(stateID sim.StateID) uint64 {
	return min(teeLog.a.Safe(stateID), teeLog.b.Safe(stateID))
}

func (teeLog teeLog) EndTick(stateID sim.StateID, tick uint64) {
	teeLog.a.EndTick(stateID, tick)
	teeLog.b.EndTick(stateID, tick)
}
