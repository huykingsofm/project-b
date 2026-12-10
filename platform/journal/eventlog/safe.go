package eventlog

import (
	"sync"

	"github.com/huykingsofm/project-b/platform/sim"
)

// tickDependencies is what an engine depends on at a tick of its own.
type tickDependencies struct {
	sourceTick uint64
	deps       []sim.StateDependency
}

// dependencyList is what the engine of a log depends on, tick by tick, for the ticks that are not
// known to be safe yet. The goroutine of the engine adds to it, and the goroutine that works out
// what is safe reads and takes from it.
type dependencyList struct {
	mu      sync.Mutex
	entries []tickDependencies // in the order of the ticks
}

// Add says what the engine depends on at a tick.
func (dependencyList *dependencyList) Add(tick uint64, deps []sim.StateDependency) {
	dependencyList.mu.Lock()
	dependencyList.entries = append(dependencyList.entries,
		tickDependencies{sourceTick: tick, deps: deps})
	dependencyList.mu.Unlock()
}

// Safe is the last tick of the engine that is safe: at most the durable tick, and before the first
// tick that depends on a tick of another engine that is not safe, as safeOf says of it. A tick all
// of whose dependencies are safe is let go of, since they stay safe.
func (dependencyList *dependencyList) Safe(durable uint64, safeOf func(sim.StateID) uint64) uint64 {
	dependencyList.mu.Lock()
	defer dependencyList.mu.Unlock()
	safe, n := durable, 0
	for n < len(dependencyList.entries) && dependencyList.entries[n].sourceTick <= durable {
		blocked := false
		for _, dep := range dependencyList.entries[n].deps {
			if dep.Tick > safeOf(dep.Source) {
				blocked = true
				break
			}
		}
		if blocked {
			safe = dependencyList.entries[n].sourceTick - 1
			break
		}
		n++
	}
	dependencyList.entries = append(dependencyList.entries[:0], dependencyList.entries[n:]...)
	return safe
}
