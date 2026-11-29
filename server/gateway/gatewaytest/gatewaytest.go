// Package gatewaytest is a gateway for the tests: a gateway that runs on a server of the test,
// whatever hub and world it is made of, and a client that follows the protocol. The toy game of the
// delivery has its own package, toygateway, since it cannot be in a program with the real game.
package gatewaytest

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/service/auth"
)

// Served is a gateway that runs on a server of the test, whatever hub and world it is made of.
type Served struct {
	// URL is where a client dials
	URL  string
	stop context.CancelFunc
}

// Serve runs a gateway of the hub, the accounts and the world on a server of the test, until the
// test ends.
func Serve(
	t testing.TB, config gateway.Config, hub gateway.Hub, accounts *auth.Service,
	world gateway.World,
) *Served {
	t.Helper()
	server := gateway.New(config, hub, accounts, world)
	httpServer := httptest.NewServer(server)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		server.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		httpServer.CloseClientConnections()
		httpServer.Close()
	})
	return &Served{URL: httpServer.URL, stop: cancel}
}

// Stop ends the gateway: it closes every connection with CloseStopping.
func (s *Served) Stop() { s.stop() }
