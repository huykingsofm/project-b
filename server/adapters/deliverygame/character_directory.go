package deliverygame

import (
	"slices"
	"sync"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/hidden"
	hiddenevent "github.com/huykingsofm/project-b/server/game/sim/state/hidden/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	worldevent "github.com/huykingsofm/project-b/server/game/sim/state/world/event"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	zonelayerevent "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/shared/stablebimap"
)

// bodyKey names a body: the engine of the zonelayer that holds it, and its entity.
type bodyKey struct {
	zoneLayer sim.StateID
	entity    state.EntityID
}

// place is where a character is: the zone and the zonelayer it is in. Where its body is and how far
// it sees are in the index of the viewers of the zonelayer.
type place struct{ zone, zoneLayer sim.StateID }

// tags is the tags of the place.
func (place place) tags() state.Tags {
	return state.NewTags(
		state.Tag{Kind: state.ZoneTagKind, ID: uint64(place.zone)},
		state.Tag{Kind: state.ZoneLayerTagKind, ID: uint64(place.zoneLayer)},
	)
}

// CharacterDirectory says which character each player plays, and where each character is: for
// each, its zone and zonelayer, where its body is, and how far it sees. It is kept in memory and
// never saved: the truth is in the states, and it is read from them when the server starts
// (LoadFromCopies) and kept by their events after (ApplyEvent and Track, which are for the
// goroutine of the hub). Any goroutine may read it: the gateway looks at it for each command of a
// client.
type CharacterDirectory struct {
	mu     sync.RWMutex
	places map[state.CharacterID]place
	bodies map[bodyKey]state.CharacterID
	// viewers is the characters of each zonelayer with where they are and how far they see, to
	// find the ones that an event may be told to
	viewers map[sim.StateID]*zonelayer.Viewers
	// watchers is, for each entity of a zonelayer that moved, the owners of the sight that sees it
	// (a group whose characters share their sight, or a character that sees by itself), kept by
	// the events that say an entity came into sight or left it, so that a move is told without
	// looking for the characters again. An entity has no entry until its first move after any
	// character entered or left the zonelayer, when the entries are made again.
	watchers   map[sim.StateID]map[state.EntityID][]state.SightOwner
	characters stablebimap.BiMap[state.PlayerID, state.CharacterID]
	// hidden is the characters that the hidden engine holds
	hidden map[state.CharacterID]struct{}
}

// NewCharacterDirectory makes an empty directory.
func NewCharacterDirectory() *CharacterDirectory {
	return &CharacterDirectory{
		places:   map[state.CharacterID]place{},
		bodies:   map[bodyKey]state.CharacterID{},
		viewers:  map[sim.StateID]*zonelayer.Viewers{},
		watchers: map[sim.StateID]map[state.EntityID][]state.SightOwner{},
		hidden:   map[state.CharacterID]struct{}{},
	}
}

// LoadFromCopies reads who plays whom from the published copy of the world, the characters that
// the published copy of its hidden engine holds, and the characters that the published copies of
// the zonelayers hold, which is how the directory starts after a
// restart: the cluster has been made and has not run, so no event comes between the read and the
// run. An engine that published no copy has nothing. It returns the characters that a person plays,
// for each zonelayer that holds any.
func (characterDirectory *CharacterDirectory) LoadFromCopies(
	source stable.LatestCopySource, worldID sim.StateID, zoneLayerIDs []sim.StateID,
) map[sim.StateID][]state.CharacterID {
	characterDirectory.mu.Lock()
	defer characterDirectory.mu.Unlock()
	if w, ok := source.LatestCopy(worldID).(*world.State); ok {
		for _, playerID := range w.PlayerIDs() {
			characterID, _ := w.CharacterOfPlayer(playerID)
			characterDirectory.characters.Link(playerID, characterID)
		}
		if h, ok := source.LatestCopy(w.HiddenID()).(*hidden.State); ok {
			for _, characterID := range h.CharacterIDs() {
				characterDirectory.hidden[characterID] = struct{}{}
			}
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
			var at state.Vec
			if body, ok := layer.CharacterEntityByCharacterID(characterID); ok {
				at = body.Position()
				characterDirectory.bodies[bodyKey{id, body.ID()}] = characterID
			}
			var sight int32
			var group state.GroupID
			if c, ok := layer.CharacterByID(characterID); ok {
				sight = c.FinalStats(layer.Tick()).SightUnits
				group = c.SightOwner().Group
			}
			characterDirectory.setPlace(characterID, place{zone: layer.ZoneID(), zoneLayer: id}, at,
				sight, group)
		}
	}
	return playedCharacterIDsByZoneLayer
}

