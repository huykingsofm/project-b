package logging

import (
	"fmt"
	"os"
	"time"

	"github.com/huykingsofm/project-b/shared/channels"
)

// queueLogger puts an entry into its queue, which has no limit, so a log call never waits.
type queueLogger struct {
	q      *queue
	fields []any
}

func (queueLogger *queueLogger) Debug(message string, keysAndValues ...any) {
	queueLogger.log(LevelDebug, message, keysAndValues)
}

func (queueLogger *queueLogger) Info(message string, keysAndValues ...any) {
	queueLogger.log(LevelInfo, message, keysAndValues)
}

func (queueLogger *queueLogger) Warn(message string, keysAndValues ...any) {
	queueLogger.log(LevelWarn, message, keysAndValues)
}

func (queueLogger *queueLogger) Error(message string, keysAndValues ...any) {
	queueLogger.log(LevelError, message, keysAndValues)
}

func (l *queueLogger) With(keysAndValues ...any) Logger {
	return &queueLogger{q: l.q, fields: appendFields(l.fields, keysAndValues)}
}

func (queueLogger *queueLogger) log(level Level, message string, keysAndValues []any) {
	queueLogger.q.entries.Send(Entry{
		Time: time.Now(), Level: level, Message: message,
		Fields: appendFields(queueLogger.fields, keysAndValues),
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
func (queue *queue) run(consumer Consumer, every time.Duration, stop <-chan struct{},
	done chan<- struct{}) {
	defer close(done)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			queue.flush(consumer)
		case <-stop:
			queue.flush(consumer)
			return
		}
	}
}

// flush gives c the entries that wait now.
func (queue *queue) flush(consumer Consumer) {
	entries := queue.entries.TakeNow()
	if len(entries) == 0 {
		return
	}
	if err := consumer.Consume(entries); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"logging: the consumer failed and %d entries are lost: %v\n",
			len(entries),
			err,
		)
	}
	queue.entries.Recycle(entries)
}
