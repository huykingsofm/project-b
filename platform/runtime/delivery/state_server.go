package delivery

import (
	"context"
	"sync"
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/logging"
)

// stateJob is a request for a state that waits for the published copy it needs.
type stateJob[V any] struct {
	connection *Connection
	engine     sim.StateID
	generation uint64
	minTick    uint64
	viewer     V
	deadline   time.Time
	// emitted is the latest tick of the engine that the hub had seen when the request came
	emitted uint64
	warned  bool
}

// stateServer answers the requests for a state, in rounds, off the goroutine of the hub: it waits
// until the published copy of the engine has reached the tick that was asked, and makes a bounded
// number of states in a round, so that a crowd that enters together does not stop the server.
type stateServer[V any] struct {
	hub *Hub[V]

	mu   sync.Mutex
	jobs []stateJob[V]
}

func newStateServer[V any](hub *Hub[V]) *stateServer[V] { return &stateServer[V]{hub: hub} }

func (stateServer *stateServer[V]) add(job stateJob[V]) {
	stateServer.mu.Lock()
	stateServer.jobs = append(stateServer.jobs, job)
	stateServer.mu.Unlock()
}

func (stateServer *stateServer[V]) run(ctx context.Context) {
	ticker := time.NewTicker(stateServer.hub.config.StateEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			stateServer.round(time.Now())
		}
	}
}

func (stateServer *stateServer[V]) round(now time.Time) {
	stateServer.mu.Lock()
	jobs := stateServer.jobs
	stateServer.jobs = nil
	stateServer.mu.Unlock()

	var waiting []stateJob[V]
	builds := 0
	for _, job := range jobs {
		if job.connection.isClosed() {
			continue
		}
		published := stateServer.hub.config.LatestCopySource.LatestCopy(job.engine)
		switch {
		case published == nil || published.Tick() < job.minTick:
			if now.After(job.deadline) {
				logging.Warn(
					"a state was not ready in time", "connection", job.connection.id,
					"engine", job.engine, "tick", job.minTick,
				)
				stateServer.hub.give(job.connection, StateRefusedFrame{
					Engine: job.engine, Generation: job.generation, Reason: ErrStateTimedOut,
				})
				continue
			}
			stateServer.warnWhenCopyIsBehind(&job, published)
			waiting = append(waiting, job)
		case builds >= stateServer.hub.config.StateBuildsPerRound:
			waiting = append(waiting, job)
		default:
			builds++
			view, err := stateServer.hub.config.Views.BuildState(job.engine, published, job.viewer)
			if err != nil {
				logging.Warn(
					"a state could not be made", "connection", job.connection.id,
					"engine", job.engine, "err", err,
				)
				stateServer.hub.give(job.connection, StateRefusedFrame{
					Engine: job.engine, Generation: job.generation, Reason: ErrStateNotMade,
				})
				continue
			}
			stateServer.hub.give(job.connection, StateReadyFrame{
				Engine: job.engine, Generation: job.generation, Tick: published.Tick(), View: view,
			})
		}
	}
	if len(waiting) > 0 {
		stateServer.mu.Lock()
		stateServer.jobs = append(waiting, stateServer.jobs...)
		stateServer.mu.Unlock()
	}
}

func (stateServer *stateServer[V]) warnWhenCopyIsBehind(job *stateJob[V], published sim.State) {
	var tick uint64
	if published != nil {
		tick = published.Tick()
	}
	if !job.warned && job.emitted > tick+stateServer.hub.config.CopyLagWarnTicks {
		job.warned = true
		logging.Warn(
			"the published copy is behind the engine", "engine", job.engine, "copy", tick,
			"emitted", job.emitted,
		)
	}
}
