// Command assetreview serves, on this machine only, a page to review the media of a world: every
// picture, song and sound with its key and what in the game uses it (see docs/world_file.md).
//
//	assetreview -world W              serves the page at http://127.0.0.1:5180
//	assetreview -world W -addr A      serves it at A, which must be an address of this machine
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/huykingsofm/project-b/tools/assetreview/review"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "assetreview:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("assetreview", flag.ContinueOnError)
	worldPath := flags.String("world", "", "the world file whose media are shown")
	address := flags.String("addr", "127.0.0.1:5180", "the address of this machine to serve at")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *worldPath == "" {
		return fmt.Errorf("-world is needed")
	}
	host, _, err := net.SplitHostPort(*address)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("the address %s is not one of this machine only", *address)
	}
	fmt.Fprintf(out, "the media of %s are at http://%s\n", *worldPath, *address)
	server := &http.Server{
		Addr: *address, Handler: review.Handler(*worldPath), ReadHeaderTimeout: 10 * time.Second,
	}
	return server.ListenAndServe()
}
