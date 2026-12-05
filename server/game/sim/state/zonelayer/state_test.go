package zonelayer_test

import (
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/table"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// tile is the width of a tile in units; the map keeps it private, so a test that wants to name a
// place by its tile says it here.
const tile = 64

func newState() *zonelayer.State { return zonelayer.NewState(1, 9) }

// viewedBy is the tags of a viewer that holds the character.
func viewedBy(characterID state.CharacterID) state.Tags {
	return state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: uint64(characterID)})
}

func TestAnItemAppearsAndDisappearsAndTheEventsSayIt(t *testing.T) {
	zoneLayerState := newState()
	id := zoneLayerState.AddItemEntity(
		7, 1, state.Vec{X: 3500, Y: 3500}, state.Vec{X: 3500, Y: 3500}, 0,
	)
	item, ok := zoneLayerState.ItemEntityByID(id)
	if !ok || item.ItemID() != 7 || item.Position() != (state.Vec{X: 3500, Y: 3500}) {
		t.Fatalf("ItemEntityByID = %+v, %v", item, ok)
	}
	if _, ok := zoneLayerState.RemoveItemEntity(id); !ok {
		t.Fatal("the item could not be removed")
	}
	if _, ok := zoneLayerState.RemoveItemEntity(id); ok {
		t.Fatal("an item was removed twice")
	}
	if _, ok := zoneLayerState.EntityByID(id); ok {
		t.Fatal("the item is still in the zonelayer")
	}
	events := zoneLayerState.TakeEvents()
	if len(events) != 2 || events[0].(event.Event).ID() != event.ItemAppearedID ||
		events[1].(event.Event).ID() != event.ItemDisappearedID {
		t.Fatalf("events = %+v, want appeared then disappeared", events)
	}
}

func TestAnyEntityCanBeMovedIncludingAnItem(t *testing.T) {
	zoneLayerState := newState()
	item := zoneLayerState.AddItemEntity(
		7,
		1,
		state.Vec{X: 3*tile + tile/2, Y: 3*tile + tile/2},
		state.Vec{X: 3*tile + tile/2, Y: 3*tile + tile/2},
		0,
	)
	to := state.Vec{X: 5*tile + tile/2, Y: 3*tile + tile/2}
	if !zoneLayerState.MoveEntityAlong(item, []state.Vec{to}, 0) {
		t.Fatal("an item did not move")
	}
	if entity, _ := zoneLayerState.ItemEntityByID(item); entity.Position() != to {
		t.Fatalf("the item is at %+v, want %+v", entity.Position(), to)
	}
	if zoneLayerState.MoveEntityAlong(item, []state.Vec{to}, 0) {
		t.Fatal("an entity moved to where it is")
	}
	if zoneLayerState.MoveEntityAlong(state.EntityID(999), []state.Vec{to}, 0) {
		t.Fatal("an entity that does not exist moved")
	}
}

func TestACharacterThatMovesLooksTheWayTheActionSaysAndTheEventSaysSo(t *testing.T) {
	zoneLayerState := newState()
	at := state.Vec{X: 5 * tile, Y: 5 * tile}
	id := zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 3, 12), at)
	zoneLayerState.TakeEvents()
	for _, testCase := range []struct {
		to   state.Vec
		want state.Facing
	}{
		{state.Vec{X: 5*tile + 3, Y: 5 * tile}, 0},
		{state.Vec{X: 5*tile + 3, Y: 5*tile + 3}, 4},
		{state.Vec{X: 5*tile + 6, Y: 5*tile + 4}, 1},
		{state.Vec{X: 5*tile + 3, Y: 5*tile + 1}, 10},
	} {
		if !zoneLayerState.MoveEntityAlong(id, []state.Vec{testCase.to}, testCase.want) {
			t.Fatalf("the body did not move to %+v", testCase.to)
		}
		body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
		moved := zoneLayerState.TakeEvents()[0].(event.EntityMoved)
		if body.Facing() != testCase.want || moved.Facing != testCase.want {
			t.Fatalf("the body looks %d and the event says %d, want %d",
				body.Facing(), moved.Facing, testCase.want)
		}
	}
}

