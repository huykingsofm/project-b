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

func (c Config) withDefaults() Config {
	c.CommandWindow = orDefault(c.CommandWindow, 50*time.Millisecond)
	c.HelloTimeout = orDefault(c.HelloTimeout, 5*time.Second)
	c.HeartbeatPeriod = orDefault(c.HeartbeatPeriod, 10*time.Second)
	c.SyncTimeout = orDefault(c.SyncTimeout, 10*time.Second)
	c.CloseGrace = orDefault(c.CloseGrace, 2*time.Second)
	c.MaxFrameBytes = orDefault(c.MaxFrameBytes, 16<<10)
	c.MaxCommandsPerTick = orDefault(c.MaxCommandsPerTick, 8)
	c.MaxTextBytes = orDefault(c.MaxTextBytes, 200)
	c.MaxMovePoints = orDefault(c.MaxMovePoints, 512)
	c.MaxPendingFrames = orDefault(c.MaxPendingFrames, 256)
	return c
}

func orDefault[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
