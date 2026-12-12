package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	hiddenevent "github.com/huykingsofm/project-b/server/game/sim/state/hidden/event"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// The engines of the tests of the hidden engine, and where the character of the tests stands.
var (
	hiddenTestWorldID  = sim.NewStateID(state.WorldType, 1)
	hiddenTestZoneID   = sim.NewStateID(state.ZoneType, 1)
	hiddenTestLayerID  = sim.NewStateID(state.ZoneLayerType, 1)
	hiddenTestHiddenID = sim.NewStateID(state.HiddenType, 1)
	hiddenTestAt       = state.Vec{X: 200, Y: 160}
)

func TestAHiddenCharacterLeavesForTheHiddenEngineWithWhereItStoodAndTheRealTime(t *testing.T) {
	for _, test := range []struct {
		name       string
		health     int32
		wantHealth int32
		wantFrom   state.Vec
	}{
		{name: "a living character keeps its health and its place", health: 60, wantHealth: 60,
			wantFrom: hiddenTestAt},
		{name: "a dead character is healed and comes back at the spawn", health: 0,
			wantHealth: 100, wantFrom: state.Vec{X: -1, Y: -1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			layer := hiddenTestLayer(test.health)
			store := publishHiddenTestWorld(t, true, 2, layer)
			registry := hiddenTestRegistry[*zonelayerstate.State](t, store, hiddenTestLayerID)

			(action.ZoneLayerCharacterHideAction{CharacterID: 1}).Apply(
				&sim.Context{Tick: 10, Self: hiddenTestLayerID}, layer, registry,
				sim.NewPlan[*zonelayerstate.State](),
			)

			if layer.CharacterCount() != 0 {
				t.Fatal("the character still stands in the zonelayer")
			}
			messages := registry.Take()
			if len(messages) != 1 {
				t.Fatalf("%d messages were sent, want one to the hidden engine", len(messages))
			}
			message := messages[0].(*sim.ActionMessage[*hiddenstate.State])
			if _, compensates := message.OnFail().(onfail.Compensate); !compensates ||
				message.To != hiddenTestHiddenID {
				t.Fatalf("the message goes to %v with %T, want the hidden engine with a "+
					"compensation", message.To, message.OnFail())
			}
			hidden := message.Actions[0].(action.HiddenCharacterAddAction).Hidden
			want := hiddenstate.From{
				ZoneID: hiddenTestZoneID, ZoneLayerID: hiddenTestLayerID, Position: test.wantFrom,
			}
			if hidden.From != want || hidden.HiddenAtUnixMilliseconds != 1_001_000 {
				t.Fatalf("it is hidden from %+v at %d, want %+v at 1001000",
					hidden.From, hidden.HiddenAtUnixMilliseconds, want)
			}
			if hidden.Character.Health() != test.wantHealth {
				t.Fatalf("its health is %d, want %d", hidden.Character.Health(), test.wantHealth)
			}
			if left := attackReadyAt(hidden.Character); left != 10_000 {
				t.Fatalf("its attack is ready in %d ms, want 10000 carried", left)
			}
		})
	}
}

func TestACharacterOfAWorldWithNoHiddenEngineStaysWhereItIs(t *testing.T) {
	layer := hiddenTestLayer(60)
	store := publishHiddenTestWorld(t, false, 2, layer)
	registry := hiddenTestRegistry[*zonelayerstate.State](t, store, hiddenTestLayerID)

	(action.ZoneLayerCharacterHideAction{CharacterID: 1}).Apply(
		&sim.Context{Tick: 10, Self: hiddenTestLayerID}, layer, registry,
		sim.NewPlan[*zonelayerstate.State](),
	)

	if layer.CharacterCount() != 1 || len(registry.Take()) != 0 {
		t.Fatal("the character left a world that has nowhere to hide it")
	}
}

func TestTheHiddenEngineKeepsACharacterOnceAndSaysSo(t *testing.T) {
	hidden := hiddenstate.NewState(hiddenTestWorldID)
	add := action.HiddenCharacterAddAction{Hidden: hiddenTestCharacter(t)}

	for range 2 {
		add.Apply(&sim.Context{Self: hiddenTestHiddenID}, hidden,
			&sim.ActionRegistry[*hiddenstate.State]{}, sim.NewPlan[*hiddenstate.State]())
	}

	events := hidden.TakeEvents()
	if hidden.CharacterCount() != 1 || len(events) != 1 ||
		events[0] != (hiddenevent.CharacterHidden{CharacterID: 1, PlayerID: 31}) {
		t.Fatalf("the engine holds %d characters and said %v, want the character 1 once",
			hidden.CharacterCount(), events)
	}
}

