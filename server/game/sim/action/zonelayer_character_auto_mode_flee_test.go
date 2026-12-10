package action_test

import (
	"math/rand/v2"
	"sort"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// TestAPigThatIsNearAPersonRunsAwayEveryTickWithNoStop runs the auto mode and the walks of a pig,
// tick by tick, with a person standing next to it: it moves in each tick that it runs away.
func TestAPigThatIsNearAPersonRunsAwayEveryTickWithNoStop(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	pig, err := zonelayerstate.NewCharacterOfTemplate(autoMonster, state.CharacterTemplate{
		Species: state.SpeciesPig, Name: "pig",
		Stats: state.CharacterStats{
			MaxHealth: 10, WalkSpeedPerSecond: 200, RunSpeedBonusPerSecond: 40, Radius: 16,
			SightUnits: 512,
		},
		Skills: state.Skills{state.Skill{ID: action.NormalAttackSkillID}}, CorpseTicks: 100,
		Auto: state.AutoMode{
			Enabled: true, PatrolRange: 32_000, PatrolMovePercent: 40, PatrolMaxDistance: 300,
			ActivityRange: 32_000, ReactionTicks: 10, HitReaction: state.HitReactionFlee,
			AlarmTicks: 200, RunWhen: state.RunThreatened, ThreatRange: 100, FleeMinDistance: 200,
		},
	}, state.Group{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	pig.SetAutoHome(state.Vec{X: 1600, Y: 1600})
	zoneLayerState.AddCharacterEntity(pig, state.Vec{X: 1600, Y: 1600})
	zoneLayerState.AddCharacterEntity(
		newCharacter(autoPlayer, "person", 100, 200, 24), state.Vec{X: 1550, Y: 1600},
	)
	tiles := tilemaptest.New(t, 200, 200, state.Vec{X: 96, Y: 96}, nil)
	registry := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshot(t),
		Stable:      testStable{zone: zonestate.NewState(9, tiles)},
	}
	queue := []sim.ScheduledAction[*zonelayerstate.State]{{
		At: 10, Action: action.ZoneLayerCharacterAutoModeRunAction{CharacterID: autoMonster},
	}}
	var before state.Vec
	for tick := uint64(10); tick < 130; tick++ {
		registry.Begin(tick)
		sort.SliceStable(queue, func(i, j int) bool { return queue[i].At < queue[j].At })
		var due []sim.Action[*zonelayerstate.State]
		later := queue[:0]
		for _, scheduled := range queue {
			if scheduled.At <= tick {
				due = append(due, scheduled.Action)
			} else {
				later = append(later, scheduled)
			}
		}
		queue = later
		plan := sim.NewPlan[*zonelayerstate.State]()
		plan.Build(due)
		for {
			entry, ok := plan.Next(8)
			if !ok {
				break
			}
			entry.Action().Apply(&sim.Context{
				Tick: tick, Self: 1, Rand: rand.New(rand.NewPCG(tick, 7)),
			}, zoneLayerState, registry, plan)
		}
		queue = append(queue, registry.TakeSelf()...)
		body, _ := zoneLayerState.CharacterEntityByCharacterID(autoMonster)
		if tick > 11 && body.Position() == before {
			t.Fatalf("the pig stood still in tick %d while it ran away from the person", tick)
		}
		before = body.Position()
	}
}
