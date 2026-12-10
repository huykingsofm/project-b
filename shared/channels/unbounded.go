package channels

import (
	"context"
	"sync"
	"time"
)

// Unbounded is a queue with no limit, in the order the values were sent: a sender never waits and a
// value that was sent is there to be taken at once. It is for a flow that must not be dropped and
// whose rate is not known; how long it is, is for the caller to watch (Backlog, WarnAbove). It is
// filled by any number of goroutines and taken by one.
type Unbounded[T any] struct {
	wake chan struct{}

	mu     sync.Mutex
	list   []T
	spare  []T
	closed bool

	// the watch of the length of the list, set once before the queue is used
	warnLimit int
	warnEvery time.Duration
	warn      func(backlog int)
	lastWarn  time.Time
}

// NewUnbounded makes an empty queue.
func NewUnbounded[T any]() *Unbounded[T] {
	return &Unbounded[T]{wake: make(chan struct{}, 1)}
}

// WarnAbove makes the queue call warn with its length when a value is sent that makes it longer
// than limit, and at most once in every period. It is called before the queue is used, and warn
// must not wait.
func (unbounded *Unbounded[T]) WarnAbove(limit int, every time.Duration, warn func(backlog int)) {
	unbounded.warnLimit, unbounded.warnEvery, unbounded.warn = limit, every, warn
}

// Send puts the value in the queue and returns true. It returns false, and keeps nothing, once the
// queue is closed.
func (unbounded *Unbounded[T]) Send(value T) bool {
	unbounded.mu.Lock()
	if unbounded.closed {
		unbounded.mu.Unlock()
		return false
	}
	unbounded.list = append(unbounded.list, value)
	backlog, warn := len(unbounded.list), unbounded.shouldWarn(len(unbounded.list))
	unbounded.mu.Unlock()
	select {
	case unbounded.wake <- struct{}{}:
	default:
	}
	if warn {
		unbounded.warn(backlog)
	}
	return true
}

// TakeNow takes what is in the queue now, in order, and does not wait: it is empty when there is
// nothing.
func (unbounded *Unbounded[T]) TakeNow() []T {
	unbounded.mu.Lock()
	defer unbounded.mu.Unlock()
	batch := unbounded.list
	unbounded.list, unbounded.spare = unbounded.spare, nil
	return batch
}

// Recycle gives back a batch that Take or TakeNow returned and that the caller is done with, so
// that the queue fills it again and a queue that is taken at a steady rate allocates nothing. The
// caller does not use the batch after.
func (unbounded *Unbounded[T]) Recycle(batch []T) {
	clear(batch)
	unbounded.mu.Lock()
	defer unbounded.mu.Unlock()
	if cap(batch) > cap(unbounded.spare) {
		unbounded.spare = batch[:0]
	}
}

// Take waits until there is something in the queue and takes all of it, in order. It returns false
// when the context ends, or when the queue is closed and empty.
func (unbounded *Unbounded[T]) Take(ctx context.Context) ([]T, bool) {
	for {
		unbounded.mu.Lock()
		batch, closed := unbounded.list, unbounded.closed
		unbounded.list, unbounded.spare = unbounded.spare, nil
		unbounded.mu.Unlock()
		if len(batch) > 0 {
			return batch, true
		}
		if closed {
			return nil, false
		}
		select {
		case <-unbounded.wake:
		case <-ctx.Done():
			return nil, false
		}
	}
}

// Ready is a channel that gets a value when something was sent or the queue was closed, for a
// goroutine that waits for the queue and for something else at once: when it gets one it takes
// (TakeNow) and looks at Closed. A value that is there when the goroutine takes is taken, and the
// channel may hold a value for what was already taken, so TakeNow can return nothing.
func (unbounded *Unbounded[T]) Ready() <-chan struct{} { return unbounded.wake }

// Closed says whether Close was called.
func (unbounded *Unbounded[T]) Closed() bool {
	unbounded.mu.Lock()
	defer unbounded.mu.Unlock()
	return unbounded.closed
}

// Backlog is how many values wait in the queue.
func (unbounded *Unbounded[T]) Backlog() int {
	unbounded.mu.Lock()
	defer unbounded.mu.Unlock()
	return len(unbounded.list)
}

// Close ends the queue: what was sent stays to be taken, and a later Send returns false. A Take
// that waits returns.
func (unbounded *Unbounded[T]) Close() {
	unbounded.mu.Lock()
	unbounded.closed = true
	unbounded.mu.Unlock()
	select {
	case unbounded.wake <- struct{}{}:
	default:
	}
}

// shouldWarn says whether this send is to be warned of, and starts the period. The caller holds mu.
func (unbounded *Unbounded[T]) shouldWarn(backlog int) bool {
	if unbounded.warn == nil || backlog <= unbounded.warnLimit {
		return false
	}
	now := time.Now()
	if now.Sub(unbounded.lastWarn) < unbounded.warnEvery {
		return false
	}
	unbounded.lastWarn = now
	return true
}
