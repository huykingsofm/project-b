package zonelayer_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/table"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// tile is the width of a tile in units; the map keeps it private, so a test that wants to name a
// place by its tile says it here.
const tile = 1024

const cooldownKey zonelayer.CooldownKey = 1

func newState() *zonelayer.State { return zonelayer.NewState(1, 9) }

func map10x5(t testing.TB) *tilemap.TileMap {
	return tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, nil)
}

func TestAnItemAppearsAndDisappearsAndTheEventsSayIt(t *testing.T) {
	st := newState()
	id := st.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, 0)
	item, ok := st.ItemEntityByID(id)
	if !ok || item.ItemID() != 7 || item.Position() != (state.Vec{X: 3500, Y: 3500}) {
		t.Fatalf("ItemEntityByID = %+v, %v", item, ok)
	}
	if _, ok := st.RemoveItemEntity(id); !ok {
		t.Fatal("the item could not be removed")
	}
	if _, ok := st.RemoveItemEntity(id); ok {
		t.Fatal("an item was removed twice")
	}
	if _, ok := st.EntityByID(id); ok {
		t.Fatal("the item is still in the zonelayer")
	}
	events := st.TakeEvents()
	if len(events) != 2 || events[0].(event.Event).ID() != event.ItemAppearedID ||
		events[1].(event.Event).ID() != event.ItemDisappearedID {
		t.Fatalf("events = %+v, want appeared then disappeared", events)
	}
}

func TestAnyEntityCanBeMovedIncludingAnItem(t *testing.T) {
	st := newState()
	tiles := map10x5(t)
	item := st.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, 0)
	if !st.MoveEntity(tiles, item, state.East, 2000) {
		t.Fatal("an item did not move")
	}
	if e, _ := st.ItemEntityByID(item); e.Position() != (state.Vec{X: 5500, Y: 3500}) {
		t.Fatalf("the item is at %+v, want the middle of tile (5,3)", e.Position())
	}
	if st.MoveEntity(tiles, state.EntityID(999), state.East, 1000) {
		t.Fatal("an entity that does not exist moved")
	}
}

func TestACharacterIsNotRemovedAsAnItem(t *testing.T) {
	st := newState()
	id := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), state.Vec{X: 1500, Y: 1500})
	if _, ok := st.RemoveItemEntity(id); ok {
		t.Fatal("a character was removed as an item")
	}
}

func TestTheHealthOfACharacterLivesOnItsBodyAndTravelsWithIt(t *testing.T) {
	st := newState()
	id := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), state.Vec{X: 1500, Y: 1500})
	if died := st.DamageEntity(id, 4); died {
		t.Fatal("4 damage killed a character with 10 health")
	}
	if c, _ := st.CharacterByID(1); c.Health() != 6 || c.MaxHealth() != 10 {
		t.Fatalf("health = %d of %d, want 6 of 10", c.Health(), c.MaxHealth())
	}
	st.HealAllEntities(100)
	if c, _ := st.CharacterByID(1); c.Health() != 10 {
		t.Fatalf("health after a heal = %d, want 10", c.Health())
	}
	st.DamageEntity(id, 3)
	out, _ := st.RemoveCharacterEntityToMove(1)
	if out.Health() != 7 || out.MaxHealth() != 10 {
		t.Fatalf(
			"the character left with %d of %d health, want 7 of 10", out.Health(), out.MaxHealth(),
		)
	}
	back := st.AddCharacterEntity(out, state.Vec{X: 2500, Y: 2500})
	if body, _ := st.CharacterEntityByCharacterID(1); body.ID() != back || body.Health() != 7 {
		t.Fatalf("the body that came back has %d health, want 7", body.Health())
	}
}

func TestOnlyADamageableEntityLosesHealth(t *testing.T) {
	st := newState()
	item := st.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, 0)
	if st.DamageEntity(item, 5) {
		t.Fatal("an item that cannot be damaged died")
	}
	if _, ok := st.ItemEntityByID(item); !ok {
		t.Fatal("damage removed an item")
	}
}

