package state_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestDamageIsTheAttackTimesTheScaleLessTheDefenseAndNeverLessThanNothing(t *testing.T) {
	const whole = state.BasisPointsPerWhole
	for name, c := range map[string]struct {
		attack, scale, defense, want int32
	}{
		"the whole attack":                 {10, whole, 0, 10},
		"the defense is taken away":        {10, whole, 3, 7},
		"80 percent of 6 is 4.8, dropped":  {6, 8_000, 0, 4},
		"the scale is taken before":        {10, 8_000, 3, 5},
		"a defense as large as the damage": {5, whole, 5, 0},
		"a defense larger than the damage": {5, whole, 9, 0},
		"a scale of nothing":               {100, 0, 0, 0},
		"two decimals of a percent":        {10_000, 12_345, 0, 12_345},
		"more than the attack":             {10, 25_000, 0, 25},
		"a product larger than 32 bits":    {1 << 30, 10_000_000, 0, 1<<31 - 1},
	} {
		if got := state.DamageOf(c.attack, c.scale, c.defense); got != c.want {
			t.Errorf("%s: damage of attack %d, scale %d, defense %d is %d, want %d",
				name, c.attack, c.scale, c.defense, got, c.want)
		}
	}
}

func TestSkillsAreFoundByKindCopiedWhole(t *testing.T) {
	skills := state.Skills{
		{ID: state.NormalAttackSkillID, RangeUnits: 48, DamageScaleBasisPoints: 8_000},
		{ID: 9, RangeUnits: 5, DamageScaleBasisPoints: 25_000},
	}
	if got, ok := skills.ByID(9); !ok || got.RangeUnits != 5 {
		t.Fatalf("the skill 9 is %+v, %v", got, ok)
	}
	if _, ok := skills.ByID(4); ok {
		t.Fatal("a skill that the character does not own was found")
	}
	clone := skills.Clone()
	clone[0].RangeUnits = 1
	if skills[0].RangeUnits != 48 {
		t.Fatal("changing the copy changed the skills it came from")
	}
}

func TestSkillsAndStatsComeBackAsTheyWereWrittenAndACutOffOneIsAnError(t *testing.T) {
	skills := state.Skills{
		{ID: state.NormalAttackSkillID, RangeUnits: 64, DamageScaleBasisPoints: 10_000},
		{ID: 9, RangeUnits: 5, DamageScaleBasisPoints: 25_000},
	}
	var w binary.Writer
	skills.Encode(&w)
	for cut := range len(w.B) {
		if _, err := state.DecodeSkills(binary.NewReader(w.B[:cut]), 1); err == nil {
			t.Fatalf("skills cut at %d of %d bytes were read", cut, len(w.B))
		}
	}
	got, err := state.DecodeSkills(binary.NewReader(w.B), 1)
	if err != nil || !reflect.DeepEqual(got, skills) {
		t.Fatalf("got %+v, %v; want %+v", got, err, skills)
	}
	stats := state.Stats{MaxHealth: 100, Attack: 5, Defense: 2}
	var sw binary.Writer
	stats.Encode(&sw)
	back, err := state.DecodeStats(binary.NewReader(sw.B))
	if err != nil || back != stats {
		t.Fatalf("stats %+v, %v; want %+v", back, err, stats)
	}
}
