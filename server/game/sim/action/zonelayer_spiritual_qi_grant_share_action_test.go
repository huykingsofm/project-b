package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// anAbsorber puts a character of the species in the zonelayer, with the enlightenment.
func anAbsorber(
	t *testing.T, zoneLayerState *zonelayerstate.State, id state.CharacterID,
	species state.Species, enlightenment int32,
) {
	t.Helper()
	var qiFromMajorRealm uint32
	if species == state.SpeciesPerson {
		qiFromMajorRealm = 1
	}
	character, err := zonelayerstate.NewCharacterOfTemplate(id, state.CharacterTemplate{
		Species: species, Name: "absorber", QiFromMajorRealm: qiFromMajorRealm,
		Stats: state.CharacterStats{
			MaxHealth: 10_000, WalkSpeedPerSecond: 250, Radius: 24, Enlightenment: enlightenment,
		},
	}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 2048 + 100*int32(id), Y: 2048})
}

func shareGrant(t *testing.T, zoneLayerState *zonelayerstate.State, amount uint32) {
	t.Helper()
	reg := sim.ActionRegistry[*zonelayerstate.State]{StartConfig: testkit.ConfigSnapshot(t)}
	reg.Begin(10)
	action.ZoneLayerSpiritualQiGrantShareAction{Amount: amount}.Apply(
		&sim.Context{Tick: 10}, zoneLayerState, &reg, sim.NewPlan[*zonelayerstate.State](),
	)
}

func qiOf(zoneLayerState *zonelayerstate.State, id state.CharacterID) uint32 {
	character, _ := zoneLayerState.CharacterByID(id)
	return character.Progress().SpiritualQi
}

func TestAGrantGoesByEnlightenmentToWhoAbsorbsAndAPersonAbsorbsOnlyInSeclusion(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	const rabbit, person = state.CharacterID(1), state.CharacterID(2)
	anAbsorber(t, zoneLayerState, rabbit, state.SpeciesRabbit, 10)
	anAbsorber(t, zoneLayerState, person, state.SpeciesPerson, 30)
	zoneLayerState.SetCharacterProgress(person, state.CharacterProgress{MajorRealm: 1})

	shareGrant(t, zoneLayerState, 400)
	if qiOf(zoneLayerState, rabbit) != 400 || qiOf(zoneLayerState, person) != 0 {
		t.Fatalf("the rabbit has %d and the person %d, want 400 and 0: a person that is not in "+
			"seclusion absorbs nothing", qiOf(zoneLayerState, rabbit), qiOf(zoneLayerState, person))
	}

	zoneLayerState.StartCharacterActivityInPlace(person, action.SeclusionActivity{})
	shareGrant(t, zoneLayerState, 401)
	// 401 * 10 / 40 = 100 for the rabbit and 300 for the person, and the 1 left goes to the first
	if qiOf(zoneLayerState, rabbit) != 400+101 || qiOf(zoneLayerState, person) != 300 {
		t.Fatalf("the rabbit has %d and the person %d, want 501 and 300",
			qiOf(zoneLayerState, rabbit), qiOf(zoneLayerState, person))
	}
}

func TestAGrantThatFindsNoAbsorberIsDropped(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	anAbsorber(t, zoneLayerState, 2, state.SpeciesPerson, 30)
	shareGrant(t, zoneLayerState, 400)
	if got := qiOf(zoneLayerState, 2); got != 0 {
		t.Fatalf("the person has %d, want 0", got)
	}
}

func TestAMortalInSeclusionAbsorbsNothing(t *testing.T) {
	zoneLayerState := zonelayerstate.NewState(1, 9).WithTickMs(50)
	anAbsorber(t, zoneLayerState, 2, state.SpeciesPerson, 30)
	zoneLayerState.StartCharacterActivityInPlace(2, action.SeclusionActivity{})

	shareGrant(t, zoneLayerState, 400)

	if got := qiOf(zoneLayerState, 2); got != 0 {
		t.Fatalf("a mortal has %d qi, want 0", got)
	}
}
