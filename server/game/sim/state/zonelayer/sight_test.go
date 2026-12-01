package zonelayer_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

func TestCellsOfTheGridAreOfThePositionsAndNegativeOnesGoToTheLeft(t *testing.T) {
	for _, c := range []struct {
		at   state.Vec
		want state.CellRef
	}{
		{state.Vec{X: 0, Y: 0}, state.CellRef{X: 0, Y: 0}},
		{state.Vec{X: 255, Y: 256}, state.CellRef{X: 0, Y: 1}},
		{state.Vec{X: 512, Y: 767}, state.CellRef{X: 2, Y: 2}},
		{state.Vec{X: -1, Y: -256}, state.CellRef{X: -1, Y: -1}},
		{state.Vec{X: -257, Y: 0}, state.CellRef{X: -2, Y: 0}},
	} {
		if got := zonelayer.CellOf(c.at); got != c.want {
			t.Errorf("CellOf(%+v) = %+v, want %+v", c.at, got, c.want)
		}
		if area := zonelayer.CellArea(c.want); !area.Contains(c.at) {
			t.Errorf("CellArea(%+v) = %+v does not hold %+v", c.want, area, c.at)
		}
	}
	area := zonelayer.CellArea(state.CellRef{X: 2, Y: -1})
	if area.Min != (state.Vec{X: 512, Y: -256}) || area.Max != (state.Vec{X: 767, Y: -1}) {
		t.Errorf("CellArea = %+v", area)
	}
	if got := zonelayer.CellsOfArea(state.Rect{
		Min: state.Vec{X: 250, Y: 250}, Max: state.Vec{X: 260, Y: 520},
	}); !slices.Equal(got, []state.CellRef{
		{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: 1, Y: 1}, {X: 0, Y: 2}, {X: 1, Y: 2},
	}) {
		t.Errorf("CellsOfArea = %+v", got)
	}
}

func TestACellIsPackedIntoOneNumberAndReadBack(t *testing.T) {
	for _, c := range []state.CellRef{
		{X: 0, Y: 0}, {X: 1, Y: 2}, {X: -1, Y: -1}, {X: -5, Y: 7}, {X: 1 << 20, Y: -(1 << 20)},
	} {
		if got := state.UnpackCellRef(c.Pack()); got != c {
			t.Errorf("%+v came back as %+v", c, got)
		}
	}
}

func TestTheSubscriptionIsAsWideAsTheSightPlusTheDistanceFromItsCentre(t *testing.T) {
	for _, c := range []struct{ sight, cells int32 }{
		{0, 1}, {1, 2}, {256, 2}, {257, 3}, {1024, 5}, {1536, 7}, {-5, 1},
		{zonelayer.MaxSightUnits, 33}, {1 << 30, 33},
	} {
		if got := zonelayer.SightRadiusInCells(c.sight); got != c.cells {
			t.Errorf("SightRadiusInCells(%d) = %d, want %d", c.sight, got, c.cells)
		}
	}
	area := zonelayer.SightArea(state.CellRef{X: 10, Y: 10}, 1024) // 5 cells each way
	if area.Min != (state.Vec{X: 5 * 256, Y: 5 * 256}) ||
		area.Max != (state.Vec{X: 16*256 - 1, Y: 16*256 - 1}) {
		t.Errorf("SightArea = %+v", area)
	}
}

func TestTheCentreOfTheSubscriptionMovesOnlyWhenTheViewerIsTwoCellsFromIt(t *testing.T) {
	anchor := state.CellRef{X: 4, Y: 4}
	for _, c := range []struct{ at, want state.CellRef }{
		{state.CellRef{X: 4, Y: 4}, anchor},
		{state.CellRef{X: 5, Y: 5}, anchor},
		{state.CellRef{X: 3, Y: 5}, anchor},
		{state.CellRef{X: 6, Y: 4}, state.CellRef{X: 6, Y: 4}},
		{state.CellRef{X: 4, Y: 2}, state.CellRef{X: 4, Y: 2}},
		{state.CellRef{X: 2, Y: 6}, state.CellRef{X: 2, Y: 6}},
	} {
		if got := zonelayer.NextSightAnchor(anchor, c.at); got != c.want {
			t.Errorf("NextSightAnchor(%+v, %+v) = %+v, want %+v", anchor, c.at, got, c.want)
		}
	}
}

