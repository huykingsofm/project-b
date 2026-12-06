package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// What each kind of ground adds to the speed of a character that stands on it, in units a second
// (a negative number takes some away). It is told to the clients, which work out the same speed
// for their prediction. A cell that is of several kinds adds them all. The world file is refused
// when the speed with it does not come to whole units in the tick of a zone.
var terrainRoadSpeedDelta = config.NewVar[int](
	"terrain.road.speed_delta_per_second", config.Range(-32000, 32000), config.Public,
)

// terrainSpeedDeltaByKind says, for each kind of ground, what it adds to the speed of a
// character: a new kind is a new entry (R0).
var terrainSpeedDeltaByKind = map[state.TerrainKind]func(config.ReadOnlySnapshot) int{
	state.TerrainRoad: terrainRoadSpeedDelta.Get,
}

// terrainSpeedDeltaAt is what the ground at the position adds to the speed of a character, in
// units a second.
func terrainSpeedDeltaAt(
	configuration config.ReadOnlySnapshot, tiles tilemap.ReadOnlyTileMap, at state.Vec,
) int32 {
	terrains := tiles.TerrainAt(at)
	if terrains == 0 {
		return 0
	}
	var delta int
	for kind, deltaOf := range terrainSpeedDeltaByKind {
		if terrains.Has(kind) {
			delta += deltaOf(configuration)
		}
	}
	return int32(delta)
}

// speedPerTickAt is how far the character goes in a tick of the zonelayer when it stands at the
// position: its speed, as much of it as its activities leave (activityMoveSpeedPercent), with
// what the ground there adds.
func speedPerTickAt(
	configuration config.ReadOnlySnapshot, zoneLayerState *zonelayerstate.State,
	tiles tilemap.ReadOnlyTileMap, character zonelayerstate.Character, at state.Vec,
) int32 {
	return zoneLayerState.SpeedPerTickWith(
		character, activityMoveSpeedPercent(configuration, zoneLayerState, character.CharacterID()),
		terrainSpeedDeltaAt(configuration, tiles, at),
	)
}
