package command_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

type translator interface {
	Translate() []sim.Action[*zonelayerstate.State]
}

func TestEveryOrderThatControlsTheCharacterTurnsItsAutoModeOffFirst(t *testing.T) {
	const character = state.CharacterID(7)
	orders := map[string]translator{
		"a move": command.ZoneLayerCharacterMoveToCommand{
			CharacterID: character, Points: []state.Vec{{X: 10, Y: 10}},
		},
		"a skill": command.ZoneLayerCharacterSkillCastCommand{
			CharacterID: character, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
		},
		"a pick up": command.ZoneLayerCharacterItemPickupCommand{CharacterID: character},
		"an exit":   command.ZoneLayerCharacterExitToCommand{CharacterID: character},
	}
	for name, order := range orders {
		actions := order.Translate()
		off := action.ZoneLayerCharacterAutoModeSetAction{CharacterID: character}
		if len(actions) == 0 || actions[0] != sim.Action[*zonelayerstate.State](off) {
			t.Errorf("%s does not begin by turning the auto mode off: %v", name, actions)
		}
	}
}

func TestAChatLineLeavesTheAutoModeAlone(t *testing.T) {
	for _, translated := range (command.ZoneLayerChatSendCommand{FromID: 7,
		Text: "hi"}).Translate() {
		if _, isSet := translated.(action.ZoneLayerCharacterAutoModeSetAction); isSet {
			t.Fatal("a chat line turns the auto mode off")
		}
	}
}