func TestAStepThatGoesRoundAPointIsOneEventWithThePathAndItsEndIsWhereTheBodyIs(t *testing.T) {
	zoneLayerState := newState()
	at := state.Vec{X: 5 * tile, Y: 5 * tile}
	id := zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 10, 12), at)
	zoneLayerState.TakeEvents()
	path := []state.Vec{{X: 5*tile + 4, Y: 5 * tile}, {X: 5*tile + 4, Y: 5*tile + 6}}

	if !zoneLayerState.MoveEntityAlong(id, path, 4) {
		t.Fatal("the body did not move")
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Position() != (state.Vec{X: 5*tile + 4, Y: 5*tile + 6}) {
		t.Fatalf("the body is at %+v, want the end of the path", body.Position())
	}
	events := zoneLayerState.TakeEvents()
	if len(events) != 1 {
		t.Fatalf("%d events, want one for the whole tick", len(events))
	}
	moved := events[0].(event.EntityMoved)
	firstStop := state.Vec{X: 5*tile + 4, Y: 5 * tile}
	if moved.From != at || len(moved.Path) != 2 || moved.Path[0] != firstStop {
		t.Fatalf("the event says %+v, want from %+v through the two positions", moved, at)
	}
}

func TestAnAttackTurnsTheAttackerToTheTargetAndIsTold(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(
		newCharacter(1, "a", 10, 3, 12), state.Vec{X: 5 * tile, Y: 5 * tile},
	)
	target := zoneLayerState.AddCharacterEntity(
		newCharacter(2, "b", 10, 3, 12), state.Vec{X: 4 * tile, Y: 5 * tile},
	)
	attacker, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	zoneLayerState.TakeEvents()

	zoneLayerState.StartEntityAttack(attacker.ID(), target, true, true)

	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	events := zoneLayerState.TakeEvents()
	started, ok := events[0].(event.AttackStarted)
	if len(events) != 1 || !ok || started.AttackerID != attacker.ID() ||
		started.TargetID != target || started.Facing != 8 || body.Facing() != 8 ||
		!started.Hit || !started.Cooldown {
		t.Fatalf("events = %+v and the attacker looks %d, want one attack that faces west (8)",
			events, body.Facing())
	}
}

func TestAnOrderNumberCountsUpForEachOrderOfACharacter(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 3, 12), state.Vec{X: tile, Y: tile})
	first, second := zoneLayerState.GiveOrder(1), zoneLayerState.GiveOrder(1)
	if first != 1 || second != 2 {
		t.Fatalf("the numbers are %d and %d, want 1 and 2", first, second)
	}
	if character, _ := zoneLayerState.CharacterByID(1); character.OrderNumber() != 2 {
		t.Fatalf("the character holds the order %d, want 2", character.OrderNumber())
	}
	if zoneLayerState.GiveOrder(99) != 0 {
		t.Fatal("a character that is not there was given an order")
	}
}

func TestACharacterIsNotRemovedAsAnItem(t *testing.T) {
	zoneLayerState := newState()
	id := zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0),
		state.Vec{X: 1500, Y: 1500})
	if _, ok := zoneLayerState.RemoveItemEntity(id); ok {
		t.Fatal("a character was removed as an item")
	}
}

func TestTheHealthOfACharacterLivesOnItsBodyAndTravelsWithIt(t *testing.T) {
	zoneLayerState := newState()
	id := zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0),
		state.Vec{X: 1500, Y: 1500})
	if died := zoneLayerState.DamageEntity(id, 4, 0); died {
		t.Fatal("4 damage killed a character with 10 health")
	}
	if character, _ := zoneLayerState.CharacterByID(1); character.Health() != 6 ||
		character.Stats().MaxHealth != 10 {
		t.Fatalf("health = %d of %d, want 6 of 10", character.Health(), character.Stats().MaxHealth)
	}
	zoneLayerState.HealAllEntities(100)
	if character, _ := zoneLayerState.CharacterByID(1); character.Health() != 10 {
		t.Fatalf("health after a heal = %d, want 10", character.Health())
	}
	zoneLayerState.DamageEntity(id, 3, 0)
	out, _ := zoneLayerState.RemoveCharacterEntityToMove(1)
	if out.Health() != 7 || out.Stats().MaxHealth != 10 {
		t.Fatalf(
			"the character left with %d of %d health, want 7 of 10",
			out.Health(), out.Stats().MaxHealth,
		)
	}
	back := zoneLayerState.AddCharacterEntity(out, state.Vec{X: 2500, Y: 2500})
	if body, _ := zoneLayerState.CharacterEntityByCharacterID(1); body.ID() != back ||
		body.Health() != 7 {
		t.Fatalf("the body that came back has %d health, want 7", body.Health())
	}
}

