package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	hiddenstate "github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
)

func TestAPlayerJoinsWithItsCharacterOutOfTheHiddenEngine(t *testing.T) {
	for _, test := range []struct {
		name      string
		hasHidden bool
		join      action.WorldPlayerJoinAction
		wantShown bool
	}{
		{name: "the character of the player is shown", hasHidden: true,
			join: action.WorldPlayerJoinAction{PlayerID: 5, CharacterID: 1}, wantShown: true},
		{name: "a character that the player does not play is not", hasHidden: true,
			join: action.WorldPlayerJoinAction{PlayerID: 5, CharacterID: 2}},
		{name: "a player with no character has nothing to show", hasHidden: true,
			join: action.WorldPlayerJoinAction{PlayerID: 6, CharacterID: 1}},
		{name: "a world with no hidden engine has nowhere to ask",
			join: action.WorldPlayerJoinAction{PlayerID: 5, CharacterID: 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			worldState, reg := worldWithHiddenTestHiddenID(t, test.hasHidden)
			worldState.CreateCharacterOfPlayer(5, "An")

			test.join.Apply(
				&sim.Context{Tick: 10, Self: 9}, worldState, reg, sim.NewPlan[*worldstate.State](),
			)

			messages := reg.Take()
			if !test.wantShown {
				if len(messages) != 0 {
					t.Fatalf("%d messages were sent, want none", len(messages))
				}
				return
			}
			if len(messages) != 1 {
				t.Fatalf("%d messages were sent, want one to the hidden engine", len(messages))
			}
			message := messages[0].(*sim.ActionMessage[*hiddenstate.State])
			_, retries := message.OnFail().(onfail.Retry)
			if message.To != hiddenTestHiddenID || !retries ||
				message.Actions[0] != (action.HiddenCharacterShowAction{CharacterID: 1}) {
				t.Fatalf("the message is %+v with %T, want the show of the character 1, again "+
					"until it is taken", message, message.OnFail())
			}
		})
	}
}
