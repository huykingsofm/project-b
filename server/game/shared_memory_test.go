package game_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// A caller that keeps the character it sent (a gateway, an adapter that saves it) and reads it
// while the engine runs must not race with the engine: the state that the character enters owns its
// own copy of it (R13).
func TestACallerThatKeepsTheCharacterItSentCanReadItWhileTheEngineChangesItsCooldowns(
	t *testing.T,
) {
	c, _, _ := testkit.NewWorld(t, 1, 0)
	kept := testkit.NewCharacter(1, "An", 100, 1000, 0)
	kept.SetCooldown(zonelayerstate.CooldownKey(60000), 7)
	kept.SetCooldown(action.ZoneLayerCharacterNormalAttackTriggerActionCooldownKey, 5)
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
			command.ZoneLayerCharacterNormalAttackTriggerCommand{CharacterID: 1, TargetID: 2},
		)
		c.ZoneLayer(testkit.Layer1).SendCommand(
			command.ZoneLayerCharacterMoveToCommand{
				CharacterID: 1, Points: []state.Vec{testkit.EastExitPoint},
			},
		)
		// the caller reads what it kept, as a gateway that saves the character would
		_ = len(kept.CooldownKeys())
		time.Sleep(time.Millisecond)
	}
	cancel()
	wg.Wait()

	if got, _ := kept.CooldownUntil(
		action.ZoneLayerCharacterNormalAttackTriggerActionCooldownKey,
	); got != 5 {
		t.Fatalf("the engine changed the cooldown of the character that was sent: %d, want 5", got)
	}
	if len(kept.CooldownKeys()) != 2 {
		t.Fatalf(
			"the engine changed the cooldowns of the character that was sent: %d of them, want 2",
			len(kept.CooldownKeys()),
		)
	}
}
