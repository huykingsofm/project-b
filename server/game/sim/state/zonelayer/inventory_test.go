package zonelayer_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// the kinds of item of these tests, and how many of each a slot holds
const (
	fur, sword, pill       state.ItemID      = 1, 2, 3
	furLimit, swordLimit   uint32            = 10, 1
	inventoryTestSlotCount                   = 3
	inventoryTestCharacter state.CharacterID = 1
)

// newInventoryTestState is a zonelayer with the character 1, whose inventory has 3 empty slots.
func newInventoryTestState(t *testing.T) *zonelayer.State {
	t.Helper()
	character, err := zonelayer.NewCharacterOfTemplate(inventoryTestCharacter,
		state.CharacterTemplate{
			Name: "An", Stats: state.CharacterStats{MaxHealth: 10},
			InventorySlotCount: inventoryTestSlotCount,
		}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 1500, Y: 1500})
	zoneLayerState.TakeEvents()
	return zoneLayerState
}

// slotsOf is the kind and the count of each slot of the character 1, and the ID of each stack.
func slotsOf(zoneLayerState *zonelayer.State) ([][2]uint32, []state.InventoryItemID) {
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	var kinds [][2]uint32
	var ids []state.InventoryItemID
	for _, slot := range character.Inventory().Slots() {
		kinds = append(kinds, [2]uint32{uint32(slot.ItemID()), slot.Count()})
		ids = append(ids, slot.InventoryItemID())
	}
	return kinds, ids
}

func TestItemsFillTheStacksOfTheKindFirstThenTheEmptySlotsAndWhatDoesNotFitIsReturned(
	t *testing.T,
) {
	zoneLayerState := newInventoryTestState(t)
	add := func(itemID state.ItemID, count, limit uint32) uint32 {
		return zoneLayerState.AddItemToCharacter(inventoryTestCharacter, itemID, count, limit)
	}
	for _, step := range []struct {
		itemID       state.ItemID
		count, limit uint32
		wantLeft     uint32
		wantSlots    [][2]uint32
	}{
		{fur, 4, furLimit, 0, [][2]uint32{{1, 4}, {0, 0}, {0, 0}}},
		// 6 fill the stack of furs up to its limit, and the 3 others go to a new slot
		{fur, 9, furLimit, 0, [][2]uint32{{1, 10}, {1, 3}, {0, 0}}},
		{sword, 2, swordLimit, 1, [][2]uint32{{1, 10}, {1, 3}, {2, 1}}},
		// no slot is empty, and the stack of furs that is not full takes 7 of 8
		{fur, 8, furLimit, 1, [][2]uint32{{1, 10}, {1, 10}, {2, 1}}},
		{pill, 5, 20, 5, [][2]uint32{{1, 10}, {1, 10}, {2, 1}}},
	} {
		if left := add(step.itemID, step.count, step.limit); left != step.wantLeft {
			t.Fatalf("adding %d of %d left %d, want %d", step.count, step.itemID, left,
				step.wantLeft)
		}
		if got, _ := slotsOf(zoneLayerState); !slices.Equal(got, step.wantSlots) {
			t.Fatalf("after adding %d of %d the slots are %v, want %v", step.count, step.itemID,
				got, step.wantSlots)
		}
	}
	if left := zoneLayerState.AddItemToCharacter(42, fur, 3, furLimit); left != 3 {
		t.Fatalf("a character that is not there took %d", 3-left)
	}
}

func TestEachSlotThatChangedIsToldWholeToTheCharacterAlone(t *testing.T) {
	zoneLayerState := newInventoryTestState(t)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 13, furLimit)
	_, ids := slotsOf(zoneLayerState)
	want := []event.CharacterInventorySlotChanged{
		{CharacterID: 1, SlotIndex: 0, InventoryItemID: ids[0], ItemID: fur, Count: 10},
		{CharacterID: 1, SlotIndex: 1, InventoryItemID: ids[1], ItemID: fur, Count: 3},
	}
	var told []event.CharacterInventorySlotChanged
	for _, happened := range zoneLayerState.TakeEvents() {
		changed := happened.(event.CharacterInventorySlotChanged)
		if audience := changed.Audience(); !slices.Equal(audience.Characters,
			[]state.CharacterID{1}) {
			t.Fatalf("a slot is told to %+v, want the character alone", audience)
		}
		told = append(told, changed)
	}
	if !slices.Equal(told, want) {
		t.Fatalf("the character was told %+v, want %+v", told, want)
	}
	zoneLayerState.DeleteCharacterInventoryItem(inventoryTestCharacter, ids[1])
	emptied := zoneLayerState.TakeEvents()
	if len(emptied) != 1 || emptied[0] != (event.CharacterInventorySlotChanged{
		CharacterID: 1, SlotIndex: 1,
	}) {
		t.Fatalf("a deleted stack was told as %+v, want an empty slot 1", emptied)
	}
}

