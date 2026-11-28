package logging

import (
	"fmt"
	"os"
	"time"

	"github.com/huykingsofm/project-b/shared/channels"
)

// queueLogger puts an entry into its queue, which has no limit, so a log call never waits and never
// holds a tick.
type queueLogger struct {
	q      *queue
	fields []any
}

func (l *queueLogger) Debug(msg string, kv ...any) { l.log(LevelDebug, msg, kv) }

func (l *queueLogger) Info(msg string, kv ...any) { l.log(LevelInfo, msg, kv) }

func (l *queueLogger) Warn(msg string, kv ...any) { l.log(LevelWarn, msg, kv) }

func (l *queueLogger) Error(msg string, kv ...any) { l.log(LevelError, msg, kv) }

func (l *queueLogger) With(kv ...any) Logger {
	return &queueLogger{q: l.q, fields: appendFields(l.fields, kv)}
}

func (l *queueLogger) log(level Level, msg string, kv []any) {
	l.q.entries.Send(Entry{
		Time: time.Now(), Level: level, Message: msg, Fields: appendFields(l.fields, kv),
	})
}

// queue is what lies between the loggers and the goroutine of Init: the entries that wait for the
// next flush.
type queue struct {
	entries *channels.Unbounded[Entry]
}

// newQueue makes the queue. When more than warnAbove entries wait, an entry that says so is put in
// it, at most once in every warnEvery.
func newQueue(warnAbove int, warnEvery time.Duration) *queue {
	q := &queue{entries: channels.NewUnbounded[Entry]()}
	q.entries.WarnAbove(warnAbove, warnEvery, func(backlog int) {
		q.entries.Send(Entry{
			Time: time.Now(), Level: LevelWarn, Message: "the queue of the log is long",
			Fields: []any{"backlog", backlog},
		})
	})
	return q
}

// run gives the entries to c every period, and once more when it is told to stop.
func (q *queue) run(c Consumer, every time.Duration, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			q.flush(c)
		case <-stop:
			q.flush(c)
			return
		}
	}
}

// flush gives c the entries that wait now.
func (q *queue) flush(c Consumer) {
	entries := q.entries.TakeNow()
	if len(entries) == 0 {
		return
	}
	if err := c.Consume(entries); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"logging: the consumer failed and %d entries are lost: %v\n",
			len(entries),
			err,
		)
	}
	q.entries.Recycle(entries)
}
