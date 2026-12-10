package logging

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// Level is how serious a log line is.
type Level uint8

// String is the text written after `level=`.
func (level Level) String() string {
	switch level {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	}
	return "unknown"
}
