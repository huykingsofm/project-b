package action_test

import (
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// theBreakthroughTick is the tick that a breakthrough is tried at in these tests (50 ms a tick).
const theBreakthroughTick = 10

// Overrides of the test configuration that decide the outcome whatever the generator says: a
// chance of 0 fails, and a pill that adds a whole makes the chance the greatest, a whole.
var (
	alwaysFails    = map[string]string{"cultivation.person.breakthrough.greatest_basis_points": "0"}
	alwaysSucceeds = map[string]string{
		"cultivation.person.breakthrough.greatest_basis_points": "10000",
		"cultivation.person.breakthrough.pill_basis_points":     "10000",
	}
)

// aBreakthroughWorld is a person of the player 1 with 100 health in a zonelayer, at the progress
// given and with 5 qi refining pills and 5 foundation pills, under the test configuration with the
// overrides. It returns the IDs of the stack of each kind of pill.
func aBreakthroughWorld(
	t *testing.T, overrides map[string]string, progress state.CharacterProgress,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State], [2]state.InventoryItemID) {
	t.Helper()
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	character, err := zonelayerstate.NewCharacterOfTemplate(1, state.CharacterTemplate{
		Name: "An", InventorySlotCount: 10, EquipmentSlotCount: 8,
		Stats: state.CharacterStats{
			MaxHealth: 100, WalkSpeedPerSecond: 250, Radius: 24, Enlightenment: 10,
		},
	}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	character.SetPlayerID(1)
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2048, Y: 2048})
	zoneLayerState.SetCharacterProgress(1, progress)
	zoneLayerState.AddItemToCharacter(1, action.QiRefiningPillItemID, 5, 99)
	zoneLayerState.AddItemToCharacter(1, action.FoundationPillItemID, 5, 99)
	held, _ := zoneLayerState.CharacterByID(1)
	slots := held.Inventory().Slots()
	registry := &sim.ActionRegistry[*zonelayerstate.State]{
		StartConfig: testkit.ConfigSnapshotWith(t, overrides),
	}
	registry.Begin(theBreakthroughTick)
	return zoneLayerState, registry, [2]state.InventoryItemID{
		slots[0].InventoryItemID(), slots[1].InventoryItemID(),
	}
}

func tryBreakthrough(
	zoneLayerState *zonelayerstate.State, registry *sim.ActionRegistry[*zonelayerstate.State],
	pills ...state.InventoryItemID,
) {
	action.ZoneLayerCharacterBreakthroughAction{CharacterID: 1, Pills: pills}.Apply(
		&sim.Context{Tick: theBreakthroughTick, Rand: rand.New(rand.NewPCG(1, 2))},
		zoneLayerState, registry, sim.NewPlan[*zonelayerstate.State](),
	)
}

func pillsHeld(zoneLayerState *zonelayerstate.State, itemID state.ItemID) uint32 {
	character, _ := zoneLayerState.CharacterByID(1)
	return character.Inventory().CountOf(itemID)
}

// qiRefiningEarly is the progress of a person at the first step of the qi refining realm with the
// qi (2,000 asked to go up in the test configuration).
func qiRefiningEarly(qi uint32) state.CharacterProgress {
	return state.CharacterProgress{MajorRealm: 1, SpiritualQi: qi}
}

