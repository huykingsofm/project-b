// Package zone holds the state of a zone: the map, and the zonelayers it runs. It follows the same
// rules as the state of a zonelayer: data and nothing else, changed only through its own methods,
// with events of its own.
//
// The zone also holds entities that belong to it and not to one of its zonelayers, such as the
// exits of its map: they stand in every zonelayer of the zone at once. The ID of an entity is
// unique in the scope that holds it, so an ID of the zone and an ID of one of its zonelayers can be
// the same number.
//
// The zone does not keep count of who is in its zonelayers. An action that needs a count reads it
// from what the zonelayers published.
package zone

import (
	"iter"
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
	"github.com/huykingsofm/project-b/shared/ring"
	"github.com/huykingsofm/project-b/shared/stablemap"
	"github.com/huykingsofm/project-b/shared/table"
)

// chatKeep is how many messages a zone keeps of what was said in it.
const chatKeep = 100

// TagZoneLayer is the first byte of the tag that the zone gives its request for a zonelayer, which
// the cluster gives back with the answer; ZoneLayerTag writes the rest.
const TagZoneLayer byte = 1

// ZoneLayerTag is the tag of a request for a zonelayer with room for capacity characters: the
// answer of the cluster names the engine and the tag says what room it has.
func ZoneLayerTag(capacity int32) []byte {
	var w binary.Writer
	w.Uvarint(uint64(TagZoneLayer))
	w.Varint(int64(capacity))
	return w.B
}

// ChatMessage is something a character said in the zone.
type ChatMessage struct {
	fromID state.CharacterID
	text   string
	tick   uint64
}

// NewChatMessage makes a message that a character said in a zone at a tick.
func NewChatMessage(fromID state.CharacterID, text string, tick uint64) ChatMessage {
	return ChatMessage{
		fromID: fromID, text: text, tick: tick,
	}
}

// State is the state of a zone.
type State struct {
	// Data.
	worldID    sim.StateID
	tick       uint64
	tickMs     uint32 // how long a tick of the engine is, in milliseconds (0: not told)
	tiles      *tilemap.TileMap
	entities   table.Table[state.EntityID, state.Entity]
	zoneLayers stablemap.Map[sim.StateID, ZoneLayerSlot]
	chat       ring.Ring[ChatMessage]

	// statics are the static entities that every zonelayer of the zone puts on its map when it is
	// made: the zone keeps what the map starts with. The list is never changed.
	statics []state.StaticSpec

	// lastEntityID is the number that the last entity of the zone was given, counted up from 1.
	lastEntityID uint64

	// Events: not data, never cloned.
	events sim.Events[sim.Event]
}

// NewState makes the state of a zone with no zonelayer and no exit, on a map. The world joins it to
// other zones with exits while the game runs (AddExit).
func NewState(worldID sim.StateID, tiles *tilemap.TileMap) *State {
	s := &State{
		worldID: worldID, tiles: tiles,
		chat: ring.New[ChatMessage](chatKeep),
	}
	return s
}

// WithStatics sets the static entities that every zonelayer of the zone starts with, and returns
// the state. The zone keeps the list as it is given.
func (s *State) WithStatics(statics []state.StaticSpec) *State {
	s.statics = statics
	return s
}

// Statics are the static entities that a zonelayer of the zone starts with.
func (s *State) Statics() []state.StaticSpec { return s.statics }

// ExitEntityByID returns the entity with the ID when it is an exit.
func (s *State) ExitEntityByID(entityID state.EntityID) (entity.ExitEntity, bool) {
	e, ok := s.entities.Get(entityID)
	if !ok {
		return entity.ExitEntity{}, false
	}
	exit, ok := e.(entity.ExitEntity)
	return exit, ok
}

// View returns what a viewer may see of the zone: its map and its exits, which every viewer sees.
func (s *State) View(_ state.Tags) ZoneView {
	view := ZoneView{
		TickMs:      s.tickMs,
		WidthCells:  s.tiles.WidthCells(),
		HeightCells: s.tiles.HeightCells(),
		Walls:       s.tiles.WallBits(),
	}
	for _, e := range s.entities.All() {
		if exit, ok := e.(entity.ExitEntity); ok {
			view.Exits = append(view.Exits, ExitView{
				ID: exit.ID(), Area: exit.Area(), ToZoneID: exit.ToZoneID(),
				Arrival: exit.Arrival(),
			})
		}
	}
	return view
}

// TileMap returns the map of the zone.
func (s *State) TileMap() tilemap.ReadOnlyTileMap { return s.tiles }

// ZoneLayerSlots returns the zonelayers of the zone, in order, with the room each has.
func (s *State) ZoneLayerSlots() iter.Seq2[sim.StateID, ZoneLayerSlot] {
	return s.zoneLayers.All()
}

