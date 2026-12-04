package game_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// A caller that keeps the character it sent (a gateway, an adapter that saves it) and reads it
// while the engine runs must not race with the engine: the action that makes it enter hands the
// state a copy of it (R13).
func TestACallerThatKeepsTheCharacterItSentCanReadItWhileTheEngineChangesItsSkills(
	t *testing.T,
) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	kept := testkit.NewCharacter(1, "An", 100, 1000, 0)
	kept.SetSkills(state.Skills{action.NewNormalAttackSkill(64, 10_000, 5)})
	target := testkit.NewCharacter(2, "Binh", 1000, 1000, 0)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Go(func() {
		if err := c.Run(ctx, time.Millisecond); err != nil {
			t.Error(err)
		}
	})

	c.Zone(testkit.Zone1).SendCommand(command.ZoneCharacterEnterCommand{Character: kept})
	c.Zone(testkit.Zone1).SendCommand(command.ZoneCharacterEnterCommand{Character: target})
	time.Sleep(20 * time.Millisecond)

	deadline := time.Now().Add(150 * time.Millisecond)
	for time.Now().Before(deadline) {
		c.ZoneLayer(testkit.Layer1).SendCommand(
			command.ZoneLayerCharacterSkillCastCommand{
				CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2,
			},
		)
		c.ZoneLayer(testkit.Layer1).SendCommand(
			command.ZoneLayerCharacterMoveToCommand{
				CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
			},
		)
		// the caller reads what it kept, as a gateway that saves the character would
		_ = kept.Skills()
		time.Sleep(time.Millisecond)
	}
	cancel()
	wg.Wait()

	kept2, _ := kept.SkillByID(action.NormalAttackSkillID)
	if got := kept2.(action.NormalAttackSkill).ReadyAtTick(); got != 0 {
		t.Fatalf("the engine used the skill of the character that was sent: ready at %d", got)
	}
}