func TestTheChanceOfABreakthroughIsTheBaseTheEnlightenmentTheSurplusAndThePills(t *testing.T) {
	configuration := testkit.ConfigSnapshot(t)
	for _, test := range []struct {
		name    string
		attempt action.BreakthroughAttempt
		want    int
	}{
		{"the base alone", action.BreakthroughAttempt{BaseBasisPoints: 7000}, 7000},
		{"10 points of enlightenment add 200",
			action.BreakthroughAttempt{BaseBasisPoints: 5000, Enlightenment: 10}, 5200},
		{"a surplus of half of what the step asks adds a tenth", action.BreakthroughAttempt{
			BaseBasisPoints: 5000, Qi: 3000, QiToGoUp: 2000,
		}, 6000},
		{"no qi to go up adds no surplus", action.BreakthroughAttempt{
			BaseBasisPoints: 5000, Qi: 3000,
		}, 5000},
		{"a pill of the level of the breakthrough adds 10 points", action.BreakthroughAttempt{
			Level: 2, PillLevels: []uint8{2},
		}, 1000},
		{"the third step of the realm takes 2 points off the pill", action.BreakthroughAttempt{
			Level: 2, MinorStepsEntered: 2, PillLevels: []uint8{2},
		}, 800},
		{"a pill a level lower adds a tenth of that", action.BreakthroughAttempt{
			Level: 2, PillLevels: []uint8{1},
		}, 100},
		{"a pill two levels lower adds a hundredth of that", action.BreakthroughAttempt{
			Level: 3, PillLevels: []uint8{1},
		}, 10},
		{"a pill two levels higher adds 30 points", action.BreakthroughAttempt{
			Level: 1, PillLevels: []uint8{3},
		}, 3000},
		{"three pills add up", action.BreakthroughAttempt{
			Level: 1, PillLevels: []uint8{1, 1, 1},
		}, 3000},
		{"the chance is held at the greatest", action.BreakthroughAttempt{
			BaseBasisPoints: 9000, PillLevels: []uint8{0, 0}, Level: 0,
		}, 9500},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := action.BreakthroughChanceBasisPoints(configuration, test.attempt)
			if got != test.want {
				t.Fatalf("the chance is %d, want %d", got, test.want)
			}
		})
	}
}

func TestAMortalGoesUpToTheFirstRealmWithAPillAndStartsToWaitForTheNext(t *testing.T) {
	zoneLayerState, registry, pills := aBreakthroughWorld(
		t, alwaysSucceeds, state.CharacterProgress{},
	)

	tryBreakthrough(zoneLayerState, registry, pills[0])

	character, _ := zoneLayerState.CharacterByID(1)
	progress := character.Progress()
	if progress.MajorRealm != 1 || progress.MinorRealm != 0 || progress.SpiritualQi != 0 {
		t.Fatalf("the progress is %+v, want the first step of the first realm", progress)
	}
	// 10 minutes at 50 milliseconds a tick, from the tick of the attempt
	if progress.BreakthroughReadyTick != theBreakthroughTick+12_000 {
		t.Fatalf("it can try again at tick %d, want %d", progress.BreakthroughReadyTick,
			theBreakthroughTick+12_000)
	}
	if character.Stats().MaxHealth != 1100 {
		t.Fatalf("its most health is %d, want 100 and the 1000 that the realm gives",
			character.Stats().MaxHealth)
	}
	if got := pillsHeld(zoneLayerState, action.QiRefiningPillItemID); got != 4 {
		t.Fatalf("it holds %d pills, want the one put in used up", got)
	}
}

func TestASuccessTakesAllTheQiAndAFailureHalvesTheSurplus(t *testing.T) {
	for _, test := range []struct {
		name      string
		overrides map[string]string
		wantQi    uint32
		wantMinor uint8
	}{
		{"success", alwaysSucceeds, 0, 1},
		// 3,000 qi, 2,000 asked: the surplus 1,000 is halved
		{"failure", alwaysFails, 2_500, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			zoneLayerState, registry, pills := aBreakthroughWorld(
				t, test.overrides, qiRefiningEarly(3_000),
			)

			tryBreakthrough(zoneLayerState, registry, pills[0])

			character, _ := zoneLayerState.CharacterByID(1)
			progress := character.Progress()
			if progress.SpiritualQi != test.wantQi || progress.MinorRealm != test.wantMinor {
				t.Fatalf("the progress is %+v, want %d qi at minor step %d", progress,
					test.wantQi, test.wantMinor)
			}
			if progress.BreakthroughReadyTick <= theBreakthroughTick {
				t.Fatal("an attempt, won or lost, starts no wait")
			}
			if got := pillsHeld(zoneLayerState, action.QiRefiningPillItemID); got != 4 {
				t.Fatalf("it holds %d pills, want one used up", got)
			}
			if body, _ := zoneLayerState.CharacterEntityByCharacterID(1); body.Health() != 100 {
				t.Fatalf("it has %d health, a minor step takes none off", body.Health())
			}
		})
	}
}

