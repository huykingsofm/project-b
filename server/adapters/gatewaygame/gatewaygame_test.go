package gatewaygame_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygame"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygamecluster"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/server/service/auth/authmemory"
)

// aRealWorld is the whole of the server but its main: the engines of the test world, the hub and
// the game of the delivery with the encoder of the protocol, the gateway with the game of the
// gateway, and the accounts in memory. The test steps the engines, and clients dial the URL.
type aRealWorld struct {
	cluster *testkit.Cluster
	hub     *delivery.Hub[state.Tags]
	url     string
}

func startARealWorld(t *testing.T) aRealWorld {
	t.Helper()
	store := stable.NewStateStore()
	directory := deliverygame.NewCharacterDirectory()
	removals := deliverygamecluster.NewZoneLayerCharacterRemovalSender()
	remover := deliverygame.NewGuestCharacterRemover(directory, removals)
	game := deliverygame.NewGame(testkit.World, directory, protobufencoder.Encoder{}, remover)
	hub, err := delivery.NewHub(delivery.HubConfig[state.Tags]{
		Tags: game, ClaimObserver: game, Subscriptions: game, Routes: game, EventEncoder: game,
		Views: game, LatestCopySource: store, StateEvery: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	remover.SetClaimHolders(hub)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	o := testkit.Options(t, 7)
	o.Emitter, o.StableStore = hub, store
	cluster := testkit.NewCluster(t, o, 0)
	removals.SetCluster(cluster.Cluster)
	commands := gatewaygamecluster.NewCommandSender(testkit.World)
	commands.SetCluster(cluster.Cluster)
	world := gatewaygame.New(directory, commands, gatewaygame.Config{})
	served := gatewaytest.Serve(
		t, gateway.Config{MaxCommandsPerTick: 100}, hub, auth.New(authmemory.New()), world,
	)
	return aRealWorld{cluster: cluster, hub: hub, url: served.URL}
}

// settle runs the engines for a few ticks and lets the hub take what they emitted.
func (w aRealWorld) settle(t *testing.T) {
	t.Helper()
	testkit.Steps(t, w.cluster, 8)
	w.hub.WaitUntilCaughtUp()
}

// login dials, logs in as a guest, and returns the client.
func (w aRealWorld) login(t *testing.T, name string) *gatewaytest.Client {
	t.Helper()
	c := gatewaytest.Dial(t, w.url)
	c.SendHello(name)
	return c
}

func command(seq uint32, message *gamev1.ClientMessage) *transportv1.ClientFrame {
	bytes, err := proto.Marshal(message)
	if err != nil {
		panic(err)
	}
	return &transportv1.ClientFrame{Body: &transportv1.ClientFrame_Game{
		Game: &transportv1.GameCommand{Seq: seq, Message: bytes},
	}}
}

func enterWorld(seq uint32, name string) *transportv1.ClientFrame {
	return command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_EnterWorld{
		EnterWorld: &gamev1.EnterWorld{Name: name},
	}})
}

func move(seq uint32, dir gamev1.Dir, ticks uint32) *transportv1.ClientFrame {
	return command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_Move{
		Move: &gamev1.Move{Dir: dir, Ticks: ticks},
	}})
}

func chat(seq uint32, scope gamev1.ChatScope, text string) *transportv1.ClientFrame {
	return command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_Chat{
		Chat: &gamev1.Chat{Scope: scope, Text: text},
	}})
}

// messagesOf is the messages that the events of a frame of the server are.
func messagesOf(t *testing.T, frame *transportv1.ServerFrame) []*gamev1.ServerMessage {
	t.Helper()
	var messages []*gamev1.ServerMessage
	for _, event := range frame.GetBatch().GetEvents() {
		var message gamev1.ServerMessage
		if err := proto.Unmarshal(event.GetMessage(), &message); err != nil {
			t.Fatalf("an event is not a ServerMessage: %v", err)
		}
		messages = append(messages, &message)
	}
	return messages
}

// receiveUntil reads the frames of the server until one is what the test looks for, and answers
// each Subscribed with the request for a state, as a client does, so that it syncs.
func receiveUntil(
	t *testing.T, c *gatewaytest.Client, what string, is func(frame *transportv1.ServerFrame) bool,
) *transportv1.ServerFrame {
	t.Helper()
	for range 400 {
		frame := c.Receive()
		if subscribed := frame.GetSubscribed(); subscribed != nil {
			c.Send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_StateRequest{
				StateRequest: &transportv1.StateRequest{
					EngineId: subscribed.GetEngineId(), Generation: subscribed.GetGeneration(),
				},
			}})
		}
		if is(frame) {
			return frame
		}
	}
	t.Fatalf("the client never saw %s", what)
	return nil
}

