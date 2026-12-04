package protobufencoder_test

import (
	"fmt"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

func BenchmarkEncoder(b *testing.B) {
	encoder := protobufencoder.Encoder{}
	engine := sim.NewStateID(state.ZoneLayerType, 1)
	b.Run("EncodeEvent of a move", func(b *testing.B) {
		event := zonelayerevent.EntityMoved{EntityID: 8, From: at, Path: []state.Vec{to}}
		b.ReportAllocs()
		for range b.N {
			encoder.EncodeEvent(engine, 4, event)
		}
	})
	b.Run("EncodeEvent of a character that enters", func(b *testing.B) {
		event := zonelayerevent.CharacterEntered{
			EntityID: 8, CharacterID: 5, Name: "Linh", Pos: at, Radius: 400, Health: 90,
			Stats: state.CharacterStats{MaxHealth: 100, Radius: 400},
		}
		b.ReportAllocs()
		for range b.N {
			encoder.EncodeEvent(engine, 4, event)
		}
	})
	b.Run("EncodeEvent of an event that a client is never told", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			encoder.EncodeEvent(engine, 4, struct{}{})
		}
	})
	b.Run("EncodeZoneLayerView of 150 entities", func(b *testing.B) {
		view := zonelayer.ZoneLayerView{ZoneID: 2, ViewerCharacterID: 5, ViewerEntityID: 8}
		for i := range 150 {
			view.Entities = append(view.Entities, state.EntityView{
				ID: state.EntityID(i + 1), Kind: state.CharacterKindID, Pos: at, Radius: 400,
				CharacterID: state.CharacterID(i + 1), Name: fmt.Sprintf("Linh %d", i),
				Health: 90, Stats: state.CharacterStats{MaxHealth: 100},
			})
		}
		b.ReportAllocs()
		for range b.N {
			if _, err := encoder.EncodeZoneLayerView(engine, view); err != nil {
				b.Fatal(err)
			}
		}
	})
}
