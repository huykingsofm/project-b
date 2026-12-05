package gateway

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lxzan/gws"
	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/gateway/frames"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/shared/logging"
)

// windowsToClose is how many windows of a tick in a row a client may go over the limit of commands,
// and still be refused one by one: the next is closed.
const windowsToClose = 5

// session is one client: the socket, and the connection of the hub once it has logged in. The
// goroutine that reads the socket calls handle, the goroutine pump writes what the hub gives, and
// timers and the heartbeat may close it from others.
type session struct {
	server *Server
	socket *gws.Conn

	seen    atomic.Int64
	pending atomic.Int32

	mu         sync.Mutex
	conn       *delivery.Connection
	login      auth.Login
	closed     bool
	helloTimer *time.Timer
	syncTimers map[sim.StateID]*time.Timer

	// what only the goroutine that reads uses
	claims          []delivery.ClaimKey
	windowTick      int64
	windowCommands  uint32
	windowViolated  bool
	violatedWindows int
}

func newSession(server *Server, socket *gws.Conn) *session {
	s := &session{server: server, socket: socket, syncTimers: map[sim.StateID]*time.Timer{}}
	s.seen.Store(time.Now().UnixNano())
	return s
}

// start gives the client the time to say Hello.
func (s *session) start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.helloTimer = time.AfterFunc(s.server.config.HelloTimeout, func() {
		s.mu.Lock()
		silent := s.conn == nil
		s.mu.Unlock()
		if silent {
			s.closeWith(CloseInvalidFrame, "no Hello came")
		}
	})
}

func (s *session) lastSeen() time.Time { return time.Unix(0, s.seen.Load()) }

// handle takes one frame of the client.
func (s *session) handle(data []byte) {
	s.seen.Store(time.Now().UnixNano())
	if len(data) > int(s.server.config.MaxFrameBytes) {
		s.closeWith(CloseInvalidFrame, "the frame is too large")
		return
	}
	var frame transportv1.ClientFrame
	if err := proto.Unmarshal(data, &frame); err != nil {
		s.closeWith(CloseInvalidFrame, "the frame is not a frame")
		return
	}
	if hello := frame.GetHello(); hello != nil {
		s.hello(hello)
		return
	}
	if !s.isLive() {
		s.closeWith(CloseInvalidFrame, "Hello comes first")
		return
	}
	switch {
	case frame.GetPing() != nil:
		s.pong(frame.GetPing())
	case frame.GetStateRequest() != nil:
		request := frame.GetStateRequest()
		s.server.hub.RequestState(
			s.connection(), sim.StateID(request.GetEngineId()), request.GetGeneration(),
			request.GetMinTick(),
		)
	case frame.GetGame() != nil:
		s.command(frame.GetGame())
	default:
		s.closeWith(CloseInvalidFrame, "the frame says nothing")
	}
}

// hello logs the client in, makes its connection in the hub and gives it what its player holds.
func (s *session) hello(hello *transportv1.Hello) {
	if s.isLive() {
		s.closeWith(CloseInvalidFrame, "Hello was said already")
		return
	}
	if hello.GetProtocolVersion() != ProtocolVersion {
		s.closeWith(CloseVersion, "the version of the protocol is 1")
		return
	}
	login, err := s.logIn(hello)
	if err != nil {
		if errors.Is(err, auth.ErrBadName) || errors.Is(err, auth.ErrBadToken) ||
			errors.Is(err, auth.ErrTemporaryClosed) {
			s.closeWith(CloseCredentials, "the credentials are refused")
		} else {
			logging.Error("gateway: the login failed", "err", err)
			s.closeWith(CloseInternal, "the login failed")
		}
		return
	}
	_, hasCharacter, err := s.server.accounts.CharacterOf(login.Player)
	if err != nil {
		logging.Error("gateway: the character of the player was not read", "err", err,
			"player", login.Player)
		s.forgetTemporary(login)
		s.closeWith(CloseInternal, "the login failed")
		return
	}
	s.claims = s.server.world.ClaimsOf(login.Player)
	conn := s.server.hub.Open()
	if err := s.server.hub.Takeover(conn, s.claims); err != nil {
		s.server.hub.Close(conn)
		s.forgetTemporary(login)
		s.closeWith(closeCodeOf(err), "the claims were not taken")
		return
	}
	if !s.setConnection(conn, login) {
		s.server.hub.Close(conn)
		s.forgetTemporary(login)
		return
	}
	s.sendFrame(&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Welcome{
		Welcome: &transportv1.Welcome{
			ProtocolVersion: ProtocolVersion,
			CommandWindowMs: uint32(s.server.config.CommandWindow.Milliseconds()),
			HasCharacter:    hasCharacter,
			Config:          s.server.config.PublicConfig,
			Limits: &transportv1.Limits{
				MaxFrameBytes:      s.server.config.MaxFrameBytes,
				MaxCommandsPerTick: s.server.config.MaxCommandsPerTick,
				MaxTextBytes:       s.server.config.MaxTextBytes,
				MaxMovePoints:      s.server.config.MaxMovePoints,
			},
		},
	}})
	go s.pump(conn)
}