func TestARemovedHiddenCharacterIsForgottenByTheWorld(t *testing.T) {
	hidden := hiddenstate.NewState(hiddenTestWorldID)
	hidden.HideCharacter(hiddenTestCharacter(t))
	hidden.TakeEvents()
	registry := &sim.ActionRegistry[*hiddenstate.State]{}

	for range 2 {
		(action.HiddenCharacterRemoveAction{CharacterID: 1}).Apply(
			&sim.Context{Self: hiddenTestHiddenID}, hidden, registry,
			sim.NewPlan[*hiddenstate.State](),
		)
	}

	messages := registry.Take()
	if hidden.CharacterCount() != 0 || len(messages) != 1 {
		t.Fatalf("the engine holds %d characters and sent %d messages, want none and one",
			hidden.CharacterCount(), len(messages))
	}
	message := messages[0].(*sim.ActionMessage[*worldstate.State])
	if message.To != hiddenTestWorldID ||
		message.Actions[0] != (action.WorldCharacterForgetAction{CharacterID: 1}) {
		t.Fatalf("the message is %+v, want the world to forget the character 1", message)
	}
}

func TestAShownCharacterGoesBackWithTheRealTimeThatPassedTakenOff(t *testing.T) {
	for _, test := range []struct {
		name            string
		layerPublished  bool
		layerFull       bool
		clockUnixMs     uint64 // 0: the clock of the hidden engine was never set
		wantToZoneLayer bool
		wantAttackLeft  uint64
		wantBuffLeft    uint64
	}{
		{name: "4 s later it goes to its place, its cooldown and its buff 4 s nearer the end",
			layerPublished: true, clockUnixMs: 1_004_000, wantToZoneLayer: true,
			wantAttackLeft: 6_000, wantBuffLeft: 1},
		{name: "with a clock never set no time passes",
			layerPublished: true, wantToZoneLayer: true, wantAttackLeft: 10_000,
			wantBuffLeft: 3_000},
		{name: "a zonelayer that is full sends it to the spawn of the zone it stood in",
			layerPublished: true, layerFull: true, clockUnixMs: 1_001_000,
			wantAttackLeft: 9_000, wantBuffLeft: 2_000},
		{name: "a zonelayer that is gone sends it to the spawn of the zone it stood in",
			clockUnixMs: 1_001_000, wantAttackLeft: 9_000, wantBuffLeft: 2_000},
	} {
		t.Run(test.name, func(t *testing.T) {
			var layer *zonelayerstate.State
			if test.layerPublished {
				layer = zonelayerstate.NewState(hiddenTestZoneID, hiddenTestWorldID)
				if test.layerFull {
					layer.AddCharacterEntity(newCharacter(2, "Binh", 100, 3, 12), hiddenTestAt)
				}
			}
			store := publishHiddenTestWorld(t, true, 1, layer)
			hidden := hiddenstate.NewState(hiddenTestWorldID).WithTickMs(1000)
			if test.clockUnixMs != 0 {
				hidden.SyncClock(test.clockUnixMs)
			}
			hidden.HideCharacter(hiddenTestCharacter(t))
			hidden.TakeEvents()
			registry := hiddenTestRegistry[*hiddenstate.State](t, store, hiddenTestHiddenID)

			(action.HiddenCharacterShowAction{CharacterID: 1}).Apply(
				&sim.Context{Self: hiddenTestHiddenID}, hidden, registry,
				sim.NewPlan[*hiddenstate.State](),
			)

			if hidden.CharacterCount() != 0 || len(hidden.TakeEvents()) != 1 {
				t.Fatal("the hidden engine did not let the character go and say so")
			}
			messages := registry.Take()
			if len(messages) != 1 {
				t.Fatalf("%d messages were sent, want one", len(messages))
			}
			var character zonelayerstate.Character
			switch message := messages[0].(type) {
			case *sim.ActionMessage[*zonelayerstate.State]:
				enter := message.Actions[0].(action.ZoneLayerCharacterEnterAction)
				if !test.wantToZoneLayer || message.To != hiddenTestLayerID ||
					enter.At != hiddenTestAt {
					t.Fatalf("it goes to the zonelayer %v at %v", message.To, enter.At)
				}
				character = enter.Character
			case *sim.ActionMessage[*zonestate.State]:
				if test.wantToZoneLayer || message.To != hiddenTestZoneID {
					t.Fatalf("it goes to the zone %v", message.To)
				}
				character = message.Actions[0].(action.ZoneCharacterEnterAction).Character
			default:
				t.Fatalf("the message is a %T", message)
			}
			if left := attackReadyAt(character); left != test.wantAttackLeft {
				t.Fatalf("its attack is ready in %d ms, want %d", left, test.wantAttackLeft)
			}
			if left := character.Modifiers()[0].ExpiresAtTick; left != test.wantBuffLeft {
				t.Fatalf("its buff ends in %d ms, want %d", left, test.wantBuffLeft)
			}
		})
	}
}

