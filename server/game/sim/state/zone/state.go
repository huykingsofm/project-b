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
	var writer binary.Writer
	writer.Uvarint(uint64(TagZoneLayer))
	writer.Varint(int64(capacity))
	return writer.B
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
	tickMs     uint32      // how long a tick of the engine is, in milliseconds (0: not told)
	clock      state.Clock // the real time of a tick, which what is outside the game sets
	tiles      *tilemap.TileMap
	entities   table.Table[state.EntityID, state.Entity]
	zoneLayers stablemap.Map[sim.StateID, ZoneLayerSlot]
	chat       ring.Ring[ChatMessage]

	// spiritualQi is the qi of the zone, shared by its zonelayers
	spiritualQi SpiritualQiPool

	// statics are the static entities that every zonelayer of the zone puts on its map when it is
	// made: the zone keeps what the map starts with. The list is never changed.
	statics []state.StaticSpec

	// townsfolk are the townsfolk that every zonelayer of the zone has from when it is made. The
	// list is never changed.
	townsfolk []state.TownsfolkSpec

	// lastEntityID is the number that the last entity of the zone was given, counted up from 1.
	lastEntityID uint64

	// Events: not data, never cloned.
	events sim.Events[sim.Event]
}

// NewState makes the state of a zone with no zonelayer and no exit, on a map. The world joins it to
// other zones with exits while the game runs (AddExit).
func NewState(worldID sim.StateID, tiles *tilemap.TileMap) *State {
	zoneState := &State{
		worldID: worldID, tiles: tiles,
		chat: ring.New[ChatMessage](chatKeep),
	}
	return zoneState
}

// WithStatics sets the static entities that every zonelayer of the zone starts with, and returns
// the state. The zone keeps the list as it is given.
func (zoneState *State) WithStatics(statics []state.StaticSpec) *State {
	zoneState.statics = statics
	return zoneState
}

// WithTownsfolk sets the townsfolk that every zonelayer of the zone has from when it is made, and
// returns the state. The zone keeps the list as it is given.
func (zoneState *State) WithTownsfolk(townsfolk []state.TownsfolkSpec) *State {
	zoneState.townsfolk = townsfolk
	return zoneState
}

// WithSpiritualQi gives the zone an empty pool of spiritual qi that makes perSecond units a second
// and holds capacity at most, and returns the state.
func (zoneState *State) WithSpiritualQi(perSecond, capacity uint32) *State {
	zoneState.spiritualQi = NewSpiritualQiPool(perSecond, capacity)
	return zoneState
}

// MakeSpiritualQi adds to the pool the units that it makes in milliseconds, up to its capacity.
func (zoneState *State) MakeSpiritualQi(milliseconds uint64) {
	zoneState.spiritualQi.Make(uint64(zoneState.spiritualQi.PerSecond()) * milliseconds / 1000)
}

// RecordSpiritualQiDemand keeps what a zonelayer of the zone asks for, in units.
func (zoneState *State) RecordSpiritualQiDemand(zoneLayerID sim.StateID, units uint64) {
	zoneState.spiritualQi.RecordDemand(zoneLayerID, units)
}

// ShareSpiritualQi shares the pool among the zonelayers that asked, and returns what each is
// given (SpiritualQiPool.Share).
func (zoneState *State) ShareSpiritualQi() []SpiritualQiGrant {
	return zoneState.spiritualQi.Share()
}

// SpiritualQiHeld is the units of spiritual qi that the zone holds.
func (zoneState *State) SpiritualQiHeld() uint32 { return zoneState.spiritualQi.Held() }

// Statics are the static entities that a zonelayer of the zone starts with.
func (zoneState *State) Statics() []state.StaticSpec { return zoneState.statics }

// Townsfolk are the townsfolk that a zonelayer of the zone has from when it is made.
func (zoneState *State) Townsfolk() []state.TownsfolkSpec { return zoneState.townsfolk }

// ExitEntityByID returns the entity with the ID when it is an exit.
func (zoneState *State) ExitEntityByID(entityID state.EntityID) (entity.ExitEntity, bool) {
	heldEntity, ok := zoneState.entities.Get(entityID)
	if !ok {
		return entity.ExitEntity{}, false
	}
	exit, ok := heldEntity.(entity.ExitEntity)
	return exit, ok
}

