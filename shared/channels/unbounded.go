package channels

import (
	"context"
	"sync"
)

// Unbounded is a queue with no limit that one side fills through a Go channel and the other takes
// from in batches, in the order the values were sent. A goroutine of its own moves each value from
// the channel into a list, so a sender waits only when that goroutine cannot keep up with it. It is
// for a flow that must not be dropped and whose rate is not known: how long the list is, is for
// the caller to watch (Backlog).
type Unbounded[T any] struct {
	entry    chan T
	done     chan struct{}
	finished chan struct{}
	wake     chan struct{}

	mu   sync.Mutex
	list []T
}

// NewUnbounded makes the queue, with an entry channel of the capacity given, and starts the
// goroutine that fills the list.
func NewUnbounded[T any](entryCapacity int) *Unbounded[T] {
	u := &Unbounded[T]{
		entry:    make(chan T, entryCapacity),
		done:     make(chan struct{}),
		finished: make(chan struct{}),
		wake:     make(chan struct{}, 1),
	}
	go u.collect()
	return u
}

// Send puts the value in the queue and returns true. It waits while the entry channel is full. It
// returns false, and keeps nothing, once the queue is closed.
func (u *Unbounded[T]) Send(value T) bool {
	select {
	case <-u.done:
		return false
	default:
	}
	select {
	case u.entry <- value:
		return true
	case <-u.done:
		return false
	}
}

// Take waits until there is something in the queue and returns all of it, in order. It returns
// false when the context ends, or when the queue is closed and empty.
func (u *Unbounded[T]) Take(ctx context.Context) ([]T, bool) {
	for {
		if batch := u.takeList(); len(batch) > 0 {
			return batch, true
		}
		select {
		case <-u.wake:
		case <-ctx.Done():
			return nil, false
		case <-u.finished:
			batch := u.takeList()
			return batch, len(batch) > 0
		}
	}
}

// Backlog is how many values wait in the queue, in the list and in the entry channel.
func (u *Unbounded[T]) Backlog() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.list) + len(u.entry)
}

// Close ends the queue: the values that were sent before stay to be taken, and a later Send
// returns false. A value that is sent while Close runs may be lost.
func (u *Unbounded[T]) Close() {
	select {
	case <-u.done:
	default:
		close(u.done)
	}
}

func (u *Unbounded[T]) collect() {
	defer close(u.finished)
	for {
		select {
		case value := <-u.entry:
			u.add(value)
		case <-u.done:
			for {
				select {
				case value := <-u.entry:
					u.add(value)
				default:
					return
				}
			}
		}
	}
}

func (u *Unbounded[T]) add(value T) {
	u.mu.Lock()
	u.list = append(u.list, value)
	u.mu.Unlock()
	select {
	case u.wake <- struct{}{}:
	default:
	}
}

func (u *Unbounded[T]) takeList() []T {
	u.mu.Lock()
	defer u.mu.Unlock()
	batch := u.list
	u.list = nil
	return batch
}