func (s *session) logIn(hello *transportv1.Hello) (auth.Login, error) {
	switch {
	case hello.GetTemporary() != nil:
		return s.server.accounts.LoginTemporary(hello.GetTemporary().GetName())
	case hello.GetGuest() != nil:
		return s.server.accounts.LoginGuest(hello.GetGuest().GetToken())
	}
	return auth.Login{}, auth.ErrBadToken
}

// forgetTemporary deletes the account of a temporary login, once its connection is gone: the hub
// has released its claims, so the game removes its character.
func (s *session) forgetTemporary(login auth.Login) {
	if login.Kind != auth.AccountKindTemporary {
		return
	}
	if err := s.server.accounts.ForgetTemporary(login.Player); err != nil {
		logging.Error("gateway: the temporary account was not deleted", "err", err,
			"player", login.Player)
	}
}

func (s *session) pong(ping *transportv1.Ping) {
	s.sendFrame(&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Pong{
		Pong: &transportv1.Pong{
			ClientTimeMs: ping.GetClientTimeMs(), ServerTimeMs: uint64(time.Now().UnixMilli()),
		},
	}})
}

// command gives the game a command, if the client is not over the limit of commands for a tick.
func (s *session) command(command *transportv1.GameCommand) {
	if !s.admit() {
		s.refuse(command.GetSeq(), RefusalTooFast)
		return
	}
	code := s.server.world.Command(s.claims, command.GetSeq(), command.GetMessage())
	if code != RefusalAccepted {
		s.refuse(command.GetSeq(), code)
	}
}

// admit counts a command in the window of the tick that it came in, and says whether it is within
// the limit. A client that is over the limit in many windows in a row is closed.
func (s *session) admit() bool {
	config := s.server.config
	tick := time.Now().UnixNano() / int64(config.CommandWindow)
	if tick != s.windowTick {
		switch {
		case tick-s.windowTick > 1 || !s.windowViolated:
			s.violatedWindows = 0
		default:
			s.violatedWindows++
		}
		s.windowTick, s.windowCommands, s.windowViolated = tick, 0, false
	}
	s.windowCommands++
	if s.windowCommands <= config.MaxCommandsPerTick {
		return true
	}
	s.windowViolated = true
	if s.violatedWindows >= windowsToClose {
		s.closeWith(CloseTooManyCommands, "too many commands")
	}
	return false
}

func (s *session) refuse(seq uint32, code RefusalCode) {
	s.sendFrame(&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Refusal{
		Refusal: &transportv1.Refusal{ClientSeq: seq, Code: uint32(code)},
	}})
}

// pump writes what the hub gives the connection, in order, until the connection is closed, and
// then closes the socket for the reason that the connection was closed for.
func (s *session) pump(conn *delivery.Connection) {
	for {
		select {
		case frame := <-conn.Out():
			s.deliver(frame)
		case <-conn.Done():
			s.closeWith(closeCodeOf(conn.Err()), conn.Err().Error())
			return
		}
	}
}

