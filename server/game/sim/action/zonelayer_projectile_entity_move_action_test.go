package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// aDragonFlightWorld is a zonelayer of ticks of 50 ms with the character 1 at (800, 800), who owns
// dragon flight with the numbers of the test configuration (443 units of range, from 42, a radius
// of 42, 406 units a second, 150 percent, 3 s) and a magic attack of 20, and the characters 2 to
// 6, each with a body of radius 24 and 100 health, at the positions given.
func aDragonFlightWorld(t *testing.T) (
	*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State],
) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	dragonFlight, _ := action.NewSkill("dragon_flight", "player", testkit.ConfigSnapshot(t))
	zoneLayerState.AddCharacterEntity(
		aFighter(1, state.CharacterStats{MaxHealth: 100, MagicAttack: 20},
			state.Skills{dragonFlight}),
		state.Vec{X: 800, Y: 800},
	)
	for id, at := range map[state.CharacterID]state.Vec{
		2: {X: 900, Y: 800},  // on the line
		3: {X: 1000, Y: 860}, // its body 36 units from the line: within the radius
		4: {X: 1100, Y: 870}, // its body 46 units from the line: out of it
		5: {X: 700, Y: 800},  // behind the caster
		6: {X: 1310, Y: 800}, // its body 43 units past the end of the range
	} {
		zoneLayerState.AddCharacterEntity(
			aFighter(id, state.CharacterStats{MaxHealth: 100, MagicDefense: 1}, nil), at,
		)
	}
	return zoneLayerState, &sim.ActionRegistry[*zonelayerstate.State]{}
}

// flyUntilGone runs what the actions set for the next ticks, from the tick, until nothing is set,
// and returns the tick after the last one that ran.
func flyUntilGone(
	zoneLayerState *zonelayerstate.State, reg *sim.ActionRegistry[*zonelayerstate.State],
	tick uint64,
) uint64 {
	for {
		self := reg.TakeSelf()
		if len(self) == 0 {
			return tick
		}
		tick++
		for _, scheduled := range self {
			runTick(zoneLayerState, reg, tick, scheduled.Action)
		}
	}
}

// healthLost is how much health each of the characters 1 to 6 has lost, by its ID.
func healthLost(zoneLayerState *zonelayerstate.State) map[state.CharacterID]int32 {
	lost := map[state.CharacterID]int32{}
	for id := state.CharacterID(1); id <= 6; id++ {
		character, _ := zoneLayerState.CharacterByID(id)
		if character.Health() < 100 {
			lost[id] = 100 - character.Health()
		}
	}
	return lost
}

func TestDragonFlightHitsEachCharacterThatItPassesOnceWithMagicDamage(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)

	runTick(zoneLayerState, reg, 10, action.ZoneLayerCharacterSkillCastAction{
		CharacterID: 1, SkillID: action.DragonFlightSkillID,
		TargetPoint: state.Vec{X: 1200, Y: 800},
	})
	if got := len(zoneLayerState.EntityIDsOfKind(state.ProjectileKindID)); got != 1 {
		t.Fatalf("%d projectiles were thrown, want 1", got)
	}
	last := flyUntilGone(zoneLayerState, reg, 10)

	// 20 * 150 percent, less the magic defense of 1
	want := map[state.CharacterID]int32{2: 29, 3: 29}
	if got := healthLost(zoneLayerState); len(got) != len(want) || got[2] != 29 || got[3] != 29 {
		t.Fatalf("the health lost is %v, want %v", got, want)
	}
	if got := len(zoneLayerState.EntityIDsOfKind(state.ProjectileKindID)); got != 0 {
		t.Fatalf("%d projectiles are left at the end of the range", got)
	}
	// 401 units at 20 units a tick (406 a second in ticks of 50 ms, rounded): 21 ticks of flight
	if last != 31 {
		t.Fatalf("the projectile was taken out at the tick %d, want 31", last)
	}
	hits := 0
	for _, told := range zoneLayerState.TakeEvents() {
		switch told := told.(type) {
		case zonelayerevent.ProjectileAppeared:
			if told.Flight.SkillID != action.DragonFlightSkillID {
				t.Fatalf("the projectile is told as one of the skill %d", told.Flight.SkillID)
			}
		case zonelayerevent.EntityHealthChanged:
			hits++
			if told.SkillID != action.DragonFlightSkillID {
				t.Fatalf("a hit of the dragon flight is told as one of the skill %d", told.SkillID)
			}
		}
	}
	if hits != 2 {
		t.Fatalf("%d hits were told, want 2", hits)
	}
}

func TestDragonFlightIsNotCastBeforeItsCooldownOrAtTheCaster(t *testing.T) {
	zoneLayerState, reg := aDragonFlightWorld(t)
	cast := func(tick uint64, at state.Vec) {
		runTick(zoneLayerState, reg, tick, action.ZoneLayerCharacterDragonFlightTriggerAction{
			CharacterID: 1, TargetPoint: at,
		})
	}

	cast(10, state.Vec{X: 800, Y: 800})
	cast(10, state.Vec{X: 800, Y: 900})
	// 3 s are 60 ticks of 50 ms
	cast(69, state.Vec{X: 800, Y: 900})
	thrown := len(zoneLayerState.EntityIDsOfKind(state.ProjectileKindID))
	cast(70, state.Vec{X: 800, Y: 900})

	if after := len(zoneLayerState.EntityIDsOfKind(state.ProjectileKindID)); thrown != 1 ||
		after != 2 {
		t.Fatalf("%d then %d projectiles, want 1 then 2", thrown, after)
	}
}
