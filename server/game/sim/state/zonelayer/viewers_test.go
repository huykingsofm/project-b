package zonelayer_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

func seeingAt(v *zonelayer.Viewers, at state.Vec) []state.CharacterID {
	var ids []state.CharacterID
	for viewer := range v.Seeing(at) {
		ids = append(ids, viewer.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestViewersFindTheCharactersWhoseSightReachesAPositionAndFollowEveryChange(t *testing.T) {
	v, err := zonelayer.NewViewers()
	if err != nil {
		t.Fatal(err)
	}
	v.Set(1, state.Vec{X: 0, Y: 0}, 500, 0)
	v.Set(2, state.Vec{X: 900, Y: 0}, 300, 0)
	v.Set(3, state.Vec{X: 5000, Y: 5000}, 8000, 0)
	at := state.Vec{X: 450, Y: 0}
	if got := seeingAt(&v, at); !slices.Equal(got, []state.CharacterID{1, 3}) {
		t.Fatalf("the characters that see %+v: %v, want 1 and 3 (2 is too far)", at, got)
	}
	v.Set(3, state.Vec{X: 5000, Y: 5000}, 100, 0) // the farthest sight shrinks: 8000 goes
	if got := seeingAt(&v, at); !slices.Equal(got, []state.CharacterID{1}) {
		t.Fatalf("after the third saw less: %v, want 1", got)
	}
	v.Set(2, state.Vec{X: 600, Y: 0}, 300, 0) // moved near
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
	if got, ok := clone.Get(1); !ok || got.Sight != 500 || got.At != (state.Vec{X: 0, Y: 0}) {
		t.Fatalf("the first in the clone is %+v, %v", got, ok)
	}
}

// Seeing and Crossing leave out a whole cell without a look at each character, and give a whole
// cell as it is: what they give must be what looking at every character gives.
func TestViewersThatSkipOrTakeAWholeCellGiveWhatLookingAtEveryCharacterGives(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	v, err := zonelayer.NewViewers()
	if err != nil {
		t.Fatal(err)
	}
	type viewer struct {
		at    state.Vec
		sight int32
	}
	all := map[state.CharacterID]viewer{}
	for round := range 300 {
		id := state.CharacterID(r.IntN(60) + 1)
		if r.IntN(5) == 0 {
			v.Remove(id)
			delete(all, id)
		} else {
			w := viewer{
				at:    state.Vec{X: r.Int32N(3000), Y: r.Int32N(3000)},
				sight: []int32{100, 400, 1024, 1500}[r.IntN(4)],
			}
			v.Set(id, w.at, w.sight, 0)
			all[id] = w
		}
		from := state.Vec{X: r.Int32N(3000), Y: r.Int32N(3000)}
		to := state.Vec{X: from.X + r.Int32N(30) - 15, Y: from.Y + r.Int32N(30) - 15}
		if r.IntN(3) == 0 {
			to = state.Vec{X: r.Int32N(3000), Y: r.Int32N(3000)}
		}
		var want []state.CharacterID
		var changed []state.CharacterID
		for id, w := range all {
			if zonelayer.Sees(w.at, w.sight, from) {
				want = append(want, id)
			}
			if zonelayer.Sees(w.at, w.sight, from) != zonelayer.Sees(w.at, w.sight, to) {
				changed = append(changed, id)
			}
		}
		slices.Sort(want)
		if got := seeingAt(&v, from); !slices.Equal(got, want) {
			t.Fatalf("round %d: Seeing(%+v) = %v, want %v", round, from, got, want)
		}
		var crossing []state.CharacterID
		for w := range v.Crossing(from, to) {
			crossing = append(crossing, w.ID)
		}
		for _, id := range changed {
			if !slices.Contains(crossing, id) {
				t.Fatalf("round %d: %d sees only one of %+v and %+v, and Crossing leaves it out",
					round, id, from, to)
			}
		}
	}
}