// R13: nothing in a state is shared with its clone.
func TestAChangeAfterCloneDoesNotChangeTheCopyAndTheOtherWayRound(t *testing.T) {
	st := newState()
	st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), state.Vec{X: 1500, Y: 1500})
	st.SetCooldown(1, cooldownKey, 5)
	st.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, 0)
	st.SendMessage(zonelayer.NewChatMessage(1, "hi", 0))

	before := st.Hash()
	chatBefore := st.ChatMessageCount()
	copied := st.Clone().(*zonelayer.State)

	st.SetCooldown(1, cooldownKey, 99)
	st.DamageEntity(state.EntityID(1), 3)
	st.AddItemEntity(8, 1, state.Vec{X: 4500, Y: 4500}, 0)
	st.SendMessage(zonelayer.NewChatMessage(1, "again", 0))
	if copied.Hash() != before || copied.ChatMessageCount() != chatBefore {
		t.Fatal("a change of the state changed its copy")
	}

	copiedHash := copied.Hash()
	copied.SetCooldown(1, cooldownKey, 7)
	copied.RemoveItemEntity(state.EntityID(2))
	if st.Hash() == copiedHash {
		t.Fatal("the test did not change the state apart from the copy")
	}
	if until := st.CooldownUntil(1, cooldownKey); until != 99 {
		t.Fatalf("a change of the copy changed the state: cooldown = %d", until)
	}
	if _, ok := st.ItemEntityByID(state.EntityID(2)); !ok {
		t.Fatal("removing an item from the copy removed it from the state")
	}
}

func TestAMoveStopsAtTheLastUnitBeforeAWallAndCanBeShorterThanATile(t *testing.T) {
	walls := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 3}})
	st := newState()
	id := st.AddItemEntity(7, 1, state.Vec{X: 2*tile + tile/2, Y: 3*tile + tile/2}, 0)
	// The item is in the middle of tile (2,3); the wall is tile (4,3), which starts a tile and a
	// half away.
	if !st.MoveEntity(walls, id, state.East, 5*tile) {
		t.Fatal("the item did not move")
	}
	want := state.Vec{X: 4*tile - 1, Y: 3*tile + tile/2}
	if e, _ := st.ItemEntityByID(id); e.Position() != want {
		t.Fatalf("the item stopped at %+v, want the last unit before the wall", e.Position())
	}
	if !st.MoveEntity(walls, id, state.South, tile/4) {
		t.Fatal("a move of a quarter of a tile did not move")
	}
	if e, _ := st.ItemEntityByID(
		id,
	); e.Position() != (state.Vec{X: 4*tile - 1, Y: 3*tile + tile/2 + tile/4}) {
		t.Fatalf("the item is at %+v, want it a quarter of a tile south", e.Position())
	}
}

func TestTheRadiusOfACharacterLivesOnItsBodyAndTravelsWithIt(t *testing.T) {
	st := newState()
	id := st.AddCharacterEntity(
		newCharacter(1, "a", 10, 1000, 300), state.Vec{X: tile + tile/2, Y: tile + tile/2},
	)
	body, _ := st.CharacterEntityByCharacterID(1)
	if body.Radius() != 300 || body.ID() != id {
		t.Fatalf("body = %+v, want a radius of 300", body)
	}
	if c, _ := st.CharacterByID(1); c.Radius() != 300 {
		t.Fatalf("the character says a radius of %d, want 300", c.Radius())
	}
	c, _ := st.RemoveCharacterEntityToMove(1)
	if c.Radius() != 300 {
		t.Fatalf("the character that left has a radius of %d, want 300", c.Radius())
	}
}

func TestABodyMovesOnlyAsFarAsItsRadiusAllows(t *testing.T) {
	walls := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 3}})
	st := newState()
	at := state.Vec{X: 2 * tile, Y: 2*tile + tile/2}
	point := st.AddCharacterEntity(newCharacter(1, "point", 10, 1000, 0), at)
	body := st.AddCharacterEntity(newCharacter(2, "body", 10, 1000, 600), at)

	st.MoveEntity(walls, point, state.East, 9*tile)
	st.MoveEntity(walls, body, state.East, 9*tile)
	p, _ := st.CharacterEntityByCharacterID(1)
	b, _ := st.CharacterEntityByCharacterID(2)
	if p.Position().X != 10*tile-1 {
		t.Fatalf("the point is at %+v, want it to pass the wall beside its path", p.Position())
	}
	if b.Position().X != 4*tile-1-600 {
		t.Fatalf("the body is at %+v, want it stopped by the wall beside its path", b.Position())
	}
}

func BenchmarkMoveEntity(b *testing.B) {
	tiles := tilemaptest.New(b, 200, 200, tilemap.Tile{}, nil)
	for _, radius := range []int32{0, 256} {
		b.Run(fmt.Sprintf("radius %d/a character's step of a tick", radius), func(b *testing.B) {
			st := newState()
			id := st.AddCharacterEntity(
				newCharacter(1, "a", 10, 1000, radius), state.Vec{X: 100 * tile, Y: 100 * tile},
			)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				dir := state.East
				if i%2 == 1 {
					dir = state.West
				}
				st.MoveEntity(tiles, id, dir, 250)
				st.TakeEvents()
			}
		})
	}
}

