package gateway

import "time"

// ProtocolVersion is the version of the protocol that the gateway speaks.
const ProtocolVersion = 1

// Config is the times and the limits of the gateway. A value that is zero takes the one in the
// comment.
type Config struct {
	// CommandWindow is the window in which the commands of a connection are counted against the
	// limit, which the client is told (50 milliseconds). It has nothing to do with the tick of an
	// engine: each zone has its own.
	CommandWindow time.Duration
	// HelloTimeout is how long a connection may take to say Hello (5 seconds)
	HelloTimeout time.Duration
	// HeartbeatPeriod is how often a client is expected to say something: one that is silent for
	// two periods is closed (10 seconds)
	HeartbeatPeriod time.Duration
	// SyncTimeout is how long a connection may take to ask for the state of an engine that it was
	// told it subscribes to, and to be given it (10 seconds)
	SyncTimeout time.Duration
	// CloseGrace is how long a client has to answer a close frame before the socket is closed by
	// force (2 seconds)
	CloseGrace time.Duration

	// MaxFrameBytes, MaxCommandsPerTick, MaxTextBytes and MaxMovePoints are the limits that the
	// client is told in Welcome (16 KB, 8, 200, 512)
	MaxFrameBytes      uint32
	MaxCommandsPerTick uint32
	MaxTextBytes       uint32
	MaxMovePoints      uint32
	// PublicConfig is the values of the configuration that the client is told in Welcome, each by
	// its name, as the text of its JSON value (none)
	PublicConfig map[string]string
	// MaxPendingFrames is how many frames may wait to be written to a connection that does not
	// read, before it is closed (256)
	MaxPendingFrames int
}

func (config Config) withDefaults() Config {
	config.CommandWindow = orDefault(config.CommandWindow, 50*time.Millisecond)
	config.HelloTimeout = orDefault(config.HelloTimeout, 5*time.Second)
	config.HeartbeatPeriod = orDefault(config.HeartbeatPeriod, 10*time.Second)
	config.SyncTimeout = orDefault(config.SyncTimeout, 10*time.Second)
	config.CloseGrace = orDefault(config.CloseGrace, 2*time.Second)
	config.MaxFrameBytes = orDefault(config.MaxFrameBytes, 16<<10)
	config.MaxCommandsPerTick = orDefault(config.MaxCommandsPerTick, 8)
	config.MaxTextBytes = orDefault(config.MaxTextBytes, 200)
	config.MaxMovePoints = orDefault(config.MaxMovePoints, 512)
	config.MaxPendingFrames = orDefault(config.MaxPendingFrames, 256)
	return config
}

func orDefault[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
