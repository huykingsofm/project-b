package game_test

import (
	"fmt"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/server/game/testkit"
)

// BenchmarkTickWithMonsters is one tick of the cluster (the world, the zone and one zonelayer) with
// rabbits that patrol on an open map of 400 by 400 cells, alone and with 20 people among them, whom
// the rabbits go after and hit. The rabbits are all there before the measure begins.
func BenchmarkTickWithMonsters(b *testing.B) {
	for _, monsters := range []int{100, 500} {
		for _, people := range []int{0, 20} {
			name := fmt.Sprintf("monsters=%d/people=%d", monsters, people)
			b.Run(name, func(b *testing.B) { benchMonsters(b, monsters, people) })
		}
	}
}

func benchMonsters(b *testing.B, monsters, people int) {
	spawn := state.Vec{X: 3200, Y: 3200}
	c := testkit.Make(b, testkit.Options(b, 7), nil, testkit.ZoneSpec{
		Tiles:  tilemaptest.New(b, 400, 400, spawn, nil),
		Layers: []testkit.LayerSpec{{Capacity: int32(monsters + people + 10)}},
		TickMs: 50,
		Spawners: state.SpawnerSpecs{{
			Species: state.SpeciesRabbit, Center: spawn, Radius: 900, Max: int32(monsters),
			EveryTicks: 1,
		}},
	})
	for i := range people {
		join := command.WorldPlayerJoinCommand{PlayerID: state.PlayerID(i + 1), Name: "p"}
		for !c.World.SendCommand(join) {
			testkit.Steps(b, c, 1)
		}
	}
	testkit.Steps(b, c, 300)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if err := c.Step(); err != nil {
			b.Fatal(err)
		}
	}
}
