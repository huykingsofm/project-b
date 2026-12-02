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
	st := worldstate.NewState()
	reg := &sim.ActionRegistry[*worldstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	template := aTemplate()
	at := state.Vec{X: 300, Y: 400}
	create := action.WorldCharacterCreateAction{
		Template: template, Group: 4, SpawnerID: 2, ZoneLayerID: 77, At: at,
	}
	create.Apply(&sim.Context{Tick: 5, Self: 9}, st, reg, sim.NewPlan[*worldstate.State]())
	create.Apply(&sim.Context{Tick: 5, Self: 9}, st, reg, sim.NewPlan[*worldstate.State]())

	messages := reg.Take()
	if len(messages) != 2 {
		t.Fatalf("%d messages were sent, want one for each character", len(messages))
	}
	for i, message := range messages {
		sent := message.(*sim.ActionMessage[*zonelayerstate.State])
		enter := sent.Actions[0].(action.ZoneLayerCharacterEnterAction)
		c := enter.Character
		if sent.To != 77 || enter.At != at || c.CharacterID() != state.CharacterID(i+1) {
			t.Fatalf("message %d goes to %v at %v with %d", i, sent.To, enter.At, c.CharacterID())
		}
		if c.Name() != "Thỏ" || c.MaxHealth() != 10 || c.SpeedPerSecond() != 120 ||
			c.Radius() != 16 || c.Species() != state.SpeciesRabbit || c.SpawnerID() != 2 ||
			c.CorpseTicks() != 100 ||
			c.Group() != (state.Group{ID: 4, ShareSight: true}) || c.PlayerID() != 0 ||
			c.Auto() != template.Auto {
			t.Fatalf("the character is %+v", c)
		}
		if _, ok := sent.OnFail().(onfail.Drop); !ok {
			t.Fatalf("the message has the on-fail %T, want Drop", sent.OnFail())
		}
	}
	if id := st.NewCharacterID(); id != 3 {
		t.Fatalf("the next ID is %d, want 3: the world never gives an ID twice", id)
	}
}

func TestAGroupThatTheWorldRegistersHasTheIDOneAboveTheLargestItKeeps(t *testing.T) {
	st := worldstate.NewState()
	if first := st.RegisterGroup(); first != (state.Group{ID: 1, ShareSight: true}) {
		t.Fatalf("the first group is %+v, want 1", first)
	}
	st.AddGroupIfMissing(40)
	if next := st.RegisterGroup(); next.ID != 41 {
		t.Fatalf("the group after 40 is %d, want 41", next.ID)
	}
}
