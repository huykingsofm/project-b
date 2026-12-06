package zonelayer_test

import (
	"fmt"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// aPopulatedZoneLayer holds 150 characters, each with an item on the ground by it and half of its
// 40 slots full.
func aPopulatedZoneLayer() (*zonelayer.State, state.EntityID, state.EntityID) {
	zoneLayerState := newState()
	var body, item state.EntityID
	for index := range 150 {
		at := state.Vec{X: int32(1000 + 40*index), Y: 2500}
		character := newCharacter(state.CharacterID(index+1), "Binh", 100, 250, 256)
		body = zoneLayerState.AddCharacterEntity(character, at)
		item = zoneLayerState.AddItemEntity(state.ItemID(index%9+1), 3, at, at, 500)
		for kind := range newCharacterInventorySlotCount / 2 {
			zoneLayerState.AddItemToCharacter(character.CharacterID(), state.ItemID(kind+1), 5, 99)
		}
	}
	zoneLayerState.TakeEvents()
	return zoneLayerState, body, item
}

// BenchmarkMethods is each method of the state that an action calls, on a zonelayer of 150
// characters. A method that makes something is measured with the one that takes it away, in the
// same run, so that the state is the same at each; the name says both.
func BenchmarkMethods(b *testing.B) {
	zoneLayerState, body, item := aPopulatedZoneLayer()
	at := state.Vec{X: 3000, Y: 2500}
	extra := newCharacter(1000, "Binh", 100, 250, 256)
	text := zonelayer.NewChatMessage(1, "hello", 10)

	b.Run("CharacterByID", func(b *testing.B) {
		for b.Loop() {
			zoneLayerState.CharacterByID(75)
		}
	})
	b.Run("EntityByID", func(b *testing.B) {
		for b.Loop() {
			zoneLayerState.EntityByID(body)
		}
	})
	b.Run("ItemEntityByID", func(b *testing.B) {
		for b.Loop() {
			zoneLayerState.ItemEntityByID(item)
		}
	})
	b.Run("CharacterEntityByCharacterID", func(b *testing.B) {
		for b.Loop() {
			zoneLayerState.CharacterEntityByCharacterID(75)
		}
	})
	b.Run("SetCharacterSkill", func(b *testing.B) {
		used := state.Skill{ID: action.NormalAttackSkillID}
		for b.Loop() {
			zoneLayerState.SetCharacterSkill(75, used)
		}
	})
	b.Run("EntityIDsOfKind", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.EntityIDsOfKind(state.ItemKindID)
		}
	})
	b.Run("AddCharacterEntity and RemoveCharacterEntityToMove", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.AddCharacterEntity(extra, at)
			zoneLayerState.RemoveCharacterEntityToMove(extra.CharacterID())
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("AddCharacterEntity and RemoveCharacterEntityFromWorld", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.AddCharacterEntity(extra, at)
			zoneLayerState.RemoveCharacterEntityFromWorld(extra.CharacterID())
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("CharacterIDsWithPlayer", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.CharacterIDsWithPlayer()
		}
	})
	b.Run("AddItemEntity and RemoveItemEntity", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			id := zoneLayerState.AddItemEntity(7, 1, at, at, 0)
			zoneLayerState.RemoveItemEntity(id)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("DamageEntity", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.DamageEntity(body, 0, 0)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("HealAllEntities", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.HealAllEntities(1)
			zoneLayerState.TakeEvents()
		}
	})
	// a stack that a split can take one from at each run, for as long as a benchmark runs
	zoneLayerState.AddItemToCharacter(75, 77, 1_000_000_000, 1_000_000_000)
	held, _ := zoneLayerState.CharacterByID(75)
	stacks := held.Inventory().Slots()
	large := stacks[newCharacterInventorySlotCount/2]
	b.Run("AddItemToCharacter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.AddItemToCharacter(75, stacks[10].ItemID(), 1, 1<<30)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("MoveCharacterInventoryItem there and back", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.MoveCharacterInventoryItem(75, stacks[0].InventoryItemID(), 30)
			zoneLayerState.MoveCharacterInventoryItem(75, stacks[0].InventoryItemID(), 0)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("SplitCharacterInventoryItem and DeleteCharacterInventoryItem", func(b *testing.B) {
		b.ReportAllocs()
		// the stack that a split makes takes the next ID of the character, which none had
		next := large.InventoryItemID()
		for b.Loop() {
			next++
			zoneLayerState.SplitCharacterInventoryItem(75, large.InventoryItemID(), 1, 30)
			zoneLayerState.DeleteCharacterInventoryItem(75, next)
			zoneLayerState.TakeEvents()
		}
	})
	worn := stacks[1].InventoryItemID()
	sword := []state.Modifier{{
		Stat: state.StatPhysicalAttack, Amount: 10, Kind: state.FlatModifierKind,
		Audience: state.OwnModifierAudience,
	}}
	b.Run("EquipCharacterItem and UnequipCharacterItem", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.EquipCharacterItem(75, worn, 0, sword)
			zoneLayerState.UnequipCharacterItem(75, 0)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("AddCharacterModifier and ExpireCharacterModifier", func(b *testing.B) {
		b.ReportAllocs()
		// a modifier that ends at the tick of the zonelayer, which is past 0 (never)
		zoneLayerState.AdvanceTick()
		ending := sword[0]
		ending.ExpiresAtTick = zoneLayerState.Tick()
		for b.Loop() {
			id, _ := zoneLayerState.AddCharacterModifier(75, ending)
			zoneLayerState.ExpireCharacterModifier(75, id)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("LearnCharacterSkill and UnlearnCharacterSkill", func(b *testing.B) {
		b.ReportAllocs()
		focus := []state.Modifier{{
			Stat: state.StatMagicAttack, Amount: 10, Kind: state.FlatModifierKind,
			Audience: state.OwnModifierAudience,
		}}
		for b.Loop() {
			zoneLayerState.LearnCharacterSkill(
				75, worn, state.Skill{ID: action.MagicFocusSkillID}, focus,
			)
			zoneLayerState.UnlearnCharacterSkill(75, worn)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("SetCharacterUsableItemSlot", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.SetCharacterUsableItemSlot(75, 0, stacks[2].ItemID())
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("ConsumeCharacterItem and AddItemToCharacter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.ConsumeCharacterItem(75, stacks[2].InventoryItemID(), 0)
			zoneLayerState.AddItemToCharacter(75, stacks[2].ItemID(), 1, 99)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("HealEntity", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.DamageEntity(body, 1, 0)
			zoneLayerState.HealEntity(body, 1)
			zoneLayerState.TakeEvents()
		}
	})
	b.Run("AddSkillEntity, ChangeSkillEntity and RemoveSkillEntity", func(b *testing.B) {
		dragons := action.DragonFlightEntityDetail{
			Origin: state.Vec{X: 100, Y: 100}, Toward: state.Vec{X: 900, Y: 100}, StartUnits: 42,
			RangeUnits: 443, RadiusUnits: 42, SpeedPerSecond: 406, UnitsPerTick: 20,
		}
		flown := dragons.Advanced()
		b.ReportAllocs()
		for b.Loop() {
			id := zoneLayerState.AddSkillEntity(
				action.DragonFlightSkillID, 1, dragons.Position(), 42, dragons,
			)
			zoneLayerState.ChangeSkillEntity(id, flown.Position(), 42, flown)
			zoneLayerState.RemoveSkillEntity(id)
			zoneLayerState.TakeEvents()
		}
	})
	// a stretch of 20 units through the row of the characters, which the bodies near it touch
	b.Run("CharacterIDsTouchedAlong 20 units", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.CharacterIDsTouchedAlong(
				state.Vec{X: 2000, Y: 2500}, state.Vec{X: 9000, Y: 2500}, 42, 62, 42,
			)
		}
	})
	b.Run("SendMessage", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneLayerState.SendMessage(text)
			zoneLayerState.TakeEvents()
		}
	})
}

// BenchmarkView is what a viewer is told of a zonelayer of 150 characters with an item by each (300
// entities).
func BenchmarkView(b *testing.B) {
	zoneLayerState, _, _ := aPopulatedZoneLayer()
	for _, sight := range []int32{1024, zonelayer.MaxSightUnits} {
		seeingFar(zoneLayerState, 75, sight)
		tags := viewedBy(75)
		b.Run(fmt.Sprintf("View/sight=%d", sight), func(b *testing.B) {
			b.ReportAllocs()
			held := 0
			for b.Loop() {
				held = len(zoneLayerState.View(tags).Entities)
			}
			b.ReportMetric(float64(held), "entities")
		})
	}
}
