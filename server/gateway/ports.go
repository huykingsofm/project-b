// Package gateway is the network face of the server: it takes a WebSocket from a client, logs it
// in, gives the commands it sends to the game, and writes what the delivery gives its connection
// as frames. It knows nothing of the game: what a command or an event says is bytes.
package gateway

import (
	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/service/auth"
)

// RefusalCode says why a command was not taken: 0 is that it was.
type RefusalCode uint32

// Hub is what the gateway uses of the delivery; a *delivery.Hub is one.
type Hub interface {
	Open() *delivery.Connection
	Close(c *delivery.Connection)
	Takeover(c *delivery.Connection, claims []delivery.ClaimKey) error
	RequestState(c *delivery.Connection, engine sim.StateID, generation, minTick uint64)
}

// World is the game, as the gateway needs it.
type World interface {
	// ClaimsOf is what a connection of the player holds: the connection takes them when it logs
	// in.
	ClaimsOf(player auth.PlayerID) []delivery.ClaimKey
	// Command gives the game the bytes of a command of a connection that holds the claims, with the
	// number that the client gave it, and returns why it was not taken, or RefusalAccepted. Game
	// codes are from RefusalGameFrom.
	Command(claims []delivery.ClaimKey, seq uint32, message []byte) RefusalCode
}
