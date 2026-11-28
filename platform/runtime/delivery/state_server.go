package delivery

import (
	"context"
	"fmt"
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

func (s *stateServer[V]) add(job stateJob[V]) {
	s.mu.Lock()
	s.jobs = append(s.jobs, job)
	s.mu.Unlock()
}

func (s *stateServer[V]) run(ctx context.Context) {
	ticker := time.NewTicker(s.hub.config.StateEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.round(time.Now())
		}
	}
}

func (s *stateServer[V]) round(now time.Time) {
	s.mu.Lock()
	jobs := s.jobs
	s.jobs = nil
	s.mu.Unlock()

	var waiting []stateJob[V]
	builds := 0
	for _, job := range jobs {
		if job.connection.isClosed() {
			continue
		}
		published := s.hub.config.Copies.Copy(0, 0, job.engine)
		switch {
		case published == nil || published.Tick() < job.minTick:
			if now.After(job.deadline) {
				logging.Warn(
					"a state was not ready in time", "connection", job.connection.id,
					"engine", job.engine, "tick", job.minTick,
				)
				s.deliver(job.connection, StateRefused{
					Engine: job.engine, Generation: job.generation, Reason: ErrStateTimedOut,
				})
				continue
			}
			s.warnWhenCopyIsBehind(&job, published)
			waiting = append(waiting, job)
		case builds >= s.hub.config.StateBuildsPerRound:
			waiting = append(waiting, job)
		default:
			builds++
			view, err := s.hub.config.Views.BuildState(job.engine, published, job.viewer)
			if err != nil {
				logging.Warn(
					"a state could not be made", "connection", job.connection.id,
					"engine", job.engine, "err", err,
				)
				s.deliver(job.connection, StateRefused{
					Engine: job.engine, Generation: job.generation,
					Reason: fmt.Errorf("the state of the engine %d: %w", job.engine, err),
				})
				continue
			}
			s.deliver(job.connection, StateReady{
				Engine: job.engine, Generation: job.generation, Tick: published.Tick(), View: view,
			})
		}
	}
	if len(waiting) > 0 {
		s.mu.Lock()
		s.jobs = append(waiting, s.jobs...)
		s.mu.Unlock()
	}
}

func (s *stateServer[V]) warnWhenCopyIsBehind(job *stateJob[V], published sim.State) {
	var tick uint64
	if published != nil {
		tick = published.Tick()
	}
	if !job.warned && job.emitted > tick+s.hub.config.CopyLagWarnTicks {
		job.warned = true
		logging.Warn(
			"the published copy is behind the engine", "engine", job.engine, "copy", tick,
			"emitted", job.emitted,
		)
	}
}

func (s *stateServer[V]) deliver(c *Connection, d Delivery) {
	if !c.push(d) {
		s.hub.inbox.Send(func() { s.hub.closeConnection(c, ErrQueueFull) })
	}
}