// AdvanceTick takes the state to the next tick.
func (s *State) AdvanceTick() { s.tick++ }

// WorldID is the ID of the world that the zone is in.
func (s *State) WorldID() sim.StateID { return s.worldID }

// Type is the type of the state of a zone.
func (s *State) Type() sim.StateType { return state.ZoneType }

// Tick is the tick that the state is at.
func (s *State) Tick() uint64 { return s.tick }

// TickPeriod is how long a tick of the engine of this state is, or 0 when the state was given none
// and its engine ticks at the period of the cluster.
func (s *State) TickPeriod() time.Duration { return state.PeriodOf(s.tickMs) }

// TickMs is the length of a tick in milliseconds: 0 when the state was given none.
func (s *State) TickMs() uint32 { return s.tickMs }

// WithTickMs gives the state the length of a tick of its engine, in milliseconds, and returns it.
func (s *State) WithTickMs(ms uint32) *State {
	s.tickMs = ms
	return s
}

// Clone returns a copy of the data that shares nothing with the state, and has no event: what the
// engine publishes for the other engines to read.
func (s *State) Clone() sim.State { return s.clone() }

// TakeEvents returns the events of the tick and empties them.
func (s *State) TakeEvents() []sim.Event { return s.events.Take() }

// AddExit puts an exit in the zone: the area (in units, in the map) that leads to the zone
// toZoneID, where a character comes out at the position arrival of that zone. It returns the
// entity of the exit, and false, changing nothing, for an area that is empty or not in the map,
// and for a zone that is not a zone. The clients are told (ExitAdded).
func (s *State) AddExit(
	area state.Rect, toZoneID sim.StateID, arrival state.Vec,
) (state.EntityID, bool) {
	if !s.tiles.Holds(area) || toZoneID.Type() != state.ZoneType || toZoneID.Local() == 0 {
		return 0, false
	}
	s.lastEntityID++
	id := state.EntityID(s.lastEntityID)
	s.entities.Set(id, entity.NewExitEntity(id, area, toZoneID, arrival))
	s.events.Add(event.ExitAdded{EntityID: id, Area: area, ToZoneID: toZoneID, Arrival: arrival})
	return id, true
}

// AddSpawner puts a spawner in the zone: a place where monsters appear, with how many live there
// and how often one is made (the spec), what each is made from (the template) and the group that
// they are in. It returns the entity of the spawner, whose ID the zonelayers use for it too. The
// spawner is not in the view: no client is told of it.
func (s *State) AddSpawner(
	spec state.SpawnerSpec, template state.CharacterTemplate, group state.Group,
) entity.SpawnerEntity {
	s.lastEntityID++
	spawner := entity.NewSpawnerEntity(state.EntityID(s.lastEntityID), spec, template, group)
	s.entities.Set(spawner.ID(), spawner)
	return spawner
}

// SpawnerEntities returns the spawners of the zone, in the order they were added.
func (s *State) SpawnerEntities() iter.Seq[entity.SpawnerEntity] {
	return func(yield func(entity.SpawnerEntity) bool) {
		for _, e := range s.entities.All() {
			if spawner, ok := e.(entity.SpawnerEntity); ok && !yield(spawner) {
				return
			}
		}
	}
}

// AddZoneLayer makes the zone know a zonelayer with room for capacity characters.
func (s *State) AddZoneLayer(zoneLayerID sim.StateID, capacity int32) {
	s.zoneLayers.Set(zoneLayerID, ZoneLayerSlot{id: zoneLayerID, capacity: capacity})
}

// SendMessage records a message that was sent in the zone and tells the clients.
func (s *State) SendMessage(m ChatMessage) {
	s.chat.Add(m)
	s.events.Add(event.ChatMessageSent{FromID: m.fromID, Text: m.text, Tick: m.tick})
}

// ChatMessageCount is how many chat messages the zone keeps.
func (s *State) ChatMessageCount() int { return s.chat.Len() }

// ZoneLayerCount is how many zonelayers the zone knows.
func (s *State) ZoneLayerCount() int { return s.zoneLayers.Len() }

// HasZoneLayer reports whether the zone knows the zonelayer.
func (s *State) HasZoneLayer(zoneLayerID sim.StateID) bool {
	_, ok := s.zoneLayers.Get(zoneLayerID)
	return ok
}

// RemoveZoneLayer makes the zone forget a zonelayer.
func (s *State) RemoveZoneLayer(zoneLayerID sim.StateID) { s.zoneLayers.Delete(zoneLayerID) }

