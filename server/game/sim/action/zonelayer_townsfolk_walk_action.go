package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// zoneLayerTownsfolkWalkActionPathPoints is how many points the way of a townsfolk to the next
// point of its way has at most.
const zoneLayerTownsfolkWalkActionPathPoints = 256

// ZoneLayerTownsfolkWalkAction walks a townsfolk along its way (state.Way), again and again, and
// sets itself again as long as the townsfolk is in the zonelayer. With Go it walks to the next
// point of the way, by the way that the server works out for it, and looks again in
// `townsfolk.reaction_ticks` ticks. Without Go it looks whether the townsfolk still walks: when it
// does, it looks again later; when it stands, it waits a time picked by chance between
// `townsfolk.pause_min_milliseconds` and `townsfolk.pause_max_milliseconds`, and then goes. A way
// that the server finds none to is left for the point after it, after a wait.
type ZoneLayerTownsfolkWalkAction struct {
	CharacterID state.CharacterID
	Go          bool
}

// decodeZoneLayerTownsfolkWalkAction reads what Encode wrote.
func decodeZoneLayerTownsfolkWalkAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerTownsfolkWalkAction, error) {
	action := ZoneLayerTownsfolkWalkAction{
		CharacterID: reader.Uint[state.CharacterID](), Go: reader.Bool(),
	}
	return action, reader.Err()
}

func (action ZoneLayerTownsfolkWalkAction) ID() sim.ActionID {
	return ZoneLayerTownsfolkWalkActionID
}

func (action ZoneLayerTownsfolkWalkAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerTownsfolkWalkAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerTownsfolkWalkAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply walks the townsfolk to the next point of its way, or waits, and sets the action again.
func (action ZoneLayerTownsfolkWalkAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	body, found := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !ok || !found || !character.Way().Walks() {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		registry.ToSelfAt(context.Tick+1, action)
		return
	}
	configuration := registry.Config()
	reaction := uint64(townsfolkReactionTicks.Get(configuration))
	looks := ZoneLayerTownsfolkWalkAction{CharacterID: action.CharacterID}
	if !action.Go {
		if characterWalks(zoneLayerState, action.CharacterID) {
			registry.ToSelfAt(context.Tick+reaction, looks)
			return
		}
		least := townsfolkPauseMinMilliseconds.Get(configuration)
		most := max(townsfolkPauseMaxMilliseconds.Get(configuration), least)
		pause := uint64(least+context.Rand.IntN(most-least+1)) / uint64(
			max(zoneLayerState.TickMs(), 1),
		)
		goes := ZoneLayerTownsfolkWalkAction{CharacterID: action.CharacterID, Go: true}
		registry.ToSelfAt(context.Tick+max(pause, 1), goes)
		return
	}
	registry.ToSelfAt(context.Tick+reaction, looks)
	way, _ := zoneLayerState.AdvanceCharacterWay(action.CharacterID)
	tiles := zone.TileMap().WithOccupancy(zoneLayerState.Occupancy())
	here := body.Position()
	points := tiles.FindPath(
		here, way.Points[way.Next], body.Radius(),
		speedPerTickAt(configuration, zoneLayerState, tiles, character, here),
		tilemap.PathOptions{MaxPoints: zoneLayerTownsfolkWalkActionPathPoints},
	)
	if len(points) == 0 {
		return
	}
	registry.ToSelf(ZoneLayerCharacterMoveToReplaceAction{CharacterID: action.CharacterID})
	registry.ToSelf(ZoneLayerCharacterMoveToAction{
		CharacterID: action.CharacterID, Walk: tilemap.NewWalk(points),
	})
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerTownsfolkWalkAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Bool(action.Go)
}
