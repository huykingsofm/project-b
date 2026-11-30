// Command game runs the server of the game: the engines of the world, the delivery of what they
// emit, the gateway that clients connect to, and the login. The world of a new cluster, and the
// configuration, are the ones that the world file says.
//
//	go run ./server/cmd/game -dir /var/lib/game -world test/world-test-small.json
//
// The event log and the checkpoints of every engine are written under -dir. When -dir holds a
// cluster, the server makes it again from them and goes on, and takes the characters that a
// person played out of the world, since no connection holds them any more; when it holds none, the
// server makes a new cluster from the world file. The server prints "listening <address>" when
// it takes connections, and stops, closing every connection, on SIGINT or SIGTERM.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/huykingsofm/project-b/shared/logging"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run is main with its exit code.
func run(args []string) int {
	o, err := parseOptions(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "game:", err)
		return 2
	}
	closeLogs, err := logging.Init(logging.NewWriterConsumer(os.Stderr),
		logging.WithBacklogWarnAt(4096), logging.WithFlushEvery(time.Second))
	if err != nil {
		fmt.Fprintln(os.Stderr, "game:", err)
		return 1
	}
	defer closeLogs()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	announce := func(addr string) { fmt.Println("listening", addr) }
	if err := serve(ctx, o, announce); err != nil {
		logging.Error("the server stopped with an error", "err", err)
		return 1
	}
	return 0
}
