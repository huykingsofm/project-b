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
func (session *session) start() {
	session.mu.Lock()
	defer session.mu.Unlock()
	session.helloTimer = time.AfterFunc(session.server.config.HelloTimeout, func() {
		session.mu.Lock()
		silent := session.conn == nil
		session.mu.Unlock()
		if silent {
			session.closeWith(CloseInvalidFrame, "no Hello came")
		}
	})
}

func (session *session) lastSeen() time.Time { return time.Unix(0, session.seen.Load()) }

// handle takes one frame of the client.
func (session *session) handle(data []byte) {
	session.seen.Store(time.Now().UnixNano())
	if len(data) > int(session.server.config.MaxFrameBytes) {
		session.closeWith(CloseInvalidFrame, "the frame is too large")
		return
	}
	var frame transportv1.ClientFrame
	if err := proto.Unmarshal(data, &frame); err != nil {
		session.closeWith(CloseInvalidFrame, "the frame is not a frame")
		return
	}
	if hello := frame.GetHello(); hello != nil {
		session.hello(hello)
		return
	}
	if !session.isLive() {
		session.closeWith(CloseInvalidFrame, "Hello comes first")
		return
	}
	switch {
	case frame.GetPing() != nil:
		session.pong(frame.GetPing())
	case frame.GetStateRequest() != nil:
		request := frame.GetStateRequest()
		session.server.hub.RequestState(
			session.connection(), sim.StateID(request.GetEngineId()), request.GetGeneration(),
			request.GetMinTick(),
		)
	case frame.GetGame() != nil:
		session.command(frame.GetGame())
	default:
		session.closeWith(CloseInvalidFrame, "the frame says nothing")
	}
}

// hello logs the client in, makes its connection in the hub and gives it what its player holds.
func (session *session) hello(hello *transportv1.Hello) {
	if session.isLive() {
		session.closeWith(CloseInvalidFrame, "Hello was said already")
		return
	}
	if hello.GetProtocolVersion() != ProtocolVersion {
		session.closeWith(CloseVersion, "the version of the protocol is 1")
		return
	}
	login, err := session.logIn(hello)
	if err != nil {
		if errors.Is(err, auth.ErrBadName) || errors.Is(err, auth.ErrBadToken) ||
			errors.Is(err, auth.ErrTemporaryClosed) {
			session.closeWith(CloseCredentials, "the credentials are refused")
		} else {
			logging.Error("gateway: the login failed", "err", err)
			session.closeWith(CloseInternal, "the login failed")
		}
		return
	}
	_, hasCharacter, err := session.server.accounts.CharacterOf(login.Player)
	if err != nil {
		logging.Error("gateway: the character of the player was not read", "err", err,
			"player", login.Player)
		session.forgetTemporary(login)
		session.closeWith(CloseInternal, "the login failed")
		return
	}
	session.claims = session.server.world.ClaimsOf(login.Player)
	conn := session.server.hub.Open()
	if err := session.server.hub.Takeover(conn, session.claims); err != nil {
		session.server.hub.Close(conn)
		session.forgetTemporary(login)
		session.closeWith(closeCodeOf(err), "the claims were not taken")
		return
	}
	if !session.setConnection(conn, login) {
		session.server.hub.Close(conn)
		session.forgetTemporary(login)
		return
	}
	session.sendFrame(&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Welcome{
		Welcome: &transportv1.Welcome{
			ProtocolVersion: ProtocolVersion,
			CommandWindowMs: uint32(session.server.config.CommandWindow.Milliseconds()),
			HasCharacter:    hasCharacter,
			Config:          session.server.config.PublicConfig,
			Limits: &transportv1.Limits{
				MaxFrameBytes:      session.server.config.MaxFrameBytes,
				MaxCommandsPerTick: session.server.config.MaxCommandsPerTick,
				MaxTextBytes:       session.server.config.MaxTextBytes,
				MaxMovePoints:      session.server.config.MaxMovePoints,
			},
		},
	}})
	go session.pump(conn)
}

func (session *session) logIn(hello *transportv1.Hello) (auth.Login, error) {
	switch {
	case hello.GetTemporary() != nil:
		return session.server.accounts.LoginTemporary(hello.GetTemporary().GetName())
	case hello.GetGuest() != nil:
		return session.server.accounts.LoginGuest(hello.GetGuest().GetToken())
	}
	return auth.Login{}, auth.ErrBadToken
}

// forgetTemporary deletes the account of a temporary login, once its connection is gone: the hub
// has released its claims, so the game removes its character.
func (session *session) forgetTemporary(login auth.Login) {
	if login.Kind != auth.AccountKindTemporary {
		return
	}
	if err := session.server.accounts.ForgetTemporary(login.Player); err != nil {
		logging.Error("gateway: the temporary account was not deleted", "err", err,
			"player", login.Player)
	}
}

func (session *session) pong(ping *transportv1.Ping) {
	session.sendFrame(&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Pong{
		Pong: &transportv1.Pong{
			ClientTimeMs: ping.GetClientTimeMs(), ServerTimeMs: uint64(time.Now().UnixMilli()),
		},
	}})
}

// command gives the game a command, if the client is not over the limit of commands for a tick.
func (session *session) command(command *transportv1.GameCommand) {
	if !session.admit() {
		session.refuse(command.GetSeq(), RefusalTooFast)
		return
	}
	code := session.server.world.Command(session.claims, command.GetSeq(), command.GetMessage())
	if code != RefusalAccepted {
		session.refuse(command.GetSeq(), code)
	}
}

