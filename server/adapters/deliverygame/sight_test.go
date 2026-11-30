package deliverygame_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/deliverygametest"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

var (
	layerID = sim.NewStateID(state.ZoneLayerType, 1)
	zoneID  = sim.NewStateID(state.ZoneType, 1)
	worldID = sim.NewStateID(state.WorldType, 1)
)

// aPlayerInALayer is a directory that knows the player 5, who plays the character 7 whose body is
// the entity 40 in the zonelayer at the position, with the sight.
func aPlayerInALayer(at state.Vec, sight int32) *deliverygame.CharacterDirectory {
	d := deliverygame.NewCharacterDirectory()
	d.ApplyEvent(worldID, worldevent.PlayerJoined{PlayerID: 5, CharacterID: 7, Name: "An"})
	d.ApplyEvent(layerID, zonelayerevent.CharacterEntered{
		EntityID: 40, CharacterID: 7, ZoneID: zoneID, Pos: at, Radius: 24, Sight: sight,
	})
	return d
}

func moved(entity state.EntityID, to state.Vec) zonelayerevent.EntityMoved {
	return zonelayerevent.EntityMoved{EntityID: entity, From: to, Path: state.Path{to}, Radius: 24}
}

func tagOf(tags state.Tags, kind state.TagKind) uint64 {
	id, _ := tags.IDOfKind(kind)
	return id
}

func TestTheDirectoryKnowsTheCellAndTheSightOfACharacterThatEnters(t *testing.T) {
	d := aPlayerInALayer(state.Vec{X: 1000, Y: 700}, 1500)
	tags := state.NewTags(d.TagsOfPlayer(5)...)
	got := state.UnpackCellRef(tagOf(tags, state.CellTagKind))
	if got != (state.CellRef{X: 3, Y: 2}) {
		t.Errorf("the cell is %+v, want (3, 2)", got)
	}
	if got := tagOf(tags, state.SightTagKind); got != 1500 {
		t.Errorf("the sight is %d, want 1500", got)
	}
	inPlace := tagOf(tags, state.ZoneLayerTagKind) == uint64(layerID) &&
		tagOf(tags, state.ZoneTagKind) == uint64(zoneID)
	if !inPlace {
		t.Errorf("the tags are %v, want the zone and the zonelayer", tags.All())
	}
}

