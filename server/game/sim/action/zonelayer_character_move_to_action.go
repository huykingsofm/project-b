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

// ZoneLayerCharacterMoveToAction is a character going through a list of points, a run of steps in
// each tick, by setting itself for the next tick until it ends. The server finds no way: the client
// works out the points, and the server goes straight to the next one along the line from where it
// began that stretch, as far as the speed of the character goes in the tick, and on along the next
// stretch with what is left (tilemap.Walk), so the path is the line and not a line that the
// rounding of each step has bent. A step that a corner is in the way of slides along it
// (tilemap.TileMap.Go); one that cannot go at all ends the move where the character stopped. It
// also ends when the character is at the last point, or when its walk no longer runs.
//
// The first run of the action asks what the character does (beginCharacterMove): an activity that
// roots the character refuses the move, and the player is told; else the activities that a walk
// breaks end and the character starts a walk (WalkActivity), whose number every run after it
// holds, so it ends at once when something else ended the walk (a new move, a skill, an attack).
// The player is told of the command with the number Seq (0 for none) on that first run. A move
// that begins in the same tick as another that is still to run is replaced by
// [ZoneLayerCharacterMoveToReplaceAction] before it runs. The map is the one of the zone, which the
// action reads from the state of the zone; when the zone has not published its state yet it does
// nothing more in that tick and tries again in the next.
type ZoneLayerCharacterMoveToAction struct {
	CharacterID state.CharacterID
	Walk        tilemap.Walk // the points to go through, and how far the character is along them
	// ActivityNumber is the number of the walk, 0 for the first run, which starts it
	ActivityNumber uint64
	Seq            uint32
}

// decodeZoneLayerCharacterMoveToAction reads what Encode wrote.
func decodeZoneLayerCharacterMoveToAction(
	reader *binary.Reader, version codec.Version,
) (ZoneLayerCharacterMoveToAction, error) {
	action := ZoneLayerCharacterMoveToAction{
		CharacterID:    reader.Uint[state.CharacterID](),
		ActivityNumber: reader.Uvarint(),
		Seq:            reader.Uint[uint32](),
	}
	walk, err := tilemap.DecodeWalk(reader, version)
	action.Walk = walk
	if err != nil {
		return action, err
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterMoveToAction) ID() sim.ActionID {
	return ZoneLayerCharacterMoveToActionID
}

func (action ZoneLayerCharacterMoveToAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterMoveToAction) Actor() any { return action.CharacterID }

// Clone returns a copy that shares its points with nothing.
func (action ZoneLayerCharacterMoveToAction) Clone() sim.Action[*zonelayerstate.State] {
	action.Walk = action.Walk.Clone()
	return action
}

// Apply moves the character a run of steps, or ends.
func (action ZoneLayerCharacterMoveToAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	character, ok := zoneLayerState.CharacterByID(action.CharacterID)
	body, found := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !ok || !found || character.Health() <= 0 || zoneLayerState.SpeedPerTick(character) <= 0 {
		action.end(zoneLayerState)
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		return
	}
	if action.ActivityNumber == 0 {
		if refusedBy := beginCharacterMove(
			context, registry.Config(), zoneLayerState, action.CharacterID,
		); refusedBy != 0 {
			refuseCharacterCommand(zoneLayerState, action.CharacterID, action.Seq, refusedBy)
			return
		}
		action.ActivityNumber = zoneLayerState.StartCharacterActivity(
			action.CharacterID, WalkActivity{}, body.Position(),
		)
		resolveCharacterCast(zoneLayerState, action.CharacterID, action.Seq)
		action.Seq = 0
	} else if _, walks := zoneLayerState.CharacterActivity(
		action.CharacterID, action.ActivityNumber,
	); !walks {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		registry.ToSelf(action)
		return
	}
	tiles := zone.TileMap().WithOccupancy(zoneLayerState.Occupancy())
	speed := speedPerTickAt(registry.Config(), zoneLayerState, tiles, character, body.Position())
	walk, path, facing := tiles.StepWalk(
		action.Walk, body.Position(), speed, character.FinalStats(zoneLayerState.Tick()).Radius,
	)
	if len(path) == 0 {
		action.end(zoneLayerState)
		return
	}
	zoneLayerState.MoveEntityAlong(body.ID(), path, facing)
	if character.Gait() == state.GaitRun {
		zoneLayerState.SpendCharacterRunStamina(
			action.CharacterID, int32(runStaminaUnitsPerTick.Get(registry.Config())),
		)
	}
	if walk.Done() {
		action.end(zoneLayerState)
		return
	}
	action.Walk = walk
	registry.ToSelf(action)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterMoveToAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(action.ActivityNumber)
	writer.Uvarint(uint64(action.Seq))
	action.Walk.Encode(writer)
}

// end ends the walk of the move, which finished, when it started one.
func (action ZoneLayerCharacterMoveToAction) end(zoneLayerState *zonelayerstate.State) {
	if action.ActivityNumber != 0 {
		zoneLayerState.EndCharacterActivity(
			action.CharacterID, action.ActivityNumber, state.ActivityFinished,
		)
	}
}
