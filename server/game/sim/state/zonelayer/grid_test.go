package zonelayer_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func idsIn(st *zonelayer.State, area state.Rect, kinds ...state.KindID) []state.EntityID {
	var ids []state.EntityID
	for id := range st.EntityIDsInArea(area, kinds...) {
		ids = append(ids, id)
	}
	return ids
}

// scanIn is what EntityIDsInArea must give, as a set: every entity whose box shares a position with
// the area, found by walking all of them.
func scanIn(st *zonelayer.State, area state.Rect, kinds ...state.KindID) []state.EntityID {
	var ids []state.EntityID
	for _, id := range st.EntityIDs() {
		e, _ := st.EntityByID(id)
		wanted := len(kinds) == 0 || slices.Contains(kinds, e.KindID())
		if wanted && e.BoundingBox().Intersects(area) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func sortedIDs(ids []state.EntityID) []state.EntityID {
	out := slices.Clone(ids)
	slices.Sort(out)
	return out
}

func square(x, y, side int32) state.Rect {
	return state.Rect{Min: state.Vec{X: x, Y: y}, Max: state.Vec{X: x + side - 1, Y: y + side - 1}}
}

func TestEntitiesAreFoundInAreaByTheirBoundingBoxAndKind(t *testing.T) {
	st, treeID := populated() // a tree of 2 by 2 cells at the cell (10, 6): (160, 96) to (191, 127)
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 300, Y: 300})
	item := st.AddItemEntity(7, 1, state.Vec{X: 310, Y: 310}, 0)
	characters := []state.KindID{state.CharacterKindID}
	both := []state.KindID{state.CharacterKindID, state.StaticKindID}

	for _, c := range []struct {
		name  string
		area  state.Rect
		kinds []state.KindID
		want  []state.EntityID
	}{
		{"the tree", square(150, 90, 30), nil, []state.EntityID{treeID}},
		{"the body and the item", square(280, 280, 40), nil, []state.EntityID{body, item}},
		{"only the body", square(280, 280, 40), characters, []state.EntityID{body}},
		{"the body or the tree", square(0, 0, 400), both, []state.EntityID{treeID, body}},
		{"nothing", square(2000, 2000, 50), nil, nil},
		{"just off the body (its box reaches 24)", square(325, 300, 10), characters, nil},
	} {
		if got := sortedIDs(idsIn(st, c.area, c.kinds...)); !slices.Equal(got, sortedIDs(c.want)) {
			t.Errorf("%s: EntityIDsInArea = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAnEntityIsFoundWhereItMovedToAndNoMoreWhereItWas(t *testing.T) {
	st := newState()
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 100, Y: 100})
	far := state.Vec{X: 3000, Y: 2000}
	if !st.MoveEntityAlong(body, []state.Vec{far}, 0) {
		t.Fatal("the body did not move")
	}
	if got := idsIn(st, square(50, 50, 100)); len(got) != 0 {
		t.Errorf("the body is still found where it was: %v", got)
	}
	if got := idsIn(st, square(2970, 1970, 60)); !slices.Equal(got, []state.EntityID{body}) {
		t.Errorf("the body is found at %v, want it at its new place", got)
	}
	if _, ok := st.RemoveCharacterEntityFromWorld(1); !ok {
		t.Fatal("the character was not removed")
	}
	if got := idsIn(st, square(2970, 1970, 60)); len(got) != 0 {
		t.Errorf("a removed body is found: %v", got)
	}
}

func TestCharacterEntityIDsNearMeasuresTheWayTheRangeOfAnAttackIs(t *testing.T) {
	st := newState()
	near := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 1000, Y: 1000})
	st.AddCharacterEntity(newCharacter(2, "b", 10, 1000, 24), state.Vec{X: 1000, Y: 1100})
	st.AddItemEntity(7, 1, state.Vec{X: 1000, Y: 1010}, 0)
	// the body at (1000, 1100) reaches up to y = 1076: 76 units from (1000, 1000); a body is not a
	// point, so its distance is the one to its nearest unit
	got := func(radius int32) []state.EntityID {
		var ids []state.EntityID
		for id := range st.CharacterEntityIDsNear(state.Vec{X: 1000, Y: 1000}, radius) {
			ids = append(ids, id)
		}
		return sortedIDs(ids)
	}
	if ids := got(75); !slices.Equal(ids, []state.EntityID{near}) {
		t.Errorf("radius 75: %v, want only the first body (the item is no character)", ids)
	}
	if ids := got(76); len(ids) != 2 {
		t.Errorf("radius 76: %v, want both bodies", ids)
	}
	if ids := got(-1); len(ids) != 0 {
		t.Errorf("a negative radius reaches %v", ids)
	}
}