// View returns what a viewer may see of the zone: its map and its exits, which every viewer sees.
func (zoneState *State) View(_ state.Tags) ZoneView {
	view := ZoneView{
		TickMs:      zoneState.tickMs,
		WidthCells:  zoneState.tiles.WidthCells(),
		HeightCells: zoneState.tiles.HeightCells(),
		Walls:       zoneState.tiles.WallBits(),
	}
	for _, kind := range zoneState.tiles.TerrainKinds() {
		view.Terrain = append(view.Terrain, TerrainView{
			Kind: kind, Bits: zoneState.tiles.TerrainBits(kind),
		})
	}
	for _, heldEntity := range zoneState.entities.All() {
		if exit, ok := heldEntity.(entity.ExitEntity); ok {
			view.Exits = append(view.Exits, ExitView{
				ID: exit.ID(), Area: exit.Area(), ToZoneID: exit.ToZoneID(),
				Arrival: exit.Arrival(),
			})
		}
	}
	return view
}

// TileMap returns the map of the zone.
func (zoneState *State) TileMap() tilemap.ReadOnlyTileMap { return zoneState.tiles }

// ZoneLayerSlots returns the zonelayers of the zone, in order, with the room each has.
func (zoneState *State) ZoneLayerSlots() iter.Seq2[sim.StateID, ZoneLayerSlot] {
	return zoneState.zoneLayers.All()
}

// AdvanceTick takes the state to the next tick.
func (zoneState *State) AdvanceTick() { zoneState.tick++ }

// WorldID is the ID of the world that the zone is in.
func (zoneState *State) WorldID() sim.StateID { return zoneState.worldID }

// Type is the type of the state of a zone.
func (zoneState *State) Type() sim.StateType { return state.ZoneType }

// Tick is the tick that the state is at.
func (zoneState *State) Tick() uint64 { return zoneState.tick }

// TickPeriod is how long a tick of the engine of this state is, or 0 when the state was given none
// and its engine ticks at the period of the cluster.
func (zoneState *State) TickPeriod() time.Duration { return state.PeriodOf(zoneState.tickMs) }

// TickMs is the length of a tick in milliseconds: 0 when the state was given none.
func (zoneState *State) TickMs() uint32 { return zoneState.tickMs }

// WithTickMs gives the state the length of a tick of its engine, in milliseconds, and returns it.
func (zoneState *State) WithTickMs(milliseconds uint32) *State {
	zoneState.tickMs = milliseconds
	return zoneState
}

// SyncClock sets the clock of the state: now, at its tick, it is unixMs milliseconds since 1970.
func (zoneState *State) SyncClock(unixMs uint64) {
	zoneState.clock = state.Clock{UnixMs: unixMs, Tick: zoneState.tick}
}

// WithClock gives the state a clock, and returns it: what an engine is made with, from the clock
// of the engine that asked for it.
func (zoneState *State) WithClock(clock state.Clock) *State {
	zoneState.clock = clock
	return zoneState
}

// UnixMsAt is the real time of a tick of the state, in milliseconds since 1970, by its clock: 0
// when it was never set.
func (zoneState *State) UnixMsAt(tick uint64) uint64 {
	return zoneState.clock.UnixMsAt(tick, zoneState.tickMs)
}

// Clone returns a copy of the data that shares nothing with the state, and has no event: what the
// engine publishes for the other engines to read.
func (zoneState *State) Clone() sim.State { return zoneState.clone() }

// TakeEvents returns the events of the tick and empties them.
func (zoneState *State) TakeEvents() []sim.Event { return zoneState.events.Take() }

// AddExit puts an exit in the zone: the area (in units, in the map) that leads to the zone
// toZoneID, where a character comes out at the position arrival of that zone. It returns the
// entity of the exit, and false, changing nothing, for an area that is empty or not in the map,
// and for a zone that is not a zone. The clients are told (ExitAdded).
func (zoneState *State) AddExit(
	area state.Rect, toZoneID sim.StateID, arrival state.Vec,
) (state.EntityID, bool) {
	if !zoneState.tiles.Holds(area) || toZoneID.Type() != state.ZoneType || toZoneID.Local() == 0 {
		return 0, false
	}
	zoneState.lastEntityID++
	id := state.EntityID(zoneState.lastEntityID)
	zoneState.entities.Set(id, entity.NewExitEntity(id, area, toZoneID, arrival))
	zoneState.events.Add(
		event.ExitAdded{EntityID: id, Area: area, ToZoneID: toZoneID, Arrival: arrival},
	)
	return id, true
}