// deliver writes a frame of the hub, and keeps the clock of the sync of the engines: it starts
// when the connection is told that it subscribes, and stops when it is given the state.
func (s *session) deliver(frame delivery.Frame) {
	switch f := frame.(type) {
	case delivery.SubscribedFrame:
		s.startSyncClock(f.Engine)
	case delivery.StateReadyFrame:
		s.stopSyncClock(f.Engine)
	case delivery.StateRefusedFrame:
		s.stopSyncClock(f.Engine)
	case delivery.UnsubscribedFrame:
		s.stopSyncClock(f.Engine)
	}
	data, err := frames.AppendServerFrame(nil, frame)
	if err != nil {
		logging.Error("gateway: a frame of the hub was not written", "err", err)
		s.closeWith(CloseInternal, "a frame was not written")
		return
	}
	s.send(data)
}

func (s *session) sendFrame(frame *transportv1.ServerFrame) {
	data, err := proto.Marshal(frame)
	if err != nil {
		logging.Error("gateway: a frame was not made", "err", err)
		s.closeWith(CloseInternal, "a frame was not made")
		return
	}
	s.send(data)
}

// send writes without waiting, and closes a connection that has too many frames waiting to be
// written, which is one that does not read.
func (s *session) send(data []byte) {
	if int(s.pending.Add(1)) > s.server.config.MaxPendingFrames {
		s.closeWith(CloseQueueFull, "the queue of the connection is full")
		return
	}
	s.socket.WriteAsync(gws.OpcodeBinary, data, func(err error) {
		s.pending.Add(-1)
		if err != nil {
			s.closeWith(CloseNormal, "the socket cannot be written")
		}
	})
}

// closeWith closes the connection of the hub and tells the client why, and closes the socket by
// force when the client does not answer in time.
func (s *session) closeWith(code uint16, reason string) {
	conn, first := s.shutdown()
	if !first {
		return
	}
	if conn != nil {
		s.server.hub.Close(conn)
		s.forgetTemporary(s.loggedIn())
	}
	s.socket.WriteClose(code, []byte(reason))
	time.AfterFunc(s.server.config.CloseGrace, func() { s.socket.NetConn().Close() })
}

// onSocketClosed is what the session does when the socket is gone.
func (s *session) onSocketClosed() {
	if conn, first := s.shutdown(); first && conn != nil {
		s.server.hub.Close(conn)
		s.forgetTemporary(s.loggedIn())
	}
}

// shutdown marks the session closed, stops its timers, and returns its connection; first is
// false when it was closed before.
func (s *session) shutdown() (conn *delivery.Connection, first bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, false
	}
	s.closed = true
	if s.helloTimer != nil {
		s.helloTimer.Stop()
	}
	for _, timer := range s.syncTimers {
		timer.Stop()
	}
	return s.conn, true
}

func (s *session) isLive() bool { return s.connection() != nil }

func (s *session) connection() *delivery.Connection {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn
}

// setConnection gives the session its connection and who it logged in as, and says false when the
// session was closed meanwhile.
func (s *session) setConnection(conn *delivery.Connection, login auth.Login) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.conn, s.login = conn, login
	return true
}

// loggedIn is who the session logged in as, once it has its connection.
func (s *session) loggedIn() auth.Login {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.login
}

func (s *session) startSyncClock(engine sim.StateID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	if timer := s.syncTimers[engine]; timer != nil {
		timer.Stop()
	}
	s.syncTimers[engine] = time.AfterFunc(s.server.config.SyncTimeout, func() {
		s.closeWith(CloseSyncTimeout, "the state of an engine was not asked for in time")
	})
}

func (s *session) stopSyncClock(engine sim.StateID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if timer := s.syncTimers[engine]; timer != nil {
		timer.Stop()
		delete(s.syncTimers, engine)
	}
}

// closeCodeOf is the code of the protocol for the reason that the hub closed a connection.
func closeCodeOf(reason error) uint16 {
	switch {
	case errors.Is(reason, delivery.ErrQueueFull):
		return CloseQueueFull
	case errors.Is(reason, delivery.ErrReplaced):
		return CloseReplaced
	case errors.Is(reason, delivery.ErrHubStopped):
		return CloseStopping
	case errors.Is(reason, delivery.ErrConnectionClosed):
		return CloseNormal
	}
	return CloseInternal
}