func TestOnlyADamageableEntityLosesHealth(t *testing.T) {
	zoneLayerState := newState()
	item := zoneLayerState.AddItemEntity(
		7, 1, state.Vec{X: 3500, Y: 3500}, state.Vec{X: 3500, Y: 3500}, 0,
	)
	if zoneLayerState.DamageEntity(item, 5, 0) {
		t.Fatal("an item that cannot be damaged died")
	}
	if _, ok := zoneLayerState.ItemEntityByID(item); !ok {
		t.Fatal("damage removed an item")
	}
}

// R13: nothing in a state is shared with its clone.
func TestAChangeAfterCloneDoesNotChangeTheCopyAndTheOtherWayRound(t *testing.T) {
	zoneLayerState := newState()
	armed := newCharacter(1, "a", 10, 1000, 0)
	armed.SetSkills(state.Skills{action.NewNormalAttackSkill(64, 10_000, 5)})
	zoneLayerState.AddCharacterEntity(armed, state.Vec{X: 1500, Y: 1500})
	zoneLayerState.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, state.Vec{X: 3500, Y: 3500}, 0)
	zoneLayerState.SendMessage(zonelayer.NewChatMessage(1, "hi", 0))

	before := zoneLayerState.Hash()
	chatBefore := zoneLayerState.ChatMessageCount()
	copied := zoneLayerState.Clone().(*zonelayer.State)

	zoneLayerState.SetCharacterSkill(1, action.NewNormalAttackSkill(64, 10_000, 99))
	zoneLayerState.DamageEntity(state.EntityID(1), 3, 0)
	zoneLayerState.AddItemEntity(8, 1, state.Vec{X: 4500, Y: 4500}, state.Vec{X: 4500, Y: 4500}, 0)
	zoneLayerState.SendMessage(zonelayer.NewChatMessage(1, "again", 0))
	if copied.Hash() != before || copied.ChatMessageCount() != chatBefore {
		t.Fatal("a change of the state changed its copy")
	}

	copiedHash := copied.Hash()
	copied.SetCharacterSkill(1, action.NewNormalAttackSkill(64, 10_000, 7))
	copied.RemoveItemEntity(state.EntityID(2))
	if zoneLayerState.Hash() == copiedHash {
		t.Fatal("the test did not change the state apart from the copy")
	}
	character, _ := zoneLayerState.CharacterByID(1)
	owned, _ := character.SkillByID(action.NormalAttackSkillID)
	if owned.(action.NormalAttackSkill).CooldownMilliseconds() != 99 {
		t.Fatal("a change of the copy changed the skill of the state")
	}
	if _, ok := zoneLayerState.ItemEntityByID(state.EntityID(2)); !ok {
		t.Fatal("removing an item from the copy removed it from the state")
	}
}

func TestTheRadiusOfACharacterLivesOnItsBodyAndTravelsWithIt(t *testing.T) {
	zoneLayerState := newState()
	id := zoneLayerState.AddCharacterEntity(
		newCharacter(1, "a", 10, 1000, 300), state.Vec{X: tile + tile/2, Y: tile + tile/2},
	)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Radius() != 300 || body.ID() != id {
		t.Fatalf("body = %+v, want a radius of 300", body)
	}
	if character, _ := zoneLayerState.CharacterByID(1); character.Stats().Radius != 300 {
		t.Fatalf("the character says a radius of %d, want 300", character.Stats().Radius)
	}
	character, _ := zoneLayerState.RemoveCharacterEntityToMove(1)
	if character.Stats().Radius != 300 {
		t.Fatalf("the character that left has a radius of %d, want 300", character.Stats().Radius)
	}
}

func BenchmarkMoveEntityAlong(b *testing.B) {
	zoneLayerState := newState()
	id := zoneLayerState.AddCharacterEntity(
		newCharacter(1, "a", 10, 3, 12), state.Vec{X: 100 * tile, Y: 100 * tile},
	)
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		to := state.Vec{X: 100*tile + int32(index%2)*3 + 3, Y: 100 * tile}
		zoneLayerState.MoveEntityAlong(id, []state.Vec{to}, 0)
		zoneLayerState.TakeEvents()
	}
}

// newCharacterInventorySlotCount is how many slots the inventory of a character of newCharacter
// has: as many as a person has.
const newCharacterInventorySlotCount = 40