// AddSpawner puts a spawner in the zone: a place where monsters appear, with how many live there
// and how often one is made (the spec), what each is made from (the template) and the group that
// they are in. It returns the entity of the spawner, whose ID the zonelayers use for it too. The
// spawner is not in the view: no client is told of it.
func (zoneState *State) AddSpawner(
	spec state.SpawnerSpec, template state.CharacterTemplate, group state.Group,
) entity.SpawnerEntity {
	zoneState.lastEntityID++
	spawner := entity.NewSpawnerEntity(
		state.EntityID(zoneState.lastEntityID), spec, template, group,
	)
	zoneState.entities.Set(spawner.ID(), spawner)
	return spawner
}

// SpawnerEntities returns the spawners of the zone, in the order they were added.
func (zoneState *State) SpawnerEntities() iter.Seq[entity.SpawnerEntity] {
	return func(yield func(entity.SpawnerEntity) bool) {
		for _, heldEntity := range zoneState.entities.All() {
			if spawner, ok := heldEntity.(entity.SpawnerEntity); ok && !yield(spawner) {
				return
			}
		}
	}
}

// AddZoneLayer makes the zone know a zonelayer with room for capacity characters.
func (zoneState *State) AddZoneLayer(zoneLayerID sim.StateID, capacity int32) {
	zoneState.zoneLayers.Set(zoneLayerID, ZoneLayerSlot{id: zoneLayerID, capacity: capacity})
}

// SendMessage records a message that was sent in the zone and tells the clients.
func (zoneState *State) SendMessage(chatMessage ChatMessage) {
	zoneState.chat.Add(chatMessage)
	zoneState.events.Add(
		event.ChatMessageSent{
			FromID: chatMessage.fromID, Text: chatMessage.text,
			SentAtUnixMs: zoneState.UnixMsAt(chatMessage.tick),
		},
	)
}

// ChatMessageCount is how many chat messages the zone keeps.
func (zoneState *State) ChatMessageCount() int { return zoneState.chat.Len() }

// ZoneLayerCount is how many zonelayers the zone knows.
func (zoneState *State) ZoneLayerCount() int { return zoneState.zoneLayers.Len() }

// HasZoneLayer reports whether the zone knows the zonelayer.
func (zoneState *State) HasZoneLayer(zoneLayerID sim.StateID) bool {
	_, ok := zoneState.zoneLayers.Get(zoneLayerID)
	return ok
}

// RemoveZoneLayer makes the zone forget a zonelayer.
func (zoneState *State) RemoveZoneLayer(zoneLayerID sim.StateID) {
	zoneState.zoneLayers.Delete(zoneLayerID)
}

// HandleDirective takes the answer of the cluster to a request of the zone for a zonelayer: the
// zonelayer that was made is listed by the zone, which is the one that knows which zonelayers it
// has (R12), with the room that the tag of the request says. A zonelayer that could not be made is
// not listed.
func (zoneState *State) HandleDirective(
	_ *sim.Context, _ *sim.ActionRegistry[*State], directiveResponse sim.DirectiveResponse,
) {
	if directiveResponse.Kind != sim.DirectiveCreateEngine || len(directiveResponse.Tag) == 0 {
		return
	}
	if directiveResponse.Failure != "" {
		logging.Warn(
			"the zone asked for an engine that was not made", "failure", directiveResponse.Failure,
		)
		return
	}
	reader := binary.NewReader(directiveResponse.Tag)
	if reader.Uvarint() != uint64(TagZoneLayer) {
		return
	}
	capacity := reader.Int[int32]()
	if err := reader.Err(); err != nil || directiveResponse.Engine.Type() != state.ZoneLayerType {
		logging.Error("the zone got an answer that is not one of a zonelayer", "err", err)
		return
	}
	zoneState.AddZoneLayer(directiveResponse.Engine, capacity)
}