// HandleDirective takes the answer of the cluster to a request of the zone for a zonelayer: the
// zonelayer that was made is listed by the zone, which is the one that knows which zonelayers it
// has (R12), with the room that the tag of the request says. A zonelayer that could not be made is
// not listed.
func (s *State) HandleDirective(
	_ *sim.Context, _ *sim.ActionRegistry[*State], d sim.DirectiveResponse,
) {
	if d.Kind != sim.DirectiveCreateEngine || len(d.Tag) == 0 {
		return
	}
	if d.Failure != "" {
		logging.Warn("the zone asked for an engine that was not made", "failure", d.Failure)
		return
	}
	r := binary.NewReader(d.Tag)
	if r.Uvarint() != uint64(TagZoneLayer) {
		return
	}
	capacity := r.Int[int32]()
	if err := r.Err(); err != nil || d.Engine.Type() != state.ZoneLayerType {
		logging.Error("the zone got an answer that is not one of a zonelayer", "err", err)
		return
	}
	s.AddZoneLayer(d.Engine, capacity)
}

// Encode writes the data of the state: its tick, its map, its entities, the zonelayers it knows,
// what was said, and the number the next entity gets. The events are not data (R9) and are not
// written.
func (s *State) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(s.worldID))
	w.Uvarint(s.tick)
	w.Uvarint(uint64(s.tickMs))
	s.tiles.Encode(w)
	state.EncodeStaticSpecs(w, s.statics)
	w.Uvarint(uint64(s.entities.Len()))
	for _, e := range s.entities.All() {
		if err := entity.Encode(w, e); err != nil {
			return err
		}
	}
	w.Uvarint(uint64(s.zoneLayers.Len()))
	for id, slot := range s.zoneLayers.All() {
		w.Uvarint(uint64(id))
		w.Varint(int64(slot.capacity))
	}
	rows := s.chat.Rows()
	w.Uvarint(uint64(len(rows)))
	for _, m := range rows {
		w.Uvarint(uint64(m.fromID))
		w.String(m.text)
		w.Uvarint(m.tick)
	}
	w.Uvarint(s.lastEntityID)
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else.
func (s *State) Hash() uint64 {
	h := sim.NewHasher()
	h.U64(uint64(s.worldID))
	h.U64(s.tick)
	h.U64(uint64(s.tickMs))
	h.U64(s.lastEntityID)
	for _, st := range s.statics {
		h.U64(uint64(st.TypeID))
		h.U64(uint64(uint32(st.Origin.X)))
		h.U64(uint64(uint32(st.Origin.Y)))
	}
	for _, l := range s.zoneLayers.All() {
		h.U64(uint64(l.id))
		h.U64(uint64(uint32(l.capacity)))
	}
	for _, e := range s.entities.All() {
		e.Hash(&h)
	}
	h.U64(uint64(s.chat.Len()))
	return h.Sum()
}

// clone returns a copy of the data, with an empty event. The copy shares the map, which never
// changes.
func (s *State) clone() *State {
	return &State{
		worldID:      s.worldID,
		tick:         s.tick,
		tickMs:       s.tickMs,
		tiles:        s.tiles,
		statics:      s.statics,
		entities:     s.entities.Clone(),
		zoneLayers:   s.zoneLayers.Clone(),
		chat:         s.chat.Clone(),
		lastEntityID: s.lastEntityID,
	}
}

var _ ReadOnlyZoneState = (*State)(nil)

var _ sim.DirectiveHandler[*State] = (*State)(nil)

// ReadOnlyZoneState is the read methods of the state of a zone: what an action may use of a copy
// that another engine published, which it must never change (R5, R12).
type ReadOnlyZoneState interface {
	ExitEntityByID(entityID state.EntityID) (entity.ExitEntity, bool)
	// SpawnerEntities are the places where monsters appear, in the order they were added.
	SpawnerEntities() iter.Seq[entity.SpawnerEntity]
	WorldID() sim.StateID
	// TickMs is the length of a tick of the zone, in milliseconds (0: not told).
	TickMs() uint32
	TileMap() tilemap.ReadOnlyTileMap
	// Statics are the static entities that a zonelayer of the zone starts with. They are not to be
	// changed.
	Statics() []state.StaticSpec
	ZoneLayerSlots() iter.Seq2[sim.StateID, ZoneLayerSlot]
}

// ZoneLayerSlot is what a zone knows of one of its zonelayers: how many characters it takes.
type ZoneLayerSlot struct {
	id       sim.StateID
	capacity int32
}

// ID is the ID of the zonelayer.
func (z ZoneLayerSlot) ID() sim.StateID { return z.id }

// Capacity is how many characters the zonelayer takes.
func (z ZoneLayerSlot) Capacity() int32 { return z.capacity }
