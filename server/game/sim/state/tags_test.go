package state_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestTagsHoldOneTagOfEachKindAndAreNeverChanged(t *testing.T) {
	base := state.NewTags(
		state.Tag{Kind: state.ZoneLayerTagKind, ID: 5},
		state.Tag{Kind: state.CharacterTagKind, ID: 7},
	)
	moved := base.WithTag(state.Tag{Kind: state.ZoneLayerTagKind, ID: 9})
	if id, ok := moved.IDOfKind(state.ZoneLayerTagKind); !ok || id != 9 {
		t.Fatalf("the zonelayer is %v, %v, want 9", id, ok)
	}
	if id, _ := base.IDOfKind(state.ZoneLayerTagKind); id != 5 {
		t.Fatalf("the tags it was made from changed: the zonelayer is %d, want 5", id)
	}
	if got := moved.All(); !slices.Equal(got, []state.Tag{
		{Kind: state.CharacterTagKind, ID: 7}, {Kind: state.ZoneLayerTagKind, ID: 9},
	}) {
		t.Fatalf("the tags are %v, want one of each kind, ordered by kind", got)
	}
}
