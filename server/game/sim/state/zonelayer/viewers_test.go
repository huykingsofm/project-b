package zonelayer_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

func seeingAt(v *zonelayer.Viewers, at state.Vec) []state.CharacterID {
	var ids []state.CharacterID
	for id := range v.Seeing(at) {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func TestViewersFindTheCharactersWhoseSightReachesAPositionAndFollowEveryChange(t *testing.T) {
	v, err := zonelayer.NewViewers()
	if err != nil {
		t.Fatal(err)
	}
	v.Set(1, state.Vec{X: 0, Y: 0}, 500)
	v.Set(2, state.Vec{X: 900, Y: 0}, 300)
	v.Set(3, state.Vec{X: 5000, Y: 5000}, 8000)
	at := state.Vec{X: 450, Y: 0}
	if got := seeingAt(&v, at); !slices.Equal(got, []state.CharacterID{1, 3}) {
		t.Fatalf("the characters that see %+v: %v, want 1 and 3 (2 is too far)", at, got)
	}
	v.Set(3, state.Vec{X: 5000, Y: 5000}, 100) // the farthest sight shrinks: 8000 goes
	if got := seeingAt(&v, at); !slices.Equal(got, []state.CharacterID{1}) {
		t.Fatalf("after the third saw less: %v, want 1", got)
	}
	v.Set(2, state.Vec{X: 600, Y: 0}, 300) // moved near
	if got := seeingAt(&v, at); !slices.Equal(got, []state.CharacterID{1, 2}) {
		t.Fatalf("after the second moved near: %v, want 1 and 2", got)
	}
	clone := v.Clone()
	v.Remove(1)
	if got := seeingAt(&v, at); !slices.Equal(got, []state.CharacterID{2}) {
		t.Fatalf("after the first was removed: %v, want 2", got)
	}
	if got := seeingAt(&clone, at); !slices.Equal(got, []state.CharacterID{1, 2}) {
		t.Fatalf("the clone is changed by the index it came from: %v", got)
	}
	if sight, ok := clone.Sight(1); !ok || sight != 500 {
		t.Fatalf("the sight of the first in the clone is %d, %v", sight, ok)
	}
}
