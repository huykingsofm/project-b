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
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharactersRemoveAction, error) {
	count := r.Uvarint()
	if r.Err() != nil {
		return ZoneLayerCharactersRemoveAction{}, r.Err()
	}
	// an ID takes at least one byte, so a count above what is left is not a count
	if count > uint64(r.Left()) {
		return ZoneLayerCharactersRemoveAction{}, errors.New("action: more characters than bytes")
	}
	var ids []state.CharacterID
	for range count {
		ids = append(ids, r.Uint[state.CharacterID]())
	}
	return ZoneLayerCharactersRemoveAction{CharacterIDs: ids}, r.Err()
}

func (a ZoneLayerCharactersRemoveAction) ID() sim.ActionID {
	return ZoneLayerCharactersRemoveActionID
}

func (a ZoneLayerCharactersRemoveAction) Priority() int16 { return PriorityIntent }

// Actor is nil: the game does it, and no character does.
func (a ZoneLayerCharactersRemoveAction) Actor() any { return nil }

// Clone returns the action with a copy of the list of IDs.
func (a ZoneLayerCharactersRemoveAction) Clone() sim.Action[*zonelayerstate.State] {
	a.CharacterIDs = slices.Clone(a.CharacterIDs)
	return a
}

// Apply takes the characters out and tells the world to forget their items.
func (a ZoneLayerCharactersRemoveAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	for _, id := range a.CharacterIDs {
		if _, removed := s.RemoveCharacterEntityFromWorld(id); removed {
			r.Send(s.WorldID(), onfail.Drop{}, WorldCharacterItemsClearAction{CharacterID: id})
		}
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharactersRemoveAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(len(a.CharacterIDs)))
	for _, id := range a.CharacterIDs {
		w.Uvarint(uint64(id))
	}
}
