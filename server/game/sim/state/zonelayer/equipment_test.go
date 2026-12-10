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

// the slots of equipment of these tests, of which the second holds the weapon, seen by all
const (
	equipmentTestSlotCount  = 3
	equipmentTestWeaponSlot = 1
)

// swordAttack is the modifier of a sword of these tests: 10 more physical attack.
var swordAttack = state.Modifier{
	Stat: state.StatPhysicalAttack, Amount: 10, Kind: state.FlatModifierKind,
	Audience: state.OwnModifierAudience,
}

// newEquipmentTestState is a zonelayer with the character 1, with 3 slots of inventory and 3 of
// equipment, and a physical attack of 5, that holds the swords given in its first slots.
func newEquipmentTestState(t *testing.T, swords uint32) (
	*zonelayer.State, []state.InventoryItemID,
) {
	t.Helper()
	character, err := zonelayer.NewCharacterOfTemplate(inventoryTestCharacter,
		state.CharacterTemplate{
			Name: "An", Stats: state.CharacterStats{MaxHealth: 10, PhysicalAttack: 5},
			Skills:              state.Skills{state.Skill{ID: action.NormalAttackSkillID}},
			InventorySlotCount:  inventoryTestSlotCount,
			EquipmentSlotCount:  equipmentTestSlotCount,
			WeaponEquipmentSlot: equipmentTestWeaponSlot,
		}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	zoneLayerState := newState()
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 1500, Y: 1500})
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, sword, swords, swordLimit)
	zoneLayerState.TakeEvents()
	_, ids := slotsOf(zoneLayerState)
	return zoneLayerState, ids
}

// equipSword has the character 1 wear the sword of the stack in the slot of equipment.
func equipSword(zoneLayerState *zonelayer.State, id state.InventoryItemID, slot int) bool {
	return zoneLayerState.EquipCharacterItem(
		inventoryTestCharacter, id, slot, []state.Modifier{swordAttack},
	)
}

// wornOf is the kind of item in each slot of equipment of the character 1.
func wornOf(zoneLayerState *zonelayer.State) []state.ItemID {
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	var worn []state.ItemID
	for _, slot := range character.Equipment() {
		worn = append(worn, slot.ItemID())
	}
	return worn
}

// finalOf is the final stats of the character 1 at the tick of the zonelayer.
func finalOf(zoneLayerState *zonelayer.State) state.CharacterStats {
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	return character.FinalStats(zoneLayerState.Tick())
}