// ApplyEvent takes an event of the engine into the directory and returns the players whose tags it
// changed. A player that joined plays the character it was given, until it leaves; a character that
// enters a zonelayer is in it, whatever it was before, and one that leaves is in none, unless it
// has entered another since. It keeps where each body is and how far it sees, and who sees each
// entity that moved (the events of sight say who comes into sight and who leaves it). The hub
// calls it for each event before it asks where the event goes, so what the directory holds then is
// what the zonelayer had when it emitted the event.
func (characterDirectory *CharacterDirectory) ApplyEvent(from sim.StateID,
	event sim.Event) []state.PlayerID {
	characterDirectory.mu.Lock()
	defer characterDirectory.mu.Unlock()
	switch e := event.(type) {
	case worldevent.PlayerCharacterCreated:
		characterDirectory.characters.Link(e.PlayerID, e.CharacterID)
		return []state.PlayerID{e.PlayerID}
	case worldevent.PlayerLeft:
		// not the character that the player has since
		characterDirectory.characters.UnlinkByV2(e.CharacterID)
		return []state.PlayerID{e.PlayerID}
	case zonelayerevent.CharacterEntered:
		var group state.GroupID
		if e.Group.IsSharing() {
			group = e.Group.ID
		}
		characterDirectory.setPlace(
			e.CharacterID, place{zone: e.ZoneID, zoneLayer: from}, e.Pos, e.Stats.SightUnits, group,
		)
		characterDirectory.bodies[bodyKey{from, e.EntityID}] = e.CharacterID
		characterDirectory.followWatchers(from, e)
		return characterDirectory.playersOf(e.CharacterID)
	case zonelayerevent.CharacterLeft:
		characterDirectory.followWatchers(from, e)
		delete(characterDirectory.bodies, bodyKey{from, e.EntityID})
		if current, ok := characterDirectory.places[e.CharacterID]; ok &&
			current.zoneLayer == from {
			characterDirectory.dropPlace(e.CharacterID)
			return characterDirectory.playersOf(e.CharacterID)
		}
	case hiddenevent.CharacterHidden:
		characterDirectory.hidden[e.CharacterID] = struct{}{}
	case hiddenevent.CharacterShown:
		delete(characterDirectory.hidden, e.CharacterID)
	case hiddenevent.CharacterRemoved:
		delete(characterDirectory.hidden, e.CharacterID)
	case zonelayerevent.EntityMoved:
		if id, ok := characterDirectory.bodies[bodyKey{from, e.EntityID}]; ok && len(e.Path) > 0 {
			if viewer, ok := characterDirectory.viewer(from, id); ok {
				characterDirectory.viewers[from].Set(id, e.Path[len(e.Path)-1], viewer.Sight,
					viewer.Group)
			}
		}
	case zonelayerevent.CharacterOwnChanged:
		if viewer, ok := characterDirectory.viewer(from, e.CharacterID); ok {
			characterDirectory.viewers[from].Set(e.CharacterID, viewer.At, e.Stats.SightUnits,
				viewer.Group)
		}
	case zonelayerevent.CharacterStatChanged:
		if viewer, ok := characterDirectory.viewer(from, e.CharacterID); ok &&
			e.Stat == state.StatSightUnits {
			characterDirectory.viewers[from].Set(e.CharacterID, viewer.At, e.After, viewer.Group)
		}
	case zonelayerevent.EntityEnteredSight, zonelayerevent.EntityLeftSight,
		zonelayerevent.ItemDisappeared, zonelayerevent.StaticEntityRemoved:
		characterDirectory.followWatchers(from, e)
	}
	return nil
}

