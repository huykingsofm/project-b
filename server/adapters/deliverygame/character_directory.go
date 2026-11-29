package deliverygame

import (
	"slices"
	"sync"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/stablebimap"
)

// CharacterDirectory says which character each player plays, and where each character is: for
// each, the tags of its zone and its zonelayer. It is kept in memory and never saved: the truth is
// in the states, and it is read from them when the server starts (LoadFromCopies) and kept by
// their events after (ApplyEvent, which is for the goroutine of the hub). Any goroutine may read
// it: the gateway looks at it for each command of a client.
type CharacterDirectory struct {
	mu              sync.RWMutex
	tagsOfCharacter map[state.CharacterID]state.Tags
	characters      stablebimap.BiMap[state.PlayerID, state.CharacterID]
}

// NewCharacterDirectory makes an empty directory.
func NewCharacterDirectory() *CharacterDirectory {
	return &CharacterDirectory{tagsOfCharacter: map[state.CharacterID]state.Tags{}}
}

// LoadFromCopies reads who plays whom from the published copy of the world, and the characters
// that the published copies of the zonelayers hold, which is how the directory starts after a
// restart: the cluster has been made and has not run, so no event comes between the read and the
// run. An engine that published no copy has nothing. It returns the characters that a person plays,
// for each zonelayer that holds any.
func (d *CharacterDirectory) LoadFromCopies(
	source stable.LatestCopySource, worldID sim.StateID, zoneLayerIDs []sim.StateID,
) map[sim.StateID][]state.CharacterID {
	d.mu.Lock()
	defer d.mu.Unlock()
	if w, ok := source.LatestCopy(worldID).(*world.State); ok {
		for _, playerID := range w.PlayerIDs() {
			characterID, _ := w.CharacterOfPlayer(playerID)
			d.characters.Link(playerID, characterID)
		}
	}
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

// ApplyEvent takes an event of the engine into the directory and returns the players whose tags it
// changed. A player that joined plays the character it was given, until it leaves; a character that
// enters a zonelayer is in it, whatever it was before, and one that leaves is in none, unless it
// has entered another since.
func (d *CharacterDirectory) ApplyEvent(from sim.StateID, event sim.Event) []state.PlayerID {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch e := event.(type) {
	case worldevent.PlayerJoined:
		d.characters.Link(e.PlayerID, e.CharacterID)
		return []state.PlayerID{e.PlayerID}
	case worldevent.PlayerLeft:
		d.characters.UnlinkByV2(e.CharacterID) // not the character that the player has since
		return []state.PlayerID{e.PlayerID}
	case zonelayerevent.CharacterEntered:
		d.tagsOfCharacter[e.CharacterID] = state.NewTags(
			state.Tag{Kind: state.ZoneTagKind, ID: uint64(e.ZoneID)},
			state.Tag{Kind: state.ZoneLayerTagKind, ID: uint64(from)},
		)
		return d.playersOf(e.CharacterID)
	case zonelayerevent.CharacterLeft:
		current := d.tagsOfCharacter[e.CharacterID]
		if layer, ok := current.IDOfKind(state.ZoneLayerTagKind); ok && layer == uint64(from) {
			delete(d.tagsOfCharacter, e.CharacterID)
			return d.playersOf(e.CharacterID)
		}
	}
	return nil
}

// ApplyEngineRetirement forgets where the characters were that were in a zonelayer, or in a zone,
// that retired, and returns the players of those that a player plays: the place is gone, and so
// is what the directory kept of them.
func (d *CharacterDirectory) ApplyEngineRetirement(engine sim.StateID) []state.PlayerID {
	d.mu.Lock()
	defer d.mu.Unlock()
	var gone []state.CharacterID
	for id, tags := range d.tagsOfCharacter {
		layer, _ := tags.IDOfKind(state.ZoneLayerTagKind)
		zone, _ := tags.IDOfKind(state.ZoneTagKind)
		if layer == uint64(engine) || zone == uint64(engine) {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	var players []state.PlayerID
	for _, id := range gone {
		delete(d.tagsOfCharacter, id)
		players = append(players, d.playersOf(id)...)
	}
	return players
}

// TagsOfCharacter returns the tags of where the character is, and none when it is in no zonelayer.
func (d *CharacterDirectory) TagsOfCharacter(id state.CharacterID) state.Tags {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.tagsOfCharacter[id]
}

// CharacterOfPlayer returns the character that the player plays, when it plays one.
func (d *CharacterDirectory) CharacterOfPlayer(id state.PlayerID) (state.CharacterID, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.characters.GetByV1(id)
}

// TagsOfPlayer returns the tags of the player: who it is, and when it plays a character, which one
// and where it is.
func (d *CharacterDirectory) TagsOfPlayer(id state.PlayerID) []state.Tag {
	d.mu.RLock()
	defer d.mu.RUnlock()
	tags := []state.Tag{{Kind: state.PlayerTagKind, ID: uint64(id)}}
	if characterID, ok := d.characters.GetByV1(id); ok {
		tags = append(tags, state.Tag{Kind: state.CharacterTagKind, ID: uint64(characterID)})
		tags = append(tags, d.tagsOfCharacter[characterID].All()...)
	}
	return tags
}

// playersOf is the player that plays the character, if one does, as a list of what changed. The
// caller holds the lock.
func (d *CharacterDirectory) playersOf(id state.CharacterID) []state.PlayerID {
	if playerID, ok := d.characters.GetByV2(id); ok {
		return []state.PlayerID{playerID}
	}
	return nil
}