func TestTheFailureOfAMajorRealmTakesAThirdOfTheMostHealthAndMayKill(t *testing.T) {
	zoneLayerState, registry, _ := aBreakthroughWorld(t, alwaysFails, state.CharacterProgress{})

	tryBreakthrough(zoneLayerState, registry)

	if body, _ := zoneLayerState.CharacterEntityByCharacterID(1); body.Health() != 70 {
		t.Fatalf("it has %d health, want 70", body.Health())
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	zoneLayerState.DamageEntity(body.ID(), 50, 0)
	registry.TakeSelf()
	zoneLayerState.SetCharacterProgress(1, state.CharacterProgress{})

	tryBreakthrough(zoneLayerState, registry)

	if after, _ := zoneLayerState.CharacterEntityByCharacterID(1); after.Health() != 0 {
		t.Fatalf("it has %d health, want it dead", after.Health())
	}
}

func TestTheFailureThatKillsSetsTheRespawnAndGivesNoReward(t *testing.T) {
	zoneLayerState, registry, _ := aBreakthroughWorld(t, alwaysFails, state.CharacterProgress{})
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	zoneLayerState.DamageEntity(body.ID(), 80, 0)
	registry.TakeSelf()

	tryBreakthrough(zoneLayerState, registry)

	set := registry.TakeSelf()
	if len(set) != 2 {
		t.Fatalf("%d actions are set for later, want the respawn and the hiding", len(set))
	}
	if _, respawns := set[0].Action.(action.ZoneLayerCharacterRespawnAction); !respawns {
		t.Fatalf("%T is set for later, want the respawn", set[0].Action)
	}
}

func TestABreakthroughIsRefusedAndKeepsItsPills(t *testing.T) {
	tooLittleQi := qiRefiningEarly(1_000)
	waiting := qiRefiningEarly(3_000)
	waiting.BreakthroughReadyTick = theBreakthroughTick + 1
	lastStep := state.CharacterProgress{MajorRealm: 1, MinorRealm: 1, SpiritualQi: 9_000}
	for _, test := range []struct {
		name     string
		progress state.CharacterProgress
		pills    func(pills [2]state.InventoryItemID) []state.InventoryItemID
	}{
		{"too little qi", tooLittleQi, func(p [2]state.InventoryItemID) []state.InventoryItemID {
			return []state.InventoryItemID{p[0]}
		}},
		{"still waiting", waiting, func(p [2]state.InventoryItemID) []state.InventoryItemID {
			return []state.InventoryItemID{p[0]}
		}},
		{"the last step", lastStep, func(p [2]state.InventoryItemID) []state.InventoryItemID {
			return []state.InventoryItemID{p[0]}
		}},
		{"a mortal with a pill of another level", state.CharacterProgress{},
			func(p [2]state.InventoryItemID) []state.InventoryItemID {
				return []state.InventoryItemID{p[1]}
			}},
		{"more pills than the most", qiRefiningEarly(3_000),
			func(p [2]state.InventoryItemID) []state.InventoryItemID {
				return []state.InventoryItemID{p[0], p[0], p[0], p[0]}
			}},
		{"a stack named more times than it holds", qiRefiningEarly(3_000),
			func(p [2]state.InventoryItemID) []state.InventoryItemID {
				return []state.InventoryItemID{p[0], p[0], p[0], p[0], p[0], p[0]}
			}},
		{"a stack that is none", qiRefiningEarly(3_000),
			func([2]state.InventoryItemID) []state.InventoryItemID {
				return []state.InventoryItemID{99}
			}},
	} {
		t.Run(test.name, func(t *testing.T) {
			zoneLayerState, registry, pills := aBreakthroughWorld(t, alwaysSucceeds, test.progress)
			before, _ := zoneLayerState.CharacterByID(1)

			tryBreakthrough(zoneLayerState, registry, test.pills(pills)...)

			after, _ := zoneLayerState.CharacterByID(1)
			if after.Progress() != before.Progress() {
				t.Fatalf("the progress changed from %+v to %+v",
					before.Progress(), after.Progress())
			}
			if pillsHeld(zoneLayerState, action.QiRefiningPillItemID) != 5 ||
				pillsHeld(zoneLayerState, action.FoundationPillItemID) != 5 {
				t.Fatal("a refused breakthrough used up pills")
			}
		})
	}
}

func TestADeadPersonCannotTryABreakthrough(t *testing.T) {
	zoneLayerState, registry, pills := aBreakthroughWorld(t, alwaysSucceeds, qiRefiningEarly(3_000))
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	zoneLayerState.DamageEntity(body.ID(), 1_000, 0)

	tryBreakthrough(zoneLayerState, registry, pills[0])

	if character, _ := zoneLayerState.CharacterByID(1); character.Progress().MinorRealm != 0 {
		t.Fatal("a dead person went up")
	}
}

func TestTheResultOfABreakthroughIsToldToTheCharacterWithTheTimeToWait(t *testing.T) {
	zoneLayerState, registry, pills := aBreakthroughWorld(
		t, alwaysSucceeds, state.CharacterProgress{},
	)
	zoneLayerState.TakeEvents()

	tryBreakthrough(zoneLayerState, registry, pills[0])

	for _, told := range zoneLayerState.TakeEvents() {
		if result, ok := told.(zonelayerevent.CharacterBreakthroughResult); ok {
			// the zonelayer of the test is still at tick 0, the tick of the attempt is 10 (500 ms)
			if !result.Success || result.Milliseconds != 600_500 {
				t.Fatalf("it is told %+v, want a success and 10 minutes to wait", result)
			}
			return
		}
	}
	t.Fatal("the character was told no result")
}

func TestAMonsterDoesNotTryABreakthrough(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	rabbit, err := zonelayerstate.NewCharacterOfTemplate(2, state.CharacterTemplate{
		Species: state.SpeciesRabbit, Name: "rabbit", Stats: state.CharacterStats{MaxHealth: 10},
		InventorySlotCount: 1,
	}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState.AddCharacterEntity(rabbit, state.Vec{X: 2048, Y: 2048})
	registry := &sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	registry.Begin(theBreakthroughTick)

	action.ZoneLayerCharacterBreakthroughAction{CharacterID: 2}.Apply(
		&sim.Context{Tick: theBreakthroughTick, Rand: rand.New(rand.NewPCG(1, 2))},
		zoneLayerState, registry, sim.NewPlan[*zonelayerstate.State](),
	)

	if character, _ := zoneLayerState.CharacterByID(2); character.Progress().MajorRealm != 0 {
		t.Fatal("a monster tried a breakthrough")
	}
}

func TestABreakthroughShowsItsEffectToWhoSeesTheCharacter(t *testing.T) {
	for _, test := range []struct {
		name      string
		overrides map[string]string
		want      state.CharacterEffectKind
	}{
		{"success", alwaysSucceeds, state.EffectBreakthroughSuccess},
		{"failure", alwaysFails, state.EffectBreakthroughFailure},
	} {
		t.Run(test.name, func(t *testing.T) {
			zoneLayerState, registry, pills := aBreakthroughWorld(
				t, test.overrides, qiRefiningEarly(3_000),
			)
			zoneLayerState.TakeEvents()

			tryBreakthrough(zoneLayerState, registry, pills[0])

			var shown []zonelayerevent.CharacterEffectShown
			for _, raised := range zoneLayerState.TakeEvents() {
				if effect, isEffect := raised.(zonelayerevent.CharacterEffectShown); isEffect {
					shown = append(shown, effect)
				}
			}
			if len(shown) != 1 || shown[0].Kind != test.want || shown[0].CharacterID != 1 {
				t.Fatalf("the effects shown are %+v, want one of the kind %d", shown, test.want)
			}
		})
	}
}
