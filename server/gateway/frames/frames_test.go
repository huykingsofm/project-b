package frames_test

import (
	"errors"
	"math/rand/v2"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/gateway/frames"
)

// entryOf is the entry of an event as the encoder of a game makes it: an EventBatch that holds
// only that event, which is the field events of one.
func entryOf(t testing.TB, number uint32, message string) []byte {
	t.Helper()
	entry, err := proto.Marshal(&transportv1.EventBatch{
		Events: []*transportv1.Event{{Number: number, Message: []byte(message)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

func decode(t testing.TB, bytes []byte) *transportv1.ServerFrame {
	t.Helper()
	var frame transportv1.ServerFrame
	if err := proto.Unmarshal(bytes, &frame); err != nil {
		t.Fatalf("the bytes are not a ServerFrame: %v", err)
	}
	return &frame
}

func TestATickFrameIsTheHeaderAndTheBlocksJoinedAsTheyAre(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		var want []*transportv1.Event
		var blocks []*delivery.Block
		number := uint32(0)
		for range random.IntN(4) {
			var entries [][]byte
			for range 1 + random.IntN(5) {
				message := string(rune('a' + random.IntN(26)))
				for range random.IntN(300) {
					message += "x"
				}
				entries = append(entries, entryOf(t, number, message))
				want = append(want, &transportv1.Event{Number: number, Message: []byte(message)})
				number++
			}
			blocks = append(blocks, delivery.NewBlock(delivery.Channel{}, 0, entries...))
		}
		tick := delivery.TickFrame{
			Engine: sim.StateID(3<<56 | 7), Tick: 41, Generation: 2, Blocks: blocks,
		}

		bytes, err := frames.AppendServerFrame(nil, tick)
		if err != nil {
			t.Fatal(err)
		}

		batch := decode(t, bytes).GetBatch()
		wantBatch := &transportv1.EventBatch{
			EngineId: uint64(tick.Engine), Tick: 41, Generation: 2, Events: want,
		}
		if !proto.Equal(batch, wantBatch) {
			t.Fatalf("the batch is %v, want %v", batch, wantBatch)
		}
	}
}

func TestABeatIsAFrameWithNoEvent(t *testing.T) {
	bytes, err := frames.AppendServerFrame(
		nil, delivery.TickFrame{Engine: 5, Tick: 9, Generation: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	batch := decode(t, bytes).GetBatch()
	if batch.GetTick() != 9 || batch.GetEngineId() != 5 || len(batch.GetEvents()) != 0 {
		t.Fatalf("the beat is %v", batch)
	}
}

func TestEveryOtherFrameOfTheDeliveryHasItsMessage(t *testing.T) {
	cases := []struct {
		name  string
		frame delivery.Frame
		want  *transportv1.ServerFrame
	}{
		{
			"subscribed", delivery.SubscribedFrame{Engine: 4, Generation: 3},
			&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Subscribed{
				Subscribed: &transportv1.Subscribed{EngineId: 4, Generation: 3},
			}},
		},
		{
			"unsubscribed", delivery.UnsubscribedFrame{Engine: 4},
			&transportv1.ServerFrame{Body: &transportv1.ServerFrame_Unsubscribed{
				Unsubscribed: &transportv1.Unsubscribed{EngineId: 4},
			}},
		},
		{
			"state", delivery.StateReadyFrame{Engine: 4, Generation: 3, Tick: 8, View: []byte("v")},
			&transportv1.ServerFrame{Body: &transportv1.ServerFrame_State{
				State: &transportv1.StateResponse{
					EngineId: 4, Generation: 3, Tick: 8, View: []byte("v"),
				},
			}},
		},
	}
	for _, c := range cases {
		bytes, err := frames.AppendServerFrame(nil, c.frame)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := decode(t, bytes); !proto.Equal(got, c.want) {
			t.Errorf("%s: the frame is %v, want %v", c.name, got, c.want)
		}
	}
}

func TestARefusedStateHasTheReasonOfTheError(t *testing.T) {
	cases := []struct {
		err  error
		want transportv1.StateRefusalReason
	}{
		{
			delivery.ErrStaleGeneration,
			transportv1.StateRefusalReason_STATE_REFUSAL_REASON_STALE_GENERATION,
		},
		{
			delivery.ErrTooFarAhead,
			transportv1.StateRefusalReason_STATE_REFUSAL_REASON_TOO_FAR_AHEAD,
		},
		{
			delivery.ErrStateTimedOut,
			transportv1.StateRefusalReason_STATE_REFUSAL_REASON_TIMED_OUT,
		},
		{
			delivery.ErrStateNotMade,
			transportv1.StateRefusalReason_STATE_REFUSAL_REASON_NOT_MADE,
		},
		{
			errors.New("another"),
			transportv1.StateRefusalReason_STATE_REFUSAL_REASON_UNSPECIFIED,
		},
	}
	for _, c := range cases {
		bytes, err := frames.AppendServerFrame(
			nil, delivery.StateRefusedFrame{Engine: 4, Generation: 3, Reason: c.err},
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := decode(t, bytes).GetStateRefusal().GetReason(); got != c.want {
			t.Errorf("the reason of %v is %v, want %v", c.err, got, c.want)
		}
	}
}

func TestNoFrameIsAnError(t *testing.T) {
	if _, err := frames.AppendServerFrame(nil, nil); err == nil {
		t.Fatal("no error for no frame")
	}
}
