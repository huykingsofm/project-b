package zone_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
)

// BenchmarkMethods is each method of the state that an action calls, on a zone of 200 by 200 tiles
// with 10 exits and 4 zonelayers. A method that makes something is measured with the one that
// takes it away, in the same run, so that the state is the same at each.
func BenchmarkMethods(b *testing.B) {
	tiles := tilemaptest.New(b, 800, 800, state.Vec{X: 32, Y: 32}, nil)
	zoneState := zone.NewState(sim.NewStateID(state.WorldType, 1), tiles)
	other := sim.NewStateID(state.ZoneType, 2)
	var exit state.EntityID
	for index := range 10 {
		left := int32(1000 * (index + 1))
		area := state.Rect{
			Min: state.Vec{X: left, Y: 1000}, Max: state.Vec{X: left + 500, Y: 1500},
		}
		exit, _ = zoneState.AddExit(area, other, state.Vec{X: 500, Y: 500})
	}
	layer := sim.NewStateID(state.ZoneLayerType, 9)
	for index := range 4 {
		zoneState.AddZoneLayer(sim.NewStateID(state.ZoneLayerType, uint64(index+1)), 20)
	}
	text := zone.NewChatMessage(1, "hello", 10)

	b.Run("ExitEntityByID", func(b *testing.B) {
		for b.Loop() {
			zoneState.ExitEntityByID(exit)
		}
	})
	b.Run("ZoneLayerSlots", func(b *testing.B) {
		for b.Loop() {
			for range zoneState.ZoneLayerSlots() {
			}
		}
	})
	b.Run("AddExit", func(b *testing.B) {
		area := state.Rect{Min: state.Vec{X: 500, Y: 500}, Max: state.Vec{X: 900, Y: 900}}
		b.ReportAllocs()
		// a zone that holds the exits of the run is not the one that is measured: it is made again
		// from the first every 1,000 exits
		fresh := zoneState
		for index := 0; b.Loop(); index++ {
			if index%1000 == 0 {
				fresh = zoneState.Clone().(*zone.State)
			}
			fresh.AddExit(area, other, state.Vec{X: 500, Y: 500})
			fresh.TakeEvents()
		}
	})
	b.Run("AddZoneLayer and RemoveZoneLayer", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneState.AddZoneLayer(layer, 20)
			zoneState.RemoveZoneLayer(layer)
			zoneState.TakeEvents()
		}
	})
	b.Run("SendMessage", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			zoneState.SendMessage(text)
			zoneState.TakeEvents()
		}
	})
}

// BenchmarkView is what a viewer is told of a zone of 200 by 200 tiles with 10 exits: the walls as
// bits (5,000 bytes) and the exits.
func BenchmarkView(b *testing.B) {
	tiles := tilemaptest.New(b, 800, 800, state.Vec{X: 32, Y: 32}, nil)
	zoneState := zone.NewState(sim.NewStateID(state.WorldType, 1), tiles)
	for index := range 10 {
		left := int32(1000 * (index + 1))
		area := state.Rect{Min: state.Vec{X: left, Y: 1000}, Max: state.Vec{X: left + 500, Y: 1500}}
		zoneState.AddExit(area, sim.NewStateID(state.ZoneType, 2), state.Vec{X: 500, Y: 500})
	}
	b.ReportAllocs()
	for b.Loop() {
		zoneState.View(state.Tags{})
	}
}
