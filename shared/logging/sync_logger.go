package logging

import (
	"fmt"
	"os"
	"time"
)

// syncLogger gives every entry to its consumer at once, in the goroutine of the caller. It is the
// logger of a program that has not called Init, where a line must not be lost and nothing is
// flushing.
type syncLogger struct {
	c      Consumer
	fields []any
}

func newSyncLogger(consumer Consumer) *syncLogger { return &syncLogger{c: consumer} }

func (syncLogger *syncLogger) Debug(message string, keysAndValues ...any) {
	syncLogger.log(LevelDebug, message, keysAndValues)
}

func (syncLogger *syncLogger) Info(message string, keysAndValues ...any) {
	syncLogger.log(LevelInfo, message, keysAndValues)
}

func (syncLogger *syncLogger) Warn(message string, keysAndValues ...any) {
	syncLogger.log(LevelWarn, message, keysAndValues)
}

func (syncLogger *syncLogger) Error(message string, keysAndValues ...any) {
	syncLogger.log(LevelError, message, keysAndValues)
}

func (l *syncLogger) With(keysAndValues ...any) Logger {
	return &syncLogger{c: l.c, fields: appendFields(l.fields, keysAndValues)}
}

func (syncLogger *syncLogger) log(level Level, message string, keysAndValues []any) {
	e := Entry{Time: time.Now(), Level: level, Message: message,
		Fields: appendFields(syncLogger.fields, keysAndValues)}
	if err := syncLogger.c.Consume([]Entry{e}); err != nil {
		fmt.Fprintf(os.Stderr, "logging: the consumer failed and 1 entry is lost: %v\n", err)
	}
}

// defaultLogger is the global logger when no log is running.
func defaultLogger() Logger { return newSyncLogger(NewWriterConsumer(os.Stderr)) }
