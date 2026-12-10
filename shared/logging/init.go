package logging

import (
	"errors"
	"sync"
	"time"
)

// ErrAlreadyInitialized is returned by Init while an earlier Init has not been closed.
var ErrAlreadyInitialized = errors.New("logging: already initialized")

// ErrNoConsumer is returned by Init when the consumer is nil.
var ErrNoConsumer = errors.New("logging: a consumer is needed")

var (
	initMu      sync.Mutex
	initialized bool
)

// Init makes the global logger and starts a goroutine that gives the entries to c every flush
// period (one second unless WithFlushEvery says otherwise). It returns the function that stops the
// log: it makes the global logger synchronous again, gives c what is left and waits for it. Call it
// once, at the start of main, and defer the function:
//
//	closeLogs, err := logging.Init(consumer)
//	if err != nil { ... }
//	defer closeLogs()
//
// Init returns an error when a log is already running or when c is nil, and then changes nothing.
func Init(consumer Consumer, opts ...Option) (func(), error) {
	if consumer == nil {
		return nil, ErrNoConsumer
	}
	o := options{warnAbove: 4096, flushEvery: time.Second}
	for _, opt := range opts {
		opt(&o)
	}
	initMu.Lock()
	defer initMu.Unlock()
	if initialized {
		return nil, ErrAlreadyInitialized
	}
	initialized = true

	q := newQueue(o.warnAbove, o.flushEvery)
	root := &queueLogger{q: q}
	setGlobal(root)
	stop, done := make(chan struct{}), make(chan struct{})
	go q.run(consumer, o.flushEvery, stop, done)

	var once sync.Once
	return func() {
		once.Do(func() {
			initMu.Lock()
			defer initMu.Unlock()
			setGlobal(defaultLogger())
			close(stop)
			<-done
			q.entries.Close()
			initialized = false
		})
	}, nil
}

type options struct {
	warnAbove  int
	flushEvery time.Duration
}

// Option changes how Init sets the log up.
type Option func(*options)

// WithBacklogWarnAt sets how many entries may wait for the next flush before the log says that
// its queue is long (4096 by default); a value below one is ignored. The queue has no limit and
// no entry is dropped.
func WithBacklogWarnAt(n int) Option {
	return func(o *options) {
		if n >= 1 {
			o.warnAbove = n
		}
	}
}

// WithFlushEvery sets how often the consumer is given the entries (one second by default); a value
// that is not positive is ignored.
func WithFlushEvery(duration time.Duration) Option {
	return func(o *options) {
		if duration > 0 {
			o.flushEvery = duration
		}
	}
}
