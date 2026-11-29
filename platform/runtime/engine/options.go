package engine

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
)

// Options is what a cluster is made with, and what a replay of it needs to make it again: the seed
// of the random numbers of its engines, how many commands their queues hold, the codecs that read
// back what they wrote and the registry that makes their engines. The rest is only for a cluster
// that runs.
type Options struct {
	// what the engines are made with: QueueSize is how many commands wait for an engine, the one
	// queue that can be full (it is what the clients send), and MessageBacklogWarnAt how many
	// messages of other engines may wait for one before it is logged (4096 when it is 0); the
	// queue of messages has no limit
	Seed                 uint64
	QueueSize            int
	MessageBacklogWarnAt int
	Codecs               *sim.Codecs
	Engines              *EngineRegistry

	// InitialConfig is the configuration that the coordinator engine starts with, when it is made
	// new and not from a checkpoint: a replay is given the one that the live run had
	InitialConfig *config.Snapshot

	// where the engines write what a replay needs, and what changed in their states, and their
	// checkpoints; nil is none: nothing is written, discarded, or taken. StableStore is where they
	// publish their states: nil makes a new one, and a caller that needs it before the cluster
	// (whoever reads the copies for the clients) gives its own.
	EventLog         eventlog.Log
	Emitter          Emitter
	CheckpointWriter CheckpointWriter
	StableStore      *stable.StateStore
}