// admit counts a command in the window of the tick that it came in, and says whether it is within
// the limit. A client that is over the limit in many windows in a row is closed.
func (session *session) admit() bool {
	config := session.server.config
	tick := time.Now().UnixNano() / int64(config.CommandWindow)
	if tick != session.windowTick {
		switch {
		case tick-session.windowTick > 1 || !session.windowViolated:
			session.violatedWindows = 0
		default:
			session.violatedWindows++
		}
		session.windowTick, session.windowCommands, session.windowViolated = tick, 0, false
	}
	session.windowCommands++
	if session.windowCommands <= config.MaxCommandsPerTick {
		return true
	}
	session.windowViolated = true
	if session.violatedWindows >= windowsToClose {
		session.closeWith(CloseTooManyCommands, "too many commands")
	}
	return false
}

func (session *session) refuse(seq uint32, code RefusalCode) {
	session.sendFrame(&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Refusal{
		Refusal: &transportv1.Refusal{ClientSeq: seq, Code: uint32(code)},
	}})
}

// pump writes what the hub gives the connection, in order, until the connection is closed, and
// then closes the socket for the reason that the connection was closed for.
func (session *session) pump(conn *delivery.Connection) {
	for {
		select {
		case frame := <-conn.Out():
			session.deliver(frame)
		case <-conn.Done():
			session.closeWith(closeCodeOf(conn.Err()), conn.Err().Error())
			return
		}
	}
}

// deliver writes a frame of the hub, and keeps the clock of the sync of the engines: it starts
// when the connection is told that it subscribes, and stops when it is given the state.
func (session *session) deliver(frame delivery.Frame) {
	switch f := frame.(type) {
	case delivery.SubscribedFrame:
		session.startSyncClock(f.Engine)
	case delivery.StateReadyFrame:
		session.stopSyncClock(f.Engine)
	case delivery.StateRefusedFrame:
		session.stopSyncClock(f.Engine)
	case delivery.UnsubscribedFrame:
		session.stopSyncClock(f.Engine)
	}
	data, err := frames.AppendServerFrame(nil, frame)
	if err != nil {
		logging.Error("gateway: a frame of the hub was not written", "err", err)
		session.closeWith(CloseInternal, "a frame was not written")
		return
	}
	session.send(data)
}

func (session *session) sendFrame(frame *transportv1.ServerFrame) {
	data, err := proto.Marshal(frame)
	if err != nil {
		logging.Error("gateway: a frame was not made", "err", err)
		session.closeWith(CloseInternal, "a frame was not made")
		return
	}
	session.send(data)
}

// send writes without waiting, and closes a connection that has too many frames waiting to be
// written, which is one that does not read.
func (session *session) send(data []byte) {
	if int(session.pending.Add(1)) > session.server.config.MaxPendingFrames {
		session.closeWith(CloseQueueFull, "the queue of the connection is full")
		return
	}
	session.socket.WriteAsync(gws.OpcodeBinary, data, func(err error) {
		session.pending.Add(-1)
		if err != nil {
			session.closeWith(CloseNormal, "the socket cannot be written")
		}
	})
}

// closeWith closes the connection of the hub and tells the client why, and closes the socket by
// force when the client does not answer in time.
func (session *session) closeWith(code uint16, reason string) {
	conn, first := session.shutdown()
	if !first {
		return
	}
	if conn != nil {
		session.server.hub.Close(conn)
		session.forgetTemporary(session.loggedIn())
	}
	session.socket.WriteClose(code, []byte(reason))
	time.AfterFunc(session.server.config.CloseGrace, func() { session.socket.NetConn().Close() })
}

// onSocketClosed is what the session does when the socket is gone.
func (session *session) onSocketClosed() {
	if conn, first := session.shutdown(); first && conn != nil {
		session.server.hub.Close(conn)
		session.forgetTemporary(session.loggedIn())
	}
}

// shutdown marks the session closed, stops its timers, and returns its connection; first is
// false when it was closed before.
func (session *session) shutdown() (conn *delivery.Connection, first bool) {
	session.mu.Lock()
	defer session.mu.Unlock()
	if session.closed {
		return nil, false
	}
	session.closed = true
	if session.helloTimer != nil {
		session.helloTimer.Stop()
	}
	for _, timer := range session.syncTimers {
		timer.Stop()
	}
	return session.conn, true
}

func (session *session) isLive() bool { return session.connection() != nil }

func (session *session) connection() *delivery.Connection {
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.conn
}

// setConnection gives the session its connection and who it logged in as, and says false when the
// session was closed meanwhile.
func (session *session) setConnection(conn *delivery.Connection, login auth.Login) bool {
	session.mu.Lock()
	defer session.mu.Unlock()
	if session.closed {
		return false
	}
	session.conn, session.login = conn, login
	return true
}

// loggedIn is who the session logged in as, once it has its connection.
func (session *session) loggedIn() auth.Login {
	session.mu.Lock()
	defer session.mu.Unlock()
	return session.login
}

func (session *session) startSyncClock(engine sim.StateID) {
	session.mu.Lock()
	defer session.mu.Unlock()
	if session.closed {
		return
	}
	if timer := session.syncTimers[engine]; timer != nil {
		timer.Stop()
	}
	session.syncTimers[engine] = time.AfterFunc(session.server.config.SyncTimeout, func() {
		session.closeWith(CloseSyncTimeout, "the state of an engine was not asked for in time")
	})
}

func (session *session) stopSyncClock(engine sim.StateID) {
	session.mu.Lock()
	defer session.mu.Unlock()
	if timer := session.syncTimers[engine]; timer != nil {
		timer.Stop()
		delete(session.syncTimers, engine)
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
