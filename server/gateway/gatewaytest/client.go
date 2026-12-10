package gatewaytest

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lxzan/gws"
	"google.golang.org/protobuf/proto"

	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
)

// receiveTimeout is how long a client waits for a frame or a close before the test fails.
const receiveTimeout = 5 * time.Second

// Hello is a Hello frame with the credentials.
func Hello(credentials any) *transportv1.ClientFrame {
	hello := &transportv1.Hello{ProtocolVersion: 1, Client: "gatewaytest"}
	switch c := credentials.(type) {
	case *transportv1.Hello_Temporary:
		hello.Credentials = c
	case *transportv1.Hello_Guest:
		hello.Credentials = c
	}
	return &transportv1.ClientFrame{Body: &transportv1.ClientFrame_Hello{Hello: hello}}
}

// Client is a client of the protocol that a test drives: it keeps what the server says, in order.
type Client struct {
	t      testing.TB
	socket *gws.Conn
	events *clientEvents
}

// Dial opens a WebSocket to the gateway at the URL.
func Dial(t testing.TB, url string) *Client {
	t.Helper()
	events := &clientEvents{
		frames: make(chan *transportv1.ServerFrame, 4096), closed: make(chan uint16, 1),
		resume: make(chan struct{}),
	}
	socket, _, err := gws.NewClient(events, &gws.ClientOption{
		Addr: "ws" + strings.TrimPrefix(url, "http"), ReadMaxPayloadSize: 64 << 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	go socket.ReadLoop()
	c := &Client{t: t, socket: socket, events: events}
	t.Cleanup(func() { socket.NetConn().Close() })
	return c
}

// Send gives the server a frame.
func (client *Client) Send(frame *transportv1.ClientFrame) {
	client.t.Helper()
	data, err := proto.Marshal(frame)
	if err != nil {
		client.t.Fatal(err)
	}
	client.SendBytes(data)
}

// SendBytes gives the server bytes as a binary message.
func (client *Client) SendBytes(data []byte) {
	client.t.Helper()
	if err := client.socket.WriteMessage(gws.OpcodeBinary, data); err != nil {
		client.t.Fatalf("the frame was not sent: %v", err)
	}
}

// SendTemporaryHello logs in as a temporary account with the name, and returns the Welcome that
// the server answers.
func (client *Client) SendTemporaryHello(name string) *transportv1.Welcome {
	client.t.Helper()
	client.Send(Hello(&transportv1.Hello_Temporary{Temporary: &transportv1.Temporary{Name: name}}))
	return client.ReceiveWelcome()
}

// SendGuestHello logs in as the guest of the token, and returns the Welcome that the server
// answers.
func (client *Client) SendGuestHello(token string) *transportv1.Welcome {
	client.t.Helper()
	client.Send(Hello(&transportv1.Hello_Guest{Guest: &transportv1.Guest{Token: token}}))
	return client.ReceiveWelcome()
}

// Receive returns the next frame of the server.
func (client *Client) Receive() *transportv1.ServerFrame {
	client.t.Helper()
	select {
	case frame := <-client.events.frames:
		return frame
	case <-time.After(receiveTimeout):
		client.t.Fatal("the server said nothing")
		return nil
	}
}

// ReceiveWelcome returns the next frame, which must be Welcome.
func (client *Client) ReceiveWelcome() *transportv1.Welcome {
	client.t.Helper()
	welcome := client.Receive().GetWelcome()
	if welcome == nil {
		client.t.Fatal("the server did not say Welcome")
	}
	return welcome
}

// ReceiveNothing fails the test when the server says something in a short time.
func (client *Client) ReceiveNothing() {
	client.t.Helper()
	select {
	case frame := <-client.events.frames:
		client.t.Fatalf("the server said %v, want nothing", frame)
	case <-time.After(100 * time.Millisecond):
	}
}

// ReceiveClose returns the code that the server closed the connection with, or 1006 when it ended
// the socket with no close frame.
func (client *Client) ReceiveClose() uint16 {
	client.t.Helper()
	select {
	case code := <-client.events.closed:
		return code
	case <-time.After(receiveTimeout):
		client.t.Fatal("the connection was not closed")
		return 0
	}
}

// ReceiveCloseWithin returns the code that the server closed the connection with, and false when
// it was not closed within the time.
func (client *Client) ReceiveCloseWithin(wait time.Duration) (uint16, bool) {
	select {
	case code := <-client.events.closed:
		return code, true
	case <-time.After(wait):
		return 0, false
	}
}

// Close ends the connection at once, with no close frame, as a client does that is gone.
func (client *Client) Close() { client.socket.NetConn().Close() }

// Pause stops reading, so that what the server writes waits; Resume reads again.
func (client *Client) Pause() { client.events.paused.Store(true) }

// Resume reads again after Pause.
func (client *Client) Resume() {
	client.events.paused.Store(false)
	select {
	case client.events.resume <- struct{}{}:
	default:
	}
}

// clientEvents is what gws tells the client.
type clientEvents struct {
	frames chan *transportv1.ServerFrame
	closed chan uint16
	paused atomic.Bool
	resume chan struct{}
}

func (clientEvents *clientEvents) OnOpen(*gws.Conn) {}

func (clientEvents *clientEvents) OnClose(_ *gws.Conn, err error) {
	code := uint16(1006)
	if closeError, ok := err.(*gws.CloseError); ok {
		code = closeError.Code
	}
	select {
	case clientEvents.closed <- code:
	default:
	}
}

func (clientEvents *clientEvents) OnPing(socket *gws.Conn, payload []byte) {
	socket.WritePong(payload)
}

func (clientEvents *clientEvents) OnPong(*gws.Conn, []byte) {}

func (clientEvents *clientEvents) OnMessage(_ *gws.Conn, message *gws.Message) {
	defer message.Close()
	for clientEvents.paused.Load() {
		select {
		case <-clientEvents.resume:
		case <-time.After(10 * time.Millisecond):
		}
	}
	var frame transportv1.ServerFrame
	if err := proto.Unmarshal(message.Bytes(), &frame); err != nil {
		return
	}
	clientEvents.frames <- &frame
}
