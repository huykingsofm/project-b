// Package gatewaygametest is a client of this game for the tests: the commands that a player says,
// and the reading of what the server tells it, over a gatewaytest.Client.
package gatewaygametest

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	serverstate "github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest"
)

func Command(seq uint32, message *gamev1.ClientMessage) *transportv1.ClientFrame {
	bytes, err := proto.Marshal(message)
	if err != nil {
		panic(err)
	}
	return &transportv1.ClientFrame{Body: &transportv1.ClientFrame_Game{
		Game: &transportv1.GameCommand{Seq: seq, Message: bytes},
	}}
}

// EnterSeq is the seq of the CreateCharacter that Enter sends, and its JoinWorld has the next one:
// far from the seqs that a test counts itself.
const EnterSeq = 1000

func CreateCharacter(seq uint32, name string) *transportv1.ClientFrame {
	return Command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_CreateCharacter{
		CreateCharacter: &gamev1.CreateCharacter{Name: name, LookId: 1, StartZone: 1},
	}})
}

func JoinWorld(seq uint32) *transportv1.ClientFrame {
	return Command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_JoinWorld{
		JoinWorld: &gamev1.JoinWorld{},
	}})
}

// Enter makes the character of the player with the name and brings it into the world, as a client
// does: CreateCharacter, and JoinWorld once the player is told its character. settle lets the
// engines run, for a test that steps them. It returns what the player was told.
func Enter(
	t testing.TB, client *gatewaytest.Client, name string, settle func(),
) *gamev1.PlayerCharacterCreated {
	t.Helper()
	client.Send(CreateCharacter(EnterSeq, name))
	settle()
	created := ReceiveMessage(t, client, "PlayerCharacterCreated",
		func(m *gamev1.ServerMessage) bool {
			return m.GetPlayerCharacterCreated() != nil
		}).GetPlayerCharacterCreated()
	client.Send(JoinWorld(EnterSeq + 1))
	settle()
	return created
}

func MoveTo(seq uint32, points ...*gamev1.Vec) *transportv1.ClientFrame {
	return Command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_MoveTo{
		MoveTo: &gamev1.MoveTo{Points: points},
	}})
}

func Chat(seq uint32, scope gamev1.ChatScope, text string) *transportv1.ClientFrame {
	return Command(seq, &gamev1.ClientMessage{Body: &gamev1.ClientMessage_Chat{
		Chat: &gamev1.Chat{Scope: scope, Text: text},
	}})
}

// messagesOf is the messages that the events of a frame of the server are.
func MessagesOf(t testing.TB, frame *transportv1.ServerFrame) []*gamev1.ServerMessage {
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
func ReceiveUntil(
	t testing.TB, client *gatewaytest.Client, what string,
	is func(frame *transportv1.ServerFrame) bool,
) *transportv1.ServerFrame {
	t.Helper()
	for range 400 {
		frame := client.Receive()
		if subscribed := frame.GetSubscribed(); subscribed != nil {
			client.Send(&transportv1.ClientFrame{Body: &transportv1.ClientFrame_StateRequest{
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
func ReceiveMessages(
	t testing.TB, client *gatewaytest.Client, what string, n int,
	pick func(*gamev1.ServerMessage) bool,
) []*gamev1.ServerMessage {
	t.Helper()
	var found []*gamev1.ServerMessage
	ReceiveUntil(t, client, what, func(frame *transportv1.ServerFrame) bool {
		for _, message := range MessagesOf(t, frame) {
			if pick(message) {
				found = append(found, message)
			}
		}
		return len(found) >= n
	})
	return found
}

// receiveMessage reads until a frame has a message that the test picks, and returns it.
func ReceiveMessage(
	t testing.TB, client *gatewaytest.Client, what string, pick func(*gamev1.ServerMessage) bool,
) *gamev1.ServerMessage {
	t.Helper()
	return ReceiveMessages(t, client, what, 1, pick)[0]
}

// receiveZoneLayerView reads until the state of a zonelayer comes, and returns it.
func ReceiveZoneLayerView(t testing.TB, client *gatewaytest.Client) *gamev1.ZoneLayerView {
	t.Helper()
	var view *gamev1.ZoneLayerView
	ReceiveUntil(t, client, "the state of a zonelayer", func(frame *transportv1.ServerFrame) bool {
		response := frame.GetState()
		if response == nil {
			return false
		}
		if sim.StateID(response.GetEngineId()).Type() != serverstate.ZoneLayerType {
			return false
		}
		var engineView gamev1.EngineView
		if err := proto.Unmarshal(response.GetView(), &engineView); err != nil {
			t.Fatalf("a state is not an EngineView: %v", err)
		}
		view = engineView.GetZonelayer()
		return view != nil
	})
	return view
}

// receiveRefusal reads until a refusal of the command comes, and returns its reason.
func ReceiveRefusal(t testing.TB, client *gatewaytest.Client, seq uint32) gamev1.RefusalReason {
	t.Helper()
	frame := ReceiveUntil(t, client, "a refusal", func(frame *transportv1.ServerFrame) bool {
		return frame.GetRefusal() != nil
	})
	if got := frame.GetRefusal().GetClientSeq(); got != seq {
		t.Fatalf("the refusal is of the command %d, want %d", got, seq)
	}
	return gamev1.RefusalReason(frame.GetRefusal().GetCode())
}