// newCharacter is a character of the values of a test, which are never invalid, with an empty
// inventory.
func newCharacter(
	characterID state.CharacterID, name string, maxHealth, speed, radius int32,
) zonelayer.Character {
	stats := state.CharacterStats{MaxHealth: maxHealth, SpeedPerSecond: speed, Radius: radius}
	character, err := zonelayer.NewCharacterOfTemplate(characterID, state.CharacterTemplate{
		Name: name, Stats: stats, InventorySlotCount: newCharacterInventorySlotCount,
		EquipmentSlotCount: 8, PublicEquipmentSlotCount: 3, SkillSlotCount: 6,
		UsableItemSlotCount: 6,
	}, state.Group{}, 0)
	if err != nil {
		panic(err)
	}
	return character
}

func TestACharacterWithANegativeRadiusIsAnErrorNotACharacter(t *testing.T) {
	if _, err := zonelayer.NewCharacter(
		1, "a", state.CharacterStats{MaxHealth: 10, SpeedPerSecond: 1000, Radius: -1}); err == nil {
		t.Fatal("a negative radius was accepted")
	}
}

// R13: a character that leaves is the one the state held, now outside it; what it gives up is not
// shared with a copy that was published.
func TestAClonedStateSharesNoMemoryWithTheState(t *testing.T) {
	zoneLayerState := newState()
	character := newCharacter(1, "a", 10, 1000, 0)
	character.SetSkills(state.Skills{action.NewNormalAttackSkill(64, 10_000, 5)})
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 1500, Y: 1500})
	zoneLayerState.AddItemEntity(7, 1, state.Vec{X: 3500, Y: 3500}, state.Vec{X: 3500, Y: 3500}, 0)
	zoneLayerState.SendMessage(zonelayer.NewChatMessage(1, "hi", 0))
	if err := aliasing.Disjoint(zoneLayerState, zoneLayerState.Clone()); err != nil {
		t.Fatal(err)
	}
}

func TestTheTypesOfTheZoneLayerStateObeyTheRuleOfData(t *testing.T) {
	// an Entity and a Skill are implemented only by value types
	rules := aliasing.Rules{
		Interfaces: []reflect.Type{reflect.TypeFor[state.Entity](), reflect.TypeFor[state.Skill]()},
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
	zoneLayerState := zonelayer.NewState(1, 9)
	at := state.Vec{X: 3500, Y: 3500}
	first := zoneLayerState.AddItemEntity(7, 1, at, at, 0)
	zoneLayerState.RemoveItemEntity(first)
	for tick := uint64(1); tick <= 10; tick++ {
		zoneLayerState.AdvanceTick()
		if got := zoneLayerState.AddItemEntity(7, 1, at, at, 0); got == first {
			t.Fatalf("the ID of an entity that left was given again at tick %d", tick)
		}
	}
}

func TestTheBodyOfACharacterThatLeavesGetsANewIDWhenItComesBack(t *testing.T) {
	zoneLayerState := zonelayer.NewState(1, 9)
	at := state.Vec{X: 1500, Y: 1500}
	body := zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), at)
	if _, ok := zoneLayerState.RemoveCharacterEntityToMove(1); !ok {
		t.Fatal("the character was not taken out")
	}
	zoneLayerState.AdvanceTick()
	back := zoneLayerState.AddCharacterEntity(newCharacter(1, "a", 10, 1000, 0), at)
	if back == body {
		t.Fatalf("the body that came back got the ID of the one that left, %d", body)
	}
}

func TestTheEventsOfACharacterThatComesAndGoesNameTheZoneAndTheCharacter(t *testing.T) {
	zoneLayerState := newState() // the zone 1
	character, err := zonelayer.NewCharacter(
		7, "Binh", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256})
	if err != nil {
		t.Fatal(err)
	}
	entityID := zoneLayerState.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	if _, ok := zoneLayerState.RemoveCharacterEntityToMove(7); !ok {
		t.Fatal("the character could not be removed")
	}
	events := zoneLayerState.TakeEvents()
	if len(events) != 3 {
		t.Fatalf("%d events, want 3", len(events))
	}
	entered, left := events[0].(event.CharacterEntered), events[2].(event.CharacterLeft)
	own := events[1].(event.CharacterOwnChanged)
	if own.CharacterID != 7 || own.Stats.SpeedPerSecond != 250 {
		t.Fatalf("own = %+v, want the stats of character 7", own)
	}
	if entered.CharacterID != 7 || entered.ZoneID != 1 || entered.EntityID != entityID {
		t.Fatalf("entered = %+v, want character 7, zone 1, entity %d", entered, entityID)
	}
	if left.CharacterID != 7 || left.EntityID != entityID {
		t.Fatalf("left = %+v, want character 7 with the entity %d", left, entityID)
	}
}