// newCharacter is a character of the values of a test, which are never invalid.
func newCharacter(
	characterID state.CharacterID, name string, maxHealth, speed, radius int32,
) zonelayer.Character {
	c, err := zonelayer.NewCharacter(characterID, name, maxHealth, speed, radius)
	if err != nil {
		panic(err)
	}
	return c
}

func TestACharacterWithANegativeRadiusIsAnErrorNotACharacter(t *testing.T) {
	if _, err := zonelayer.NewCharacter(1, "a", 10, 1000, -1); err == nil {
		t.Fatal("a negative radius was accepted")
	}
}

// R13: a character that enters is copied, so the state shares nothing with what the caller sent and
// still holds.
func TestACharacterThatEntersSharesNothingWithTheStateItEnters(t *testing.T) {
	st := newState()
	c := newCharacter(1, "a", 10, 1000, 0)
	c.SetCooldown(cooldownKey, 5)
	st.AddCharacterEntity(c, state.Vec{X: 1500, Y: 1500})
	stored, _ := st.CharacterByID(1)
	if err := aliasing.Disjoint(c, stored); err != nil {
		t.Fatal(err)
	}
	st.SetCooldown(1, cooldownKey, 99)
	if got, _ := c.CooldownUntil(cooldownKey); got != 5 || len(c.CooldownKeys()) != 1 {
		t.Fatalf(
			"the state changed the character that was sent: %d, %d cooldowns",
			got,
			len(c.CooldownKeys()),
		)
	}
}

// R13: a character that leaves is the one the state held, now outside it; what it gives up is not
// shared with a copy that was published.
func TestAClonedStateSharesNoMemoryWithTheState(t *testing.T) {
	st := newState()
	c := newCharacter(1, "a", 10, 1000, 0)
	c.SetCooldown(cooldownKey, 5)
	st.AddCharacterEntity(c, state.Vec{X: 1500, Y: 1500})
	st.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, 0)
	st.SendMessage(zonelayer.NewChatMessage(1, "hi", 0))
	if err := aliasing.Disjoint(st, st.Clone()); err != nil {
		t.Fatal(err)
	}
}

func TestTheTypesOfTheZoneLayerStateObeyTheRuleOfData(t *testing.T) {
	// an Entity is implemented only by value types
	rules := aliasing.Rules{
		Interfaces: []reflect.Type{reflect.TypeFor[state.Entity]()},
		// the columns of a table are copied by its Clone, and Disjoint checks that on a real value
		Skip: []string{
			"zonelayer.State.events",
			reflect.TypeFor[table.Table[state.EntityID, state.Entity]]().String() + ".cols",
		},
	}
	if err := aliasing.CheckCloneable(reflect.TypeFor[zonelayer.State](), rules); err != nil {
		t.Fatal(err)
	}
}

func TestAnEntityThatLeavesIsNeverGivenItsIDAgain(t *testing.T) {
	st := zonelayer.NewState(1, 9)
	at := state.Vec{X: 3500, Y: 3500}
	first := st.AddItemEntity(7, 1, at, 0)
	st.RemoveItemEntity(first)
	for tick := uint64(1); tick <= 10; tick++ {
		st.AdvanceTick()
		if got := st.AddItemEntity(7, 1, at, 0); got == first {
			t.Fatalf("the ID of an entity that left was given again at tick %d", tick)
		}
	}
}

func TestTheBodyOfACharacterThatLeavesGetsANewIDWhenItComesBack(t *testing.T) {
	st := zonelayer.NewState(1, 9)
	at := state.Vec{X: 1500, Y: 1500}
	body := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), at)
	if _, ok := st.RemoveCharacterEntityToMove(1); !ok {
		t.Fatal("the character was not taken out")
	}
	st.AdvanceTick()
	back := st.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), at)
	if back == body {
		t.Fatalf("the body that came back got the ID of the one that left, %d", body)
	}
}

func TestTheEventsOfACharacterThatComesAndGoesNameTheZoneAndTheCharacter(t *testing.T) {
	st := newState() // the zone 1
	character, err := zonelayer.NewCharacter(7, "Binh", 100, 250, 256)
	if err != nil {
		t.Fatal(err)
	}
	entityID := st.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	if _, ok := st.RemoveCharacterEntityToMove(7); !ok {
		t.Fatal("the character could not be removed")
	}
	events := st.TakeEvents()
	if len(events) != 2 {
		t.Fatalf("%d events, want 2", len(events))
	}
	entered, left := events[0].(event.CharacterEntered), events[1].(event.CharacterLeft)
	if entered.CharacterID != 7 || entered.ZoneID != 1 || entered.EntityID != entityID {
		t.Fatalf("entered = %+v, want character 7, zone 1, entity %d", entered, entityID)
	}
	if left.CharacterID != 7 || left.EntityID != entityID {
		t.Fatalf("left = %+v, want character 7 with the entity %d", left, entityID)
	}
}