// receiveMessages reads until n messages that the test picks have come, in the frames of the server
// (one frame may hold more than one), and returns them.
func receiveMessages(
	t *testing.T, c *gatewaytest.Client, what string, n int, pick func(*gamev1.ServerMessage) bool,
) []*gamev1.ServerMessage {
	t.Helper()
	var found []*gamev1.ServerMessage
	receiveUntil(t, c, what, func(frame *transportv1.ServerFrame) bool {
		for _, message := range messagesOf(t, frame) {
			if pick(message) {
				found = append(found, message)
			}
		}
		return len(found) >= n
	})
	return found
}

// receiveMessage reads until a frame has a message that the test picks, and returns it.
func receiveMessage(
	t *testing.T, c *gatewaytest.Client, what string, pick func(*gamev1.ServerMessage) bool,
) *gamev1.ServerMessage {
	t.Helper()
	return receiveMessages(t, c, what, 1, pick)[0]
}

// receiveZoneLayerView reads until the state of a zonelayer comes, and returns it.
func receiveZoneLayerView(t *testing.T, c *gatewaytest.Client) *gamev1.ZoneLayerView {
	t.Helper()
	var view *gamev1.ZoneLayerView
	receiveUntil(t, c, "the state of a zonelayer", func(frame *transportv1.ServerFrame) bool {
		state := frame.GetState()
		if state == nil || sim.StateID(state.GetEngineId()).Type() != 3 {
			return false
		}
		var engineView gamev1.EngineView
		if err := proto.Unmarshal(state.GetView(), &engineView); err != nil {
			t.Fatalf("a state is not an EngineView: %v", err)
		}
		view = engineView.GetZonelayer()
		return view != nil
	})
	return view
}

// receiveRefusal reads until a refusal of the command comes, and returns its reason.
func receiveRefusal(t *testing.T, c *gatewaytest.Client, seq uint32) gamev1.RefusalReason {
	t.Helper()
	frame := receiveUntil(t, c, "a refusal", func(frame *transportv1.ServerFrame) bool {
		return frame.GetRefusal() != nil
	})
	if got := frame.GetRefusal().GetClientSeq(); got != seq {
		t.Fatalf("the refusal is of the command %d, want %d", got, seq)
	}
	return gamev1.RefusalReason(frame.GetRefusal().GetCode())
}

func TestAPlayerEntersTheWorldWalksAndWhoeverSeesItIsTold(t *testing.T) {
	w := startARealWorld(t)
	an, binh := w.login(t, "An"), w.login(t, "Binh")
	an.Send(enterWorld(1, "An"))
	binh.Send(enterWorld(1, "Binh"))
	w.settle(t)

	joined := receiveMessage(t, an, "PlayerJoined", func(m *gamev1.ServerMessage) bool {
		return m.GetPlayerJoined() != nil
	}).GetPlayerJoined()
	if joined.GetCharacterId() != 1 || joined.GetName() != "An" {
		t.Fatalf("the player was told %v, want the character 1 named An", joined)
	}
	view := receiveZoneLayerView(t, an)
	if view.GetViewerCharacterId() != 1 || view.GetViewerEntityId() == 0 {
		t.Fatalf("the state of the zonelayer is %v, want the character 1 as the viewer", view)
	}
	receiveZoneLayerView(t, binh)

	an.Send(move(2, gamev1.Dir_DIR_EAST, 3))
	w.settle(t)

	for name, c := range map[string]*gatewaytest.Client{"the one that moved": an, "another": binh} {
		moved := receiveMessage(t, c, "EntityMoved", func(m *gamev1.ServerMessage) bool {
			return m.GetEntityMoved().GetEntityId() == view.GetViewerEntityId()
		}).GetEntityMoved()
		if moved.GetTo().GetX() <= moved.GetFrom().GetX() {
			t.Fatalf("%s was told %v: the character walks east", name, moved)
		}
	}
}

