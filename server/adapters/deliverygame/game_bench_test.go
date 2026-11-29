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
			CharacterID: state.CharacterID(i + 1), ZoneID: testkit.Zone1,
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
		entered := zonelayerevent.CharacterEntered{CharacterID: 1000, ZoneID: testkit.Zone1}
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
	b.Run("ChannelsOf the claims of a connection", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ports.ChannelsOf(claims)
		}
	})
	b.Run("Resolve an event for whoever sees an area", func(b *testing.B) {
		b.ReportAllocs()
		moved := zonelayerevent.EntityMoved{}
		for b.Loop() {
			ports.Resolve(testkit.Layer1, moved)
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