func TestAViewIsOfTheEntitiesInTheCellsTheOnesAllSeeAndTheViewersOwnBody(t *testing.T) {
	st := newState()
	st.PrepareOccupancy(400, 400)
	tree := st.AddStaticEntity(aTreeSpec) // seen by all, far from the viewer
	for _, far := range []state.Vec{{X: 5000, Y: 5000}} {
		st.AddItemEntity(1, 1, far, 0)
	}
	nearItem := st.AddItemEntity(2, 1, state.Vec{X: 1200, Y: 1000}, 0)
	farItem := st.AddItemEntity(3, 1, state.Vec{X: 4000, Y: 4000}, 0)
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 1000, Y: 1000})
	other := st.AddCharacterEntity(newCharacter(2, "b", 10, 1000, 24), state.Vec{X: 1500, Y: 1000})

	ids := func(tags state.Tags) []state.EntityID {
		var got []state.EntityID
		for _, e := range st.View(tags).Entities {
			got = append(got, e.ID)
		}
		return got
	}
	// the viewer is in the cell (3, 3); a sight of 256 reaches 2 cells: from (1, 1) to (5, 5)
	seen := ids(seeing(1, state.Vec{X: 1000, Y: 1000}, 256))
	for _, want := range []state.EntityID{tree, nearItem, body, other} {
		if !slices.Contains(seen, want) {
			t.Errorf("the entity %d is not in the view %v", want, seen)
		}
	}
	if slices.Contains(seen, farItem) || len(seen) != 4 {
		t.Errorf("the view holds %v: the item far away must not be there", seen)
	}
	if !slices.IsSorted(seen) {
		t.Errorf("the view is not in the order of the IDs: %v", seen)
	}
	// a viewer with no cell is told of what everyone sees, and of its own body
	if got := ids(state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 1})); !slices.Equal(
		got, []state.EntityID{tree, body},
	) {
		t.Errorf("a view with no cell holds %v, want the tree and the body", got)
	}
	// a viewer that holds nothing sees only what everyone sees
	if got := ids(state.Tags{}); !slices.Equal(got, []state.EntityID{tree}) {
		t.Errorf("a view of nothing holds %v, want the tree", got)
	}
	// a larger sight sees the far item as well
	if got := ids(seeing(1, state.Vec{X: 1000, Y: 1000}, 4000)); !slices.Contains(got, farItem) {
		t.Errorf("a sight of 4000 does not reach the item: %v", got)
	}
}

func TestAViewTellsHowFarTheViewersCharacterSees(t *testing.T) {
	st := newState()
	c := newCharacter(1, "a", 10, 1000, 24)
	c.SetSightUnits(777)
	st.AddCharacterEntity(c, state.Vec{X: 100, Y: 100})
	if got := st.View(seeing(1, state.Vec{X: 100, Y: 100}, 100)).ViewerSight; got != 777 {
		t.Errorf("ViewerSight = %d, want the sight of the character, 777", got)
	}
	if got := st.View(state.Tags{}).ViewerSight; got != 0 {
		t.Errorf("a viewer that holds no character has a sight of %d", got)
	}
}

