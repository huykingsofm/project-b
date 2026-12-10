package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

const worldEngineID = sim.StateID(1<<56 | 1) // the first world: its type is 1

var zoneEngineID = sim.NewStateID(state.ZoneType, 7)

func aZone(t *testing.T, tickMs uint32) *zonestate.State {
	t.Helper()
	tiles, err := tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return zonestate.NewState(worldEngineID, tiles).WithTickMs(tickMs)
}

func TestTheWorldAsksForAZoneOfItsOwnOnTheMap(t *testing.T) {
	tiles, err := tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var reg sim.ActionRegistry[*worldstate.State]
	ctx := &sim.Context{Self: worldEngineID, Tick: 3}
	action.WorldZoneAddAction{Tiles: tiles}.Apply(ctx, worldstate.NewState(), &reg, nil)
	requests := reg.TakeDirectiveRequests()
	if len(requests) != 1 {
		t.Fatalf("%d requests, want 1", len(requests))
	}
	zone, ok := requests[0].State.(*zonestate.State)
	if requests[0].Kind != sim.DirectiveCreateEngine || !ok || zone.WorldID() != worldEngineID ||
		requests[0].Tag[0] != worldstate.TagZone {
		t.Fatalf("the request for the zone is %+v", requests[0])
	}
}

func TestTheZoneAsksForAZoneLayerThatTicksAsItDoesAndStartsByPopulatingAndAskingForSpawners(
	t *testing.T,
) {
	zone := aZone(t, 50)
	var reg sim.ActionRegistry[*zonestate.State]
	ctx := &sim.Context{Self: zoneEngineID, Tick: 3}
	action.ZoneZoneLayerCreateAction{Capacity: 20, RegenEvery: 15}.Apply(ctx, zone, &reg, nil)
	action.ZoneZoneLayerCreateAction{Capacity: 5}.Apply(ctx, zone, &reg, nil)
	requests := reg.TakeDirectiveRequests()
	if len(requests) != 2 {
		t.Fatalf("%d requests, want 2", len(requests))
	}
	layer, ok := requests[0].State.(*zonelayerstate.State)
	if !ok || layer.ZoneID() != zoneEngineID || layer.WorldID() != worldEngineID ||
		layer.TickMs() != 50 || requests[0].Kind != sim.DirectiveCreateEngine {
		t.Fatalf("the request for the zonelayer is %+v", requests[0])
	}
	if string(requests[0].Tag) != string(zonestate.ZoneLayerTag(20)) ||
		string(requests[1].Tag) != string(zonestate.ZoneLayerTag(5)) {
		t.Fatalf("the tags are %v and %v", requests[0].Tag, requests[1].Tag)
	}
	start := requests[0].StartActions
	if len(start) != 4 || start[0] != (action.ZoneLayerPopulateAction{}) ||
		start[1] != (action.ZoneLayerSpawnersRequestAction{}) ||
		start[2] != (action.ZoneLayerSpiritualQiDemandSendAction{Every: 1}) ||
		start[3] != (action.ZoneLayerCharacterRegenAction{Every: 15}) {
		t.Fatalf("the zonelayer starts with %+v, want populate, ask, ask for qi and heal", start)
	}
	if got := requests[1].StartActions; len(got) != 3 {
		t.Fatalf("a zonelayer that never heals starts with %+v, want populate, ask, qi", got)
	}
}

func TestAZoneLayerThatStartsAsksItsZoneForItsSpawnersUntilTheyAreDelivered(t *testing.T) {
	layerID := sim.NewStateID(state.ZoneLayerType, 5)
	layer := zonelayerstate.NewState(zoneEngineID, worldEngineID)
	var reg sim.ActionRegistry[*zonelayerstate.State]
	action.ZoneLayerSpawnersRequestAction{}.Apply(&sim.Context{Self: layerID}, layer, &reg, nil)
	messages := reg.Take()
	if len(messages) != 1 || messages[0].Dest() != zoneEngineID {
		t.Fatalf("the messages are %v, want one to the zone", messages)
	}
	sent := messages[0].(*sim.ActionMessage[*zonestate.State])
	if _, ok := sent.OnFail().(onfail.Retry); !ok ||
		sent.Actions[0] != (action.ZoneSpawnersSendAction{ZoneLayerID: layerID}) {
		t.Fatalf("the zone is told %+v with %T", sent.Actions[0], sent.OnFail())
	}
}

func TestTheZoneSendsItsSpawnersToAZoneLayerOnlyOnceItListsIt(t *testing.T) {
	layerID := sim.NewStateID(state.ZoneLayerType, 5)
	zone := aZone(t, 50)
	zone.AddSpawner(aSpawnerSpec(), aTemplate(), state.Group{ID: 4})
	zone.AddSpawner(aSpawnerSpec(), aTemplate(), state.Group{ID: 5})
	ask := action.ZoneSpawnersSendAction{ZoneLayerID: layerID}
	var reg sim.ActionRegistry[*zonestate.State]

	ask.Apply(&sim.Context{Self: zoneEngineID}, zone, &reg, nil)
	if len(reg.Take()) != 0 || len(reg.TakeSelf()) != 1 {
		t.Fatal("a zone that does not list the zonelayer yet sent spawners or did not wait")
	}

	zone.AddZoneLayer(layerID, 10)
	ask.Apply(&sim.Context{Self: zoneEngineID}, zone, &reg, nil)
	messages := reg.Take()
	if len(messages) != 2 || len(reg.TakeSelf()) != 0 {
		t.Fatalf("the zone sent %d messages, want one for each of its two spawners", len(messages))
	}
	for index, message := range messages {
		sent := message.(*sim.ActionMessage[*zonelayerstate.State])
		add, ok := sent.Actions[0].(action.ZoneLayerSpawnerAddAction)
		if _, retry := sent.OnFail().(onfail.Retry); !ok || !retry || message.Dest() != layerID ||
			add.Spawner.ID() != state.EntityID(index+1) {
			t.Fatalf("message %d is %+v to %v", index, sent.Actions[0], message.Dest())
		}
	}
}