// ApplyEngineRetirement forgets where the characters were that were in a zonelayer, or in a zone,
// that retired, and returns the players of those that a player plays: the place is gone, and so
// is what the directory kept of them.
func (characterDirectory *CharacterDirectory) ApplyEngineRetirement(
	engine sim.StateID,
) []state.PlayerID {
	characterDirectory.mu.Lock()
	defer characterDirectory.mu.Unlock()
	var gone []state.CharacterID
	for id, p := range characterDirectory.places {
		if p.zoneLayer == engine || p.zone == engine {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	var players []state.PlayerID
	for _, id := range gone {
		characterDirectory.dropPlace(id)
		players = append(players, characterDirectory.playersOf(id)...)
	}
	for key := range characterDirectory.bodies {
		if key.zoneLayer == engine {
			delete(characterDirectory.bodies, key)
		}
	}
	delete(characterDirectory.viewers, engine)
	delete(characterDirectory.watchers, engine)
	return players
}

// TagsOfCharacter returns the tags of where the character is and what it sees, and none when it is
// in no zonelayer.
func (characterDirectory *CharacterDirectory) TagsOfCharacter(id state.CharacterID) state.Tags {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	p, ok := characterDirectory.places[id]
	if !ok {
		return state.Tags{}
	}
	return p.tags()
}

// CharacterOfPlayer returns the character that the player plays, when it plays one.
func (characterDirectory *CharacterDirectory) CharacterOfPlayer(
	id state.PlayerID,
) (state.CharacterID, bool) {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	return characterDirectory.characters.GetByV1(id)
}

// PlayerOfCharacter returns the player that plays the character, when one does.
func (characterDirectory *CharacterDirectory) PlayerOfCharacter(
	id state.CharacterID,
) (state.PlayerID, bool) {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	return characterDirectory.characters.GetByV2(id)
}

// HiddenCharacterIDs returns the characters that the hidden engine holds, in the order of their
// IDs.
func (characterDirectory *CharacterDirectory) HiddenCharacterIDs() []state.CharacterID {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	ids := make([]state.CharacterID, 0, len(characterDirectory.hidden))
	for id := range characterDirectory.hidden {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// IsHidden reports whether the hidden engine holds the character.
func (characterDirectory *CharacterDirectory) IsHidden(id state.CharacterID) bool {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	_, hidden := characterDirectory.hidden[id]
	return hidden
}

// TagsOfPlayer returns the tags of the player: who it is, and when it plays a character, which one
// and where it is.
func (characterDirectory *CharacterDirectory) TagsOfPlayer(id state.PlayerID) []state.Tag {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	tags := []state.Tag{{Kind: state.PlayerTagKind, ID: uint64(id)}}
	if characterID, ok := characterDirectory.characters.GetByV1(id); ok {
		tags = append(tags, state.Tag{Kind: state.CharacterTagKind, ID: uint64(characterID)})
		if p, ok := characterDirectory.places[characterID]; ok {
			tags = append(tags, p.tags().All()...)
			if viewer, ok := characterDirectory.viewer(p.zoneLayer, characterID); ok &&
				viewer.Group != 0 {
				tags = append(tags, state.Tag{
					Kind: state.SharedGroupTagKind, ID: uint64(viewer.Group),
				})
			}
		}
	}
	return tags
}

// playersOf is the player that plays the character, if one does, as a list of what changed. The
// caller holds the lock.
func (characterDirectory *CharacterDirectory) playersOf(id state.CharacterID) []state.PlayerID {
	if playerID, ok := characterDirectory.characters.GetByV2(id); ok {
		return []state.PlayerID{playerID}
	}
	return nil
}

// OwnersSeeing returns the owners of a zonelayer whose sight touches any of the areas, each once:
// the ones that the events about what the areas cover (a footprint) are told to. An owner is a
// group, when the character sees by its group, and the character otherwise. The index finds the
// bodies within the farthest sight of an area, and the sight of each chooses among them.
func (characterDirectory *CharacterDirectory) OwnersSeeing(
	zoneLayer sim.StateID, areas ...state.Rect,
) []state.SightOwner {
	characterDirectory.mu.RLock()
	defer characterDirectory.mu.RUnlock()
	return state.SightOwners(characterDirectory.appendOwnersSeeing(nil, zoneLayer,
		areas)).Distinct()
}

// appendOwnersSeeing adds to `into` the owners that see any of the areas. The caller holds the
// lock.
func (characterDirectory *CharacterDirectory) appendOwnersSeeing(
	into []state.SightOwner, zoneLayer sim.StateID, areas []state.Rect,
) []state.SightOwner {
	if index := characterDirectory.viewers[zoneLayer]; index != nil {
		for viewer := range index.Seeing(areas...) {
			into = append(into, viewer.Owner())
		}
	}
	return into
}

// WatchersOfMove returns the owners that an EntityMoved is told to: the ones that saw a part of the
// entity where it was, and the ones that see a part of it where it is (by its footprints), and the
// owner of the character whose body it
// is. The ones that see it only where it is are told the whole entity as well, by the events of the
// zonelayer. The list is the one that the directory keeps, which the caller only reads.
func (characterDirectory *CharacterDirectory) WatchersOfMove(
	from sim.StateID, moved zonelayerevent.EntityMoved,
) []state.SightOwner {
	characterDirectory.mu.Lock()
	defer characterDirectory.mu.Unlock()
	if watchers, known := characterDirectory.watchers[from][moved.EntityID]; known {
		return watchers
	}
	// the first move since the watchers were forgotten: the ones that see it where it ended are
	// kept, with the owner of its own character, and the ones that saw it where it began are told
	// of this move only, since the events of sight tell the others when they lose it
	kept := characterDirectory.appendOwnersSeeing(nil, from, moved.Footprint)
	if own, isBody := characterDirectory.bodies[bodyKey{from, moved.EntityID}]; isBody {
		if viewer, ok := characterDirectory.viewer(from, own); ok {
			kept = append(kept, viewer.Owner())
		} else {
			kept = append(kept, state.SightOwnerOfCharacter(own))
		}
	}
	kept = state.SightOwners(kept).Distinct()
	if characterDirectory.watchers[from] == nil {
		characterDirectory.watchers[from] = map[state.EntityID][]state.SightOwner{}
	}
	characterDirectory.watchers[from][moved.EntityID] = kept
	return state.SightOwners(
		characterDirectory.appendOwnersSeeing(slices.Clone(kept), from, moved.FromFootprint),
	).Distinct()
}

// followWatchers takes into the watchers what an event says of who sees whom. The caller holds the
// lock.
func (characterDirectory *CharacterDirectory) followWatchers(from sim.StateID, event sim.Event) {
	switch e := event.(type) {
	case zonelayerevent.EntityEnteredSight:
		if known, ok := characterDirectory.watchers[from][e.Entity.ID]; ok {
			for _, owner := range e.Owners {
				if !slices.Contains(known, owner) {
					known = append(known, owner)
				}
			}
			characterDirectory.watchers[from][e.Entity.ID] = known
		}
	case zonelayerevent.EntityLeftSight:
		if known, ok := characterDirectory.watchers[from][e.EntityID]; ok {
			for _, owner := range e.Owners {
				known = slices.DeleteFunc(known, func(other state.SightOwner) bool {
					return other == owner
				})
			}
			characterDirectory.watchers[from][e.EntityID] = known
		}
	case zonelayerevent.CharacterEntered, zonelayerevent.CharacterLeft:
		delete(characterDirectory.watchers, from)
	case zonelayerevent.ItemDisappeared:
		delete(characterDirectory.watchers[from], e.EntityID)
	case zonelayerevent.StaticEntityRemoved:
		delete(characterDirectory.watchers[from], e.EntityID)
	}
}

// setPlace keeps where a character is, where its body is, how far it sees and the group whose sight
// it shares (0: none), and files it in the index of its zonelayer. The caller holds the lock.
func (characterDirectory *CharacterDirectory) setPlace(
	id state.CharacterID, p place, at state.Vec, sight int32, group state.GroupID,
) {
	if old, ok := characterDirectory.places[id]; ok && old.zoneLayer != p.zoneLayer {
		characterDirectory.unfile(id, old.zoneLayer)
	}
	characterDirectory.places[id] = p
	index := characterDirectory.viewers[p.zoneLayer]
	if index == nil {
		made, err := zonelayer.NewViewers()
		if err != nil {
			return
		}
		index = &made
		characterDirectory.viewers[p.zoneLayer] = index
	}
	index.Set(id, at, sight, group)
}

// viewer is where a character is and how far it sees, in the index of its zonelayer. The caller
// holds the lock.
func (characterDirectory *CharacterDirectory) viewer(
	zoneLayer sim.StateID, id state.CharacterID,
) (zonelayer.Viewer, bool) {
	if index := characterDirectory.viewers[zoneLayer]; index != nil {
		return index.Get(id)
	}
	return zonelayer.Viewer{}, false
}

// dropPlace forgets where a character is. The caller holds the lock.
func (characterDirectory *CharacterDirectory) dropPlace(id state.CharacterID) {
	if old, ok := characterDirectory.places[id]; ok {
		characterDirectory.unfile(id, old.zoneLayer)
		delete(characterDirectory.places, id)
	}
}

// unfile takes a character out of the index of a zonelayer. The caller holds the lock.
func (characterDirectory *CharacterDirectory) unfile(id state.CharacterID, zoneLayer sim.StateID) {
	if index := characterDirectory.viewers[zoneLayer]; index != nil {
		index.Remove(id)
	}
}
