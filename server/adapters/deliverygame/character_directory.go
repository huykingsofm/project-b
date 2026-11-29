package deliverygame

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// CharacterDirectory says where each character is: for each, the tags of its zone and its
// zonelayer. It is kept in memory and never saved: the truth is in the states, and it is read from
// them when the server starts (LoadFromCopies) and kept by their events after (ApplyEvent). It is
// for one goroutine, the one of the hub.
type CharacterDirectory struct {
	tagsOfCharacter map[state.CharacterID]state.Tags
}

// NewCharacterDirectory makes an empty directory.
func NewCharacterDirectory() *CharacterDirectory {
	return &CharacterDirectory{tagsOfCharacter: map[state.CharacterID]state.Tags{}}
}

// LoadFromCopies reads the characters that the published copies of the zonelayers hold, which is
// how the directory starts after a restart: the cluster has been made and has not run, so no event
// comes between the read and the run. A zonelayer that published no copy has no character. It
// returns the characters that a person plays, for each zonelayer that holds any.
func (d *CharacterDirectory) LoadFromCopies(
	source stable.LatestCopySource, zoneLayerIDs []sim.StateID,
) map[sim.StateID][]state.CharacterID {
	playedCharacterIDsByZoneLayer := map[sim.StateID][]state.CharacterID{}
	for _, id := range zoneLayerIDs {
		layer, ok := source.LatestCopy(id).(*zonelayer.State)
		if !ok {
			continue
		}
		if ids := layer.CharacterIDsWithPlayer(); len(ids) > 0 {
			playedCharacterIDsByZoneLayer[id] = ids
		}
		for _, characterID := range layer.CharacterIDs() {
			d.tagsOfCharacter[characterID] = state.NewTags(
				state.Tag{Kind: state.ZoneTagKind, ID: uint64(layer.ZoneID())},
				state.Tag{Kind: state.ZoneLayerTagKind, ID: uint64(id)},
			)
		}
	}
	return playedCharacterIDsByZoneLayer
}

// ApplyEvent takes an event of the engine into the directory and returns the characters whose tags
// it changed. A character that enters a zonelayer is in it, whatever it was before; one that
// leaves is in none, unless it has entered another since.
func (d *CharacterDirectory) ApplyEvent(from sim.StateID, event sim.Event) []state.CharacterID {
	switch e := event.(type) {
	case zonelayerevent.CharacterEntered:
		d.tagsOfCharacter[e.CharacterID] = state.NewTags(
			state.Tag{Kind: state.ZoneTagKind, ID: uint64(e.ZoneID)},
			state.Tag{Kind: state.ZoneLayerTagKind, ID: uint64(from)},
		)
		return []state.CharacterID{e.CharacterID}
	case zonelayerevent.CharacterLeft:
		current := d.tagsOfCharacter[e.CharacterID]
		if layer, ok := current.IDOfKind(state.ZoneLayerTagKind); ok && layer == uint64(from) {
			delete(d.tagsOfCharacter, e.CharacterID)
			return []state.CharacterID{e.CharacterID}
		}
	}
	return nil
}

// ApplyEngineRetirement forgets the characters that were in a zonelayer, or in a zone, that
// retired, and returns them: the place is gone, and so is what the directory kept of them.
func (d *CharacterDirectory) ApplyEngineRetirement(engine sim.StateID) []state.CharacterID {
	var gone []state.CharacterID
	for id, tags := range d.tagsOfCharacter {
		layer, _ := tags.IDOfKind(state.ZoneLayerTagKind)
		zone, _ := tags.IDOfKind(state.ZoneTagKind)
		if layer == uint64(engine) || zone == uint64(engine) {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	for _, id := range gone {
		delete(d.tagsOfCharacter, id)
	}
	return gone
}

// TagsOfCharacter returns the tags of where the character is, and none when it is in no zonelayer.
func (d *CharacterDirectory) TagsOfCharacter(id state.CharacterID) state.Tags {
	return d.tagsOfCharacter[id]
}