func TestAStackKeepsItsIDWhenItMovesAndASplitMakesAStackWithANewOne(t *testing.T) {
	zoneLayerState := newInventoryTestState(t)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 8, furLimit)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, sword, 1, swordLimit)
	_, before := slotsOf(zoneLayerState)
	furs, swords := before[0], before[1]

	if !zoneLayerState.MoveCharacterInventoryItem(inventoryTestCharacter, furs, 2) {
		t.Fatal("a stack was not moved to an empty slot")
	}
	if !zoneLayerState.MoveCharacterInventoryItem(inventoryTestCharacter, swords, 2) {
		t.Fatal("a stack was not swapped with another")
	}
	kinds, ids := slotsOf(zoneLayerState)
	if want := []state.InventoryItemID{0, furs, swords}; !slices.Equal(ids, want) {
		t.Fatalf("the stacks are %v, want %v: each keeps its ID where it goes", ids, want)
	}
	if want := [][2]uint32{{0, 0}, {1, 8}, {2, 1}}; !slices.Equal(kinds, want) {
		t.Fatalf("the slots are %v, want %v", kinds, want)
	}

	if !zoneLayerState.SplitCharacterInventoryItem(inventoryTestCharacter, furs, 3, 0) {
		t.Fatal("a stack was not split to an empty slot")
	}
	kinds, ids = slotsOf(zoneLayerState)
	if want := [][2]uint32{{1, 3}, {1, 5}, {2, 1}}; !slices.Equal(kinds, want) {
		t.Fatalf("after the split the slots are %v, want %v", kinds, want)
	}
	if ids[1] != furs || ids[0] == furs || ids[0] == swords || ids[0] == 0 {
		t.Fatalf("the stacks are %v: the split keeps %d and makes a new one", ids, furs)
	}
	zoneLayerState.DeleteCharacterInventoryItem(inventoryTestCharacter, ids[0])
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, pill, 1, 20)
	if _, again := slotsOf(zoneLayerState); slices.Contains(before, again[0]) ||
		again[0] == ids[0] {
		t.Fatalf("a new stack got the ID %d, which was given before", again[0])
	}
}

func TestWhatCannotBeDoneToAStackChangesNothing(t *testing.T) {
	for name, try := range map[string]func(*zonelayer.State, state.InventoryItemID) bool{
		"a split of none": func(s *zonelayer.State, id state.InventoryItemID) bool {
			return s.SplitCharacterInventoryItem(inventoryTestCharacter, id, 0, 2)
		},
		"a split of the whole stack": func(s *zonelayer.State, id state.InventoryItemID) bool {
			return s.SplitCharacterInventoryItem(inventoryTestCharacter, id, 8, 2)
		},
		"a split to a slot that holds a stack": func(
			s *zonelayer.State, id state.InventoryItemID,
		) bool {
			return s.SplitCharacterInventoryItem(inventoryTestCharacter, id, 3, 1)
		},
		"a split to no slot": func(s *zonelayer.State, id state.InventoryItemID) bool {
			return s.SplitCharacterInventoryItem(inventoryTestCharacter, id, 3, 3)
		},
		"a move to its own slot": func(s *zonelayer.State, id state.InventoryItemID) bool {
			return s.MoveCharacterInventoryItem(inventoryTestCharacter, id, 0)
		},
		"a move to no slot": func(s *zonelayer.State, id state.InventoryItemID) bool {
			return s.MoveCharacterInventoryItem(inventoryTestCharacter, id, -1)
		},
		"a move of a stack that is none": func(s *zonelayer.State, _ state.InventoryItemID) bool {
			return s.MoveCharacterInventoryItem(inventoryTestCharacter, 99, 2)
		},
		"a delete of a stack that is none": func(
			s *zonelayer.State, _ state.InventoryItemID,
		) bool {
			return s.DeleteCharacterInventoryItem(inventoryTestCharacter, 99)
		},
		"a delete by a character that is not there": func(
			s *zonelayer.State, id state.InventoryItemID,
		) bool {
			return s.DeleteCharacterInventoryItem(42, id)
		},
	} {
		t.Run(name, func(t *testing.T) {
			zoneLayerState := newInventoryTestState(t)
			zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 8, furLimit)
			zoneLayerState.AddItemToCharacter(inventoryTestCharacter, sword, 1, swordLimit)
			_, ids := slotsOf(zoneLayerState)
			zoneLayerState.TakeEvents()
			before := zoneLayerState.Hash()

			if try(zoneLayerState, ids[0]) {
				t.Fatal("it was done")
			}
			if zoneLayerState.Hash() != before || len(zoneLayerState.TakeEvents()) != 0 {
				t.Fatal("it changed the state or told something")
			}
		})
	}
}

