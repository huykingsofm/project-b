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
			ZoneID: testkit.Zone1, Pos: state.Vec{X: 3000, Y: 3000}, Radius: 24, Sight: 1024,
		})
	}
	directory.ApplyEvent(testkit.World, worldevent.PlayerJoined{PlayerID: 31, CharacterID: 1000})
	remover := deliverygame.NewGuestCharacterRemover(
		directory, deliverygamecluster.NewZoneLayerCharacterRemovalSender(),
	)
	ports := deliverygame.NewGame(
		testkit.World, directory, deliverygametest.TextEncoder{}, remover,
	)
	claims := []delivery.ClaimKey{deliverygame.PlayerClaimKey(31)}

	b.Run("ApplyEvent of a character that enters", func(b *testing.B) {
		b.ReportAllocs()
		entered := zonelayerevent.CharacterEntered{
			EntityID: 1000, CharacterID: 1000, ZoneID: testkit.Zone1,
			Pos:   state.Vec{X: 3000, Y: 3000},
			Sight: 1024,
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
	b.Run("ApplyEvent of a move that keeps the cell of a subscription", func(b *testing.B) {
		b.ReportAllocs()
		to := state.Vec{X: 3010, Y: 3000}
		moved := zonelayerevent.EntityMoved{
			EntityID: 1000, From: to, Path: state.Path{to}, Radius: 24,
		}
		for b.Loop() {
			ports.ApplyEvent(testkit.Layer1, moved)
		}
	})
	b.Run("ApplyEvent of a move that moves the cell of a subscription", func(b *testing.B) {
		b.ReportAllocs()
		far := zonelayerevent.EntityMoved{EntityID: 1000, Path: state.Path{{X: 3000, Y: 3000}}}
		near := zonelayerevent.EntityMoved{EntityID: 1000, Path: state.Path{{X: 6000, Y: 3000}}}
		for i := 0; b.Loop(); i++ {
			if i%2 == 0 {
				ports.ApplyEvent(testkit.Layer1, far)
			} else {
				ports.ApplyEvent(testkit.Layer1, near)
			}
		}
	})
	b.Run("ChannelsOf the claims of a connection", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ports.ChannelsOf(claims)
		}
	})
	b.Run("Resolve an event for whoever sees an area", func(b *testing.B) {
		b.ReportAllocs()
		to := state.Vec{X: 3010, Y: 3000}
		moved := zonelayerevent.EntityMoved{EntityID: 1, From: to, Path: state.Path{to}, Radius: 24}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, moved)
		}
	})
	b.Run("Resolve an event for whoever sees an area, across four cells", func(b *testing.B) {
		b.ReportAllocs()
		at := state.Vec{X: 256, Y: 256}
		moved := zonelayerevent.EntityMoved{EntityID: 1, From: at, Path: state.Path{at}, Radius: 24}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, moved)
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
		added := worldevent.CharacterItemAdded{CharacterID: 1000}
		for b.Loop() {
			ports.Resolve(testkit.World, added)
		}
	})
}
