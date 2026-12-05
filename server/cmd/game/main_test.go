package main_test

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	gametest "github.com/huykingsofm/project-b/server/adapters/gatewaygame/gatewaygametest"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest"
)

// binary is the server of this package, built once for the tests: they run the real program, with
// its flags and its signals.
var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "game-binary")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "game")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "the server cannot be built:", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// running is a server that runs as a process.
type running struct {
	process *exec.Cmd
	url     string
	stderr  *bytes.Buffer
}

// start runs the server on the directory, and returns it when it says that it takes connections.
func start(t *testing.T, dir string, extra ...string) running {
	t.Helper()
	args := append(
		[]string{
			"-dir", dir, "-addr", "127.0.0.1:0", "-world", "../../../test/world-test-small.json",
			"-environment", "development",
		}, extra...,
	)
	process := exec.Command(binary, args...)
	stderr := &bytes.Buffer{}
	process.Stderr = stderr
	stdout, err := process.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { process.Process.Kill() })
	lines := make(chan string, 8)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	select {
	case line, ok := <-lines:
		if !ok || !strings.HasPrefix(line, "listening ") {
			t.Fatalf("the server said %q, want its address\n%s", line, stderr)
		}
		return running{
			process: process, stderr: stderr,
			url: "http://" + strings.TrimPrefix(line, "listening ") + "/ws",
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("the server did not say that it takes connections\n%s", stderr)
		return running{}
	}
}

// stop sends the server SIGTERM, and requires that it ends with the code 0.
func (r running) stop(t *testing.T) {
	t.Helper()
	if err := r.process.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- r.process.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the server ended with %v\n%s", err, r.stderr)
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("the server did not stop\n%s", r.stderr)
	}
}

// enter logs a guest in and enters the world, and returns the client with the character it was
// given and what the zonelayer told it.
func enter(
	t *testing.T, r running, name string,
) (*gatewaytest.Client, uint64, *gamev1.ZoneLayerView) {
	t.Helper()
	c := gatewaytest.Dial(t, r.url)
	c.SendTemporaryHello(name)
	c.Send(gametest.EnterWorld(1, name))
	joined := gametest.ReceiveMessage(t, c, "PlayerJoined", func(m *gamev1.ServerMessage) bool {
		return m.GetPlayerJoined() != nil
	}).GetPlayerJoined()
	return c, joined.GetCharacterId(), gametest.ReceiveZoneLayerView(t, c)
}

// enterAsGuest logs the guest of the token in and enters the world, and returns the client, the
// Welcome, the character it plays, and where the character stands.
func enterAsGuest(
	t *testing.T, r running, token string,
) (*gatewaytest.Client, *transportv1.Welcome, uint64, *gamev1.Vec) {
	t.Helper()
	c := gatewaytest.Dial(t, r.url)
	welcome := c.SendGuestHello(token)
	c.Send(gametest.EnterWorld(1, "An"))
	joined := gametest.ReceiveMessage(t, c, "PlayerJoined", func(m *gamev1.ServerMessage) bool {
		return m.GetPlayerJoined() != nil
	}).GetPlayerJoined()
	view := gametest.ReceiveZoneLayerView(t, c)
	for _, entity := range view.GetEntities() {
		if entity.GetEntityId() == view.GetViewerEntityId() {
			return c, welcome, joined.GetCharacterId(), entity.GetPos()
		}
	}
	t.Fatalf("the zonelayer does not tell the guest its own body: %v", view)
	return nil, nil, 0, nil
}

// walkEast walks the character a tile east of where it stands, and returns where it stops.
func walkEast(t *testing.T, c *gatewaytest.Client, at *gamev1.Vec) *gamev1.Vec {
	t.Helper()
	to := &gamev1.Vec{X: at.GetX() + 96, Y: at.GetY()}
	c.Send(gametest.MoveTo(2, to))
	gametest.ReceiveMessage(t, c, "EntityMoved", func(m *gamev1.ServerMessage) bool {
		return m.GetEntityMoved() != nil
	})
	time.Sleep(time.Second) // 96 units at 200 units a second
	return to
}

