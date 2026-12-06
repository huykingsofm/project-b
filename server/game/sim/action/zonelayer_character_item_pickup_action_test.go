package action_test

import (
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// newPickupTestLayer makes a zonelayer with characters 1 and 2 standing in the middle of tiles
// (1,2) and (9,2) in a map 10 by 5, and an item lying in the middle of tile (2,2). It returns the
// layer, its registry and the entity of the item.
func newPickupTestLayer(
	t *testing.T,
) (*zonelayerstate.State, *sim.ActionRegistry[*zonelayerstate.State], state.EntityID) {
	moveTestWorld, reg := newMoveTestWorld(t, true)
	moveTestWorld.AddCharacterEntity(newCharacter(2, "b", 100, 1000, 0), state.Vec{X: 600, Y: 160})
	return moveTestWorld, reg, moveTestWorld.AddItemEntity(
		7, 1, state.Vec{X: 160, Y: 160}, state.Vec{X: 160, Y: 160}, 0,
	)
}

func pickup(
	characterID state.CharacterID,
	item state.EntityID,
	tick uint64,
	zoneLayerState *zonelayerstate.State,
	reg *sim.ActionRegistry[*zonelayerstate.State],
) {
	runTick(zoneLayerState, reg, tick, action.ZoneLayerCharacterItemPickupAction{
		CharacterID: characterID, ItemEntityID: item,
	})
}

// held is how many items of the kind the character holds.
func held(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, itemID state.ItemID,
) uint32 {
	character, _ := zoneLayerState.CharacterByID(characterID)
	return character.Inventory().CountOf(itemID)
}

// itemsOnTheGround is every item that lies on the ground of the zonelayer.
func itemsOnTheGround(zoneLayerState *zonelayerstate.State) []entityItem {
	var found []entityItem
	for _, id := range zoneLayerState.EntityIDsOfKind(state.ItemKindID) {
		item, _ := zoneLayerState.ItemEntityByID(id)
		found = append(found, entityItem{item.ItemID(), item.Count(), item.Position()})
	}
	return found
}

type entityItem struct {
	itemID state.ItemID
	count  uint32
	pos    state.Vec
}

func TestAnItemWithinTheRadiusIsTakenOffTheGroundIntoTheInventory(t *testing.T) {
	pickupTestLayer, reg, item := newPickupTestLayer(t)
	pickupTestLayer.TakeEvents()
	pickup(1, item, 10, pickupTestLayer, reg)

	if _, ok := pickupTestLayer.EntityByID(item); ok {
		t.Fatal("the item is still on the ground")
	}
	if got := held(pickupTestLayer, 1, 7); got != 1 {
		t.Fatalf("the character holds %d of the item, want 1", got)
	}
	if got := len(reg.Take()); got != 0 {
		t.Fatalf("%d messages were sent, want none: the inventory is in the zonelayer", got)
	}
	var told []zonelayerevent.CharacterInventorySlotChanged
	for _, happened := range pickupTestLayer.TakeEvents() {
		if changed, ok := happened.(zonelayerevent.CharacterInventorySlotChanged); ok {
			told = append(told, changed)
		}
	}
	if len(told) != 1 || told[0].CharacterID != 1 || told[0].SlotIndex != 0 ||
		told[0].ItemID != 7 || told[0].Count != 1 || told[0].InventoryItemID == 0 {
		t.Fatalf("the character was told %+v, want the first slot with one item 7", told)
	}
}

func TestAnItemOutsideTheRadiusStaysOnTheGround(t *testing.T) {
	pickupTestLayer, reg, item := newPickupTestLayer(t)
	pickup(2, item, 10, pickupTestLayer, reg) // seven tiles away; the radius is 2 tiles

	if _, ok := pickupTestLayer.ItemEntityByID(item); !ok {
		t.Fatal("an item out of reach was taken")
	}
	if got := held(pickupTestLayer, 2, 7); got != 0 {
		t.Fatalf("the character holds %d of an item out of reach", got)
	}
}

func TestTheReachIsASquareOfUnitsAroundTheItem(t *testing.T) {
	pickupTestLayer, reg, _ := newPickupTestLayer(t)
	// The character is at (96, 160) with a radius of 12. The reach is 128 units from the edge of
	// its body, on every side of the item's point.
	inside := pickupTestLayer.AddItemEntity(
		7, 1, state.Vec{X: 236, Y: 300}, state.Vec{X: 236, Y: 300}, 0,
	)
	pickup(1, inside, 10, pickupTestLayer, reg)
	if _, ok := pickupTestLayer.ItemEntityByID(inside); ok {
		t.Fatal("an item exactly at the edge of the reach, on the diagonal, was out of reach")
	}
	outside := pickupTestLayer.AddItemEntity(
		7, 1, state.Vec{X: 237, Y: 160}, state.Vec{X: 237, Y: 160}, 0,
	)
	pickup(1, outside, 10, pickupTestLayer, reg)
	if _, ok := pickupTestLayer.ItemEntityByID(outside); !ok {
		t.Fatal("an item one unit past the reach was taken")
	}
}

func TestABigBodyReachesAnItemWithItsEdgeNotItsCentre(t *testing.T) {
	pickupTestLayer, reg, _ := newPickupTestLayer(t)
	big := newCharacter(5, "boss", 1000, 3, 94)
	pickupTestLayer.AddCharacterEntity(big, state.Vec{X: 344, Y: 282})
	// The edge of the body is at 250 on x, and the reach, 128 units, is from there; the centre is
	// 222 from the item.
	near := pickupTestLayer.AddItemEntity(
		7, 1, state.Vec{X: 122, Y: 282}, state.Vec{X: 122, Y: 282}, 0,
	)
	pickup(5, near, 10, pickupTestLayer, reg)
	if _, ok := pickupTestLayer.ItemEntityByID(near); ok {
		t.Fatal("an item within the reach of the edge of the body was out of reach")
	}
	far := pickupTestLayer.AddItemEntity(
		7, 1, state.Vec{X: 121, Y: 282}, state.Vec{X: 121, Y: 282}, 0,
	)
	pickup(5, far, 10, pickupTestLayer, reg)
	if _, ok := pickupTestLayer.ItemEntityByID(far); !ok {
		t.Fatal("an item one unit past the reach of the edge of the body was taken")
	}
}

func TestAPickupFillsTheStacksOfTheKindUpToItsLimitAndLeavesTheRestOnTheGround(t *testing.T) {
	at := state.Vec{X: 160, Y: 160}
	for _, c := range []struct {
		name string
		// what the inventory holds before: swords in all its slots but the last, and furs in it
		furs, onTheGround   uint32
		wantHeld            uint32
		wantLeftOnTheGround []entityItem
		// the character is told that its inventory is full when some was left
		wantFull bool
	}{
		{"all of it fits", 90, 9, 99, nil, false},
		{"what does not fit falls again", 90, 20, 99,
			[]entityItem{{action.RabbitFurItemID, 11, at}}, true},
		{"nothing fits and all of it falls again", 99, 5, 99,
			[]entityItem{{action.RabbitFurItemID, 5, at}}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			pickupTestLayer, reg, first := newPickupTestLayer(t)
			pickupTestLayer.RemoveItemEntity(first)
			pickupTestLayer.AddItemToCharacter(1, action.SwordItemID, testInventorySlotCount-1, 1)
			pickupTestLayer.AddItemToCharacter(1, action.RabbitFurItemID, c.furs, 99)
			stack := pickupTestLayer.AddItemEntity(
				action.RabbitFurItemID, c.onTheGround, at, at, 40,
			)

			pickup(1, stack, 10, pickupTestLayer, reg)

			if got := held(pickupTestLayer, 1, action.RabbitFurItemID); got != c.wantHeld {
				t.Fatalf("the character holds %d furs, want %d", got, c.wantHeld)
			}
			if got := itemsOnTheGround(pickupTestLayer); !slices.Equal(got, c.wantLeftOnTheGround) {
				t.Fatalf("on the ground: %+v, want %+v", got, c.wantLeftOnTheGround)
			}
			if _, same := pickupTestLayer.ItemEntityByID(stack); same {
				t.Fatal("the stack is still on the ground as the entity that was picked up")
			}
			full, flewInto, fellFrom, expiry := false, state.EntityID(0), state.Vec{}, uint64(0)
			for _, told := range pickupTestLayer.TakeEvents() {
				switch told := told.(type) {
				case zonelayerevent.CharacterInventoryFull:
					full = told.CharacterID == 1
				case zonelayerevent.ItemDisappeared:
					flewInto = told.PickedBy
				case zonelayerevent.ItemAppeared:
					fellFrom = told.From
				}
			}
			for _, id := range pickupTestLayer.EntityIDsOfKind(state.ItemKindID) {
				left, _ := pickupTestLayer.ItemEntityByID(id)
				expiry = left.Expiry()
			}
			body, _ := pickupTestLayer.CharacterEntityByCharacterID(1)
			if full != c.wantFull || flewInto != body.ID() {
				t.Fatalf("told full %v, flew into %d: want %v and the character %d",
					full, flewInto, c.wantFull, body.ID())
			}
			if c.wantFull && (fellFrom != body.Position() || expiry != 40) {
				t.Fatalf("the rest fell from %v and lies until the tick %d, want %v and 40",
					fellFrom, expiry, body.Position())
			}
		})
	}
}

