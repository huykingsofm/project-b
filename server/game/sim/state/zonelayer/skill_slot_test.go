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

// focus is the kind of item of these tests that teaches the passive skill, one in a slot
const (
	focus      state.ItemID = 4
	focusLimit uint32       = 1
)

// focusMagic is the modifier of the item that teaches the passive skill: 10 more magic attack.
var focusMagic = state.Modifier{
	Stat: state.StatMagicAttack, Amount: 10, Kind: state.FlatModifierKind,
	Audience: state.OwnModifierAudience,
}

// newSkillTestState is a zonelayer of 50 ms a tick with the character 1, with a magic attack of 5
// and 6 of its 10 health, the normal attack, the slots of skills given, 2 slots of the items that
// it uses, and 3 slots of inventory: two stacks of the item that teaches the passive skill, and two
// pills. It returns the IDs of the stacks.
func newSkillTestState(t *testing.T, skillSlots uint32) (
	*zonelayer.State, []state.InventoryItemID,
) {
	t.Helper()
	character, err := zonelayer.NewCharacterOfTemplate(inventoryTestCharacter,
		state.CharacterTemplate{
			Name: "An", Stats: state.CharacterStats{MaxHealth: 10, MagicAttack: 5},
			Skills:              state.Skills{state.Skill{ID: action.NormalAttackSkillID}},
			InventorySlotCount:  inventoryTestSlotCount,
			SkillSlotCount:      skillSlots,
			UsableItemSlotCount: 2,
		}, state.Group{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	character.SetHealth(6)
	zoneLayerState := newState().WithTickMs(50)
	zoneLayerState.AddCharacterEntity(character, state.Vec{X: 1500, Y: 1500})
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, focus, 2, focusLimit)
	zoneLayerState.AddItemToCharacter(inventoryTestCharacter, pill, 2, 10)
	zoneLayerState.TakeEvents()
	_, ids := slotsOf(zoneLayerState)
	return zoneLayerState, ids
}

// learnFocus has the character 1 learn the passive skill from the stack.
func learnFocus(zoneLayerState *zonelayer.State, id state.InventoryItemID) bool {
	return zoneLayerState.LearnCharacterSkill(
		inventoryTestCharacter, id, state.Skill{ID: action.MagicFocusSkillID},
		[]state.Modifier{focusMagic},
	)
}

// skillSlotsOf is the stack and the kind of skill of each slot of the skills of the character 1.
func skillSlotsOf(zoneLayerState *zonelayer.State) [][2]uint64 {
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	var slots [][2]uint64
	for _, slot := range character.SkillSlots() {
		slots = append(slots, [2]uint64{uint64(slot.InventoryItemID()), uint64(slot.SkillID())})
	}
	return slots
}

func TestLearningPutsTheSkillInTheFirstEmptySlotWithTheModifiersOfTheStack(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 2)

	if !learnFocus(zoneLayerState, ids[0]) {
		t.Fatal("the skill was not learned")
	}

	want := [][2]uint64{{uint64(ids[0]), uint64(action.MagicFocusSkillID)}, {0, 0}}
	if got := skillSlotsOf(zoneLayerState); !reflect.DeepEqual(got, want) {
		t.Fatalf("the slots are %v, want %v", got, want)
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	if _, owns := character.SkillByID(action.MagicFocusSkillID); !owns {
		t.Fatal("the character does not own the skill")
	}
	if got := finalOf(zoneLayerState).MagicAttack; got != 15 {
		t.Fatalf("the magic attack is %d, want 5 and 10 of the skill", got)
	}
	if kinds, _ := slotsOf(zoneLayerState); kinds[0] != [2]uint32{uint32(focus), 1} {
		t.Fatalf("the inventory is %v, want the stack kept where it was", kinds)
	}
	events := takenEvents(zoneLayerState)
	slots := eventsOf[event.CharacterSkillSlotChanged](events)
	if len(slots) != 1 || slots[0].SlotIndex != 0 || slots[0].InventoryItemID != ids[0] ||
		slots[0].Skill != (state.Skill{ID: action.MagicFocusSkillID}) {
		t.Fatalf("the slots told are %+v, want the first with the skill", slots)
	}
	added := eventsOf[event.CharacterModifierAdded](events)
	if len(added) != 1 || added[0].Modifier.Source != ids[0] {
		t.Fatalf("the modifiers told are %+v, want one of the stack", added)
	}
	changed := eventsOf[event.CharacterStatChanged](events)
	if len(changed) != 1 || changed[0].Stat != state.StatMagicAttack || changed[0].Before != 5 ||
		changed[0].After != 15 {
		t.Fatalf("the stats told are %+v, want the magic attack from 5 to 15", changed)
	}
}

func TestWhatCannotBeLearnedChangesNothingAndTellsNothing(t *testing.T) {
	for _, testCase := range []struct {
		name         string
		skillSlots   uint32
		learnedFirst bool // the first stack taught the skill before
		learn        func(*zonelayer.State, []state.InventoryItemID) bool
	}{
		{"a stack that the character does not hold", 2, false,
			func(zoneLayerState *zonelayer.State, _ []state.InventoryItemID) bool {
				return learnFocus(zoneLayerState, 99)
			}},
		{"a stack that already taught it", 2, true,
			func(zoneLayerState *zonelayer.State, ids []state.InventoryItemID) bool {
				return zoneLayerState.LearnCharacterSkill(
					inventoryTestCharacter, ids[0], state.Skill{ID: action.NormalAttackSkillID},
					nil,
				) || learnFocus(zoneLayerState, ids[0])
			}},
		{"a skill of a kind that it owns", 2, false,
			func(zoneLayerState *zonelayer.State, ids []state.InventoryItemID) bool {
				return zoneLayerState.LearnCharacterSkill(
					inventoryTestCharacter, ids[1], state.Skill{ID: action.NormalAttackSkillID},
					nil,
				)
			}},
		{"no empty slot", 0, false,
			func(zoneLayerState *zonelayer.State, ids []state.InventoryItemID) bool {
				return learnFocus(zoneLayerState, ids[0])
			}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			zoneLayerState, ids := newSkillTestState(t, testCase.skillSlots)
			if testCase.learnedFirst {
				learnFocus(zoneLayerState, ids[0])
				zoneLayerState.TakeEvents()
			}
			before := zoneLayerState.Hash()

			if testCase.learn(zoneLayerState, ids) {
				t.Fatal("it was learned")
			}
			if zoneLayerState.Hash() != before || len(zoneLayerState.TakeEvents()) != 0 {
				t.Fatal("a skill that was not learned changed the state or told something")
			}
		})
	}
}