func TestChangingTheSightOfACharacterIsToldToItAndKeptInTheState(t *testing.T) {
	st := newState()
	st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 100, Y: 100})
	st.TakeEvents()
	if !st.SetCharacterSight(1, 1500) {
		t.Fatal("the sight of a character that is here was not set")
	}
	if c, _ := st.CharacterByID(1); c.SightUnits() != 1500 {
		t.Errorf("the sight is %d", c.SightUnits())
	}
	events := st.TakeEvents()
	if len(events) != 1 {
		t.Fatalf("events = %+v", events)
	}
	changed, ok := events[0].(event.CharacterSightChanged)
	if !ok || changed.CharacterID != 1 || changed.Sight != 1500 ||
		changed.Audience().Kind != state.CharactersKind {
		t.Errorf("the event is %+v, want the sight told to the character only", events[0])
	}
	st.SetCharacterSight(1, 1<<30)
	if c, _ := st.CharacterByID(1); c.SightUnits() != zonelayer.MaxSightUnits {
		t.Errorf("a sight of a billion units was kept as %d, want %d",
			c.SightUnits(), zonelayer.MaxSightUnits)
	}
	st.SetCharacterSight(1, -10)
	if c, _ := st.CharacterByID(1); c.SightUnits() != 0 {
		t.Errorf("a negative sight was kept: %d", c.SightUnits())
	}
	if st.SetCharacterSight(9, 100) {
		t.Error("the sight of a character that is not here was set")
	}
}

func TestEventsSayWhoTheyAreForByHowTheEntityIsSeen(t *testing.T) {
	st := newState()
	st.PrepareOccupancy(400, 400)
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 1000, Y: 1000})
	tree := st.AddStaticEntity(aTreeSpec) // seen by all
	st.TakeEvents()
	st.MoveEntityAlong(body, []state.Vec{{X: 1003, Y: 1000}}, 0)
	st.DamageEntity(body, 1)
	st.MoveStaticEntity(tree, state.Vec{X: 320, Y: 96})
	st.RemoveStaticEntity(tree)
	got := map[string]state.AudienceKind{}
	for _, e := range st.TakeEvents() {
		switch e := e.(type) {
		case event.EntityMoved:
			names := map[state.EntityID]string{body: "body moved", tree: "tree moved"}
			got[names[e.EntityID]] = e.Audience().Kind
		case event.EntityHealthChanged:
			got["body health"] = e.Audience().Kind
		case event.StaticEntityRemoved:
			got["tree removed"] = e.Audience().Kind
		}
	}
	want := map[string]state.AudienceKind{
		"body moved": state.InSightOfKind, "body health": state.InSightOfKind,
		"tree moved": state.EveryoneKind, "tree removed": state.EveryoneKind,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("audiences = %v, want %v", got, want)
	}
}

func TestAnAttackOnAnEntityThatEveryoneSeesIsToldToEveryone(t *testing.T) {
	st := newState()
	attacker := st.AddCharacterEntity(
		newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 1000, Y: 1000},
	)
	target := st.AddCharacterEntity(newCharacter(2, "b", 10, 1000, 24), state.Vec{X: 1010, Y: 1000})
	st.TakeEvents()
	st.StartEntityAttack(attacker, target, true, true)
	events := st.TakeEvents()
	if len(events) != 1 || events[0].(event.AttackStarted).Audience().Kind != state.InSightOfKind {
		t.Fatalf("the attack of two bodies seen in sight is %+v", events)
	}
	got := state.MoreVisible(state.VisibleInSight, state.VisibleToAll)
	if got != state.VisibleToAll {
		t.Errorf("MoreVisible = %v", got)
	}
}

// crossings are the events of an entity that came into cells and went out of others.
func crossings(
	events []sim.Event,
) (left []event.EntityLeftCells, entered []event.EntityEnteredCells) {
	for _, e := range events {
		switch e := e.(type) {
		case event.EntityLeftCells:
			left = append(left, e)
		case event.EntityEnteredCells:
			entered = append(entered, e)
		}
	}
	return left, entered
}

func TestAMoveInsideTheCellsTellsNothingOfCells(t *testing.T) {
	st := newState()
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 1000, Y: 1000})
	st.TakeEvents()
	st.MoveEntityAlong(body, []state.Vec{{X: 1010, Y: 1000}}, 0)
	left, entered := crossings(st.TakeEvents())
	if len(left) != 0 || len(entered) != 0 {
		t.Errorf("a step inside a cell told %+v and %+v", left, entered)
	}
}