func TestAViewHoldsEveryEntityAndSaysWhichBodyIsTheViewers(t *testing.T) {
	zoneLayerState := newState() // the zone 1
	binh, err := zonelayer.NewCharacter(
		7, "Binh", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256},
	)
	if err != nil {
		t.Fatal(err)
	}
	character, err := zonelayer.NewCharacter(
		8, "An", state.CharacterStats{
			MaxHealth: 90, PhysicalAttack: 17, PhysicalDefense: 4, SpeedPerSecond: 250, Radius: 256,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	character.SetGroup(state.Group{ID: 3})
	binhBody := zoneLayerState.AddCharacterEntity(binh, state.Vec{X: 3500, Y: 3500})
	anBody := zoneLayerState.AddCharacterEntity(character, state.Vec{X: 5500, Y: 3500})
	sword := zoneLayerState.AddItemEntity(
		4, 2, state.Vec{X: 7500, Y: 3500}, state.Vec{X: 7500, Y: 3500}, 0,
	)

	seeingFar(zoneLayerState, 7, 20000)
	view := zoneLayerState.View(viewedBy(7))

	if view.ZoneID != 1 || view.ViewerCharacterID != 7 || view.ViewerEntityID != binhBody {
		t.Fatalf("the view is of the zone %d, with the self %d and %d; want 1, 7 and %d",
			view.ZoneID, view.ViewerCharacterID, view.ViewerEntityID, binhBody)
	}
	byID := map[state.EntityID]state.EntityView{}
	for _, entity := range view.Entities {
		byID[entity.ID] = entity
	}
	if len(byID) != 3 {
		t.Fatalf("the view holds %d entities, want 3", len(byID))
	}
	other := byID[anBody]
	if other.Stats.PhysicalAttack != 0 || other.Stats.PhysicalDefense != 0 || other.Group != 3 {
		t.Fatalf("the body of the other character tells attack %d, defense %d, group %d",
			other.Stats.PhysicalAttack, other.Stats.PhysicalDefense, other.Group)
	}
	if other.CharacterID != 8 || other.Name != "An" || other.Health != 90 ||
		other.Stats.MaxHealth != 90 {
		t.Fatalf("the body of the other character is %+v", other)
	}
	entity := byID[sword]
	if entity.ItemID != 4 || entity.Count != 2 || entity.Pos != (state.Vec{X: 7500, Y: 3500}) {
		t.Fatalf("the item is %+v", entity)
	}
}

func TestAViewForAViewerThatHoldsNoCharacterHereHasNoSelf(t *testing.T) {
	zoneLayerState := newState()
	character, err := zonelayer.NewCharacter(
		7, "Binh", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256})
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	for _, tags := range []state.Tags{
		{}, state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 99}),
	} {
		if view := zoneLayerState.View(
			tags,
		); view.ViewerCharacterID != 0 || view.ViewerEntityID != 0 {
			t.Fatalf("a viewer that is not here has a self: %+v", view)
		}
	}
}

func TestAViewSharesNothingWithTheState(t *testing.T) {
	zoneLayerState := newState()
	zoneLayerState.AddItemEntity(4, 2, state.Vec{X: 7500, Y: 3500}, state.Vec{X: 7500, Y: 3500}, 0)
	zoneLayerState.AddCharacterEntity(newCharacter(99, "a", 10, 1000, 0),
		state.Vec{X: 7500, Y: 3500})
	seeingFar(zoneLayerState, 99, 1000)
	tags := viewedBy(99)
	view := zoneLayerState.View(tags)
	view.Entities[0].Count = 99
	if again := zoneLayerState.View(tags); again.Entities[0].Count != 2 {
		t.Fatal("changing a view changed the state")
	}
}

