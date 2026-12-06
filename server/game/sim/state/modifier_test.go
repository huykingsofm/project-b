package state_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestFinalStatsAreTheStatsPlusTheFlatAmountsTimesOnePlusTheSharesRoundedDown(t *testing.T) {
	stats := state.CharacterStats{
		MaxHealth: 10, PhysicalAttack: 15, WalkSpeedPerSecond: 333, Visibility: state.VisibleToAll,
	}
	modifiers := []state.Modifier{
		{Stat: state.StatPhysicalAttack, Amount: 5, Kind: state.FlatModifierKind},
		{Stat: state.StatPhysicalAttack, Amount: 1_000, Kind: state.BasisPointsModifierKind},
		{Stat: state.StatWalkSpeedPerSecond, Amount: -500, Kind: state.BasisPointsModifierKind},
		{Stat: state.StatMaxHealth, Amount: -30, Kind: state.FlatModifierKind},
		// ended at the tick, of two stats at once, of the visibility: none counts
		{Stat: state.StatDodge, Amount: 7, Kind: state.FlatModifierKind, ExpiresAtTick: 7},
		{Stat: state.StatLuck | state.StatDodge, Amount: 7, Kind: state.FlatModifierKind},
		{Stat: state.StatVisibility, Amount: 7, Kind: state.FlatModifierKind},
	}

	got := stats.Modified(modifiers, 7)

	want := stats
	want.PhysicalAttack, want.WalkSpeedPerSecond, want.MaxHealth = 22, 316, 0
	if got != want {
		t.Fatalf("the final stats are %+v, want %+v", got, want)
	}
	if stats.PhysicalAttack != 15 {
		t.Fatal("the stats themselves were changed")
	}
	if ending := stats.Modified(modifiers[4:5], 6); ending.Dodge != 7 {
		t.Fatalf("a modifier that ends at 7 counts at 6 as %d, want 7", ending.Dodge)
	}
}

func TestATimeIsCarriedAsTheMillisecondsLeftAndComesBackRoundedUp(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		got, want uint64
	}{
		{"left, 2 ticks of 50 ms", state.MillisecondsLeft(1200, 1198, 50), 100},
		{"left, a time that has come", state.MillisecondsLeft(1000, 1100, 50), 0},
		{"back, a whole number of ticks", state.TickAfter(5000, 300, 100), 350},
		{"back, a part of a tick is a tick", state.TickAfter(150, 300, 100), 302},
		{"back, a millisecond is a tick", state.TickAfter(1, 300, 100), 301},
		{"back, none", state.TickAfter(0, 300, 100), 300},
	} {
		if testCase.got != testCase.want {
			t.Errorf("%s: %d, want %d", testCase.name, testCase.got, testCase.want)
		}
	}
}