func TestCrossingAnEdgeOfACellTellsTheCellsLeftAndTheWholeEntityInTheCellsItIsIn(t *testing.T) {
	st := newState()
	// the body reaches 24 units: at x = 1000 it is in the cell (3, 3) only (768 to 1023)
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 980, Y: 900})
	st.TakeEvents()
	// its box reaches x = 1024: the cell 4
	st.MoveEntityAlong(body, []state.Vec{{X: 1000, Y: 900}}, 0)
	events := st.TakeEvents()
	left, entered := crossings(events)
	if len(left) != 0 || len(entered) != 1 {
		t.Fatalf("events = %+v", events)
	}
	if want := []state.CellRef{{X: 3, Y: 3}, {X: 4, Y: 3}}; !slices.Equal(entered[0].Cells, want) {
		t.Errorf("the entity is in the cells %+v, want %+v", entered[0].Cells, want)
	}
	if e := entered[0].Entity; e.ID != body || e.Pos != (state.Vec{X: 1000, Y: 900}) ||
		e.Kind != state.CharacterKindID || e.Name != "a" {
		t.Errorf("the entity told is %+v", e)
	}

	// its box is 1026 to 1074: the cell 4 only
	st.MoveEntityAlong(body, []state.Vec{{X: 1050, Y: 900}}, 0)
	left, entered = crossings(st.TakeEvents())
	if len(left) != 1 || !slices.Equal(left[0].Cells, []state.CellRef{{X: 3, Y: 3}}) {
		t.Errorf("left = %+v, want the cell (3, 3)", left)
	}
	if len(entered) != 1 || !slices.Equal(entered[0].Cells, []state.CellRef{{X: 4, Y: 3}}) {
		t.Errorf("entered = %+v, want the cell (4, 3)", entered)
	}
}

func TestTheEventsOfACrossingComeAfterTheMoveInTheOrderLeftThenEntered(t *testing.T) {
	st := newState()
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 24), state.Vec{X: 1000, Y: 1000})
	st.TakeEvents()
	st.MoveEntityAlong(body, []state.Vec{{X: 1100, Y: 1000}}, 0)
	var order []event.ID
	for _, e := range st.TakeEvents() {
		order = append(order, e.(event.Event).ID())
	}
	want := []event.ID{event.EntityMovedID, event.EntityLeftCellsID, event.EntityEnteredCellsID}
	if !slices.Equal(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
}

func TestAnEntityThatEveryoneSeesTellsNoCells(t *testing.T) {
	st := newState()
	st.PrepareOccupancy(400, 400)
	tree := st.AddStaticEntity(aTreeSpec)
	st.TakeEvents()
	st.MoveStaticEntity(tree, state.Vec{X: 2000, Y: 2000})
	if left, entered := crossings(st.TakeEvents()); len(left) != 0 || len(entered) != 0 {
		t.Errorf("an entity that all see told %+v and %+v", left, entered)
	}
}

func TestAStaticEntityThatIsSeenOnlyInSightTellsItsCellsWhenItIsMoved(t *testing.T) {
	st := newState()
	st.PrepareOccupancy(400, 400)
	spec := aTreeSpec
	spec.Visibility = state.VisibleInSight
	tree := st.AddStaticEntity(spec)
	st.TakeEvents()
	st.MoveStaticEntity(tree, state.Vec{X: 2000, Y: 2000})
	left, entered := crossings(st.TakeEvents())
	if len(left) != 1 || len(entered) != 1 || entered[0].Entity.Kind != state.StaticKindID {
		t.Errorf("left %+v, entered %+v", left, entered)
	}
}

// viewer is a model of a client that holds a character and is told what the delivery tells it: the
// events whose audience reaches the cells it subscribes to, applied to the state that it was given.
type viewer struct {
	cells map[state.CellRef]bool
	model map[state.EntityID]state.EntityView
}