func TestAnEventSaysWhetherACharacterLeftTheWorldOrIsOnItsWayToAnotherZonelayer(t *testing.T) {
	zoneLayerState := newState()
	for id := state.CharacterID(1); id <= 2; id++ {
		character, err := zonelayer.NewCharacter(
			id, "c", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256})
		if err != nil {
			t.Fatal(err)
		}
		zoneLayerState.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	}
	zoneLayerState.TakeEvents()

	if _, ok := zoneLayerState.RemoveCharacterEntityToMove(1); !ok {
		t.Fatal("the character 1 was not removed")
	}
	if _, ok := zoneLayerState.RemoveCharacterEntityFromWorld(2); !ok {
		t.Fatal("the character 2 was not removed")
	}
	if _, ok := zoneLayerState.RemoveCharacterEntityFromWorld(2); ok {
		t.Fatal("a character was removed twice")
	}

	var left []event.CharacterLeft
	for _, raised := range zoneLayerState.TakeEvents() {
		left = append(left, raised.(event.CharacterLeft))
	}
	if len(left) != 2 || left[0].CharacterID != 1 || left[0].LeftTheWorld ||
		left[1].CharacterID != 2 || !left[1].LeftTheWorld {
		t.Fatalf("the events are %+v, want 1 on its way and 2 out of the world", left)
	}
}

func TestCharacterIDsWithPlayerAreThoseThatAPersonPlaysInTheOrderOfTheState(t *testing.T) {
	zoneLayerState := newState()
	for id, player := range map[state.CharacterID]state.PlayerID{4: 31, 2: 0, 7: 32, 5: 0} {
		character, err := zonelayer.NewCharacter(
			id, "c", state.CharacterStats{MaxHealth: 100, SpeedPerSecond: 250, Radius: 256})
		if err != nil {
			t.Fatal(err)
		}
		character.SetPlayerID(player)
		zoneLayerState.AddCharacterEntity(character, state.Vec{X: 3500, Y: 3500})
	}
	played := zoneLayerState.CharacterIDsWithPlayer()
	want := map[state.CharacterID]bool{4: true, 7: true}
	if len(played) != 2 || !want[played[0]] || !want[played[1]] || played[0] == played[1] {
		t.Fatalf("the played characters are %v, want 4 and 7", played)
	}
}

func TestNewStatsOfACharacterInAZonelayerChangeItsBodyAndAreToldToWhoSeeIt(t *testing.T) {
	zoneLayerState := newState()
	id := zoneLayerState.AddCharacterEntity(
		newCharacter(1, "a", 100, 1000, 12), state.Vec{X: 2000, Y: 2000},
	)
	character, _ := zoneLayerState.CharacterByID(1)
	zoneLayerState.DamageEntity(id, 20, 0)
	zoneLayerState.TakeEvents()
	stats := character.Stats()
	stats.MaxHealth, stats.Radius, stats.Visibility = 50, 40, state.VisibleToAll
	stats.SightUnits, stats.SpeedPerSecond, stats.Luck = 100_000, 300, 9
	if !zoneLayerState.SetCharacterStats(1, stats) {
		t.Fatal("the stats were not set")
	}
	body, _ := zoneLayerState.CharacterEntityByCharacterID(1)
	if body.Radius() != 40 || body.MaxHealth() != 50 || body.Health() != 50 ||
		body.Visibility() != state.VisibleToAll {
		t.Fatalf("the body did not follow the stats: %+v", body)
	}
	after, _ := zoneLayerState.CharacterByID(1)
	if after.Stats().SightUnits != zonelayer.MaxSightUnits || after.Stats().Luck != 9 ||
		after.Stats().SpeedPerSecond != 300 {
		t.Fatalf("the stats are %+v", after.Stats())
	}
	var told []event.CharacterPublicChanged
	var own []event.CharacterOwnChanged
	for _, e := range zoneLayerState.TakeEvents() {
		switch changed := e.(type) {
		case event.CharacterPublicChanged:
			told = append(told, changed)
		case event.CharacterOwnChanged:
			own = append(own, changed)
		}
	}
	public := after.Stats().Only(state.PublicStats)
	if len(told) != 1 || told[0].EntityID != id || told[0].Stats != public ||
		told[0].Visibility != state.VisibleToAll {
		t.Fatalf("the public stats were told as %+v", told)
	}
	if len(own) != 1 || own[0].Stats != after.Stats() {
		t.Fatalf("the stats were told to the character as %+v", own)
	}
	if zoneLayerState.SetCharacterStats(99, stats) {
		t.Fatal("the stats of a character that is not there were set")
	}
}
