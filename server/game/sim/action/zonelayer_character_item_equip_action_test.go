package action_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// wornBy is the kind of item in each slot of equipment of the character 1 that holds one, by the
// index of the slot.
func wornBy(zoneLayerState *zonelayerstate.State) map[int]state.ItemID {
	character, _ := zoneLayerState.CharacterByID(1)
	worn := map[int]state.ItemID{}
	for index, slot := range character.Equipment() {
		if !slot.IsEmpty() {
			worn[index] = slot.ItemID()
		}
	}
	return worn
}

// attackOf is the final physical attack of the character 1.
func attackOf(zoneLayerState *zonelayerstate.State) int32 {
	character, _ := zoneLayerState.CharacterByID(1)
	return character.FinalStats(zoneLayerState.Tick()).PhysicalAttack
}

func TestASwordIsWornAsAWeaponWithTheModifiersOfTheConfiguration(t *testing.T) {
	zoneLayerState, reg, _, sword := newInventoryActionTestLayer(t)

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterItemEquipAction{CharacterID: 1, InventoryItemID: sword})

	if worn := wornBy(zoneLayerState); len(worn) != 1 || worn[0] != action.SwordItemID {
		t.Fatalf("the character wears %v, want the sword as its weapon", worn)
	}
	if attack := attackOf(zoneLayerState); attack != 1001 {
		t.Fatalf("the final attack is %d, want 1 and the 1000 of the sword", attack)
	}
	if held := slotsHeld(zoneLayerState); len(held) != 1 {
		t.Fatalf("the character holds %v, want the furs alone", held)
	}
}

func TestAnItemThatIsNoEquipmentIsNotWorn(t *testing.T) {
	zoneLayerState, reg, furs, _ := newInventoryActionTestLayer(t)

	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterItemEquipAction{CharacterID: 1, InventoryItemID: furs})

	if worn := wornBy(zoneLayerState); len(worn) != 0 {
		t.Fatalf("the character wears %v", worn)
	}
}

func TestASwordTakenOffGoesBackToTheInventoryWithoutItsModifiers(t *testing.T) {
	zoneLayerState, reg, _, sword := newInventoryActionTestLayer(t)
	runTick(zoneLayerState, reg, 10,
		action.ZoneLayerCharacterItemEquipAction{CharacterID: 1, InventoryItemID: sword})

	runTick(zoneLayerState, reg, 11,
		action.ZoneLayerCharacterItemUnequipAction{CharacterID: 1, SlotIndex: 0})

	if worn := wornBy(zoneLayerState); len(worn) != 0 || attackOf(zoneLayerState) != 1 {
		t.Fatalf("the character wears %v with an attack of %d", worn, attackOf(zoneLayerState))
	}
	if held := slotsHeld(zoneLayerState); held[1] != [2]uint32{uint32(action.SwordItemID), 1} {
		t.Fatalf("the character holds %v, want the sword back in the slot it left", held)
	}
}

func TestAModifierIsRemovedByTheActionAtItsTick(t *testing.T) {
	zoneLayerState, reg := newMoveTestWorld(t, false)
	id, _ := zoneLayerState.AddCharacterModifier(1, state.Modifier{
		Stat: state.StatPhysicalAttack, Amount: 4, Kind: state.FlatModifierKind, ExpiresAtTick: 1,
	})
	expire := action.ZoneLayerCharacterModifierExpireAction{CharacterID: 1, ModifierID: id}

	runTick(zoneLayerState, reg, 0, expire)
	if attackOf(zoneLayerState) != 5 {
		t.Fatal("the modifier was removed before its tick")
	}
	zoneLayerState.AdvanceTick()
	runTick(zoneLayerState, reg, 1, expire)
	if character, _ := zoneLayerState.CharacterByID(1); len(character.Modifiers()) != 0 {
		t.Fatalf("the modifier is still there at its tick: %+v", character.Modifiers())
	}
}

func TestACharacterThatEntersHasItsTimesInTheTicksOfTheZoneLayerAndItsEndsSet(t *testing.T) {
	zoneLayerState, reg := newMoveTestWorld(t, true)
	for range 1100 {
		zoneLayerState.AdvanceTick()
	}
	zoneLayerState.AddCharacterModifier(1, state.Modifier{
		Stat: state.StatPhysicalAttack, Amount: 4, Kind: state.FlatModifierKind,
		ExpiresAtTick: 1200,
	})
	left, _ := zoneLayerState.RemoveCharacterEntityToMove(1)
	// it left a zonelayer of 50 ms a tick, and enters one of 100 ms a tick
	left.Leave(1100, 50)
	there := zoneLayerState.WithTickMs(100)

	(action.ZoneLayerCharacterEnterAction{Character: left, At: state.Vec{X: 96, Y: 160}}).Apply(
		&sim.Context{Tick: there.Tick()}, there, reg, sim.NewPlan[*zonelayerstate.State](),
	)

	entered, _ := there.CharacterByID(1)
	want := there.Tick() + 50
	if modifiers := entered.Modifiers(); len(modifiers) != 1 || modifiers[0].ExpiresAtTick != want {
		t.Fatalf("the modifier ends at %+v, want %d: 5,000 ms in ticks of 100 ms", modifiers, want)
	}
	set := reg.TakeSelf()
	end := action.ZoneLayerCharacterModifierExpireAction{CharacterID: 1, ModifierID: 1}
	if len(set) != 1 || set[0].At != want || set[0].Action != end {
		t.Fatalf("the zonelayer set %+v, want the end of the modifier at %d", set, want)
	}
}