func TestTwoCharactersPickingUpTheSameItemInOneTickOnlyOneGetsIt(t *testing.T) {
	pickupTestLayer, reg, item := newPickupTestLayer(t)
	pickupTestLayer.AddCharacterEntity(newCharacter(3, "c", 100, 1000, 0), state.Vec{X: 96, Y: 96})
	runTick(pickupTestLayer, reg, 10,
		action.ZoneLayerCharacterItemPickupAction{CharacterID: 1, ItemEntityID: item},
		action.ZoneLayerCharacterItemPickupAction{CharacterID: 3, ItemEntityID: item},
	)

	if got := held(pickupTestLayer, 1, 7) + held(pickupTestLayer, 3, 7); got != 1 {
		t.Fatalf("%d items were handed out for one item", got)
	}
}

func TestAnItemAlreadyTakenOrNotAnItemIsNotPickedUp(t *testing.T) {
	pickupTestLayer, reg, item := newPickupTestLayer(t)
	pickup(1, item, 10, pickupTestLayer, reg)
	pickup(1, item, 11, pickupTestLayer, reg)
	pickup(1, state.EntityID(1), 11, pickupTestLayer, reg) // the entity of the character itself
	pickup(1, state.EntityID(999), 11, pickupTestLayer, reg)
	if got := held(pickupTestLayer, 1, 7); got != 1 {
		t.Fatalf("the character holds %d, want the 1 that it picked up", got)
	}
}

func TestACharacterWithNoHealthOrNotInTheZonelayerPicksNothingUp(t *testing.T) {
	pickupTestLayer, reg, item := newPickupTestLayer(t)
	pickupTestLayer.DamageEntity(state.EntityID(1), 1000, 0)
	pickup(1, item, 10, pickupTestLayer, reg)
	pickup(42, item, 10, pickupTestLayer, reg)
	if _, ok := pickupTestLayer.ItemEntityByID(item); !ok {
		t.Fatal("an item was taken by a character that could not")
	}
}

func TestAnItemOfAKindThatIsNoneIsNotPickedUp(t *testing.T) {
	pickupTestLayer, reg, _ := newPickupTestLayer(t)
	unknown := pickupTestLayer.AddItemEntity(
		999, 1, state.Vec{X: 160, Y: 160}, state.Vec{X: 160, Y: 160}, 0,
	)
	pickup(1, unknown, 10, pickupTestLayer, reg)
	if _, ok := pickupTestLayer.ItemEntityByID(unknown); !ok {
		t.Fatal("an item of no kind was taken")
	}
}
