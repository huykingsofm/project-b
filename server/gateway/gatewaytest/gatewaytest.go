// Package gatewaytest is a gateway for the tests: a hub of the toy game of the delivery, the
// accounts in memory, a world that only records, and a client that follows the protocol.
package gatewaytest

import (
	"context"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/delivery/deliverytest"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

// ToyEngine is the engine of the toy game that the events of the tests come from.
const ToyEngine sim.StateID = 1

// PlayerClaimKind is the kind of the claim of a player in the world of the tests.
const PlayerClaimKind = 1

// PublicChannelKey is the channel of ToyEngine that every claim of the tests subscribes to when
// it is told to.
var PublicChannelKey = delivery.ChannelKey{Kind: 1}

// PublicChannel is the public channel of ToyEngine.
var PublicChannel = delivery.Channel{Engine: ToyEngine, Key: PublicChannelKey}

// PlayerClaim is the claim of the player in the world of the tests.
func PlayerClaim(player auth.PlayerID) delivery.ClaimKey {
	return delivery.ClaimKey{Kind: PlayerClaimKind, ID: uint64(player)}
}

// EventText is a toy event that a client can read: the text of the event is an entry of a frame,
// which is the message as the one event of a tick (the number 0). Give it to deliverytest.Event.
func EventText(message []byte) string {
	batch := &transportv1.EventBatch{Events: []*transportv1.Event{{Number: 0, Message: message}}}
	entry, err := proto.Marshal(batch)
	if err != nil {
		panic(err)
	}
	return string(entry)
}

// Gateway is a gateway that runs on a server of the test.
type Gateway struct {
	// URL is where a client dials
	URL      string
	Hub      *delivery.Hub[string]
	Game     *deliverytest.Game
	Store    *stable.StateStore
	World    *World
	Accounts *auth.Service
	Config   gateway.Config
	stop     context.CancelFunc
}

// Start makes a gateway on a hub of the toy game, and runs it until the test ends. The config is
// the defaults, and adjust may change it.
func Start(t testing.TB, adjust func(*gateway.Config)) *Gateway {
	t.Helper()
	game, store := deliverytest.NewGame(), stable.NewStateStore()
	g := &Gateway{
		Game: game, Store: store, World: &World{},
		Accounts: auth.New(authmemory.New()),
	}
	g.Hub = deliverytest.RunHub(t, game, store, nil)
	if adjust != nil {
		adjust(&g.Config)
	}
	server := gateway.New(g.Config, g.Hub, g.Accounts, g.World)
	httpServer := httptest.NewServer(server)
	ctx, cancel := context.WithCancel(context.Background())
	g.stop = cancel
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
	g.URL = httpServer.URL
	return g
}

// Stop ends the gateway: it closes every connection with CloseStopping.
func (g *Gateway) Stop() { g.stop() }

// World is the game of the tests: a player holds the claim PlayerClaim, and a command is kept, and
// taken or refused as it is told.
type World struct {
	mu       sync.Mutex
	players  []auth.PlayerID
	commands [][]byte
	claims   [][]delivery.ClaimKey
	refusal  gateway.RefusalCode
}

// Refuse sets the code that Command returns from now on.
func (w *World) Refuse(code gateway.RefusalCode) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.refusal = code
}

// ClaimsOf is the claim of the player.
func (w *World) ClaimsOf(player auth.PlayerID) []delivery.ClaimKey {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.players = append(w.players, player)
	return []delivery.ClaimKey{PlayerClaim(player)}
}

// Command keeps the command and the claims that gave it.
func (w *World) Command(claims []delivery.ClaimKey, message []byte) gateway.RefusalCode {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.commands = append(w.commands, slices.Clone(message))
	w.claims = append(w.claims, slices.Clone(claims))
	return w.refusal
}

// Players is the players that the gateway asked the claims of, in order.
func (w *World) Players() []auth.PlayerID {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.players)
}

// Commands is the bytes of the commands that were given, in order.
func (w *World) Commands() [][]byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.commands)
}

// ClaimsOfCommands is the claims that each command came with, in order.
func (w *World) ClaimsOfCommands() [][]delivery.ClaimKey {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.claims)
}
