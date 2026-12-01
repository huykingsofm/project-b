package protobufencoder_test

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/testkit"
	"github.com/huykingsofm/project-b/server/gateway/frames"
)

// BenchmarkTickOfACrowd is one tick of the cluster, with the delivery and the encoding of the
// frame of every connection as the gateway makes it, for players that walk about at random on the
// map of 6,400 by 6,400 units. The same crowd is measured with the sight of the game (1,024
// units) and with a sight that holds the whole map, which is what every client was told before
// sight, so the difference is what sight takes off. The reader of each connection is a goroutine
// that takes the frames and writes them as the gateway would, and counts them.
func BenchmarkTickOfACrowd(b *testing.B) {
	for _, players := range []int{150, 500} {
		for _, sight := range []int{1024, 8192} {
			name := fmt.Sprintf("players=%d/sight=%d", players, sight)
			if sight >= 8192 {
				name = fmt.Sprintf("players=%d/sight=the whole map", players)
			}
			b.Run(name, func(b *testing.B) { benchCrowd(b, players, sight) })
		}
	}
}

func benchCrowd(b *testing.B, players, sight int) {
	w := newSightWorldSeeing(b, players, nil, sight)
	var wg sync.WaitGroup
	var bytes atomic.Int64
	stop := make(chan struct{})
	for _, c := range w.clients {
		wg.Go(func() {
			for {
				select {
				case frame := <-c.conn.Out():
					out, err := frames.AppendServerFrame(nil, frame)
					if err != nil {
						return
					}
					bytes.Add(int64(len(out)))
				case <-stop:
					return
				}
			}
		})
	}
	r := rand.New(rand.NewPCG(5, 6))
	retarget := func() {
		for _, c := range w.clients {
			w.walk(c.character, state.Vec{
				X: 200 + r.Int32N(sightMapUnits-400), Y: 200 + r.Int32N(sightMapUnits-400),
			})
		}
	}
	// the crowd spreads over the map before the measure begins
	retarget()
	testkit.Steps(b, w.cluster, 300)
	w.hub.WaitUntilCaughtUp()
	bytes.Store(0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%200 == 0 {
			retarget()
		}
		if err := w.cluster.Step(); err != nil {
			b.Fatal(err)
		}
		w.hub.WaitUntilCaughtUp()
	}
	b.StopTimer()
	close(stop)
	wg.Wait()
	b.ReportMetric(float64(bytes.Load())/float64(b.N)/float64(players), "bytes/tick/connection")
}