func TestTheGridFollowsEveryChangeOfTheEntitiesLikeAScanDoes(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	st := newState()
	st.PrepareOccupancy(400, 400)
	var characters, items, statics []state.EntityID
	nextCharacter := state.CharacterID(1)
	randomAt := func() state.Vec {
		return state.Vec{X: r.Int32N(6000) + 100, Y: r.Int32N(6000) + 100}
	}
	for step := range 3000 {
		switch op := r.IntN(10); {
		case op < 2:
			characters = append(characters, st.AddCharacterEntity(
				newCharacter(nextCharacter, "c", 10, 1000, r.Int32N(40)), randomAt()))
			nextCharacter++
		case op < 3:
			items = append(items, st.AddItemEntity(7, 1, randomAt(), 0))
		case op < 4:
			spec := aTreeSpec
			spec.Origin = state.Vec{X: r.Int32N(380) * 16, Y: r.Int32N(380) * 16}
			statics = append(statics, st.AddStaticEntity(spec))
		case op < 8:
			if all := slices.Concat(characters, items, statics); len(all) > 0 {
				id := all[r.IntN(len(all))]
				if slices.Contains(statics, id) {
					st.MoveStaticEntity(id, state.Vec{X: r.Int32N(380) * 16, Y: r.Int32N(380) * 16})
				} else {
					st.MoveEntityAlong(id, []state.Vec{randomAt()}, 0)
				}
			}
		case op < 9:
			if len(items) > 0 {
				i := r.IntN(len(items))
				st.RemoveItemEntity(items[i])
				items = slices.Delete(items, i, i+1)
			}
		default:
			if len(statics) > 0 && r.IntN(2) == 0 {
				i := r.IntN(len(statics))
				st.RemoveStaticEntity(statics[i])
				statics = slices.Delete(statics, i, i+1)
			} else if len(characters) > 0 {
				i := r.IntN(len(characters))
				for _, characterID := range st.CharacterIDs() {
					body, ok := st.CharacterEntityByCharacterID(characterID)
					if ok && body.ID() == characters[i] {
						st.RemoveCharacterEntityToMove(characterID)
						break
					}
				}
				characters = slices.Delete(characters, i, i+1)
			}
		}
		st.TakeEvents()
		area := square(r.Int32N(6400), r.Int32N(6400), r.Int32N(900)+1)
		if got, want := sortedIDs(idsIn(st, area)), scanIn(st, area); !slices.Equal(got, want) {
			t.Fatalf("step %d: EntityIDsInArea(%+v) = %v, want %v", step, area, got, want)
		}
	}
}

func TestTheGridComesBackFromTheBytesAndInACloneAndTheCloneIsNotTheState(t *testing.T) {
	st := aStateWithEverything(t)
	whole := square(-1000, -1000, 8000)
	want := idsIn(st, whole)
	if len(want) == 0 {
		t.Fatal("the state has no entity")
	}

	var w binary.Writer
	if err := st.Encode(&w); err != nil {
		t.Fatal(err)
	}
	decoded, err := zonelayer.DecodeState(binary.NewReader(w.B), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := idsIn(decoded, whole); !slices.Equal(got, want) {
		t.Errorf("after the bytes: %v, want %v", got, want)
	}

	clone := st.Clone().(*zonelayer.State)
	st.AddItemEntity(9, 1, state.Vec{X: 500, Y: 500}, 0)
	if got := idsIn(clone, whole); !slices.Equal(got, want) {
		t.Errorf("the clone changed with the state: %v, want %v", got, want)
	}
	if got := idsIn(st, whole); len(got) != len(want)+1 {
		t.Errorf("the state holds %d entities in the area, want %d", len(got), len(want)+1)
	}
}
