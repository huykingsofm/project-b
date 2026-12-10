package eventlog

import (
	"maps"
	"slices"
	"sort"
	"sync"

	"github.com/huykingsofm/project-b/platform/sim"
)

// MemLog keeps the records in memory.
type MemLog struct {
	mu      sync.Mutex
	Records []Record
}

// Append keeps a record.
func (memLog *MemLog) Append(stateID sim.StateID, t uint64, body Body) {
	memLog.add(Record{Engine: stateID, Tick: t, Body: body})
}

// EndTick does nothing: a MemLog has already kept every record.
func (memLog *MemLog) EndTick(sim.StateID, uint64) {}

// Safe says every tick is: a MemLog is for tests, which have no crash to lose a tick to.
func (memLog *MemLog) Safe(sim.StateID) uint64 { return ^uint64(0) }

// ByEngine groups the records that the log keeps by engine, each in the order it was kept. The
// slices are copies of what the log holds now.
func (memLog *MemLog) ByEngine() MemoryLogs {
	memLog.mu.Lock()
	defer memLog.mu.Unlock()
	out := MemoryLogs{}
	for _, r := range memLog.Records {
		out[r.Engine] = append(out[r.Engine], r)
	}
	return out
}

// Engines returns the engines that have records, in the order of their IDs.
func (memLog *MemLog) Engines() []sim.StateID { return memLog.ByEngine().Engines() }

// Last returns the highest tick of a record of the engine.
func (memLog *MemLog) Last(engine sim.StateID) (uint64, error) {
	return memLog.ByEngine().Last(engine)
}

// Open returns a source of the records of the engine from the tick from, so that a replay can read
// what a MemLog kept.
func (memLog *MemLog) Open(engine sim.StateID, from uint64) (Source, error) {
	return memLog.ByEngine().Open(engine, from)
}

func (memLog *MemLog) add(record Record) {
	memLog.mu.Lock()
	memLog.Records = append(memLog.Records, record)
	memLog.mu.Unlock()
}

// MemoryLogs holds the records of each engine in memory, each in the order of its ticks.
type MemoryLogs map[sim.StateID][]Record

// Engines returns the engines that have records, in the order of their IDs.
func (memoryLogs MemoryLogs) Engines() []sim.StateID { return slices.Sorted(maps.Keys(memoryLogs)) }

// Last returns the highest tick of a record of the engine.
func (memoryLogs MemoryLogs) Last(engine sim.StateID) (uint64, error) {
	last := uint64(0)
	for _, r := range memoryLogs[engine] {
		last = max(last, r.Tick)
	}
	return last, nil
}

// Open returns a source of the records of the engine from the tick from.
func (memoryLogs MemoryLogs) Open(engine sim.StateID, from uint64) (Source, error) {
	records := memoryLogs[engine]
	i := sort.Search(len(records), func(i int) bool { return records[i].Tick >= from })
	return &memorySource{records: records[i:]}, nil
}

// memorySource is the Source of the records of one engine that are held in memory.
type memorySource struct {
	records []Record
	next    int
	current Record
}

func (memorySource *memorySource) Next() bool {
	if memorySource.next >= len(memorySource.records) {
		return false
	}
	memorySource.current = memorySource.records[memorySource.next]
	memorySource.next++
	return true
}

func (memorySource *memorySource) Record() Record { return memorySource.current }

func (memorySource *memorySource) Err() error { return nil }

func (memorySource *memorySource) Close() error { return nil }
