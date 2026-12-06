package zonelayer_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

func seeingAt(viewers *zonelayer.Viewers, at state.Vec) []state.CharacterID {
	var ids []state.CharacterID
	for viewer := range viewers.Seeing(state.Rect{Min: at, Max: at}) {
		ids = append(ids, viewer.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestViewersFindTheCharactersWhoseSightReachesAPositionAndFollowEveryChange(t *testing.T) {
	viewers, err := zonelayer.NewViewers()
	if err != nil {
		t.Fatal(err)
	}
	viewers.Set(1, state.Vec{X: 0, Y: 0}, 500, 0)
	viewers.Set(2, state.Vec{X: 900, Y: 0}, 300, 0)
	viewers.Set(3, state.Vec{X: 5000, Y: 5000}, 8000, 0)
	at := state.Vec{X: 450, Y: 0}
	if got := seeingAt(&viewers, at); !slices.Equal(got, []state.CharacterID{1, 3}) {
		t.Fatalf("the characters that see %+v: %v, want 1 and 3 (2 is too far)", at, got)
	}
	viewers.Set(3, state.Vec{X: 5000, Y: 5000}, 100, 0) // the farthest sight shrinks: 8000 goes
	if got := seeingAt(&viewers, at); !slices.Equal(got, []state.CharacterID{1}) {
		t.Fatalf("after the third saw less: %v, want 1", got)
	}
	viewers.Set(2, state.Vec{X: 600, Y: 0}, 300, 0) // moved near
	if got := seeingAt(&viewers, at); !slices.Equal(got, []state.CharacterID{1, 2}) {
		t.Fatalf("after the second moved near: %v, want 1 and 2", got)
	}
	clone := viewers.Clone()
	viewers.Remove(1)
	if got := seeingAt(&viewers, at); !slices.Equal(got, []state.CharacterID{2}) {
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
	random := rand.New(rand.NewPCG(11, 12))
	viewers, err := zonelayer.NewViewers()
	if err != nil {
		t.Fatal(err)
	}
	type viewer struct {
		at    state.Vec
		sight int32
	}
	all := map[state.CharacterID]viewer{}
	for round := range 300 {
		id := state.CharacterID(random.IntN(60) + 1)
		if random.IntN(5) == 0 {
			viewers.Remove(id)
			delete(all, id)
		} else {
			viewer := viewer{
				at:    state.Vec{X: random.Int32N(3000), Y: random.Int32N(3000)},
				sight: []int32{100, 400, 1024, 1500}[random.IntN(4)],
			}
			viewers.Set(id, viewer.at, viewer.sight, 0)
			all[id] = viewer
		}
		// a footprint of one or two boxes of any size, which moves a little or far
		middle := state.Vec{X: random.Int32N(3000), Y: random.Int32N(3000)}
		from := []state.Rect{state.BoundingBoxAround(middle, random.Int32N(200))}
		if random.IntN(2) == 0 {
			far := state.Vec{X: random.Int32N(3000), Y: random.Int32N(3000)}
			from = append(from, state.BoundingBoxAround(far, random.Int32N(60)))
		}
		to := slices.Clone(from)
		shift := state.Vec{X: random.Int32N(30) - 15, Y: random.Int32N(30) - 15}
		if random.IntN(3) == 0 {
			shift = state.Vec{X: random.Int32N(3000) - 1500, Y: random.Int32N(3000) - 1500}
		}
		for index, box := range to {
			to[index] = state.Rect{Min: box.Min.Add(shift), Max: box.Max.Add(shift)}
		}
		var want []state.CharacterID
		var changed []state.CharacterID
		for id, viewer := range all {
			if zonelayer.SeesFootprint(viewer.at, viewer.sight, from) {
				want = append(want, id)
			}
			if zonelayer.SeesFootprint(viewer.at, viewer.sight, from) !=
				zonelayer.SeesFootprint(viewer.at, viewer.sight, to) {
				changed = append(changed, id)
			}
		}
		slices.Sort(want)
		var got []state.CharacterID
		for viewer := range viewers.Seeing(from...) {
			got = append(got, viewer.ID)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("round %d: Seeing(%+v) = %v, want %v", round, from, got, want)
		}
		var crossing []state.CharacterID
		for viewer := range viewers.Crossing(from, to) {
			crossing = append(crossing, viewer.ID)
		}
		for _, id := range changed {
			if !slices.Contains(crossing, id) {
				t.Fatalf("round %d: %d sees only one of %+v and %+v, and Crossing leaves it out",
					round, id, from, to)
			}
		}
	}
}
