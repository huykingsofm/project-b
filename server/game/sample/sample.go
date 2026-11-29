// Package sample makes the first world of the game: two zones of 10 by 5 tiles, joined by an exit
// on each side, the first with two zonelayers and the second with one. It is sample content (R2),
// there to try the whole server with: the game of cultivation makes its own world.
package sample

import (
	"errors"
	"fmt"

	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/cluster/stepping"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// The IDs of the engines that Make asks for. The cluster gives the numbers 1, 2, 3 of each type in
// the order of the requests, and Make asks in this order.
var (
	WorldID = sim.NewStateID(state.WorldType, 1)
	Zone1   = sim.NewStateID(state.ZoneType, 1)
	Zone2   = sim.NewStateID(state.ZoneType, 2)
)

const (
	// zoneLayerCapacity is how many characters a zonelayer holds: a zone with no room in any of
	// its zonelayers gives a player that enters no answer.
	zoneLayerCapacity = 50
	// regenEvery is how many ticks a zonelayer takes to heal its characters.
	regenEvery = 10
	// stepsToMake is how many ticks of the engines it takes the world to ask for the zones and the
	// zonelayers, and to take the answers; stepsToJoin is for the exits.
	stepsToMake = 4
	stepsToJoin = 3
)

// Make makes the sample world in a new cluster that has not run: the world, its zones, their
// zonelayers and the exits, by the commands of the game, stepping the engines until each is done.
// The cluster is then ready to Run.
func Make(c *cluster.Cluster) error {
	world, err := makeWorld(c)
	if err != nil {
		return err
	}
	zone1, err := tilemap.New(
		10, 5, tile(1, 2), []tilemap.Tile{tile(5, 0), tile(5, 1)},
	)
	if err != nil {
		return fmt.Errorf("sample: the map of the first zone: %w", err)
	}
	zone2, err := tilemap.New(10, 5, tile(1, 2), nil)
	if err != nil {
		return fmt.Errorf("sample: the map of the second zone: %w", err)
	}
	for _, command := range []sim.Command[*worldstate.State]{
		commandAddingZone(zone1), commandAddingZone(zone2),
		commandAddingZoneLayer(Zone1), commandAddingZoneLayer(Zone1), commandAddingZoneLayer(Zone2),
	} {
		if !world.SendCommand(command) {
			return errors.New("sample: the queue of the world is full")
		}
	}
	// the world asks, the cluster makes the engines, the world takes the answers, the zonelayers
	// tell their zones
	if err := stepping.Steps(c, stepsToMake); err != nil {
		return err
	}
	// the east edge of the first zone leads to the west of the second, and the west edge of the
	// second back
	for _, command := range []sim.Command[*worldstate.State]{
		commandAddingExit(Zone1, Zone2, tilemap.AreaOf(tile(9, 0), tile(9, 4)), tile(1, 2)),
		commandAddingExit(Zone2, Zone1, tilemap.AreaOf(tile(0, 0), tile(0, 4)), tile(8, 2)),
	} {
		if !world.SendCommand(command) {
			return errors.New("sample: the queue of the world is full")
		}
	}
	return stepping.Steps(c, stepsToJoin)
}

// makeWorld asks the coordinator engine for the world and steps until it runs.
func makeWorld(c *cluster.Cluster) (*engine.Engine[*worldstate.State], error) {
	if !c.CoordinatorEngine().SendCommand(sim.CreateEngineCommand{State: worldstate.NewState()}) {
		return nil, errors.New("sample: the queue of the coordinator engine is full")
	}
	for range 10 { // the coordinator asks, the cluster makes the world, the world runs
		if err := stepping.Step(c); err != nil {
			return nil, err
		}
		if world, ok := c.FindOfType[*worldstate.State](WorldID); ok {
			return world, nil
		}
	}
	return nil, errors.New("sample: the world was not made in 10 ticks")
}

func commandAddingZone(tiles *tilemap.TileMap) sim.Command[*worldstate.State] {
	return command.WorldZoneAddCommand{Tiles: tiles}
}

func commandAddingZoneLayer(zone sim.StateID) sim.Command[*worldstate.State] {
	return command.WorldZoneLayerAddCommand{
		ZoneID: zone, Capacity: zoneLayerCapacity, RegenEvery: regenEvery,
	}
}

// commandAddingExit is an exit in the area of a zone that leads to another zone, where it arrives
// at the center of a tile.
func commandAddingExit(
	from, to sim.StateID, area state.Rect, arrival tilemap.Tile,
) sim.Command[*worldstate.State] {
	return command.WorldZoneExitAddCommand{
		FromZoneID: from, ToZoneID: to, Area: area, Arrival: arrival.Center(),
	}
}

func tile(x, y int32) tilemap.Tile { return tilemap.Tile{X: x, Y: y} }
