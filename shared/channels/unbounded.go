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
func (u *Unbounded[T]) WarnAbove(limit int, every time.Duration, warn func(backlog int)) {
	u.warnLimit, u.warnEvery, u.warn = limit, every, warn
}

// Send puts the value in the queue and returns true. It returns false, and keeps nothing, once the
// queue is closed.
func (u *Unbounded[T]) Send(value T) bool {
	u.mu.Lock()
	if u.closed {
		u.mu.Unlock()
		return false
	}
	u.list = append(u.list, value)
	backlog, warn := len(u.list), u.shouldWarn(len(u.list))
	u.mu.Unlock()
	select {
	case u.wake <- struct{}{}:
	default:
	}
	if warn {
		u.warn(backlog)
	}
	return true
}

// TakeNow takes what is in the queue now, in order, and does not wait: it is empty when there is
// nothing.
func (u *Unbounded[T]) TakeNow() []T {
	u.mu.Lock()
	defer u.mu.Unlock()
	batch := u.list
	u.list, u.spare = u.spare, nil
	return batch
}

// Recycle gives back a batch that Take or TakeNow returned and that the caller is done with, so
// that the queue fills it again and a queue that is taken at a steady rate allocates nothing. The
// caller does not use the batch after.
func (u *Unbounded[T]) Recycle(batch []T) {
	clear(batch)
	u.mu.Lock()
	defer u.mu.Unlock()
	if cap(batch) > cap(u.spare) {
		u.spare = batch[:0]
	}
}

// Take waits until there is something in the queue and takes all of it, in order. It returns false
// when the context ends, or when the queue is closed and empty.
func (u *Unbounded[T]) Take(ctx context.Context) ([]T, bool) {
	for {
		u.mu.Lock()
		batch, closed := u.list, u.closed
		u.list, u.spare = u.spare, nil
		u.mu.Unlock()
		if len(batch) > 0 {
			return batch, true
		}
		if closed {
			return nil, false
		}
		select {
		case <-u.wake:
		case <-ctx.Done():
			return nil, false
		}
	}
}

// Ready is a channel that gets a value when something was sent or the queue was closed, for a
// goroutine that waits for the queue and for something else at once: when it gets one it takes
// (TakeNow) and looks at Closed. A value that is there when the goroutine takes is taken, and the
// channel may hold a value for what was already taken, so TakeNow can return nothing.
func (u *Unbounded[T]) Ready() <-chan struct{} { return u.wake }

// Closed says whether Close was called.
func (u *Unbounded[T]) Closed() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.closed
}

// Backlog is how many values wait in the queue.
func (u *Unbounded[T]) Backlog() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.list)
}

// Close ends the queue: what was sent stays to be taken, and a later Send returns false. A Take
// that waits returns.
func (u *Unbounded[T]) Close() {
	u.mu.Lock()
	u.closed = true
	u.mu.Unlock()
	select {
	case u.wake <- struct{}{}:
	default:
	}
}

// shouldWarn says whether this send is to be warned of, and starts the period. The caller holds mu.
func (u *Unbounded[T]) shouldWarn(backlog int) bool {
	if u.warn == nil || backlog <= u.warnLimit {
		return false
	}
	now := time.Now()
	if now.Sub(u.lastWarn) < u.warnEvery {
		return false
	}
	u.lastWarn = now
	return true
}
