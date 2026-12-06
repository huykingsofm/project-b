package deliverygame_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/deliverygametest"
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// BenchmarkGame is what the hub asks of the game for each event and for each change of what a
// connection holds, with 2,000 characters in the directory.
func BenchmarkGame(b *testing.B) {
	directory := deliverygame.NewCharacterDirectory()
	for i := range 2000 {
		directory.ApplyEvent(testkit.Layer1, zonelayerevent.CharacterEntered{
			EntityID: state.EntityID(i + 1), CharacterID: state.CharacterID(i + 1),
			ZoneID: testkit.Zone1, Pos: state.Vec{X: 3000, Y: 3000}, Radius: 24,
			Stats: state.CharacterStats{Radius: 24, SightUnits: 1024},
		})
	}
	directory.ApplyEvent(
		testkit.World, worldevent.PlayerCharacterCreated{PlayerID: 31, CharacterID: 1000},
	)
	released := deliverygame.NewReleasedCharacterSender(
		directory, deliverygamecluster.NewCharacterCommandSender(), deliverygametest.NewAccounts(),
	)
	ports := deliverygame.NewGame(
		testkit.World, directory, deliverygametest.TextEncoder{}, released,
	)
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)}

	b.Run("ApplyEvent of a character that enters", func(b *testing.B) {
		b.ReportAllocs()
		entered := zonelayerevent.CharacterEntered{
			EntityID: 1000, CharacterID: 1000, ZoneID: testkit.Zone1,
			Pos:   state.Vec{X: 3000, Y: 3000},
			Stats: state.CharacterStats{SightUnits: 1024},
		}
		for b.Loop() {
			ports.ApplyEvent(testkit.Layer1, entered)
		}
	})
	b.Run("ApplyEvent of an event that has nothing to do with tags", func(b *testing.B) {
		b.ReportAllocs()
		moved := zonelayerevent.EntityMoved{}
		for b.Loop() {
			ports.ApplyEvent(testkit.Layer1, moved)
		}
	})
	b.Run("ApplyEvent of the move of a body", func(b *testing.B) {
		b.ReportAllocs()
		near := zonelayerevent.EntityMoved{EntityID: 1000, Path: state.Path{{X: 3010, Y: 3000}}}
		far := zonelayerevent.EntityMoved{EntityID: 1000, Path: state.Path{{X: 3020, Y: 3000}}}
		for i := 0; b.Loop(); i++ {
			if i%2 == 0 {
				ports.ApplyEvent(testkit.Layer1, near)
			} else {
				ports.ApplyEvent(testkit.Layer1, far)
			}
		}
	})
	b.Run("ChannelsOf the claims of a connection", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ports.ChannelsOf(claims)
		}
	})
	b.Run("Resolve the move of an entity that characters see", func(b *testing.B) {
		b.ReportAllocs()
		to := state.Vec{X: 3010, Y: 3000}
		moved := zonelayerevent.EntityMoved{EntityID: 1, From: to, Path: state.Path{to}}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, moved)
		}
	})
	b.Run("Resolve an event for whoever sees a point", func(b *testing.B) {
		b.ReportAllocs()
		appeared := zonelayerevent.ItemAppeared{EntityID: 7, Pos: state.Vec{X: 3010, Y: 3000}}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, appeared)
		}
	})
	b.Run("Resolve an event for everyone", func(b *testing.B) {
		b.ReportAllocs()
		chat := zonelayerevent.ChatMessageSent{FromID: 1, Text: "hello"}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, chat)
		}
	})
	b.Run("Resolve an event for a character", func(b *testing.B) {
		b.ReportAllocs()
		changed := zonelayerevent.CharacterInventorySlotChanged{CharacterID: 1000, Count: 1}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, changed)
		}
	})
}
