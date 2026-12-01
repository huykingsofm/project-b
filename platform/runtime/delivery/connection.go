package delivery

import (
	"errors"
	"sync"

	"github.com/huykingsofm/project-b/platform/sim"
)

// ErrQueueFull is the reason of a connection that is closed because it did not read what it was
// given: its queue was full.
var ErrQueueFull = errors.New("delivery: the queue of the connection is full")

// ErrHubStopped is the reason of a connection that is closed because the hub stopped.
var ErrHubStopped = errors.New("delivery: the hub has stopped")

// ErrConnectionClosed is the reason of a connection that was closed on request.
var ErrConnectionClosed = errors.New("delivery: the connection is closed")

// ErrReplaced is the reason of a connection that is closed because a newer one took its claims.
var ErrReplaced = errors.New("delivery: a newer connection took the claims of the connection")

// engineLink is what one connection subscribes to in one engine.
type engineLink struct {
	generation uint64
	// channels is the channels of the engine that the connection subscribes to
	channels map[ChannelKey]struct{}
	// requested says that the state of this generation was asked for
	requested bool
}

// Connection is one client of a Hub. The gateway reads Out and writes what it finds there, and
// closes the connection when Done is closed. The Hub is the only one that writes to it.
type Connection struct {
	id   ConnectionID
	out  chan Frame
	done chan struct{}

	mu     sync.Mutex
	err    error
	closed bool

	// owned by the goroutine of the Hub
	links       map[sim.StateID]*engineLink
	generations map[sim.StateID]uint64
	// pending is the blocks that the tick being fanned out holds for the connection
	pending []*Block
}

func newConnection(id ConnectionID, queueSize int) *Connection {
	return &Connection{
		id: id, out: make(chan Frame, queueSize), done: make(chan struct{}),
		links: map[sim.StateID]*engineLink{}, generations: map[sim.StateID]uint64{},
	}
}

// ID is the number of the connection in its Hub.
func (c *Connection) ID() ConnectionID { return c.id }

// Out is what the Hub gives the connection, in order.
func (c *Connection) Out() <-chan Frame { return c.out }

// Done is closed when the connection is closed.
func (c *Connection) Done() <-chan struct{} { return c.done }

// Err is why the connection was closed, and nil while it is open.
func (c *Connection) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// offer gives the connection a frame without waiting. A connection that does not read is closed
// at once with ErrQueueFull, and offer reports true for the one frame that found the queue full;
// a frame offered to a connection that is closed is let go.
func (c *Connection) offer(f Frame) (overflowed bool) {
	if c.isClosed() {
		return false
	}
	select {
	case c.out <- f:
		return false
	default:
		return c.close(ErrQueueFull)
	}
}

func (c *Connection) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// close closes the connection with the reason, once; it returns false when it was closed before.
func (c *Connection) close(reason error) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	c.closed, c.err = true, reason
	close(c.done)
	return true
}
