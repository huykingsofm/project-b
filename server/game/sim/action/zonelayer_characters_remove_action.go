package action

import (
	"errors"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharactersRemoveAction takes characters out of the world for good: each one that stands
// in the zonelayer loses its body and its place in the zonelayer, and the world is told to forget
// its inventory. It is for the characters of guests, whose connection is gone.
//
// A character that is not in the zonelayer is left alone: it may be on its way to another one
// (ZoneLayerCharacterExitToAction), where it has to be taken out again.
type ZoneLayerCharactersRemoveAction struct {
	CharacterIDs []state.CharacterID
}

// decodeZoneLayerCharactersRemoveAction reads what Encode wrote.
func decodeZoneLayerCharactersRemoveAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharactersRemoveAction, error) {
	count := reader.Uvarint()
	if reader.Err() != nil {
		return ZoneLayerCharactersRemoveAction{}, reader.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(reader.Left()) {
		return ZoneLayerCharactersRemoveAction{}, errors.New("action: more characters than bytes")
	}
	var ids []state.CharacterID
	for range count {
		ids = append(ids, reader.Uint[state.CharacterID]())
	}
	return ZoneLayerCharactersRemoveAction{CharacterIDs: ids}, reader.Err()
}

func (action ZoneLayerCharactersRemoveAction) ID() sim.ActionID {
	return ZoneLayerCharactersRemoveActionID
}

func (action ZoneLayerCharactersRemoveAction) Priority() int16 { return PriorityIntent }

// Actor is nil: the game does it, and no character does.
func (action ZoneLayerCharactersRemoveAction) Actor() any { return nil }

// Clone returns the action with a copy of the list of IDs.
func (action ZoneLayerCharactersRemoveAction) Clone() sim.Action[*zonelayerstate.State] {
	action.CharacterIDs = slices.Clone(action.CharacterIDs)
	return action
}

// Apply takes the characters out, with their items, and tells the world to forget them.
func (action ZoneLayerCharactersRemoveAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	for _, id := range action.CharacterIDs {
		if _, removed := zoneLayerState.RemoveCharacterEntityFromWorld(id); removed {
			registry.Send(
				zoneLayerState.WorldID(), onfail.Drop{},
				WorldCharacterForgetAction{CharacterID: id},
			)
		}
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharactersRemoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(len(action.CharacterIDs)))
	for _, id := range action.CharacterIDs {
		writer.Uvarint(uint64(id))
	}
}
