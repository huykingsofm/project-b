package state_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestTheChangesFromAreTheNumbersThatAreNotTheSameInTheOrderOfTheirBits(t *testing.T) {
	before := state.CharacterStats{
		MaxHealth: 100, Dodge: 0, Luck: 3, Visibility: state.VisibleToAll,
	}
	now := before
	now.Dodge, now.Luck, now.MaxHealth = 500, 1, 150
	now.Visibility = state.VisibleInSight
	want := []state.StatChange{
		{Stat: state.StatMaxHealth, Before: 100, After: 150},
		{Stat: state.StatDodge, Before: 0, After: 500},
		{Stat: state.StatLuck, Before: 3, After: 1},
	}
	if got := now.ChangesFrom(before); !slices.Equal(got, want) {
		t.Fatalf("the changes are %+v, want %+v", got, want)
	}
	if got := before.ChangesFrom(before); len(got) != 0 {
		t.Fatalf("the same stats changed as %+v", got)
	}
}
