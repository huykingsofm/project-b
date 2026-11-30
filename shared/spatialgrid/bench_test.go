package spatialgrid_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/huykingsofm/project-b/shared/spatialgrid"
)

// counts are how many boxes the grid holds: a crowded layer, and what a layer holds when monsters
// come.
var counts = []int{150, 500, 2000}

// mapSide is the side of the map the boxes are put on, in units: 400 cells of 16.
const mapSide = 6400

// filled puts n boxes of a body (48 units) at random places of the map.
func filled(b *testing.B, n int) (spatialgrid.Grid[uint32], []spatialgrid.Box) {
	b.Helper()
	r := rand.New(rand.NewPCG(1, 2))
	g := newGrid(b, 256)
	boxes := make([]spatialgrid.Box, n)
	for i := range boxes {
		x, y := r.Int32N(mapSide-48), r.Int32N(mapSide-48)
		boxes[i] = box(x, y, x+47, y+47)
		if err := g.Set(uint32(i+1), boxes[i]); err != nil {
			b.Fatal(err)
		}
	}
	return g, boxes
}

// BenchmarkMove moves each box by a step of a tick (10 units) and back, the work of a moving crowd.
func BenchmarkMove(b *testing.B) {
	for _, n := range counts {
		b.Run(fmt.Sprintf("boxes=%d", n), func(b *testing.B) {
			g, boxes := filled(b, n)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				k := i % n
				box := boxes[k]
				box.MinX, box.MaxX = box.MinX+10, box.MaxX+10
				if i%(2*n) >= n {
					box.MinX, box.MaxX = box.MinX-20, box.MaxX-20
				}
				if err := g.Set(uint32(k+1), box); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkWithin asks which boxes are in an area of 600 by 600 units around a random place, and
// reads them all.
func BenchmarkWithin(b *testing.B) {
	for _, n := range counts {
		b.Run(fmt.Sprintf("boxes=%d", n), func(b *testing.B) {
			g, _ := filled(b, n)
			r := rand.New(rand.NewPCG(3, 4))
			areas := make([]spatialgrid.Box, 1024)
			for i := range areas {
				x, y := r.Int32N(mapSide-600), r.Int32N(mapSide-600)
				areas[i] = box(x, y, x+599, y+599)
			}
			b.ReportAllocs()
			b.ResetTimer()
			found := 0
			for i := range b.N {
				for range g.Within(areas[i%len(areas)]) {
					found++
				}
			}
			_ = found
		})
	}
}

// BenchmarkClone is the copy that an engine publishes at the end of a tick.
func BenchmarkClone(b *testing.B) {
	for _, n := range counts {
		b.Run(fmt.Sprintf("boxes=%d", n), func(b *testing.B) {
			g, _ := filled(b, n)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				_ = g.Clone()
			}
		})
	}
}