func TestUnlearningFindsTheSlotWhereverTheSkillWasMovedAndTakesItsModifiers(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 3)
	learnFocus(zoneLayerState, ids[0])
	if !zoneLayerState.MoveCharacterSkillSlot(inventoryTestCharacter, ids[0], 2) {
		t.Fatal("the skill was not moved")
	}
	want := [][2]uint64{{0, 0}, {0, 0}, {uint64(ids[0]), uint64(action.MagicFocusSkillID)}}
	if got := skillSlotsOf(zoneLayerState); !reflect.DeepEqual(got, want) {
		t.Fatalf("the slots are %v, want the skill in the last", got)
	}
	zoneLayerState.TakeEvents()

	if !zoneLayerState.UnlearnCharacterSkill(inventoryTestCharacter, ids[0]) {
		t.Fatal("the skill was not unlearned")
	}

	if got := skillSlotsOf(zoneLayerState); !reflect.DeepEqual(got, make([][2]uint64, 3)) {
		t.Fatalf("the slots are %v, want all empty", got)
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	if _, owns := character.SkillByID(action.MagicFocusSkillID); owns {
		t.Fatal("the character still owns the skill")
	}
	if got := finalOf(zoneLayerState).MagicAttack; got != 5 {
		t.Fatalf("the magic attack is %d, want 5 again", got)
	}
	events := takenEvents(zoneLayerState)
	if removed := eventsOf[event.CharacterModifierRemoved](events); len(removed) != 1 ||
		removed[0].Reason != event.ModifierRemovedBySource {
		t.Fatalf("the modifiers removed are %+v, want the one of the stack", removed)
	}
	if slots := eventsOf[event.CharacterSkillSlotChanged](events); len(slots) != 1 ||
		slots[0].SlotIndex != 2 || slots[0].Skill != (state.Skill{}) {
		t.Fatalf("the slots told are %+v, want the last, empty", slots)
	}
	if zoneLayerState.UnlearnCharacterSkill(inventoryTestCharacter, ids[0]) ||
		zoneLayerState.MoveCharacterSkillSlot(inventoryTestCharacter, ids[0], 0) {
		t.Fatal("a stack that taught nothing was unlearned or moved")
	}
}