func TestAPlayerThatEntersTwiceHasOneCharacterAndIsToldBothTimes(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")

	c.Send(enterWorld(1, "An"))
	c.Send(enterWorld(2, "An again"))
	w.settle(t)

	told := receiveMessages(t, c, "PlayerJoined twice", 2, func(m *gamev1.ServerMessage) bool {
		return m.GetPlayerJoined() != nil
	})
	for _, message := range told {
		joined := message.GetPlayerJoined()
		if joined.GetCharacterId() != 1 || joined.GetName() != "An" {
			t.Fatalf("the player was told %v, want the character 1 named An both times", joined)
		}
	}
	if got := w.cluster.ZoneLayer(testkit.Layer1).State().CharacterCount(); got != 1 {
		t.Fatalf("the zonelayer holds %d characters, want 1", got)
	}
}

func TestACommandThatTheGameDoesNotTakeIsRefusedWithItsReason(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")

	c.Send(move(1, gamev1.Dir_DIR_EAST, 3))
	if got := receiveRefusal(t, c, 1); got != gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD {
		t.Fatalf("a move before entering is refused for %v", got)
	}
	c.Send(enterWorld(2, "  "))
	if got := receiveRefusal(t, c, 2); got != gamev1.RefusalReason_REFUSAL_REASON_BAD_NAME {
		t.Fatalf("an empty name is refused for %v", got)
	}
	c.Send(enterWorld(3, "An"))
	w.settle(t)
	receiveZoneLayerView(t, c)

	cases := []struct {
		frame  *transportv1.ClientFrame
		reason gamev1.RefusalReason
	}{
		{move(4, gamev1.Dir_DIR_UNSPECIFIED, 3), gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE},
		{move(5, gamev1.Dir_DIR_EAST, 0), gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE},
		{move(6, gamev1.Dir_DIR_EAST, 21), gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE},
		{
			chat(7, gamev1.ChatScope_CHAT_SCOPE_ZONE, ""),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_TEXT,
		},
		{
			chat(8, gamev1.ChatScope_CHAT_SCOPE_ZONELAYER, strings.Repeat("x", 201)),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_TEXT,
		},
		{
			chat(9, gamev1.ChatScope_CHAT_SCOPE_UNSPECIFIED, "hi"),
			gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE,
		},
		{command(10, &gamev1.ClientMessage{}), gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE},
	}
	for _, test := range cases {
		c.Send(test.frame)
		seq := test.frame.GetGame().GetSeq()
		if got := receiveRefusal(t, c, seq); got != test.reason {
			t.Fatalf("the command %d is refused for %v, want %v", seq, got, test.reason)
		}
	}
	c.Send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_Game{
		Game: &transportv1.GameCommand{Seq: 11, Message: []byte{0xff, 0xff}},
	}})
	if got := receiveRefusal(t, c, 11); got != gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE {
		t.Fatalf("bytes that are not a message are refused for %v", got)
	}
}

func TestAPlayerThatChatsIsHeardByTheOtherInTheZonelayer(t *testing.T) {
	w := startARealWorld(t)
	an, binh := w.login(t, "An"), w.login(t, "Binh")
	an.Send(enterWorld(1, "An"))
	binh.Send(enterWorld(1, "Binh"))
	w.settle(t)
	receiveZoneLayerView(t, an)
	receiveZoneLayerView(t, binh)

	an.Send(chat(2, gamev1.ChatScope_CHAT_SCOPE_ZONELAYER, "xin chào"))
	w.settle(t)

	heard := receiveMessage(t, binh, "ChatMessage", func(m *gamev1.ServerMessage) bool {
		return m.GetChatMessage() != nil
	}).GetChatMessage()
	if heard.GetText() != "xin chào" || heard.GetScope() != gamev1.ChatScope_CHAT_SCOPE_ZONELAYER {
		t.Fatalf("the other player heard %v", heard)
	}
}

func TestAPlayerWhoseConnectionClosesIsTakenOutOfTheWorld(t *testing.T) {
	w := startARealWorld(t)
	c := w.login(t, "An")
	c.Send(enterWorld(1, "An"))
	w.settle(t)
	receiveZoneLayerView(t, c)
	layer := w.cluster.ZoneLayer(testkit.Layer1)
	if layer.State().CharacterCount() != 1 {
		t.Fatalf("the zonelayer holds %d characters, want 1", layer.State().CharacterCount())
	}

	c.Close()

	for range 100 {
		w.settle(t)
		if layer.State().CharacterCount() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the character of a player whose connection closed is still in the world")
}
