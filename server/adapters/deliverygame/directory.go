package deliverygame

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// Directory says where each character is: for each, the tags of its zone and its zonelayer. It is
// kept in memory and never saved: the truth is in the states, and it is read from them when the
// server starts (Load) and kept by their events after (Apply). It is for one goroutine, the one of
// the hub.
type Directory struct {
	tags map[state.CharacterID]state.Tags
}

// NewDirectory makes an empty directory.
func NewDirectory() *Directory {
	return &Directory{tags: map[state.CharacterID]state.Tags{}}
}

// Load reads the characters that the published copies of the zonelayers hold, which is how the
// directory starts after a restart: the cluster has been made and has not run, so no event comes
// between the read and the run. A zonelayer that published no copy has no character.
func (d *Directory) Load(copies stable.CopySource, zoneLayers []sim.StateID) {
	for _, id := range zoneLayers {
		layer, ok := copies.Copy(0, 0, id).(*zonelayer.State)
		if !ok {
			continue
		}
		for _, characterID := range layer.CharacterIDs() {
			d.tags[characterID] = state.NewTags(
				state.Tag{Kind: state.ZoneTag, ID: uint64(layer.ZoneID())},
				state.Tag{Kind: state.ZoneLayerTag, ID: uint64(id)},
			)
		}
	}
}

// Apply takes an event of the engine into the directory and returns the characters whose tags it
// changed. A character that enters a zonelayer is in it, whatever it was before; one that leaves
// is in none, unless it has entered another since.
func (d *Directory) Apply(from sim.StateID, event sim.Event) []state.CharacterID {
	switch e := event.(type) {
	case zonelayerevent.CharacterEntered:
		d.tags[e.CharacterID] = state.NewTags(
			state.Tag{Kind: state.ZoneTag, ID: uint64(e.ZoneID)},
			state.Tag{Kind: state.ZoneLayerTag, ID: uint64(from)},
		)
		return []state.CharacterID{e.CharacterID}
	case zonelayerevent.CharacterLeft:
		if layer, ok := d.tags[e.CharacterID].Get(state.ZoneLayerTag); ok && layer == uint64(from) {
			delete(d.tags, e.CharacterID)
			return []state.CharacterID{e.CharacterID}
		}
	}
	return nil
}

// EngineRetired forgets the characters that were in a zonelayer, or in a zone, that retired, and
// returns them: the place is gone, and so is what the directory kept of them.
func (d *Directory) EngineRetired(engine sim.StateID) []state.CharacterID {
	var gone []state.CharacterID
	for id, tags := range d.tags {
		layer, _ := tags.Get(state.ZoneLayerTag)
		zone, _ := tags.Get(state.ZoneTag)
		if layer == uint64(engine) || zone == uint64(engine) {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	for _, id := range gone {
		delete(d.tags, id)
	}
	return gone
}

// TagsOf returns the tags of where the character is, and none when it is in no zonelayer.
func (d *Directory) TagsOf(id state.CharacterID) state.Tags { return d.tags[id] }
