package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

func TestTheWorldMakesACharacterOfATemplateWithTheNextIDAndSendsItToTheZonelayer(t *testing.T) {
	worldState := worldstate.NewState()
	reg := &sim.ActionRegistry[*worldstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	template := aTemplate()
	at := state.Vec{X: 300, Y: 400}
	create := action.WorldCharacterCreateAction{
		Template: template, Group: 4, SpawnerID: 2, ZoneLayerID: 77, At: at,
	}
	create.Apply(&sim.Context{Tick: 5, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())
	create.Apply(&sim.Context{Tick: 5, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State]())

	messages := reg.Take()
	if len(messages) != 2 {
		t.Fatalf("%d messages were sent, want one for each character", len(messages))
	}
	for index, message := range messages {
		sent := message.(*sim.ActionMessage[*zonelayerstate.State])
		enter := sent.Actions[0].(action.ZoneLayerCharacterEnterAction)
		character := enter.Character
		if sent.To != 77 || enter.At != at || character.CharacterID() != state.CharacterID(
			index+1,
		) {
			t.Fatalf(
				"message %d goes to %v at %v with %d", index, sent.To, enter.At,
				character.CharacterID(),
			)
		}
		if character.Name() != "" || character.Stats().MaxHealth != 10 ||
			character.Stats().WalkSpeedPerSecond != 120 ||
			character.Stats().Radius != 16 || character.Species() != state.SpeciesRabbit ||
			character.SpawnerID() != 2 ||
			character.CorpseTicks() != 100 ||
			character.Group() != (state.Group{ID: 4, ShareSight: true}) ||
			character.PlayerID() != 0 ||
			character.Auto() != template.Auto {
			t.Fatalf("the character is %+v", character)
		}
		if _, ok := sent.OnFail().(onfail.Drop); !ok {
			t.Fatalf("the message has the on-fail %T, want Drop", sent.OnFail())
		}
	}
	if id := worldState.NewCharacterID(); id != 3 {
		t.Fatalf("the next ID is %d, want 3: the world never gives an ID twice", id)
	}
}

func TestAGroupThatTheWorldRegistersHasTheIDOneAboveTheLargestItKeeps(t *testing.T) {
	worldState := worldstate.NewState()
	if first := worldState.RegisterGroup(); first != (state.Group{ID: 1, ShareSight: true}) {
		t.Fatalf("the first group is %+v, want 1", first)
	}
	worldState.AddGroupIfMissing(40)
	if next := worldState.RegisterGroup(); next.ID != 41 {
		t.Fatalf("the group after 40 is %d, want 41", next.ID)
	}
}