func TestACharacterThatIsNotHiddenIsNotShown(t *testing.T) {
	hidden := hiddenstate.NewState(hiddenTestWorldID)
	store := publishHiddenTestWorld(t, true, 1, nil)
	registry := hiddenTestRegistry[*hiddenstate.State](t, store, hiddenTestHiddenID)

	(action.HiddenCharacterShowAction{CharacterID: 1}).Apply(
		&sim.Context{Self: hiddenTestHiddenID}, hidden, registry, sim.NewPlan[*hiddenstate.State](),
	)

	if len(registry.Take()) != 0 || len(hidden.TakeEvents()) != 0 {
		t.Fatal("a character that is not hidden was shown")
	}
}

// hiddenTestLayer is a zonelayer of 100 ms a tick at the tick 10, whose clock said 1000000 at the
// tick 0, with the character 1 of the health at hiddenTestAt, its attack ready at the tick 110.
func hiddenTestLayer(health int32) *zonelayerstate.State {
	layer := zonelayerstate.NewState(hiddenTestZoneID, hiddenTestWorldID).WithTickMs(100)
	layer.SyncClock(1_000_000)
	for range 10 {
		layer.AdvanceTick()
	}
	character := newCharacter(1, "An", 100, 3, 12)
	character.SetHealth(health)
	layer.AddCharacterEntity(character, hiddenTestAt)
	attack, _ := character.SkillByID(action.NormalAttackSkillID)
	layer.SetCharacterSkill(1, state.Skill{ID: attack.ID, ReadyAtTick: 110})
	return layer
}

// hiddenTestCharacter is the character 1 of the player 31 as the hidden engine holds it: hidden
// from hiddenTestAt at 1000000, with 10 s left before its attack is ready and 3 s left of a buff.
func hiddenTestCharacter(t *testing.T) hiddenstate.HiddenCharacter {
	t.Helper()
	layer := zonelayerstate.NewState(hiddenTestZoneID, hiddenTestWorldID).WithTickMs(100)
	character := newCharacter(1, "An", 100, 3, 12)
	character.SetPlayerID(31)
	layer.AddCharacterEntity(character, hiddenTestAt)
	attack, _ := character.SkillByID(action.NormalAttackSkillID)
	layer.SetCharacterSkill(1, state.Skill{ID: attack.ID, ReadyAtTick: 100})
	layer.AddCharacterModifier(1, state.Modifier{
		Stat: state.StatPhysicalAttack, Amount: 10, Kind: state.FlatModifierKind,
		ExpiresAtTick: 30, Audience: state.OwnModifierAudience,
	})
	left, ok := layer.RemoveCharacterEntityToMove(1)
	if !ok {
		t.Fatal("the character was not in the zonelayer")
	}
	left.Leave(0, 100)
	return hiddenstate.HiddenCharacter{
		Character: left,
		From: hiddenstate.From{
			ZoneID: hiddenTestZoneID, ZoneLayerID: hiddenTestLayerID, Position: hiddenTestAt,
		},
		HiddenAtUnixMilliseconds: 1_000_000,
	}
}

// publishHiddenTestWorld publishes the world, with its hidden engine or with none, the zone with a
// zonelayer of the capacity, and the zonelayer when it is given.
func publishHiddenTestWorld(
	t *testing.T, withHidden bool, capacity int32, layer *zonelayerstate.State,
) *stable.StateStore {
	t.Helper()
	world := worldstate.NewState()
	world.HandleDirective(nil, nil, sim.DirectiveResponse{
		Kind: sim.DirectiveCreateEngine, Tag: []byte{worldstate.TagZone}, Engine: hiddenTestZoneID,
	})
	if withHidden {
		world.HandleDirective(nil, nil, sim.DirectiveResponse{
			Kind: sim.DirectiveCreateEngine, Tag: []byte{worldstate.TagHidden},
			Engine: hiddenTestHiddenID,
		})
	}
	zone := zonestate.NewState(
		hiddenTestWorldID, tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil),
	)
	zone.AddZoneLayer(hiddenTestLayerID, capacity)
	store := stable.NewStateStore()
	store.Publish(hiddenTestWorldID, world.Clone())
	store.Publish(hiddenTestZoneID, zone.Clone())
	if layer != nil {
		store.Publish(hiddenTestLayerID, layer.Clone())
	}
	return store
}

// hiddenTestRegistry is the registry of the engine self, which reads what the store published.
func hiddenTestRegistry[S sim.State](
	t *testing.T, store *stable.StateStore, self sim.StateID,
) *sim.ActionRegistry[S] {
	return &sim.ActionRegistry[S]{
		StartConfig: testkit.ConfigSnapshot(t), Stable: store.View(self, &eventlog.MemLog{}),
	}
}

// attackReadyAt is when the normal attack of the character is ready: the milliseconds left, for a
// character between zonelayers.
func attackReadyAt(character zonelayerstate.Character) uint64 {
	attack, _ := character.SkillByID(action.NormalAttackSkillID)
	return attack.ReadyAtTick
}
