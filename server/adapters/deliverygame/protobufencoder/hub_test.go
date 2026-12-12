package protobufencoder_test

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	transportv1 "github.com/huykingsofm/project-b/proto/transport/v1"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/deliverygametest"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/gateway/frames"
)

func TestWhatAClientIsGivenForARealWorldIsTheProtocolOfItsStateAndItsEvents(t *testing.T) {
	store := stable.NewStateStore()
	directory := deliverygame.NewCharacterDirectory()
	commands := deliverygamecluster.NewCharacterCommandSender()
	released := deliverygame.NewReleasedCharacterSender(
		directory, commands, deliverygametest.NewAccounts(),
	)
	game := deliverygame.NewGame(testkit.World, directory, protobufencoder.Encoder{}, released)
	hub, err := delivery.NewHub(delivery.HubConfig[state.Tags]{
		Tags: game, ClaimObserver: game, Subscriptions: game, Routes: game, EventEncoder: game,
		Views: game, LatestCopySource: store, StateEvery: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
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
	commands.SetCluster(cluster.Cluster)
	released.SetClaimHolders(hub)

	// the connection holds the player before the world is asked for a character of it
	c := hub.Open()
	err = hub.Takeover(c, []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)})
	if err != nil {
		t.Fatal(err)
	}
	testkit.EnterPlayers(
		t, cluster, command.WorldPlayerCharacterCreateCommand{
			PlayerID: 31, Name: "An", LookID: 1, StartZone: 1,
		},
	)
	testkit.Steps(t, cluster, 8)
	hub.WaitUntilCaughtUp()
	var views []*gamev1.EngineView
	var moves []*gamev1.EntityMoved
	read := func() {
		for {
			select {
			case frame := <-c.Out():
				bytes, err := frames.AppendServerFrame(nil, frame)
				if err != nil {
					t.Fatal(err)
				}
				var serverFrame transportv1.ServerFrame
				if err := proto.Unmarshal(bytes, &serverFrame); err != nil {
					t.Fatalf("a frame is not a ServerFrame: %v", err)
				}
				switch body := serverFrame.Body.(type) {
				case *transportv1.ServerFrame_Subscribed:
					hub.RequestState(c, frame.EngineOf(), body.Subscribed.Generation, 0)
				case *transportv1.ServerFrame_State:
					var view gamev1.EngineView
					if err := proto.Unmarshal(body.State.View, &view); err != nil {
						t.Fatalf("a state is not an EngineView: %v", err)
					}
					views = append(views, &view)
				case *transportv1.ServerFrame_Batch:
					for _, event := range body.Batch.Events {
						var message gamev1.ServerMessage
						if err := proto.Unmarshal(event.Message, &message); err != nil {
							t.Fatalf("an event is not a ServerMessage: %v", err)
						}
						if moved := message.GetEntityMoved(); moved != nil {
							moves = append(moves, moved)
						}
					}
				}
			case <-time.After(150 * time.Millisecond):
				return
			}
		}
	}

	read()
	if len(views) != 3 {
		t.Fatalf("the connection was given %d states, want 3 (world, zone, zonelayer)", len(views))
	}
	var layer *gamev1.ZoneLayerView
	for _, view := range views {
		if view.GetZonelayer() != nil {
			layer = view.GetZonelayer()
		}
	}
	if layer == nil || layer.ViewerCharacterId != 1 || len(layer.Entities) != 1 {
		t.Fatalf("the state of the zonelayer is %v, want the character 1 alone", layer)
	}

	cluster.ZoneLayer(testkit.Layer1).SendCommand(command.ZoneLayerCharacterMoveToCommand{
		CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
	})
	testkit.Steps(t, cluster, 6)
	hub.WaitUntilCaughtUp()
	read()
	if len(moves) == 0 || moves[0].EntityId != layer.ViewerEntityId {
		t.Fatalf("the moves told are %v, want some of the entity %d", moves, layer.ViewerEntityId)
	}
}
