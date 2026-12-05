package action_test

import (
	"github.com/huykingsofm/project-b/server/game/testkit"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
)

// aWorldWithTwoZones is a world that knows two zones, and the registry that an action of it is
// applied with.
func aWorldWithTwoZones(t *testing.T) (*worldstate.State, *sim.ActionRegistry[*worldstate.State]) {
	worldState := worldstate.NewState()
	worldState.AddZone(sim.NewStateID(state.ZoneType, 1))
	worldState.AddZone(sim.NewStateID(state.ZoneType, 2))
	return worldState, &sim.ActionRegistry[*worldstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
	}
}

func TestAPlayerThatJoinsHasACharacterSentToTheFirstZoneAndIsTold(t *testing.T) {
	worldState, reg := aWorldWithTwoZones(t)
	join := action.WorldPlayerJoinAction{PlayerID: 5, Name: "An"}

	join.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	messages := reg.Take()
	if len(messages) != 1 {
		t.Fatalf("%d messages were sent, want one", len(messages))
	}
	message := messages[0].(*sim.ActionMessage[*zonestate.State])
	if message.To != sim.NewStateID(state.ZoneType, 1) {
		t.Fatalf("the message goes to %v, want the first zone", message.To)
	}
	enter := message.Actions[0].(action.ZoneCharacterEnterAction)
	character := enter.Character
	if character.CharacterID() != 1 || character.Name() != "An" || character.PlayerID() != 5 ||
		character.Stats().MaxHealth != 100 || character.Stats().SpeedPerSecond != 3 ||
		character.Stats().SightUnits != 1024 {
		t.Fatalf("the character is %+v", character)
	}
	joined, want := worldState.TakeEvents(), event.PlayerJoined{
		PlayerID: 5, CharacterID: 1, Name: "An",
	}
	if len(joined) != 1 || joined[0] != want {
		t.Fatalf("the events are %v, want the player told it joined with the character 1", joined)
	}
}

func TestACharacterThatCannotBeDeliveredToTheZoneIsForgottenAgainByTheWorld(t *testing.T) {
	worldState, reg := aWorldWithTwoZones(t)
	join := action.WorldPlayerJoinAction{PlayerID: 5, Name: "An"}
	join.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())
	worldState.TakeEvents()

	message := reg.Take()[0].(*sim.ActionMessage[*zonestate.State])
	compensate, ok := message.OnFail().(onfail.Compensate)
	if !ok {
		t.Fatalf("the message has the on-fail %T, want Compensate", message.OnFail())
	}
	undo := compensate.With.(*sim.ActionMessage[*worldstate.State])
	if undo.To != 9 || undo.Actions[0] != (action.WorldCharacterForgetAction{CharacterID: 1}) {
		t.Fatalf("the world answers a failure with %+v, want to forget the character 1", undo)
	}
}

func TestAPlayerThatJoinsAgainIsToldOfItsCharacterAndNoCharacterIsSent(t *testing.T) {
	worldState, reg := aWorldWithTwoZones(t)
	join := action.WorldPlayerJoinAction{PlayerID: 5, Name: "An"}
	join.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())
	reg.Take()
	worldState.TakeEvents()

	again := action.WorldPlayerJoinAction{PlayerID: 5, Name: "another name"}
	again.Apply(&sim.Context{Tick: 11, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	if messages := reg.Take(); len(messages) != 0 {
		t.Fatalf("%d messages were sent, want none: the character is there already", len(messages))
	}
	joined, want := worldState.TakeEvents(),
		event.PlayerJoined{PlayerID: 5, CharacterID: 1, Name: "An"}
	if len(joined) != 1 || joined[0] != want {
		t.Fatalf("the events are %v, want the character that the player has", joined)
	}
}

func TestAWorldThatKnowsNoZoneHasNowhereToPutAPlayer(t *testing.T) {
	worldState := worldstate.NewState()
	reg := &sim.ActionRegistry[*worldstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	join := action.WorldPlayerJoinAction{PlayerID: 5, Name: "An"}

	join.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	if _, ok := worldState.CharacterOfPlayer(5); ok || len(
		worldState.TakeEvents(),
	) != 0 || len(reg.Take()) != 0 {
		t.Fatal("a player was given a character in a world with no zone")
	}
}

func TestAPlayerThatJoinsWithAGroupGetsACharacterInItAndTheWorldKeepsTheGroup(t *testing.T) {
	worldState, reg := aWorldWithTwoZones(t)
	action.WorldPlayerJoinAction{PlayerID: 5, Name: "An", GroupID: 7}.Apply(
		&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State](),
	)
	message := reg.Take()[0].(*sim.ActionMessage[*zonestate.State])
	got := message.Actions[0].(action.ZoneCharacterEnterAction).Character.Group()
	if want := (state.Group{ID: 7, ShareSight: true}); got != want {
		t.Fatalf("the character is in %+v, want %+v", got, want)
	}
	if again := worldState.AddGroupIfMissing(7); again != got {
		t.Fatalf("the world keeps %+v for the group, want %+v", again, got)
	}
}

func TestAPlayerThatJoinsWithoutAGroupGetsACharacterInNone(t *testing.T) {
	worldState, reg := aWorldWithTwoZones(t)
	action.WorldPlayerJoinAction{PlayerID: 5, Name: "An"}.Apply(
		&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State](),
	)
	message := reg.Take()[0].(*sim.ActionMessage[*zonestate.State])
	enter := message.Actions[0].(action.ZoneCharacterEnterAction)
	if got := enter.Character.Group(); got != (state.Group{}) {
		t.Fatalf("the character is in %+v, want no group", got)
	}
}