func TestAGuestThatLeavesAndComesBackIsWhereItWas(t *testing.T) {
	server := start(t, t.TempDir())
	token := gatewaytest.NewGuestToken(t)
	c, welcome, characterID, at := enterAsGuest(t, server, token)
	if welcome.GetHasCharacter() {
		t.Fatal("a new guest is told that it has a character")
	}
	to := walkEast(t, c, at)
	c.Close()
	time.Sleep(500 * time.Millisecond)

	_, welcome, again, back := enterAsGuest(t, server, token)

	if !welcome.GetHasCharacter() || again != characterID {
		t.Fatalf("the guest has a character: %v, %d; want %d",
			welcome.GetHasCharacter(), again, characterID)
	}
	if back.GetX() != to.GetX() || back.GetY() != to.GetY() {
		t.Fatalf("the guest came back at %v, want %v where it left", back, to)
	}
	server.stop(t)
}

func TestAPlayerEntersWalksAndIsToldWhenTheServerStops(t *testing.T) {
	// a directory that is not there yet is made, with the database of the accounts in it
	server := start(t, filepath.Join(t.TempDir(), "data"))
	c, characterID, view := enter(t, server, "An")
	if characterID != 1 || view.GetViewerCharacterId() != 1 {
		t.Fatalf("the player plays %d and the zonelayer says %d, want 1",
			characterID, view.GetViewerCharacterId())
	}

	c.Send(gametest.MoveTo(2, &gamev1.Vec{X: 400, Y: 160}))
	moved := gametest.ReceiveMessage(t, c, "EntityMoved", func(m *gamev1.ServerMessage) bool {
		return m.GetEntityMoved().GetEntityId() == view.GetViewerEntityId()
	}).GetEntityMoved()
	if moved.GetPath()[len(moved.GetPath())-1].GetX() <= moved.GetFrom().GetX() {
		t.Fatalf("the character was told %v: it walks east", moved)
	}

	server.stop(t)

	if code := c.ReceiveClose(); code != gateway.CloseStopping && code != 1006 {
		t.Fatalf("the connection was closed with %d when the server stopped", code)
	}
}

func TestAServerThatStartsAgainOnItsDirectoryKeepsTheWorldHidesTheGuestsAndRemovesTheOthers(
	t *testing.T,
) {
	dir := t.TempDir()
	first := start(t, dir)
	token := gatewaytest.NewGuestToken(t)
	guest, _, guestCharacterID, at := enterAsGuest(t, first, token)
	to := walkEast(t, guest, at)
	enter(t, first, "Binh")
	first.stop(t)

	second := start(t, dir)
	// the characters of the last run are taken out in the first ticks
	time.Sleep(500 * time.Millisecond)
	_, characterID, view := enter(t, second, "Chi")

	if characterID != 3 {
		t.Fatalf("the player got the character %d, want 3: an ID is never given twice", characterID)
	}
	characters := 0
	for _, entity := range view.GetEntities() {
		if entity.GetKind() == gamev1.EntityKind_ENTITY_KIND_CHARACTER {
			characters++
		}
	}
	if characters != 1 {
		t.Fatalf("%d characters stand in the zonelayer, want the one that entered", characters)
	}
	_, welcome, again, back := enterAsGuest(t, second, token)
	if !welcome.GetHasCharacter() || again != guestCharacterID {
		t.Fatalf("the guest has a character: %v, %d; want %d",
			welcome.GetHasCharacter(), again, guestCharacterID)
	}
	if back.GetX() != to.GetX() || back.GetY() != to.GetY() {
		t.Fatalf("the guest came back at %v, want %v where it was", back, to)
	}
	second.stop(t)
}

func TestAServerThatCannotStartSaysWhy(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string
	}{
		"no directory": {nil, "-dir is required"},
		"an environment that is none": {
			[]string{"-dir", t.TempDir(), "-world", "w.json", "-environment", "staging"},
			`-environment is "staging"`,
		},
	}
	for what, test := range cases {
		output, err := exec.Command(binary, test.args...).CombinedOutput()
		if err == nil || !strings.Contains(string(output), test.want) {
			t.Errorf("%s: the server gave %v, %s; want %q", what, err, output, test.want)
		}
	}
}