func TestAStackThatTaughtASkillIsDeletedOnlyOnceTheSkillIsUnlearned(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 1)
	learnFocus(zoneLayerState, ids[0])

	if zoneLayerState.DeleteCharacterInventoryItem(inventoryTestCharacter, ids[0]) {
		t.Fatal("a stack that taught a skill was deleted")
	}
	zoneLayerState.UnlearnCharacterSkill(inventoryTestCharacter, ids[0])
	if !zoneLayerState.DeleteCharacterInventoryItem(inventoryTestCharacter, ids[0]) {
		t.Fatal("the stack was not deleted once the skill was unlearned")
	}
}

func TestUsingAnItemTakesOneOffTheStackAndWaitsTheCooldownOfItsKind(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 0)
	use := func() bool {
		return zoneLayerState.ConsumeCharacterItem(inventoryTestCharacter, ids[2], 1_000)
	}

	if !use() {
		t.Fatal("the pill was not used")
	}
	if kinds, _ := slotsOf(zoneLayerState); kinds[2] != [2]uint32{uint32(pill), 1} {
		t.Fatalf("the inventory is %v, want one pill left", kinds)
	}
	events := takenEvents(zoneLayerState)
	if started := eventsOf[event.CharacterItemCooldownStarted](events); len(started) != 1 ||
		started[0].ItemID != pill || started[0].Milliseconds != 1_000 {
		t.Fatalf("the cooldowns told are %+v, want one of a second", started)
	}
	for range 19 {
		zoneLayerState.AdvanceTick()
	}
	if use() {
		t.Fatal("a pill was used before its cooldown ended at the tick 20")
	}
	zoneLayerState.AdvanceTick()
	if !use() {
		t.Fatal("the pill was not used at the end of its cooldown")
	}
	if kinds, _ := slotsOf(zoneLayerState); kinds[2] != [2]uint32{} {
		t.Fatalf("the inventory is %v, want the slot of the last pill empty", kinds)
	}
}

func TestHealingNeverGoesAboveTheMostHealth(t *testing.T) {
	zoneLayerState, _ := newSkillTestState(t, 0)
	body, _ := zoneLayerState.CharacterEntityByCharacterID(inventoryTestCharacter)

	if !zoneLayerState.HealEntity(body.ID(), 50) {
		t.Fatal("the character was not healed")
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	changed := eventsOf[event.EntityHealthChanged](takenEvents(zoneLayerState))
	if character.Health() != 10 || len(changed) != 1 || changed[0].Change != 4 {
		t.Fatalf("the health is %d, told %+v; want 10, a change of 4", character.Health(), changed)
	}
	if zoneLayerState.HealEntity(body.ID(), 50) {
		t.Fatal("a character with all its health was healed")
	}
}

func TestASlotOfTheItemsUsedNamesAKindAndTellsTheCharacter(t *testing.T) {
	zoneLayerState, _ := newSkillTestState(t, 0)

	if !zoneLayerState.SetCharacterUsableItemSlot(inventoryTestCharacter, 1, pill) ||
		zoneLayerState.SetCharacterUsableItemSlot(inventoryTestCharacter, 2, pill) {
		t.Fatal("the slot 1 was not set, or the slot 2, which is none, was")
	}
	character, _ := zoneLayerState.CharacterByID(inventoryTestCharacter)
	if got := character.UsableItemSlots(); !slices.Equal(got, []state.ItemID{0, pill}) {
		t.Fatalf("the slots are %v, want the pill in the second", got)
	}
	told := eventsOf[event.CharacterUsableItemSlotChanged](takenEvents(zoneLayerState))
	if len(told) != 1 || told[0].SlotIndex != 1 || told[0].ItemID != pill {
		t.Fatalf("told %+v, want the second slot", told)
	}
}

func TestTheSlotsAndTheCooldownsOfItemsTravelWithTheCharacter(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 2)
	learnFocus(zoneLayerState, ids[0])
	zoneLayerState.SetCharacterUsableItemSlot(inventoryTestCharacter, 0, pill)
	zoneLayerState.ConsumeCharacterItem(inventoryTestCharacter, ids[2], 1_000)
	for range 10 {
		zoneLayerState.AdvanceTick()
	}
	character, _ := zoneLayerState.RemoveCharacterEntityToMove(inventoryTestCharacter)

	var writer binary.Writer
	character.Encode(&writer)
	reader := binary.NewReader(writer.B)
	got, err := zonelayer.DecodeCharacter(reader, 1)
	if err != nil || reader.Left() != 0 || !reflect.DeepEqual(got, character) {
		t.Fatalf("got %+v, error %v, %d left; want %+v", got, err, reader.Left(), character)
	}
	// it leaves at the tick 10 of 50 ms, with 500 ms left, and enters at 300 of 100 ms
	got.Leave(10, 50)
	got.Arrive(300, 100)
	if ready := got.ItemReadyAtTick(pill); ready != 305 {
		t.Fatalf("the pill is ready at %d, want 305", ready)
	}
}

