package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterRespawnAction brings a person that died back: the damage that killed it sets
// this action for the tick when the respawn time of the player has gone by
// (playerRespawnSeconds), and it puts the person at the spawn point of the map of its zone with all
// its health. What the person has (progress, items, points) is kept. It does nothing for a
// character that is not in the zonelayer or that lives.
type ZoneLayerCharacterRespawnAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterRespawnAction reads what Encode wrote.
func decodeZoneLayerCharacterRespawnAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterRespawnAction, error) {
	action := ZoneLayerCharacterRespawnAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action ZoneLayerCharacterRespawnAction) ID() sim.ActionID {
	return ZoneLayerCharacterRespawnActionID
}

func (action ZoneLayerCharacterRespawnAction) Priority() int16 { return PriorityResolve }

// Actor is nil: the time of the death runs out by itself.
func (action ZoneLayerCharacterRespawnAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterRespawnAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply puts the person at the spawn point, or sets itself again while its zone is not published.
func (action ZoneLayerCharacterRespawnAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	body, found := zoneLayerState.CharacterEntityByCharacterID(action.CharacterID)
	if !found || body.Health() > 0 {
		return
	}
	zone, err := registry.Get[zonestate.ReadOnlyZoneState](zoneLayerState.ZoneID())
	if err != nil {
		registry.ToSelf(action)
		return
	}
	zoneLayerState.RespawnCharacter(action.CharacterID, zone.TileMap().SpawnPosition())
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterRespawnAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}

// setRespawnOfPerson sets the respawn of a person that has just died for when the respawn time of
// the player has gone by.
func setRespawnOfPerson(
	context *sim.Context, registry *sim.ActionRegistry[*zonelayerstate.State],
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
) {
	respawnMilliseconds := uint64(playerRespawnSeconds.Get(registry.Config())) * 1000
	respawnTick := state.TickAfter(respawnMilliseconds, context.Tick, zoneLayerState.TickMs())
	corpseMilliseconds := uint64(playerCorpseSeconds.Get(registry.Config())) * 1000
	hideTick := state.TickAfter(corpseMilliseconds, context.Tick, zoneLayerState.TickMs())
	registry.ToSelfAt(
		max(respawnTick, context.Tick+1), ZoneLayerCharacterRespawnAction{CharacterID: characterID},
	)
	registry.ToSelfAt(
		max(hideTick, context.Tick+1),
		ZoneLayerCharacterDeadBodyHideAction{CharacterID: characterID},
	)
	zoneLayerState.TellRespawnScheduled(characterID, respawnMilliseconds)
}
