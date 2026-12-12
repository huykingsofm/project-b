package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// worldWithHiddenTestHiddenID is a world that knows two zones and has the hidden engine
// hiddenTestHiddenID, or none, with the registry that an action of it is applied with.
func worldWithHiddenTestHiddenID(
	t *testing.T, hasHidden bool,
) (*worldstate.State, *sim.ActionRegistry[*worldstate.State]) {
	t.Helper()
	worldState := worldstate.NewState()
	worldState.AddZone(sim.NewStateID(state.ZoneType, 1))
	worldState.AddZone(sim.NewStateID(state.ZoneType, 2))
	if hasHidden {
		worldState.HandleDirective(nil, nil, sim.DirectiveResponse{
			Kind: sim.DirectiveCreateEngine, Tag: []byte{worldstate.TagHidden},
			Engine: hiddenTestHiddenID,
		})
	}
	return worldState, &sim.ActionRegistry[*worldstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
	}
}

// createdCharacterOf is the hidden character that the only message that the world sent carries.
func createdCharacterOf(
	t *testing.T, messages []sim.Message,
) (*sim.ActionMessage[*hiddenstate.State], hiddenstate.HiddenCharacter) {
	t.Helper()
	if len(messages) != 1 {
		t.Fatalf("%d messages were sent, want one to the hidden engine", len(messages))
	}
	message := messages[0].(*sim.ActionMessage[*hiddenstate.State])
	if message.To != hiddenTestHiddenID {
		t.Fatalf("the message goes to %v, want the hidden engine", message.To)
	}
	return message, message.Actions[0].(action.HiddenCharacterAddAction).Hidden
}

func TestANewCharacterIsKeptInTheHiddenEngineAndThePlayerIsTold(t *testing.T) {
	worldState, reg := worldWithHiddenTestHiddenID(t, true)
	create := action.WorldPlayerCharacterCreateAction{
		PlayerID: 5, Name: "An", LookID: 1, StartZone: 1,
	}

	create.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	_, hidden := createdCharacterOf(t, reg.Take())
	character := hidden.Character
	if character.CharacterID() != 1 || character.Name() != "An" || character.PlayerID() != 5 ||
		character.LookID() != 1 ||
		character.Stats().MaxHealth != 10_000 || character.Stats().WalkSpeedPerSecond != 3 ||
		character.Stats().SightUnits != 1024 {
		t.Fatalf("the character is %+v", character)
	}
	if want := (hiddenstate.From{ZoneID: worldState.ZoneIDs()[0]}); hidden.From != want {
		t.Fatalf("a new character comes from %+v, want %+v: the zone it starts in, with no "+
			"zonelayer, so it comes out at the spawn", hidden.From, want)
	}
	created, want := worldState.TakeEvents(), event.PlayerCharacterCreated{
		PlayerID: 5, CharacterID: 1, Name: "An",
	}
	if len(created) != 1 || created[0] != want {
		t.Fatalf("the events are %v, want the player told of the character 1", created)
	}
}

func TestANewCharacterThatCannotBeDeliveredIsForgottenAgainByTheWorld(t *testing.T) {
	worldState, reg := worldWithHiddenTestHiddenID(t, true)
	create := action.WorldPlayerCharacterCreateAction{
		PlayerID: 5, Name: "An", LookID: 1, StartZone: 1,
	}
	create.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	message, _ := createdCharacterOf(t, reg.Take())
	compensate, ok := message.OnFail().(onfail.Compensate)
	if !ok {
		t.Fatalf("the message has the on-fail %T, want Compensate", message.OnFail())
	}
	undo := compensate.With.(*sim.ActionMessage[*worldstate.State])
	if undo.To != 9 || undo.Actions[0] != (action.WorldCharacterForgetAction{CharacterID: 1}) {
		t.Fatalf("the world answers a failure with %+v, want to forget the character 1", undo)
	}
}

