package frames_test

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/gateway/frames"
)

func BenchmarkAppendServerFrame(b *testing.B) {
	// the block of a channel with 150 events, shared by every connection that subscribes
	entries := make([][]byte, 150)
	for number := range entries {
		entries[number] = entryOf(b, uint32(number), "a move of an entity")
	}
	block := delivery.NewBlock(delivery.Channel{}, 0, entries...)
	tick := delivery.TickFrame{
		Engine: sim.StateID(3<<56 | 7), Tick: 41, Generation: 2, Blocks: []*delivery.Block{block},
	}
	b.Run("a tick of 150 events", func(b *testing.B) {
		var dst []byte
		b.ReportAllocs()
		for range b.N {
			var err error
			dst, err = frames.AppendServerFrame(dst[:0], tick)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("a beat", func(b *testing.B) {
		beat := delivery.TickFrame{Engine: tick.Engine, Tick: 41, Generation: 2}
		var dst []byte
		b.ReportAllocs()
		for range b.N {
			var err error
			dst, err = frames.AppendServerFrame(dst[:0], beat)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}
