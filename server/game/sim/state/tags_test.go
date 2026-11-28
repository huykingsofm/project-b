package state_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestTagsHoldOneTagOfEachKindAndAreNeverChanged(t *testing.T) {
	base := state.NewTags(
		state.Tag{Kind: state.ZoneLayerTag, ID: 5}, state.Tag{Kind: state.CharacterTag, ID: 7},
	)
	moved := base.With(state.Tag{Kind: state.ZoneLayerTag, ID: 9})
	if id, ok := moved.Get(state.ZoneLayerTag); !ok || id != 9 {
		t.Fatalf("the zonelayer is %v, %v, want 9", id, ok)
	}
	if id, _ := base.Get(state.ZoneLayerTag); id != 5 {
		t.Fatalf("the tags it was made from changed: the zonelayer is %d, want 5", id)
	}
	if got := moved.All(); !slices.Equal(got, []state.Tag{
		{Kind: state.CharacterTag, ID: 7}, {Kind: state.ZoneLayerTag, ID: 9},
	}) {
		t.Fatalf("the tags are %v, want one of each kind, ordered by kind", got)
	}
}

func TestTagsWithoutAKindHaveNoTagOfIt(t *testing.T) {
	tags := state.NewTags(
		state.Tag{Kind: state.ZoneTag, ID: 2}, state.Tag{Kind: state.ZoneLayerTag, ID: 5},
	)
	less := tags.Without(state.ZoneLayerTag)
	if _, ok := less.Get(state.ZoneLayerTag); ok {
		t.Fatal("a tag that was taken away is still there")
	}
	if id, ok := less.Get(state.ZoneTag); !ok || id != 2 {
		t.Fatal("a tag that was kept is gone")
	}
	if _, ok := tags.Get(state.ZoneLayerTag); !ok {
		t.Fatal("the tags it was made from lost a tag")
	}
	if _, ok := (state.Tags{}).Get(state.PlayerTag); ok {
		t.Fatal("no tags have a tag")
	}
}