// R13: the slots of the skills and of the items used are not shared with a copy of the state.
func TestAChangeOfTheSlotsAfterCloneDoesNotChangeTheCopy(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 2)
	learnFocus(zoneLayerState, ids[0])
	copied := zoneLayerState.Clone().(*zonelayer.State)
	before := copied.Hash()

	zoneLayerState.MoveCharacterSkillSlot(inventoryTestCharacter, ids[0], 1)
	zoneLayerState.SetCharacterUsableItemSlot(inventoryTestCharacter, 0, pill)
	zoneLayerState.ConsumeCharacterItem(inventoryTestCharacter, ids[2], 1_000)
	if copied.Hash() != before {
		t.Fatal("a change of the slots changed the copy")
	}
	if err := aliasing.Disjoint(zoneLayerState, zoneLayerState.Clone()); err != nil {
		t.Fatal(err)
	}
}

func TestTheViewTellsTheSlotsAndTheMillisecondsLeftOfTheCooldowns(t *testing.T) {
	zoneLayerState, ids := newSkillTestState(t, 2)
	learnFocus(zoneLayerState, ids[0])
	zoneLayerState.SetCharacterUsableItemSlot(inventoryTestCharacter, 1, pill)
	zoneLayerState.ConsumeCharacterItem(inventoryTestCharacter, ids[2], 1_000)
	zoneLayerState.AdvanceTick()

	view := zoneLayerState.View(viewedBy(inventoryTestCharacter))

	wantSlots := []zonelayer.SkillSlotView{
		{InventoryItemID: ids[0], Skill: state.Skill{ID: action.MagicFocusSkillID}}, {},
	}
	if !reflect.DeepEqual(view.OwnSkillSlots, wantSlots) ||
		!slices.Equal(view.OwnUsableItemSlots, []state.ItemID{0, pill}) {
		t.Fatalf("the slots are %+v and %v", view.OwnSkillSlots, view.OwnUsableItemSlots)
	}
	wantCooldowns := []zonelayer.ItemCooldownView{{ItemID: pill, MillisecondsLeft: 950}}
	if !reflect.DeepEqual(view.OwnItemCooldowns, wantCooldowns) {
		t.Fatalf("the cooldowns are %+v, want %+v", view.OwnItemCooldowns, wantCooldowns)
	}
}

func TestAUseThatBeginsACooldownOfASkillIsToldToItsCharacterOnce(t *testing.T) {
	zoneLayerState, _ := newSkillTestState(t, 2)
	zoneLayerState.AdvanceTick()
	attack := state.Skill{ID: action.NormalAttackSkillID}

	zoneLayerState.SetCharacterSkill(
		inventoryTestCharacter, state.Skill{ID: attack.ID, ReadyAtTick: 21},
	)
	zoneLayerState.SetCharacterSkill(
		inventoryTestCharacter, state.Skill{ID: attack.ID, ReadyAtTick: 21},
	)
	zoneLayerState.SetCharacterSkill(
		inventoryTestCharacter, state.Skill{ID: attack.ID, ReadyAtTick: 1},
	)

	started := eventsOf[event.CharacterSkillCooldownStarted](takenEvents(zoneLayerState))
	want := []event.CharacterSkillCooldownStarted{{
		CharacterID: inventoryTestCharacter, SkillID: action.NormalAttackSkillID,
		Milliseconds: 1_000,
	}}
	if !reflect.DeepEqual(started, want) {
		t.Fatalf("the cooldowns told are %+v, want %+v", started, want)
	}
}

func TestTheViewTellsTheMillisecondsLeftOfTheCooldownOfEachSkill(t *testing.T) {
	zoneLayerState, _ := newSkillTestState(t, 2)
	attack := state.Skill{ID: action.NormalAttackSkillID}
	zoneLayerState.SetCharacterSkill(
		inventoryTestCharacter, state.Skill{ID: attack.ID, ReadyAtTick: 20},
	)
	zoneLayerState.AdvanceTick()

	view := zoneLayerState.View(viewedBy(inventoryTestCharacter))

	want := []zonelayer.SkillCooldownView{
		{SkillID: action.NormalAttackSkillID, MillisecondsLeft: 950},
	}
	if !reflect.DeepEqual(view.OwnSkillCooldowns, want) {
		t.Fatalf("the cooldowns are %+v, want %+v", view.OwnSkillCooldowns, want)
	}
}