func TestWearingAnItemMovesItToItsSlotWithItsModifiersAndTellsItsWeapon(t *testing.T) {
	zoneLayerState, ids := newEquipmentTestState(t, 1)

	if !equipSword(zoneLayerState, ids[0], 1) {
		t.Fatal("the sword was not worn")
	}

	if kinds, _ := slotsOf(zoneLayerState); kinds[0] != [2]uint32{0, 0} {
		t.Fatalf("the slot of the inventory holds %v after the sword was worn", kinds[0])
	}
	if worn := wornOf(zoneLayerState); !slices.Equal(worn, []state.ItemID{0, sword, 0}) {
		t.Fatalf("the character wears %v, want the sword in the slot 1", worn)
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	want := swordAttack
	want.ID, want.Source = 1, ids[0]
	if modifiers := character.Modifiers(); !slices.Equal(modifiers, []state.Modifier{want}) {
		t.Fatalf("the modifiers are %+v, want %+v", modifiers, want)
	}
	if attack := finalOf(zoneLayerState).PhysicalAttack; attack != 15 ||
		character.Stats().PhysicalAttack != 5 {
		t.Fatalf("the final attack is %d of %d, want 15 of 5", attack,
			character.Stats().PhysicalAttack)
	}
	var told []string
	for _, emitted := range zoneLayerState.TakeEvents() {
		switch e := emitted.(type) {
		case event.CharacterInventorySlotChanged:
			if e.SlotIndex == 0 && e.Count == 0 {
				told = append(told, "inventory")
			}
		case event.CharacterEquipmentSlotChanged:
			if e.SlotIndex == 1 && e.InventoryItemID == ids[0] && e.ItemID == sword {
				told = append(told, "equipment")
			}
		case event.CharacterModifierAdded:
			if e.Modifier == want && slices.Equal(e.Audience().Characters,
				[]state.CharacterID{inventoryTestCharacter}) {
				told = append(told, "modifier")
			}
		case event.CharacterPublicChanged:
			if e.WeaponItemID == sword {
				told = append(told, "weapon")
			}
		case event.CharacterStatChanged:
			if e.Stat == state.StatPhysicalAttack && e.Before == 5 && e.After == 15 &&
				slices.Equal(e.Audience().Characters, []state.CharacterID{inventoryTestCharacter}) {
				told = append(told, "stats")
			}
		}
	}
	if wantTold := []string{
		"inventory", "equipment", "modifier", "weapon", "stats",
	}; !slices.Equal(told, wantTold) {
		t.Fatalf("the events told %v, want %v", told, wantTold)
	}
	view := zoneLayerState.View(viewedBy(inventoryTestCharacter))
	if len(view.OwnEquipment) != equipmentTestSlotCount || view.OwnEquipment[1].ItemID() != sword ||
		len(view.OwnModifiers) != 1 || view.OwnStats.PhysicalAttack != 15 {
		t.Fatalf("the view holds %+v and %+v and %+v", view.OwnEquipment, view.OwnModifiers,
			view.OwnStats)
	}
	for _, seen := range view.Entities {
		if seen.CharacterID == inventoryTestCharacter && seen.WeaponItemID != sword {
			t.Fatalf("the body is seen with the weapon %d", seen.WeaponItemID)
		}
	}
}

func TestWearingInASlotThatIsWornSwapsAndTheItemTakenOffLosesItsModifiers(t *testing.T) {
	zoneLayerState, ids := newEquipmentTestState(t, 2)
	equipSword(zoneLayerState, ids[0], 0)
	zoneLayerState.TakeEvents()

	equipSword(zoneLayerState, ids[1], 0)

	if _, held := slotsOf(zoneLayerState); held[1] != ids[0] {
		t.Fatalf("the slot that the second sword left holds %d, want the first %d", held[1], ids[0])
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	if modifiers := character.Modifiers(); len(modifiers) != 1 || modifiers[0].ID != 2 ||
		modifiers[0].Source != ids[1] {
		t.Fatalf("the modifiers are %+v, want the one of the second sword, with the ID 2",
			modifiers)
	}
	if attack := finalOf(zoneLayerState).PhysicalAttack; attack != 15 {
		t.Fatalf("the final attack is %d, want 15", attack)
	}
	removed := false
	for _, emitted := range zoneLayerState.TakeEvents() {
		if e, ok := emitted.(event.CharacterModifierRemoved); ok {
			removed = e.ModifierID == 1 && e.Reason == event.ModifierRemovedBySource
		}
	}
	if !removed {
		t.Fatal("the modifier of the first sword was not told removed")
	}
}

func TestTakingOffNeedsAnEmptySlotOfTheInventory(t *testing.T) {
	zoneLayerState, ids := newEquipmentTestState(t, 1)
	equipSword(zoneLayerState, ids[0], 0)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, fur, 3*furLimit, furLimit)
	zoneLayerState.TakeEvents()

	if zoneLayerState.UnequipCharacterItem(inventoryTestCharacter, 0) {
		t.Fatal("the sword was taken off to a full inventory")
	}
	if len(zoneLayerState.TakeEvents()) != 0 || wornOf(zoneLayerState)[0] != sword {
		t.Fatal("a refused taking off changed something")
	}
	_, held := slotsOf(zoneLayerState)
	zoneLayerState.DeleteCharacterInventoryItem(inventoryTestCharacter, held[1])

	if !zoneLayerState.UnequipCharacterItem(inventoryTestCharacter, 0) {
		t.Fatal("the sword was not taken off")
	}
	if kinds, again := slotsOf(zoneLayerState); kinds[1] != [2]uint32{uint32(sword), 1} ||
		again[1] != ids[0] {
		t.Fatalf("the empty slot holds %v with the ID %d, want the sword %d", kinds[1], again[1],
			ids[0])
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	if len(character.Modifiers()) != 0 || finalOf(zoneLayerState).PhysicalAttack != 5 {
		t.Fatalf("the sword taken off left %+v", character.Modifiers())
	}
}

func TestWhatCannotBeWornOrTakenOffChangesNothing(t *testing.T) {
	zoneLayerState, ids := newEquipmentTestState(t, 1)
	for name, done := range map[string]bool{
		"a stack it does not hold": zoneLayerState.EquipCharacterItem(
			inventoryTestCharacter, ids[0]+1, 0, nil),
		"a slot below the first": zoneLayerState.EquipCharacterItem(
			inventoryTestCharacter, ids[0], -1, nil),
		"a slot past the last": zoneLayerState.EquipCharacterItem(
			inventoryTestCharacter, ids[0], equipmentTestSlotCount, nil),
		"a character that is not there": zoneLayerState.EquipCharacterItem(42, ids[0], 0, nil),
		"an empty slot taken off": zoneLayerState.UnequipCharacterItem(
			inventoryTestCharacter, 0),
		"a slot past the last taken off": zoneLayerState.UnequipCharacterItem(
			inventoryTestCharacter, equipmentTestSlotCount),
	} {
		if done {
			t.Errorf("%s was done", name)
		}
	}
	if len(zoneLayerState.TakeEvents()) != 0 {
		t.Fatal("what was refused made events")
	}
}

func TestAModifierEndsAtItsTickAndNotBefore(t *testing.T) {
	zoneLayerState, _ := newEquipmentTestState(t, 0)
	buff := swordAttack
	buff.ExpiresAtTick = 2
	id, added := zoneLayerState.AddCharacterModifier(inventoryTestCharacter, buff)
	zoneLayerState.AdvanceTick()

	if !added || zoneLayerState.ExpireCharacterModifier(inventoryTestCharacter, id) ||
		finalOf(zoneLayerState).PhysicalAttack != 15 {
		t.Fatal("the modifier ended before its tick")
	}
	zoneLayerState.AdvanceTick()
	if finalOf(zoneLayerState).PhysicalAttack != 5 {
		t.Fatal("the final stats counted a modifier at the tick it ends")
	}
	zoneLayerState.TakeEvents()
	if !zoneLayerState.ExpireCharacterModifier(inventoryTestCharacter, id) ||
		zoneLayerState.ExpireCharacterModifier(inventoryTestCharacter, id) {
		t.Fatal("the modifier did not end once at its tick")
	}
	expired := false
	for _, emitted := range zoneLayerState.TakeEvents() {
		if e, ok := emitted.(event.CharacterModifierRemoved); ok {
			expired = e.ModifierID == id && e.Reason == event.ModifierExpired
		}
	}
	if !expired {
		t.Fatal("the end of the modifier was not told")
	}
}

func TestTheTimesOfACharacterAreCarriedToTheTicksOfTheZoneLayerItEnters(t *testing.T) {
	zoneLayerState, _ := newEquipmentTestState(t, 0)
	for _, expiresAt := range []uint64{1200, 1000, 0} {
		modifier := swordAttack
		modifier.ExpiresAtTick = expiresAt
		zoneLayerState.AddCharacterModifier(inventoryTestCharacter, modifier)
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	attack, _ := character.SkillByID(action.NormalAttackSkillID)
	zoneLayerState.SetCharacterSkill(
		inventoryTestCharacter, state.Skill{ID: attack.ID, ReadyAtTick: 1150},
	)
	left, _ := zoneLayerState.RemoveCharacterEntityToMove(inventoryTestCharacter)

	// it leaves a zonelayer of 50 ms a tick at 1100, and enters one of 100 ms a tick at 300
	left.Leave(1100, 50)
	left.Arrive(300, 100)

	var ends []uint64
	for _, modifier := range left.Modifiers() {
		ends = append(ends, modifier.ExpiresAtTick)
	}
	if want := []uint64{350, 301, 0}; !slices.Equal(ends, want) {
		t.Fatalf("the modifiers end at %v, want %v", ends, want)
	}
	if ready, _ := left.SkillByID(action.NormalAttackSkillID); ready.ReadyAtTick != 325 {
		t.Fatalf("the attack is ready at %d, want 325", ready.ReadyAtTick)
	}
}

func TestTheRealTimeThatPassedOutsideAZoneLayerIsTakenOffTheTimesOfACharacter(t *testing.T) {
	zoneLayerState, _ := newEquipmentTestState(t, 0)
	for _, expiresAt := range []uint64{1200, 1140, 0} {
		modifier := swordAttack
		modifier.ExpiresAtTick = expiresAt
		zoneLayerState.AddCharacterModifier(inventoryTestCharacter, modifier)
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	attack, _ := character.SkillByID(action.NormalAttackSkillID)
	zoneLayerState.SetCharacterSkill(
		inventoryTestCharacter, state.Skill{ID: attack.ID, ReadyAtTick: 1150},
	)
	left, _ := zoneLayerState.RemoveCharacterEntityToMove(inventoryTestCharacter)
	// at the tick 1100 of 50 ms: the modifiers end in 5000 ms, 2000 ms and never, the attack is
	// ready in 2500 ms
	left.Leave(1100, 50)

	left.Elapse(3000)

	var ends []uint64
	for _, modifier := range left.Modifiers() {
		ends = append(ends, modifier.ExpiresAtTick)
	}
	// the one that ended keeps a millisecond, so that it ends where it arrives
	if want := []uint64{2000, 1, 0}; !slices.Equal(ends, want) {
		t.Fatalf("the modifiers end in %v ms, want %v", ends, want)
	}
	if ready, _ := left.SkillByID(action.NormalAttackSkillID); ready.ReadyAtTick != 0 {
		t.Fatalf("the attack is ready in %d ms, want 0: no lower than ready", ready.ReadyAtTick)
	}
	left.Arrive(300, 100)
	ends = ends[:0]
	for _, modifier := range left.Modifiers() {
		ends = append(ends, modifier.ExpiresAtTick)
	}
	if want := []uint64{320, 301, 0}; !slices.Equal(ends, want) {
		t.Fatalf("the modifiers end at %v, want %v: the one that ended is not endless", ends, want)
	}
}

func TestWhatACharacterWearsTravelsWithItAndComesBackAsItWasWritten(t *testing.T) {
	zoneLayerState, ids := newEquipmentTestState(t, 2)
	equipSword(zoneLayerState, ids[0], 0)
	character, _ := zoneLayerState.RemoveCharacterEntityToMove(inventoryTestCharacter)

	var writer binary.Writer
	character.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := zonelayer.DecodeCharacter(reader, 1)
	if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, character) {
		t.Fatalf("got %+v, error %v, %d left; want %+v", got, err, reader.Left(), character)
	}
	for cut := range len(writer.B) {
		if _, err := zonelayer.DecodeCharacter(
			binary.NewReader(writer.B[:cut]), 1,
		); err == nil {
			t.Fatalf("%d of %d bytes were read as a character", cut, len(writer.B))
		}
	}
	other := newState()
	other.AddCharacterEntity(got, state.Vec{X: 500, Y: 500})
	equipSword(other, ids[1], 1)
	again, _ := other.CharacterByID(inventoryTestCharacter)
	if modifiers := again.Modifiers(); len(modifiers) != 2 || modifiers[1].ID != 2 {
		t.Fatalf("the modifiers are %+v, want a second with the ID 2: the count travels too",
			modifiers)
	}
}

// R13: what a character wears and its modifiers are not shared with a copy of the state.
func TestAChangeOfWhatIsWornAfterCloneDoesNotChangeTheCopy(t *testing.T) {
	zoneLayerState, ids := newEquipmentTestState(t, 2)
	equipSword(zoneLayerState, ids[0], 0)
	copied := zoneLayerState.Clone().(*zonelayer.State)
	before := copied.Hash()

	equipSword(zoneLayerState, ids[1], 0)
	zoneLayerState.UnequipCharacterItem(inventoryTestCharacter, 0)
	if copied.Hash() != before || !slices.Equal(wornOf(copied), []state.ItemID{sword, 0, 0}) {
		t.Fatal("a change of what is worn changed the copy")
	}
	if err := aliasing.Disjoint(zoneLayerState, zoneLayerState.Clone()); err != nil {
		t.Fatal(err)
	}
}

// A client is told a time in real time: how many milliseconds are left of a modifier, never a tick.
func TestTheEndOfAModifierIsToldAsTheMillisecondsLeft(t *testing.T) {
	zoneLayerState, _ := newEquipmentTestState(t, 0)
	zoneLayerState.WithTickMs(50)
	ending := swordAttack
	ending.ExpiresAtTick = 40
	zoneLayerState.AddCharacterModifier(inventoryTestCharacter, ending)
	zoneLayerState.AddCharacterModifier(inventoryTestCharacter, swordAttack)

	added := eventsOf[event.CharacterModifierAdded](takenEvents(zoneLayerState))
	if len(added) != 2 || added[0].MillisecondsLeft != 2_000 || added[1].MillisecondsLeft != 0 {
		t.Fatalf("told %+v, want 2,000 ms left and 0 for never", added)
	}
	left := func() []uint64 {
		var all []uint64
		for _, owned := range zoneLayerState.View(viewedBy(inventoryTestCharacter)).OwnModifiers {
			all = append(all, owned.MillisecondsLeft)
		}
		return all
	}
	for range 10 {
		zoneLayerState.AdvanceTick()
	}
	if got := left(); !slices.Equal(got, []uint64{1_500, 0}) {
		t.Fatalf("the view tells %v, want 1,500 and 0", got)
	}
	for range 30 {
		zoneLayerState.AdvanceTick()
	}
	if got := left(); !slices.Equal(got, []uint64{1, 0}) {
		t.Fatalf("the view tells %v, want 1 for one that ended and is not removed yet", got)
	}
}