func newViewer(st *zonelayer.State, tags state.Tags) *viewer {
	v := &viewer{cells: map[state.CellRef]bool{}, model: map[state.EntityID]state.EntityView{}}
	packed, _ := tags.IDOfKind(state.CellTagKind)
	sight, _ := tags.IDOfKind(state.SightTagKind)
	area := zonelayer.SightArea(state.UnpackCellRef(packed), int32(sight))
	for _, c := range zonelayer.CellsOfArea(area) {
		v.cells[c] = true
	}
	for _, e := range st.View(tags).Entities {
		v.model[e.ID] = e
	}
	return v
}

func (v *viewer) reaches(a state.Audience) bool {
	switch a.Kind {
	case state.EveryoneKind:
		return true
	case state.InSightOfKind:
		return v.anyCell(zonelayer.CellsOfArea(a.Area))
	case state.InCellsKind:
		return v.anyCell(a.Cells)
	}
	return false
}

func (v *viewer) anyCell(cells []state.CellRef) bool {
	return slices.ContainsFunc(cells, func(c state.CellRef) bool { return v.cells[c] })
}

// apply is what a client does with an event that it is told: it ignores what it does not know.
func (v *viewer) apply(e event.Event) {
	if !v.reaches(e.Audience()) {
		return
	}
	switch e := e.(type) {
	case event.CharacterEntered:
		v.model[e.EntityID] = state.EntityView{
			ID: e.EntityID, Kind: state.CharacterKindID, Pos: e.Pos, Radius: e.Radius,
			Facing: e.Facing, CharacterID: e.CharacterID, Name: e.Name, Health: e.Health,
			MaxHealth: e.MaxHealth, Speed: e.Speed,
		}
	case event.ItemAppeared:
		v.model[e.EntityID] = state.EntityView{
			ID: e.EntityID, Kind: state.ItemKindID, Pos: e.Pos, ItemID: e.ItemID, Count: e.Count,
		}
	case event.CharacterLeft:
		delete(v.model, e.EntityID)
	case event.ItemDisappeared:
		delete(v.model, e.EntityID)
	case event.EntityLeftCells:
		delete(v.model, e.EntityID)
	case event.EntityEnteredCells:
		v.model[e.Entity.ID] = e.Entity
	case event.EntityMoved:
		if known, ok := v.model[e.EntityID]; ok {
			known.Pos = e.Path[len(e.Path)-1]
			known.Facing = e.Facing
			v.model[e.EntityID] = known
		}
	case event.EntityHealthChanged:
		if known, ok := v.model[e.EntityID]; ok {
			known.Health = e.Health
			v.model[e.EntityID] = known
		}
	}
}

