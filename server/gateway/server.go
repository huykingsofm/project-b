package gateway

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/lxzan/gws"

	"github.com/huykingsofm/project-b/server/service/auth"
)

// sessionKey is where the session of a socket is kept in the socket.
const sessionKey = "gateway.session"

// Server is the gateway. It is the handler of the WebSocket of the server, and Run closes the
// connections that are silent and, when it ends, every connection.
type Server struct {
	config   Config
	hub      Hub
	accounts *auth.Service
	world    World
	upgrader *gws.Upgrader

	mu       sync.Mutex
	sessions map[*session]struct{}
}

// New makes a gateway that logs in with the accounts, takes the connections to the hub, and gives
// the commands to the world.
func New(config Config, hub Hub, accounts *auth.Service, world World) *Server {
	config = config.withDefaults()
	s := &Server{
		config: config, hub: hub, accounts: accounts, world: world,
		sessions: map[*session]struct{}{},
	}
	s.upgrader = gws.NewUpgrader(&socketEvents{server: s}, &gws.ServerOption{
		ReadMaxPayloadSize: 2 * int(config.MaxFrameBytes),
		HandshakeTimeout:   config.HelloTimeout,
	})
	return s
}

// ServeHTTP makes a WebSocket of the request and serves it until it ends.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	socket, err := s.upgrader.Upgrade(w, r)
	if err != nil {
		return
	}
	socket.ReadLoop()
}

// Run closes the connections that are silent, until the context ends, and then closes every
// connection with CloseStopping.
func (s *Server) Run(ctx context.Context) {
	ticker := time.NewTicker(s.config.HeartbeatPeriod / 2)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			for _, session := range s.snapshot() {
				session.closeWith(CloseStopping, "the server is stopping")
			}
			return
		case <-ticker.C:
			s.closeSilent()
		}
	}
}

func (s *Server) add(session *session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session] = struct{}{}
}

func (s *Server) forget(session *session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, session)
}

func (s *Server) snapshot() []*session {
	s.mu.Lock()
	defer s.mu.Unlock()
	sessions := make([]*session, 0, len(s.sessions))
	for session := range s.sessions {
		sessions = append(sessions, session)
	}
	return sessions
}

// closeSilent closes every connection that said nothing for two periods of the heartbeat.
func (s *Server) closeSilent() {
	limit := 2 * s.config.HeartbeatPeriod
	for _, session := range s.snapshot() {
		if time.Since(session.lastSeen()) > limit {
			session.closeWith(CloseSilent, "silent for two periods of the heartbeat")
		}
	}
}

// socketEvents is what gws tells the gateway: each event goes to the session of the socket.
type socketEvents struct {
	server *Server
}

func (e *socketEvents) OnOpen(socket *gws.Conn) {
	session := newSession(e.server, socket)
	socket.Session().Store(sessionKey, session)
	e.server.add(session)
	session.start()
}

func (e *socketEvents) OnClose(socket *gws.Conn, _ error) {
	session := sessionOf(socket)
	session.onSocketClosed()
	e.server.forget(session)
}

func (e *socketEvents) OnPing(socket *gws.Conn, payload []byte) { socket.WritePong(payload) }

func (e *socketEvents) OnPong(*gws.Conn, []byte) {}

func (e *socketEvents) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close()
	session := sessionOf(socket)
	if message.Opcode != gws.OpcodeBinary {
		session.closeWith(CloseInvalidFrame, "a frame is binary")
		return
	}
	session.handle(message.Bytes())
}

func sessionOf(socket *gws.Conn) *session {
	value, _ := socket.Session().Load(sessionKey)
	return value.(*session)
}
