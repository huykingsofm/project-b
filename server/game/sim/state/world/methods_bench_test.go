package world_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
)

// BenchmarkMethods is each method of the state that an action calls, on a world of 2,000
// characters with an inventory of 20 slots each, 3 zones. A method that makes
// something is measured with the one that takes it away, in the same run, so that the state is
// the same at each.
func BenchmarkMethods(b *testing.B) {
	worldState := world.NewState()
	for index := range 3 {
		worldState.AddZone(sim.NewStateID(state.ZoneType, uint64(index+1)))
	}
	for characterIndex := range 2000 {
		for item := range 20 {
			worldState.AddItemToCharacter(
				state.CharacterID(characterIndex+1), state.ItemID(item+1), 3, 20, 99,
			)
		}
	}
	for playerIndex := range 2000 {
		worldState.JoinPlayer(state.PlayerID(playerIndex+1), "An")
	}
	text := world.NewPrivateChatMessage(10, 20, "psst", 10)

	b.Run("ItemsHeld", func(b *testing.B) {
		for b.Loop() {
			worldState.ItemsHeld(1000, 7)
		}
	})
	b.Run("InventorySlots", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			worldState.InventorySlots(1000)
		}
	})
	b.Run("AddItemToCharacter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			worldState.AddItemToCharacter(1000, 7, 1, 20, 1<<30)
			worldState.TakeEvents()
		}
	})
	b.Run("AddItemToCharacter and ForgetCharacter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			worldState.AddItemToCharacter(5000, 7, 1, 20, 99)
			worldState.ForgetCharacter(5000)
			worldState.TakeEvents()
		}
	})
	b.Run("CharacterOfPlayer", func(b *testing.B) {
		for b.Loop() {
			worldState.CharacterOfPlayer(1000)
		}
	})
	b.Run("JoinPlayer and ForgetCharacter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			characterID, _ := worldState.JoinPlayer(9000, "An")
			worldState.ForgetCharacter(characterID)
			worldState.TakeEvents()
		}
	})
	b.Run("SendPrivateMessage", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			worldState.SendPrivateMessage(text)
			worldState.TakeEvents()
		}
	})
}

// BenchmarkView is what a viewer is told of a world of 2,000 characters with 20 slots each: the 20
// slots of its own character.
func BenchmarkView(b *testing.B) {
	worldState := world.NewState()
	for characterIndex := range 2000 {
		for item := range 20 {
			worldState.AddItemToCharacter(state.CharacterID(characterIndex+1), state.ItemID(item+1),
				3, 20, 99)
		}
	}
	tags := state.NewTags(state.Tag{Kind: state.CharacterTagKind, ID: 1000})
	b.ReportAllocs()
	for b.Loop() {
		worldState.View(tags)
	}
}
