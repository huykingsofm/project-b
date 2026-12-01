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

// bodyKey names a body: the engine of the zonelayer that holds it, and its entity.
type bodyKey struct {
	zoneLayer sim.StateID
	entity    state.EntityID
}

// place is where a character is: the zone and the zonelayer it is in, and where its body is.
type place struct {
	zone, zoneLayer sim.StateID
	pos             state.Vec
}

// tags is the tags of the place.
func (p place) tags() state.Tags {
	return state.NewTags(
		state.Tag{Kind: state.ZoneTagKind, ID: uint64(p.zone)},
		state.Tag{Kind: state.ZoneLayerTagKind, ID: uint64(p.zoneLayer)},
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
	// watchers is, for each entity of a zonelayer that moved, the characters that see it, kept by
	// the events that say an entity came into sight or left it, so that a move is told without
	// looking for the characters again. An entity has no entry until its first move after any
	// character entered or left the zonelayer, when the entries are made again.
	watchers   map[sim.StateID]map[state.EntityID][]state.CharacterID
	characters stablebimap.BiMap[state.PlayerID, state.CharacterID]
}

// NewCharacterDirectory makes an empty directory.
func NewCharacterDirectory() *CharacterDirectory {
	return &CharacterDirectory{
		places:   map[state.CharacterID]place{},
		bodies:   map[bodyKey]state.CharacterID{},
		viewers:  map[sim.StateID]*zonelayer.Viewers{},
		watchers: map[sim.StateID]map[state.EntityID][]state.CharacterID{},
	}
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
			p := place{zone: layer.ZoneID(), zoneLayer: id}
			if body, ok := layer.CharacterEntityByCharacterID(characterID); ok {
				p.pos = body.Position()
				d.bodies[bodyKey{id, body.ID()}] = characterID
			}
			var sight int32
			if c, ok := layer.CharacterByID(characterID); ok {
				sight = c.SightUnits()
			}
			d.setPlace(characterID, p, sight)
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
		return d.playersOf(e.CharacterID) // its place was set when the event was resolved (Track)
	case zonelayerevent.CharacterLeft:
		delete(d.bodies, bodyKey{from, e.EntityID})
		if current, ok := d.places[e.CharacterID]; ok && current.zoneLayer == from {
			d.dropPlace(e.CharacterID)
			return d.playersOf(e.CharacterID)
		}
	}
	return nil
}

// Track keeps where a body is and how far it sees from an event, for the ones that say it, and who
// sees each entity from the events of sight. The events of a tick are resolved before any of them
// is applied, so this is called as each is resolved, to resolve it with the places that the
// zonelayer had when it emitted it. ApplyEvent leaves these events to it.
func (d *CharacterDirectory) Track(from sim.StateID, event sim.Event) {
	switch event.(type) {
	case zonelayerevent.CharacterEntered, zonelayerevent.EntityMoved,
		zonelayerevent.CharacterSightChanged, zonelayerevent.EntityEnteredSight,
		zonelayerevent.EntityLeftSight, zonelayerevent.CharacterLeft,
		zonelayerevent.ItemDisappeared, zonelayerevent.StaticEntityRemoved:
		d.mu.Lock()
		d.track(from, event)
		d.followWatchers(from, event)
		d.mu.Unlock()
	}
}

// track is Track for the events that set a place. The caller holds the lock.
func (d *CharacterDirectory) track(from sim.StateID, event sim.Event) {
	switch e := event.(type) {
	case zonelayerevent.CharacterEntered:
		d.setPlace(e.CharacterID, place{zone: e.ZoneID, zoneLayer: from, pos: e.Pos}, e.Sight)
		d.bodies[bodyKey{from, e.EntityID}] = e.CharacterID
	case zonelayerevent.EntityMoved:
		characterID, ok := d.bodies[bodyKey{from, e.EntityID}]
		if !ok || len(e.Path) == 0 {
			return
		}
		p := d.places[characterID]
		p.pos = e.Path[len(e.Path)-1]
		sight, _ := d.viewers[from].Sight(characterID)
		d.setPlace(characterID, p, sight)
	case zonelayerevent.CharacterSightChanged:
		if p, ok := d.places[e.CharacterID]; ok && p.zoneLayer == from {
			d.setPlace(e.CharacterID, p, e.Sight)
		}
	}
}

// ApplyEngineRetirement forgets where the characters were that were in a zonelayer, or in a zone,
// that retired, and returns the players of those that a player plays: the place is gone, and so
// is what the directory kept of them.
func (d *CharacterDirectory) ApplyEngineRetirement(engine sim.StateID) []state.PlayerID {
	d.mu.Lock()
	defer d.mu.Unlock()
	var gone []state.CharacterID
	for id, p := range d.places {
		if p.zoneLayer == engine || p.zone == engine {
			gone = append(gone, id)
		}
	}
	slices.Sort(gone)
	var players []state.PlayerID
	for _, id := range gone {
		d.dropPlace(id)
		players = append(players, d.playersOf(id)...)
	}
	for key := range d.bodies {
		if key.zoneLayer == engine {
			delete(d.bodies, key)
		}
	}
	delete(d.viewers, engine)
	delete(d.watchers, engine)
	return players
}

