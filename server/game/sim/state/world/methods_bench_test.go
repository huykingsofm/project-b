package world_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
)

// BenchmarkMethods is each method of the state that an action calls, on a world of 2,000 players,
// 3 zones. A method that makes
// something is measured with the one that takes it away, in the same run, so that the state is
// the same at each.
func BenchmarkMethods(b *testing.B) {
	worldState := world.NewState()
	for index := range 3 {
		worldState.AddZone(sim.NewStateID(state.ZoneType, uint64(index+1)))
	}
	for playerIndex := range 2000 {
		worldState.CreateCharacterOfPlayer(state.PlayerID(playerIndex+1), "An")
	}
	text := world.NewPrivateChatMessage(10, 20, "psst", 10)

	b.Run("CharacterOfPlayer", func(b *testing.B) {
		for b.Loop() {
			worldState.CharacterOfPlayer(1000)
		}
	})
	b.Run("CreateCharacterOfPlayer and ForgetCharacter", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			characterID, _ := worldState.CreateCharacterOfPlayer(9000, "An")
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