// Encode writes the data of the state: its tick, its map, its entities, the zonelayers it knows,
// what was said, and the number the next entity gets. The events are not data (R9) and are not
// written.
func (zoneState *State) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(zoneState.worldID))
	writer.Uvarint(zoneState.tick)
	writer.Uvarint(uint64(zoneState.tickMs))
	zoneState.clock.Encode(writer)
	zoneState.tiles.Encode(writer)
	state.EncodeStaticSpecs(writer, zoneState.statics)
	state.EncodeTownsfolkSpecs(writer, zoneState.townsfolk)
	writer.Uvarint(uint64(zoneState.entities.Len()))
	for _, heldEntity := range zoneState.entities.All() {
		if err := entity.Encode(writer, heldEntity); err != nil {
			return err
		}
	}
	writer.Uvarint(uint64(zoneState.zoneLayers.Len()))
	for id, slot := range zoneState.zoneLayers.All() {
		writer.Uvarint(uint64(id))
		writer.Varint(int64(slot.capacity))
	}
	rows := zoneState.chat.Rows()
	writer.Uvarint(uint64(len(rows)))
	for _, row := range rows {
		writer.Uvarint(uint64(row.fromID))
		writer.String(row.text)
		writer.Uvarint(row.tick)
	}
	writer.Uvarint(zoneState.lastEntityID)
	zoneState.spiritualQi.Encode(writer)
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else.
func (zoneState *State) Hash() uint64 {
	hasher := sim.NewHasher()
	hasher.U64(uint64(zoneState.worldID))
	hasher.U64(zoneState.tick)
	hasher.U64(uint64(zoneState.tickMs))
	zoneState.clock.Hash(&hasher)
	hasher.U64(zoneState.lastEntityID)
	zoneState.spiritualQi.Hash(&hasher)
	for _, staticEntity := range zoneState.statics {
		hasher.U64(uint64(staticEntity.TypeID))
		hasher.U64(uint64(uint32(staticEntity.Origin.X)))
		hasher.U64(uint64(uint32(staticEntity.Origin.Y)))
	}
	for _, townsfolk := range zoneState.townsfolk {
		hasher.String(townsfolk.Name)
		hasher.U64(uint64(townsfolk.LookID))
		hasher.U64(uint64(len(townsfolk.Way.Points)))
	}
	for _, zoneLayer := range zoneState.zoneLayers.All() {
		hasher.U64(uint64(zoneLayer.id))
		hasher.U64(uint64(uint32(zoneLayer.capacity)))
	}
	for _, heldEntity := range zoneState.entities.All() {
		heldEntity.Hash(&hasher)
	}
	hasher.U64(uint64(zoneState.chat.Len()))
	return hasher.Sum()
}

// clone returns a copy of the data, with an empty event. The copy shares the map, which never
// changes.
func (zoneState *State) clone() *State {
	return &State{
		worldID:      zoneState.worldID,
		tick:         zoneState.tick,
		tickMs:       zoneState.tickMs,
		clock:        zoneState.clock,
		tiles:        zoneState.tiles,
		statics:      zoneState.statics,
		townsfolk:    zoneState.townsfolk,
		entities:     zoneState.entities.Clone(),
		zoneLayers:   zoneState.zoneLayers.Clone(),
		chat:         zoneState.chat.Clone(),
		lastEntityID: zoneState.lastEntityID,
		spiritualQi:  zoneState.spiritualQi.Clone(),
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
	// Townsfolk are the townsfolk that a zonelayer of the zone has from when it is made. They are
	// not to be changed.
	Townsfolk() []state.TownsfolkSpec
	ZoneLayerSlots() iter.Seq2[sim.StateID, ZoneLayerSlot]
}

// ZoneLayerSlot is what a zone knows of one of its zonelayers: how many characters it takes.
type ZoneLayerSlot struct {
	id       sim.StateID
	capacity int32
}

// ID is the ID of the zonelayer.
func (zoneLayerSlot ZoneLayerSlot) ID() sim.StateID { return zoneLayerSlot.id }

// Capacity is how many characters the zonelayer takes.
func (zoneLayerSlot ZoneLayerSlot) Capacity() int32 { return zoneLayerSlot.capacity }
