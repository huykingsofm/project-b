package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"time"
)

// The environments that the server runs in.
const (
	// environmentDevelopment makes temporary accounts too
	environmentDevelopment = "development"
	// environmentProduction makes guest accounts only
	environmentProduction = "production"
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
	// environment is development or production: only development makes temporary accounts
	environment string
	// accountsDatabase is the file of sqlite3 that holds the accounts
	accountsDatabase string
}

// allowsTemporaryAccounts says whether the server makes temporary accounts.
func (options options) allowsTemporaryAccounts() bool {
	return options.environment == environmentDevelopment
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
	flags.StringVar(&o.environment, "environment", environmentProduction,
		"development (temporary accounts too) or production")
	flags.StringVar(&o.accountsDatabase, "accounts-database", "",
		"file of sqlite3 of the accounts (default <dir>/accounts.sqlite3)")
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
	if o.environment != environmentDevelopment && o.environment != environmentProduction {
		return options{}, fmt.Errorf("-environment is %q: it is %s or %s", o.environment,
			environmentDevelopment, environmentProduction)
	}
	if o.accountsDatabase == "" {
		o.accountsDatabase = filepath.Join(o.dir, "accounts.sqlite3")
	}
	return o, nil
}
