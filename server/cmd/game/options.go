package main

import (
	"errors"
	"flag"
	"time"
)

// options is what the command line says.
type options struct {
	// dir holds the event log and the checkpoints of the engines: a cluster that is in it is made
	// again from them, and one that is not is made new, from the world file
	dir string
	// world is the file that defines the world: the configuration, and the zones of a new cluster
	world string
	// addr is where the server listens: the WebSocket is at /ws, and /healthz says the server runs
	addr string
	// tick is the length of a tick of every engine, which the clients are told
	tick time.Duration
	// seed is the seed of a new cluster; a cluster that is made again keeps its own
	seed uint64
}

func parseOptions(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("game", flag.ContinueOnError)
	flags.StringVar(&o.dir, "dir", "", "directory of the event log and the checkpoints (required)")
	flags.StringVar(&o.world, "world", "", "file that defines the world (required)")
	flags.StringVar(&o.addr, "addr", ":8080", "address to listen on")
	flags.DurationVar(
		&o.tick, "tick", 50*time.Millisecond, "tick of engines with none, and command window",
	)
	flags.Uint64Var(&o.seed, "seed", 1, "seed of a new cluster")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if o.dir == "" {
		return options{}, errors.New("-dir is required: where the logs of the cluster are kept")
	}
	if o.world == "" {
		return options{}, errors.New("-world is required: the file that defines the world")
	}
	if o.tick <= 0 {
		return options{}, errors.New("-tick must be above 0")
	}
	return o, nil
}