// TagsOfCharacter returns the tags of where the character is and what it sees, and none when it is
// in no zonelayer.
func (d *CharacterDirectory) TagsOfCharacter(id state.CharacterID) state.Tags {
	d.mu.RLock()
	defer d.mu.RUnlock()
	p, ok := d.places[id]
	if !ok {
		return state.Tags{}
	}
	return p.tags()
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
		if p, ok := d.places[characterID]; ok {
			tags = append(tags, p.tags().All()...)
		}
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

// CharactersSeeing returns the characters of a zonelayer whose sight reaches any of the points,
// each once: the ones that the events about those points are told to. The index finds the bodies
// within the farthest sight of a point, and the sight of each chooses among them.
func (d *CharacterDirectory) CharactersSeeing(
	zoneLayer sim.StateID, points ...state.Vec,
) []state.CharacterID {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var seeing []state.CharacterID
	for _, at := range points {
		seeing = d.charactersSeeing(zoneLayer, at, seeing)
	}
	return seeing
}

// charactersSeeing adds to `into` the characters that see the point, and that are not in it yet.
// The caller holds the lock.
func (d *CharacterDirectory) charactersSeeing(
	zoneLayer sim.StateID, at state.Vec, into []state.CharacterID,
) []state.CharacterID {
	index := d.viewers[zoneLayer]
	if index == nil {
		return into
	}
	for id := range index.Seeing(at) {
		if !slices.Contains(into, id) {
			into = append(into, id)
		}
	}
	return into
}

// WatchersOfMove returns the characters that an EntityMoved is told to: the ones that saw the
// entity where it was, and the ones that see it where it is, and the character whose body it is.
// The ones that see it only where it is are told the whole entity as well, by the events of the
// zonelayer.
func (d *CharacterDirectory) WatchersOfMove(
	from sim.StateID, moved zonelayerevent.EntityMoved,
) []state.CharacterID {
	d.mu.Lock()
	defer d.mu.Unlock()
	last := moved.Path[len(moved.Path)-1]
	own, isBody := d.bodies[bodyKey{from, moved.EntityID}]
	watchers, known := d.watchers[from][moved.EntityID]
	if !known {
		// the first move since the watchers were forgotten: look for them where it ended, and where
		// it began for the ones that the events do not tell of leaving
		whole := d.charactersSeeing(from, moved.From, nil)
		watchers = d.charactersSeeing(from, last, nil)
		if d.watchers[from] == nil {
			d.watchers[from] = map[state.EntityID][]state.CharacterID{}
		}
		d.watchers[from][moved.EntityID] = slices.Clone(watchers)
		for _, id := range whole {
			if !slices.Contains(watchers, id) {
				watchers = append(watchers, id)
			}
		}
	}
	if isBody && !slices.Contains(watchers, own) {
		watchers = append(slices.Clone(watchers), own)
	}
	return watchers
}

// followWatchers takes into the watchers what an event says of who sees whom. The caller holds the
// lock.
func (d *CharacterDirectory) followWatchers(from sim.StateID, event sim.Event) {
	switch e := event.(type) {
	case zonelayerevent.EntityEnteredSight:
		if known, ok := d.watchers[from][e.Entity.ID]; ok {
			for _, id := range e.Viewers {
				if !slices.Contains(known, id) {
					known = append(known, id)
				}
			}
			d.watchers[from][e.Entity.ID] = known
		}
	case zonelayerevent.EntityLeftSight:
		if known, ok := d.watchers[from][e.EntityID]; ok {
			for _, id := range e.Viewers {
				known = slices.DeleteFunc(known, func(other state.CharacterID) bool {
					return other == id
				})
			}
			d.watchers[from][e.EntityID] = known
		}
	case zonelayerevent.CharacterEntered, zonelayerevent.CharacterLeft:
		delete(d.watchers, from)
	case zonelayerevent.ItemDisappeared:
		delete(d.watchers[from], e.EntityID)
	case zonelayerevent.StaticEntityRemoved:
		delete(d.watchers[from], e.EntityID)
	}
}

// setPlace keeps where a character is and how far it sees, and files it in the index of its
// zonelayer. The caller holds the lock.
func (d *CharacterDirectory) setPlace(id state.CharacterID, p place, sight int32) {
	if old, ok := d.places[id]; ok && old.zoneLayer != p.zoneLayer {
		d.unfile(id, old.zoneLayer)
	}
	d.places[id] = p
	index := d.viewers[p.zoneLayer]
	if index == nil {
		made, err := zonelayer.NewViewers()
		if err != nil {
			return
		}
		index = &made
		d.viewers[p.zoneLayer] = index
	}
	index.Set(id, p.pos, sight)
}

// dropPlace forgets where a character is. The caller holds the lock.
func (d *CharacterDirectory) dropPlace(id state.CharacterID) {
	if old, ok := d.places[id]; ok {
		d.unfile(id, old.zoneLayer)
		delete(d.places, id)
	}
}

// unfile takes a character out of the index of a zonelayer. The caller holds the lock.
func (d *CharacterDirectory) unfile(id state.CharacterID, zoneLayer sim.StateID) {
	if index := d.viewers[zoneLayer]; index != nil {
		index.Remove(id)
	}
}