func TestTheInventoryTravelsWithTheCharacterAndComesBackAsItWasWritten(t *testing.T) {
	zoneLayerState := newInventoryTestState(t)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 13, furLimit)
	_, ids := slotsOf(zoneLayerState)
	zoneLayerState.DeleteCharacterInventoryItem(inventoryTestCharacter, ids[0])

	character, _ := zoneLayerState.RemoveCharacterEntityToMove(inventoryTestCharacter)
	var writer binary.Writer
	character.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := zonelayer.DecodeCharacter(reader, 1, action.SkillDecoder{})
	if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, character) {
		t.Fatalf("got %+v, error %v, %d left; want %+v", got, err, reader.Left(), character)
	}
	other := newState()
	other.AddCharacterEntity(got, state.Vec{X: 500, Y: 500})
	other.AddItemToCharacter(inventoryTestCharacter, sword, 1, swordLimit)
	kinds, again := slotsOf(other)
	if want := [][2]uint32{{2, 1}, {1, 3}, {0, 0}}; !slices.Equal(kinds, want) {
		t.Fatalf("in the other zonelayer the slots are %v, want %v", kinds, want)
	}
	if slices.Contains(ids, again[0]) {
		t.Fatalf("the other zonelayer gave the ID %d again: the count travels too", again[0])
	}
	for cut := range len(writer.B) {
		if _, err := zonelayer.DecodeCharacter(
			binary.NewReader(writer.B[:cut]), 1, action.SkillDecoder{},
		); err == nil {
			t.Fatalf("%d of %d bytes were read as a character", cut, len(writer.B))
		}
	}
}

func TestAViewHoldsTheInventoryOfTheViewerAndOfNoOther(t *testing.T) {
	zoneLayerState := newInventoryTestState(t)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 4, furLimit)

	own := zoneLayerState.View(viewedBy(inventoryTestCharacter)).OwnInventory
	if len(own) != inventoryTestSlotCount || own[0].ItemID() != fur || own[0].Count() != 4 ||
		!own[1].IsEmpty() {
		t.Fatalf("the viewer sees its inventory as %+v, want 4 furs and two empty slots", own)
	}
	if other := zoneLayerState.View(viewedBy(42)).OwnInventory; len(other) != 0 {
		t.Fatalf("a viewer with no character there sees %+v", other)
	}
}

// R13: the inventory of a character is not shared with a copy of the state.
func TestAChangeOfAnInventoryAfterCloneDoesNotChangeTheCopy(t *testing.T) {
	zoneLayerState := newInventoryTestState(t)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 4, furLimit)
	_, ids := slotsOf(zoneLayerState)
	copied := zoneLayerState.Clone().(*zonelayer.State)
	before := copied.Hash()

	zoneLayerState.SplitCharacterInventoryItem(inventoryTestCharacter, ids[0], 1, 1)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, sword, 1, swordLimit)
	if copied.Hash() != before {
		t.Fatal("a change of the inventory of the state changed its copy")
	}
	if kinds, _ := slotsOf(copied); !slices.Equal(kinds, [][2]uint32{{1, 4}, {0, 0}, {0, 0}}) {
		t.Fatalf("the copy holds %v, want the 4 furs it had", kinds)
	}
	if err := aliasing.Disjoint(zoneLayerState, zoneLayerState.Clone()); err != nil {
		t.Fatal(err)
	}
}