func TestAViewHoldsEveryEntityAndSaysWhichBodyIsTheViewers(t *testing.T) {
	st := newState() // the zone 1
	binh, err := zonelayer.NewCharacter(7, "Binh", 100, 250, 256)
	if err != nil {
		t.Fatal(err)
	}
	an, err := zonelayer.NewCharacter(8, "An", 90, 250, 256)
	if err != nil {
		t.Fatal(err)
	}
	binhBody := st.AddCharacterEntity(binh, state.Vec{X: 3500, Y: 3500})
	anBody := st.AddCharacterEntity(an, state.Vec{X: 5500, Y: 3500})
	sword := st.AddItemEntity(4, 2, state.Vec{X: 7500, Y: 3500}, 0)

	view := st.View(state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 7}))

	if view.ZoneID != 1 || view.ViewerCharacterID != 7 || view.ViewerEntityID != binhBody {
		t.Fatalf("the view is of the zone %d, with the self %d and %d; want 1, 7 and %d",
			view.ZoneID, view.ViewerCharacterID, view.ViewerEntityID, binhBody)
	}
	byID := map[state.EntityID]zonelayer.EntityView{}
	for _, e := range view.Entities {
		byID[e.ID] = e
	}
	if len(byID) != 3 {
		t.Fatalf("the view holds %d entities, want 3", len(byID))
	}
	other := byID[anBody]
	if other.CharacterID != 8 || other.Name != "An" || other.Health != 90 || other.MaxHealth != 90 {
		t.Fatalf("the body of the other character is %+v", other)
	}
	if e := byID[sword]; e.ItemID != 4 || e.Count != 2 || e.Pos != (state.Vec{X: 7500, Y: 3500}) {
		t.Fatalf("the item is %+v", e)
	}
}

func TestAViewForAViewerThatHoldsNoCharacterHereHasNoSelf(t *testing.T) {
	st := newState()
	character, err := zonelayer.NewCharacter(7, "Binh", 100, 250, 256)
	if err != nil {
		t.Fatal(err)
	}
	st.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	for _, tags := range []state.Tags{
		{}, state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 99}),
	} {
		if view := st.View(tags); view.ViewerCharacterID != 0 || view.ViewerEntityID != 0 {
			t.Fatalf("a viewer that is not here has a self: %+v", view)
		}
	}
}

func TestAViewSharesNothingWithTheState(t *testing.T) {
	st := newState()
	st.AddItemEntity(4, 2, state.Vec{X: 7500, Y: 3500}, 0)
	view := st.View(state.Tags{})
	view.Entities[0].Count = 99
	if again := st.View(state.Tags{}); again.Entities[0].Count != 2 {
		t.Fatal("changing a view changed the state")
	}
}

func TestAnEventSaysWhetherACharacterLeftTheWorldOrIsOnItsWayToAnotherZonelayer(t *testing.T) {
	st := newState()
	for id := state.CharacterID(1); id <= 2; id++ {
		character, err := zonelayer.NewCharacter(id, "c", 100, 250, 256)
		if err != nil {
			t.Fatal(err)
		}
		st.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	}
	st.TakeEvents()

	if _, ok := st.RemoveCharacterEntityToMove(1); !ok {
		t.Fatal("the character 1 was not removed")
	}
	if _, ok := st.RemoveCharacterEntityFromWorld(2); !ok {
		t.Fatal("the character 2 was not removed")
	}
	if _, ok := st.RemoveCharacterEntityFromWorld(2); ok {
		t.Fatal("a character was removed twice")
	}

	var left []event.CharacterLeft
	for _, e := range st.TakeEvents() {
		left = append(left, e.(event.CharacterLeft))
	}
	if len(left) != 2 || left[0].CharacterID != 1 || left[0].LeftTheWorld ||
		left[1].CharacterID != 2 || !left[1].LeftTheWorld {
		t.Fatalf("the events are %+v, want 1 on its way and 2 out of the world", left)
	}
}

func TestCharacterIDsWithPlayerAreThoseThatAPersonPlaysInTheOrderOfTheState(t *testing.T) {
	st := newState()
	for id, player := range map[state.CharacterID]state.PlayerID{4: 31, 2: 0, 7: 32, 5: 0} {
		character, err := zonelayer.NewCharacter(id, "c", 100, 250, 256)
		if err != nil {
			t.Fatal(err)
		}
		character.SetPlayerID(player)
		st.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	}
	played := st.CharacterIDsWithPlayer()
	want := map[state.CharacterID]bool{4: true, 7: true}
	if len(played) != 2 || !want[played[0]] || !want[played[1]] || played[0] == played[1] {
		t.Fatalf("the played characters are %v, want 4 and 7", played)
	}
}
