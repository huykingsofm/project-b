package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSeclusionSetAction is a player's character going into seclusion (On), or out
// of it, as the player asks. Going in stops a walk and is refused by an activity that keeps the
// character busy; it does nothing for a character that is in it already. A character that no
// player plays is left as it is: a monster absorbs by what its species says.
type ZoneLayerCharacterSeclusionSetAction struct {
	CharacterID state.CharacterID
	On          bool
}

// decodeZoneLayerCharacterSeclusionSetAction reads what Encode wrote.
func decodeZoneLayerCharacterSeclusionSetAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSeclusionSetAction, error) {
	action := ZoneLayerCharacterSeclusionSetAction{
		CharacterID: reader.Uint[state.CharacterID](), On: reader.Bool(),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterSeclusionSetAction) ID() sim.ActionID {
	return ZoneLayerCharacterSeclusionSetActionID
}

func (action ZoneLayerCharacterSeclusionSetAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterSeclusionSetAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterSeclusionSetAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply starts or ends the seclusion.
func (action ZoneLayerCharacterSeclusionSetAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	if !found || character.PlayerID() == 0 {
		return
	}
	secluded, inSeclusion := characterActivityTagged(
		zoneLayerState, action.CharacterID, ActivityTagSeclusion,
	)
	if !action.On {
		if inSeclusion {
			zoneLayerState.EndCharacterActivity(
				action.CharacterID, secluded.Number, state.ActivityFinished,
			)
		}
		return
	}
	if inSeclusion || character.Health() <= 0 || character.HoldsNoQi() {
		return
	}
	if _, busy := characterActivityTagged(
		zoneLayerState, action.CharacterID, ActivityTagBusy,
	); busy {
		return
	}
	breakCharacterActivitiesTagged(
		context, registry.Config(), zoneLayerState, action.CharacterID, ActivityTagMove,
	)
	zoneLayerState.StartCharacterActivityInPlace(action.CharacterID, SeclusionActivity{})
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterSeclusionSetAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Bool(action.On)
}