func TestTheEventsThatAViewerIsToldKeepWhatItHoldsEqualToTheViewOfTheState(t *testing.T) {
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(seed, 99))
		st := newState()
		st.PrepareOccupancy(400, 400)
		st.AddStaticEntity(aTreeSpec)
		at := state.Vec{X: 2000, Y: 2000}
		tags := seeing(1, at, 600)
		self := st.AddCharacterEntity(newCharacter(1, "viewer", 100, 1000, 24), at)
		var bodies []state.EntityID
		next := state.CharacterID(2)
		radiuses := []int32{8, 24, 24, 90, 300} // a big body is in many cells
		randomAt := func() state.Vec {
			return state.Vec{X: 800 + r.Int32N(2600), Y: 800 + r.Int32N(2600)}
		}
		for range 30 {
			bodies = append(bodies, st.AddCharacterEntity(
				newCharacter(next, "c", 100, 1000, radiuses[r.IntN(len(radiuses))]), randomAt()))
			next++
			st.AddItemEntity(7, 1, randomAt(), 0)
		}
		st.TakeEvents()
		v := newViewer(st, tags)
		check := func(step int) {
			t.Helper()
			want := map[state.EntityID]state.EntityView{}
			for _, e := range st.View(tags).Entities {
				want[e.ID] = e
			}
			for id, w := range want {
				got, ok := v.model[id]
				if !ok {
					t.Fatalf("seed %d step %d: the viewer does not hold the entity %d (%+v)",
						seed, step, id, w)
				}
				if got.Pos != w.Pos || got.Health != w.Health || got.Kind != w.Kind {
					t.Fatalf("seed %d step %d: the viewer holds %+v of the entity %d, want %+v",
						seed, step, got, id, w)
				}
			}
			for id := range v.model {
				if _, ok := want[id]; !ok && v.model[id].Kind != state.StaticKindID {
					t.Fatalf("seed %d step %d: the viewer holds the entity %d that it should not",
						seed, step, id)
				}
			}
		}
		for step := range 1500 {
			switch r.IntN(10) {
			case 0:
				bodies = append(bodies, st.AddCharacterEntity(
					newCharacter(next, "c", 100, 1000, 24), randomAt()))
				next++
			case 1:
				st.AddItemEntity(7, 1, randomAt(), 0)
			case 2:
				if len(bodies) > 0 {
					i := r.IntN(len(bodies))
					for _, id := range st.CharacterIDs() {
						body, ok := st.CharacterEntityByCharacterID(id)
						if ok && body.ID() == bodies[i] {
							st.RemoveCharacterEntityToMove(id)
							break
						}
					}
					bodies = slices.Delete(bodies, i, i+1)
				}
			case 3:
				if len(bodies) > 0 {
					st.DamageEntity(bodies[r.IntN(len(bodies))], 1)
				}
			default:
				if len(bodies) == 0 {
					continue
				}
				id := bodies[r.IntN(len(bodies))]
				e, _ := st.EntityByID(id)
				to := e.Position()
				to.X += r.Int32N(41) - 20
				to.Y += r.Int32N(41) - 20
				if r.IntN(40) == 0 { // a jump over cells
					to = randomAt()
				}
				st.MoveEntityAlong(id, []state.Vec{to}, 0)
			}
			for _, e := range st.TakeEvents() {
				if e, ok := e.(event.Event); ok {
					v.apply(e)
				}
			}
			check(step)
		}
		_ = self
	}
}

func TestTheSightOfACharacterAndTheVisibilityOfAStaticEntityAreWrittenAndReadBack(t *testing.T) {
	st := newState()
	st.PrepareOccupancy(400, 400)
	c := newCharacter(1, "a", 10, 1000, 24)
	c.SetSightUnits(1536)
	st.AddCharacterEntity(c, state.Vec{X: 900, Y: 900})
	seenInSight := aTreeSpec
	seenInSight.Visibility = state.VisibleInSight
	seenInSight.Origin = state.Vec{X: 1600, Y: 160}
	st.AddStaticEntity(aTreeSpec)
	st.AddStaticEntity(seenInSight)

	var w binary.Writer
	if err := st.Encode(&w); err != nil {
		t.Fatal(err)
	}
	got, err := zonelayer.DecodeState(binary.NewReader(w.B), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hash() != st.Hash() {
		t.Error("the state that came back has another hash")
	}
	if read, _ := got.CharacterByID(1); read.SightUnits() != 1536 {
		t.Errorf("the sight came back as %d", read.SightUnits())
	}
	visibilities := map[state.Visibility]int{}
	for _, id := range got.EntityIDsOfKind(state.StaticKindID) {
		e, _ := got.StaticEntityByID(id)
		visibilities[e.Visibility()]++
	}
	if visibilities[state.VisibleToAll] != 1 || visibilities[state.VisibleInSight] != 1 {
		t.Errorf("the visibilities came back as %v", visibilities)
	}
	// a state with another sight or another visibility is another state
	other := newState()
	other.PrepareOccupancy(400, 400)
	c.SetSightUnits(1000)
	other.AddCharacterEntity(c, state.Vec{X: 900, Y: 900})
	other.AddStaticEntity(aTreeSpec)
	other.AddStaticEntity(seenInSight)
	if other.Hash() == st.Hash() {
		t.Error("a state with another sight has the same hash")
	}
}