func TestAPlayerThatHasACharacterGetsNoSecondOne(t *testing.T) {
	worldState, reg := worldWithHiddenTestHiddenID(t, true)
	create := action.WorldPlayerCharacterCreateAction{
		PlayerID: 5, Name: "An", LookID: 1, StartZone: 1,
	}
	create.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())
	reg.Take()
	worldState.TakeEvents()

	again := action.WorldPlayerCharacterCreateAction{
		PlayerID: 5, Name: "another name", LookID: 1, StartZone: 1,
	}
	again.Apply(&sim.Context{Tick: 11, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	if messages, events := reg.Take(), worldState.TakeEvents(); len(messages) != 0 ||
		len(events) != 0 {
		t.Fatalf("%d messages and the events %v, want none: the player has a character",
			len(messages), events)
	}
	if id, _ := worldState.CharacterOfPlayer(5); id != 1 {
		t.Fatalf("the player plays %d, want the character 1", id)
	}
}

func TestALookThatIsNotOneOfTheLooksOfTheWorldMakesNoCharacter(t *testing.T) {
	for _, lookID := range []state.LookID{0, 3} {
		worldState, reg := worldWithHiddenTestHiddenID(t, true)
		create := action.WorldPlayerCharacterCreateAction{
			PlayerID: 5, Name: "An", LookID: lookID, StartZone: 1,
		}

		create.Apply(
			&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State](),
		)

		if _, ok := worldState.CharacterOfPlayer(5); ok || len(
			worldState.TakeEvents(),
		) != 0 || len(reg.Take()) != 0 {
			t.Fatalf("a player was given a character with the look %d, of 2 looks", lookID)
		}
	}
}

func TestANewCharacterComesOutInTheZoneThatItsPlayerChoseToStartIn(t *testing.T) {
	worldState, reg := worldWithHiddenTestHiddenID(t, true)
	create := action.WorldPlayerCharacterCreateAction{
		PlayerID: 5, Name: "An", LookID: 1, StartZone: 2,
	}

	create.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	_, hidden := createdCharacterOf(t, reg.Take())
	if want := (hiddenstate.From{ZoneID: worldState.ZoneIDs()[1]}); hidden.From != want {
		t.Fatalf("a new character that starts in the zone 2 comes from %+v, want %+v",
			hidden.From, want)
	}
}

func TestAZoneThatIsNotOneToStartInMakesNoCharacter(t *testing.T) {
	for _, startZone := range []int{0, 3} {
		worldState, reg := worldWithHiddenTestHiddenID(t, true)
		create := action.WorldPlayerCharacterCreateAction{
			PlayerID: 5, Name: "An", LookID: 1, StartZone: startZone,
		}

		create.Apply(
			&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State](),
		)

		if _, ok := worldState.CharacterOfPlayer(5); ok || len(
			worldState.TakeEvents(),
		) != 0 || len(reg.Take()) != 0 {
			t.Fatalf("a player was given a character that starts in the zone %d, of the "+
				"zones 1 and 2 to start in", startZone)
		}
	}
}

func TestAWorldWithNoHiddenEngineMakesNoCharacter(t *testing.T) {
	worldState, reg := worldWithHiddenTestHiddenID(t, false)
	create := action.WorldPlayerCharacterCreateAction{
		PlayerID: 5, Name: "An", LookID: 1, StartZone: 1,
	}

	create.Apply(&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	if _, ok := worldState.CharacterOfPlayer(5); ok || len(
		worldState.TakeEvents(),
	) != 0 || len(reg.Take()) != 0 {
		t.Fatal("a player was given a character in a world with no hidden engine")
	}
}

func TestANewCharacterIsInTheGroupThatThePlayerGaveAndTheWorldKeepsIt(t *testing.T) {
	for _, test := range []struct {
		name    string
		groupID state.GroupID
		want    state.Group
	}{
		{name: "a group", groupID: 7, want: state.Group{ID: 7, ShareSight: true}},
		{name: "no group", groupID: 0, want: state.Group{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			worldState, reg := worldWithHiddenTestHiddenID(t, true)
			action.WorldPlayerCharacterCreateAction{
				PlayerID: 5, Name: "An", GroupID: test.groupID, LookID: 1, StartZone: 1,
			}.Apply(
				&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State](),
			)
			_, hidden := createdCharacterOf(t, reg.Take())
			if got := hidden.Character.Group(); got != test.want {
				t.Fatalf("the character is in %+v, want %+v", got, test.want)
			}
			if again := worldState.AddGroupIfMissing(test.groupID); again != test.want {
				t.Fatalf("the world keeps %+v for the group, want %+v", again, test.want)
			}
		})
	}
}