func TestTheCellOfASubscriptionMovesWhenTheBodyIsTwoCellsFromItAndTheDirectorySaysWho(
	t *testing.T,
) {
	d := aPlayerInALayer(state.Vec{X: 1000, Y: 700}, 1000) // the cell (3, 2)
	cell := func() state.CellRef {
		return state.UnpackCellRef(tagOf(state.NewTags(d.TagsOfPlayer(5)...), state.CellTagKind))
	}
	for _, c := range []struct {
		name    string
		to      state.Vec
		changed bool
		want    state.CellRef
	}{
		{"a step in its cell", state.Vec{X: 1010, Y: 700}, false, state.CellRef{X: 3, Y: 2}},
		{"the next cell", state.Vec{X: 1100, Y: 700}, false, state.CellRef{X: 3, Y: 2}},
		{"back to the border", state.Vec{X: 1023, Y: 700}, false, state.CellRef{X: 3, Y: 2}},
		{"one cell to the east", state.Vec{X: 1030, Y: 700}, false, state.CellRef{X: 3, Y: 2}},
		{"two cells to the east", state.Vec{X: 1300, Y: 700}, true, state.CellRef{X: 5, Y: 2}},
		{"one back", state.Vec{X: 1100, Y: 700}, false, state.CellRef{X: 5, Y: 2}},
		{"two cells to the north", state.Vec{X: 1300, Y: 100}, true, state.CellRef{X: 5, Y: 0}},
	} {
		players := d.ApplyEvent(layerID, moved(40, c.to))
		if (len(players) == 1 && players[0] == 5) != c.changed || len(players) > 1 {
			t.Errorf("%s: the players told are %v, changed = %v", c.name, players, c.changed)
		}
		if got := cell(); got != c.want {
			t.Errorf("%s: the cell is %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestTheMoveOfAnotherBodyOrOfAnotherEngineChangesNothing(t *testing.T) {
	d := aPlayerInALayer(state.Vec{X: 1000, Y: 700}, 1000)
	other := sim.NewStateID(state.ZoneLayerType, 2)
	if got := d.ApplyEvent(layerID, moved(41, state.Vec{X: 5000, Y: 5000})); got != nil {
		t.Errorf("the move of another body told %v", got)
	}
	if got := d.ApplyEvent(other, moved(40, state.Vec{X: 5000, Y: 5000})); got != nil {
		t.Errorf("the move of the same number in another zonelayer told %v", got)
	}
	if got := d.ApplyEvent(layerID, zonelayerevent.EntityMoved{EntityID: 40}); got != nil {
		t.Errorf("a move with no path told %v", got)
	}
}

func TestChangingTheSightOfACharacterChangesTheTagsOfItsPlayerOnlyWhenItIsAnother(t *testing.T) {
	d := aPlayerInALayer(state.Vec{X: 1000, Y: 700}, 1000)
	same := zonelayerevent.CharacterSightChanged{CharacterID: 7, Sight: 1000}
	if got := d.ApplyEvent(layerID, same); got != nil {
		t.Errorf("the same sight told %v", got)
	}
	got := d.ApplyEvent(layerID, zonelayerevent.CharacterSightChanged{CharacterID: 7, Sight: 2000})
	if !slices.Equal(got, []state.PlayerID{5}) {
		t.Errorf("a new sight told %v, want the player 5", got)
	}
	if sight := tagOf(state.NewTags(d.TagsOfPlayer(5)...), state.SightTagKind); sight != 2000 {
		t.Errorf("the sight is %d", sight)
	}
	unknown := zonelayerevent.CharacterSightChanged{CharacterID: 99, Sight: 1}
	if got := d.ApplyEvent(layerID, unknown); got != nil {
		t.Errorf("the sight of a character that is not here told %v", got)
	}
}

func TestTheDirectoryForgetsTheBodyOfACharacterThatLeavesAndOfAnEngineThatRetires(t *testing.T) {
	d := aPlayerInALayer(state.Vec{X: 1000, Y: 700}, 1000)
	d.ApplyEvent(layerID, zonelayerevent.CharacterLeft{EntityID: 40, CharacterID: 7})
	if got := d.ApplyEvent(layerID, moved(40, state.Vec{X: 5000, Y: 700})); got != nil {
		t.Errorf("the move of a body that left told %v", got)
	}
	if got := state.NewTags(d.TagsOfPlayer(5)...); tagOf(got, state.CellTagKind) != 0 {
		t.Errorf("a character in no zonelayer has the tags %v", got.All())
	}

	d = aPlayerInALayer(state.Vec{X: 1000, Y: 700}, 1000)
	if got := d.ApplyEngineRetirement(layerID); !slices.Equal(got, []state.PlayerID{5}) {
		t.Errorf("the retirement of the zonelayer told %v", got)
	}
	if got := d.ApplyEvent(layerID, moved(40, state.Vec{X: 5000, Y: 700})); got != nil {
		t.Errorf("the move of a body of a zonelayer that retired told %v", got)
	}
}

func TestTheDirectoryThatEventsKeepIsTheOneThatTheCopiesGiveAfterTheBodyWalked(t *testing.T) {
	st := zonelayer.NewState(zoneID, worldID)
	character, err := zonelayer.NewCharacter(7, "An", 100, 100, 24)
	if err != nil {
		t.Fatal(err)
	}
	character.SetSightUnits(1300)
	body := st.AddCharacterEntity(character, state.Vec{X: 1000, Y: 700})
	st.SetCooldown(7, 1, 1)
	events := st.TakeEvents()
	st.MoveEntityAlong(body, []state.Vec{{X: 1300, Y: 700}}, 0)
	events = append(events, st.TakeEvents()...)

	kept := deliverygame.NewCharacterDirectory()
	kept.ApplyEvent(worldID, worldevent.PlayerJoined{PlayerID: 5, CharacterID: 7})
	for _, e := range events {
		kept.ApplyEvent(layerID, e)
	}
	read := deliverygame.NewCharacterDirectory()
	copies := stateSource{layerID: st}
	read.LoadFromCopies(copies, worldID, []sim.StateID{layerID})
	// the copies hold the character at (1300, 700): the cell (5, 2), as the events say
	got, want := read.TagsOfCharacter(7).All(), kept.TagsOfCharacter(7).All()
	if !slices.Equal(got, want) {
		t.Errorf("by the copies %v, by the events %v", got, want)
	}
}

// stateSource gives the states that it holds as the copies that the engines published.
type stateSource map[sim.StateID]sim.State

func (s stateSource) LatestCopy(id sim.StateID) sim.State { return s[id] }

func TestAConnectionSubscribesToTheCellsOfItsSightInItsZonelayerOnly(t *testing.T) {
	d := aPlayerInALayer(state.Vec{X: 2000, Y: 2000}, 1024) // the cell (7, 7), 5 cells round it
	game := deliverygame.NewGame(worldID, d, deliverygametest.TextEncoder{}, nil)
	channels := game.ChannelsOf([]delivery.ClaimKey{deliverygame.PlayerClaimKey(5)})

	inLayer := map[delivery.ChannelKey]bool{}
	for _, c := range channels {
		if c.Engine == layerID {
			inLayer[c.Key] = true
		} else if slices.Contains(cellKeys(7, 7, 5), c.Key) {
			t.Errorf("the engine %v has the channel of a cell %+v", c.Engine, c.Key)
		}
	}
	for _, key := range cellKeys(7, 7, 5) {
		if !inLayer[key] {
			t.Errorf("the channel %+v of a cell is missing", key)
		}
	}
	cells := 0
	for key := range inLayer {
		cell := state.UnpackCellRef(key.ID)
		if key == deliverygame.CellChannelKey(cell) {
			cells++
		}
	}
	if cells != 121 {
		t.Errorf("the zonelayer has %d channels of cells, want 11 by 11", cells)
	}
	// a viewer that holds no character holds no cell
	none := deliverygame.NewGame(
		worldID, deliverygame.NewCharacterDirectory(), deliverygametest.TextEncoder{}, nil,
	)
	for _, c := range none.ChannelsOf([]delivery.ClaimKey{deliverygame.PlayerClaimKey(9)}) {
		if slices.Contains(cellKeys(7, 7, 5), c.Key) {
			t.Errorf("a viewer with no character subscribes to a cell: %+v", c)
		}
	}
}

func cellKeys(cx, cy, radius int32) []delivery.ChannelKey {
	var keys []delivery.ChannelKey
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			keys = append(keys, deliverygame.CellChannelKey(state.CellRef{X: x, Y: y}))
		}
	}
	return keys
}

func TestAnEventGoesToTheCellsItTouchesInAZonelayerAndToEveryoneInAZone(t *testing.T) {
	game := deliverygame.NewGame(worldID, deliverygame.NewCharacterDirectory(),
		deliverygametest.TextEncoder{}, nil)
	// an entity of 48 by 48 units across the corner of four cells
	crossing := zonelayerevent.EntityMoved{
		EntityID: 1, From: state.Vec{X: 255, Y: 255}, Path: state.Path{{X: 256, Y: 256}},
		Radius: 24,
	}
	got := game.Resolve(layerID, crossing)
	want := []delivery.ChannelKey{
		deliverygame.CellChannelKey(state.CellRef{X: 0, Y: 0}),
		deliverygame.CellChannelKey(state.CellRef{X: 1, Y: 0}),
		deliverygame.CellChannelKey(state.CellRef{X: 0, Y: 1}),
		deliverygame.CellChannelKey(state.CellRef{X: 1, Y: 1}),
	}
	if !slices.Equal(got, want) {
		t.Errorf("a move across a corner goes to %+v, want the four cells", got)
	}
	// the same event in an engine that has no grid goes to the channel for everyone
	if got := game.Resolve(zoneID, crossing); len(got) != 1 {
		t.Errorf("an event of a zone in sight of an area goes to %+v, want the public channel", got)
	}
	// what everyone sees goes to the public channel, whatever the area
	seen := crossing
	seen.Visibility = state.VisibleToAll
	if got := game.Resolve(layerID, seen); len(got) != 1 || slices.Contains(got, want[0]) {
		t.Errorf("an event of an entity that all see goes to %+v, want the public one", got)
	}
	entered := zonelayerevent.EntityEnteredCells{
		Entity: state.EntityView{ID: 1}, Cells: []state.CellRef{{X: 4, Y: 5}, {X: 5, Y: 5}},
	}
	if got := game.Resolve(layerID, entered); !slices.Equal(got, []delivery.ChannelKey{
		deliverygame.CellChannelKey(state.CellRef{X: 4, Y: 5}),
		deliverygame.CellChannelKey(state.CellRef{X: 5, Y: 5}),
	}) {
		t.Errorf("the cells that an entity entered go to %+v", got)
	}
	private := zonelayerevent.CharacterSightChanged{CharacterID: 7, Sight: 10}
	if got := game.Resolve(layerID, private); len(got) != 1 || slices.Contains(got, want[0]) {
		t.Errorf("a private event goes to %+v, want the channel of the character", got)
	}
}
