// Package zonelayer holds the state of a zonelayer: one copy of a map, with the entities in it.
//
// A state is data and nothing else: it holds no function, channel or connection, and it never
// reaches another engine. Only the goroutine of the engine that owns it changes it, and only
// through its methods, which keep the rules of the state and write the events. It has two regions:
// the data, of which the engine publishes a Clone at the end of every tick, and the events (package
// event below this one), what happened in the tick for the clients, which are never cloned or
// published.
package zonelayer

import (
	"iter"
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/entity"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
	"github.com/huykingsofm/project-b/shared/ring"
	"github.com/huykingsofm/project-b/shared/spatialgrid"
	"github.com/huykingsofm/project-b/shared/stablebimap"
	"github.com/huykingsofm/project-b/shared/stablemap"
	"github.com/huykingsofm/project-b/shared/table"
	"time"
)

// GridCellUnits is how many units a cell of the grid of the entities is wide and high: a power of
// two, 16 cells of the map, and a constant because a state reads no configuration. The grid is made
// from the entities and never written, so a change of size breaks no file, but it changes the
// order in which the entities of an area come, so an action never depends on that order. A cell is
// large against the body of a character, so that a cell can later be what a client is told about.
const GridCellUnits int32 = 256

// entityViewFiller adds to a view what the kind of an entity holds beyond what every entity has.
type entityViewFiller func(s *State, e state.Entity, view *state.EntityView)

// entityViewFillerByKind says, for each kind of entity, what a view holds of it. A new kind of
// entity is a new entry.
var entityViewFillerByKind = map[state.KindID]entityViewFiller{
	state.CharacterKindID: func(s *State, e state.Entity, view *state.EntityView) {
		body := e.(entity.CharacterEntity)
		view.Radius = body.Radius()
		view.Health, view.MaxHealth = body.Health(), body.MaxHealth()
		if characterID, ok := s.bodies.GetByV2(body.ID()); ok {
			view.CharacterID = characterID
			if c, found := s.characters.Get(characterID); found {
				view.Name = c.name
				view.Speed = s.SpeedPerTick(c)
			}
		}
	},
	state.StaticKindID: func(_ *State, e state.Entity, view *state.EntityView) {
		static := e.(entity.StaticEntity)
		view.Static = static.Spec()
	},
	state.ItemKindID: func(_ *State, e state.Entity, view *state.EntityView) {
		item := e.(entity.ItemEntity)
		view.Radius = item.Radius()
		view.ItemID, view.Count = item.ItemID(), item.Count()
	},
}

// State is the state of a zonelayer.
type State struct {
	// Data.
	zoneID     sim.StateID
	worldID    sim.StateID
	tick       uint64
	tickMs     uint32 // how long a tick of the engine is, in milliseconds (0: not told)
	entities   table.Table[state.EntityID, state.Entity]
	characters stablemap.Map[state.CharacterID, Character]
	chat       ring.Ring[ChatMessage]

	// bodies links each character to the entity that is its body, and back.
	bodies stablebimap.BiMap[state.CharacterID, state.EntityID]
	// lastEntityID is the number that the last entity of the zonelayer was given, counted up from
	// 1: it is never given again.
	lastEntityID uint64

	// grid files each entity under the cells of the grid that its bounding box touches, to find the
	// entities in an area without looking at all of them. It is made from the entities and kept
	// with them, so it is not written: Decode makes it again.
	grid spatialgrid.Grid[state.EntityID]

	// occupied counts, for each cell of the map, the static entities that block it: the cells that
	// a body cannot enter besides the walls. It is made from the entities and kept with them, so
	// it is not written: Decode makes it again. cols and rows are the size of the map in cells.
	occupancy *tilemap.Occupancy

	// Events: not data, never cloned.
	events sim.Events[sim.Event]
}

// NewState makes the state of an empty zonelayer.
func NewState(zoneID, worldID sim.StateID) *State {
	s := &State{
		zoneID: zoneID, worldID: worldID, chat: ring.New[ChatMessage](chatKeep),
	}
	// the column of kinds finds the entities of a kind
	if err := s.entities.Index(func(e state.Entity) (state.KindID, bool) {
		return e.KindID(), true
	}); err != nil {
		logging.Error("zonelayer: the column of kinds was not declared", "err", err)
	}
	// the column of visibilities finds the entities that everyone is told of
	if err := s.entities.Index(func(e state.Entity) (state.Visibility, bool) {
		return state.VisibilityOf(e), true
	}); err != nil {
		logging.Error("zonelayer: the column of visibilities was not declared", "err", err)
	}
	grid, err := spatialgrid.New[state.EntityID](GridCellUnits)
	if err != nil {
		logging.Error("zonelayer: the grid of the entities was not made", "err", err)
	}
	s.grid = grid
	return s
}

// SpeedPerTick is how far the character moves in a tick of this zonelayer, in units: the speed
// that it has in a second, over the ticks in a second. The world file is refused when the speed of
// a character does not come to whole units in the tick of a zone, so there is nothing left over.
func (s *State) SpeedPerTick(c Character) int32 {
	return int32(int64(c.speed) * state.LengthMs(s.tickMs) / 1000)
}

// TickLengthMs is how many milliseconds a tick of the zonelayer is, for what is told in time to be
// worked out in ticks: a zonelayer that was given no tick counts it as a second.
func (s *State) TickLengthMs() int64 { return state.LengthMs(s.tickMs) }

// AdvanceTick takes the state to the next tick.
func (s *State) AdvanceTick() { s.tick++ }

// Type is the type of the state of a zonelayer.
func (s *State) Type() sim.StateType { return state.ZoneLayerType }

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

// CharacterCount returns how many characters have a body in the zonelayer.
func (s *State) CharacterCount() int { return s.characters.Len() }

// CharacterByID returns what the zonelayer knows of a character. The health it says is the health
// of the body of the character, which is where it lives while the character is in the zonelayer.
func (s *State) CharacterByID(characterID state.CharacterID) (Character, bool) {
	c, ok := s.characters.Get(characterID)
	if !ok {
		return Character{}, false
	}
	if body, ok := s.CharacterEntityByCharacterID(characterID); ok {
		c.health, c.maxHealth, c.radius = body.Health(), body.MaxHealth(), body.Radius()
	}
	return c, true
}

// EntityByID returns the entity with the ID.
func (s *State) EntityByID(entityID state.EntityID) (state.Entity, bool) {
	return s.entities.Get(entityID)
}

// ItemEntityByID returns the entity with the ID when it is an item.
func (s *State) ItemEntityByID(entityID state.EntityID) (entity.ItemEntity, bool) {
	item, ok := s.entities.Get(entityID)
	if !ok {
		return entity.ItemEntity{}, false
	}
	e, ok := item.(entity.ItemEntity)
	return e, ok
}

// CharacterEntityByCharacterID returns the body of a character.
func (s *State) CharacterEntityByCharacterID(
	characterID state.CharacterID,
) (entity.CharacterEntity, bool) {
	entityID, ok := s.bodies.GetByV1(characterID)
	if !ok {
		return entity.CharacterEntity{}, false
	}
	body, ok := s.entities.Get(entityID)
	if !ok {
		return entity.CharacterEntity{}, false
	}
	e, ok := body.(entity.CharacterEntity)
	return e, ok
}

// CooldownUntil returns the first tick at which the character is free of what the key stands for,
// or 0 when the key has no cooldown.
func (s *State) CooldownUntil(characterID state.CharacterID, key CooldownKey) uint64 {
	c, ok := s.characters.Get(characterID)
	if !ok {
		return 0
	}
	until, _ := c.cooldowns.Get(key)
	return until
}

// SetCooldown sets the first tick at which the character is free of what the key stands for.
func (s *State) SetCooldown(characterID state.CharacterID, key CooldownKey, until uint64) {
	if c := s.characters.Ptr(characterID); c != nil {
		c.cooldowns.Set(key, until)
	}
}

// AddCharacterEntity gives a character a body at a position, and returns the entity.
func (s *State) AddCharacterEntity(c Character, at state.Vec) state.EntityID {
	s.lastEntityID++
	id := state.EntityID(s.lastEntityID)
	e := entity.NewCharacterEntity(id, at, c.radius, c.health, c.maxHealth)
	s.entities.Set(e.ID(), e)
	s.fileEntity(e)
	// the state owns its copy: what the caller sent, and keeps, is never changed by the engine
	// (R13)
	c = c.Clone()
	c.health, c.maxHealth, c.radius = 0, 0, 0 // from here on they are the body's
	s.characters.Set(c.characterID, c)
	s.bodies.Link(c.characterID, e.ID())
	s.events.Add(
		event.CharacterEntered{
			EntityID: e.ID(), CharacterID: c.characterID, ZoneID: s.zoneID, Name: c.name,
			Pos: at, Radius: e.Radius(), Health: e.Health(), MaxHealth: e.MaxHealth(),
			Facing: e.Facing(), Speed: s.SpeedPerTick(c), Sight: c.sight,
			Visibility: state.VisibilityOf(e),
		},
	)
	return e.ID()
}

// RemoveCharacterEntityToMove takes a character and its body out of the zonelayer, on its way to
// another one, and returns the character, whole.
func (s *State) RemoveCharacterEntityToMove(characterID state.CharacterID) (Character, bool) {
	return s.removeCharacterEntity(characterID, false)
}

// RemoveCharacterEntityFromWorld takes a character and its body out of the zonelayer for good, and
// returns the character, whole: it is not on its way anywhere.
func (s *State) RemoveCharacterEntityFromWorld(characterID state.CharacterID) (Character, bool) {
	return s.removeCharacterEntity(characterID, true)
}

// AddItemEntity puts count items of a kind on the ground at a position, for expiry ticks (0: for
// ever), and returns its entity.
func (s *State) AddItemEntity(
	itemID state.ItemID, count uint32, at state.Vec, expiry uint64,
) state.EntityID {
	s.lastEntityID++
	id := state.EntityID(s.lastEntityID)
	e := entity.NewItemEntity(id, at, itemID, count, expiry)
	s.entities.Set(e.ID(), e)
	s.fileEntity(e)
	s.events.Add(event.ItemAppeared{
		EntityID: e.ID(), ItemID: itemID, Count: count, Pos: at, Visibility: state.VisibilityOf(e),
	})
	return e.ID()
}

// RemoveItemEntity takes an item off the ground and returns it.
func (s *State) RemoveItemEntity(entityID state.EntityID) (entity.ItemEntity, bool) {
	item, ok := s.ItemEntityByID(entityID)
	if !ok {
		return entity.ItemEntity{}, false
	}
	s.entities.Delete(entityID)
	s.grid.Remove(entityID)
	s.events.Add(event.ItemDisappeared{
		EntityID: entityID, At: item.Position(), Visibility: state.VisibilityOf(item),
	})
	return item, true
}

// MoveEntityAlong moves an entity through the positions that the action has found it can reach in
// a tick, the last of which is where it ends, and turns a character body the way the action says:
// the direction of the whole stretch that it is on, since the direction of one short step is
// rounded to whole units and flickers between two facings. It reports whether the entity moved.
func (s *State) MoveEntityAlong(
	entityID state.EntityID, path []state.Vec, facing state.Facing,
) bool {
	e, ok := s.entities.Get(entityID)
	if !ok || len(path) == 0 {
		return false
	}
	from := e.Position()
	to := path[len(path)-1]
	if to == from {
		return false
	}
	moved := e.MovedTo(to)
	if body, isBody := moved.(entity.CharacterEntity); isBody {
		moved = body.FacedTo(facing)
	}
	s.entities.Set(entityID, moved)
	s.fileEntity(moved)
	s.events.Add(event.EntityMoved{
		EntityID: entityID, From: from, Path: state.Path(path).Clone(),
		Radius: state.ReachOf(e), Facing: facing, Visibility: state.VisibilityOf(e),
	})
	s.tellCellsChanged(e, moved)
	return true
}

// ResolveCharacterCommand tells the character that its command with the number seq took effect in
// this tick, and which entities it made. The client uses it to keep what it predicted of the
// command or to put it right.
func (s *State) ResolveCharacterCommand(
	characterID state.CharacterID, seq uint32, entityIDs []state.EntityID,
) {
	s.events.Add(event.CommandResolved{
		CharacterID: characterID, Seq: seq, EntityIDs: state.EntityIDs(entityIDs).Clone(),
	})
}

// StartEntityAttack turns the attacker toward the target and tells the clients that its attack
// started, and whether it hit and whether it began the cooldown of the attack. The damage is
// another event, when it lands.
func (s *State) StartEntityAttack(attackerID, targetID state.EntityID, hit, cooldown bool) {
	attacker, ok := s.entities.Get(attackerID)
	target, found := s.entities.Get(targetID)
	if !ok || !found {
		return
	}
	body, isBody := attacker.(entity.CharacterEntity)
	if !isBody {
		return
	}
	if turned, ok := state.FacingOf(body.Position(), target.Position()); ok {
		body = body.FacedTo(turned)
		s.entities.Set(attackerID, body)
	}
	s.events.Add(event.AttackStarted{
		AttackerID: attackerID, TargetID: targetID, Facing: body.Facing(),
		AttackerPos: body.Position(), TargetPos: target.Position(), Radius: body.Radius(),
		Hit: hit, Cooldown: cooldown,
		Visibility: state.MoreVisible(state.VisibilityOf(body), state.VisibilityOf(target)),
	})
}

// GiveOrder numbers a new order for a character, and returns the number: every order that was
// given before has a number that is no longer the last, which is how it knows it was replaced. It
// returns 0 when the zonelayer has no such character.
func (s *State) GiveOrder(characterID state.CharacterID) uint64 {
	c := s.characters.Ptr(characterID)
	if c == nil {
		return 0
	}
	c.orderNumber++
	return c.orderNumber
}

// DamageEntity takes health from an entity that can be damaged, never below zero, and reports
// whether it died.
func (s *State) DamageEntity(entityID state.EntityID, amount int32) bool {
	e, ok := s.entities.Get(entityID)
	if !ok || amount <= 0 {
		return false
	}
	d, ok := e.(state.DamageableEntity)
	if !ok || d.Health() <= 0 {
		return false
	}
	after := d.OnDamage(amount)
	s.entities.Set(entityID, after)
	s.events.Add(
		event.EntityHealthChanged{
			EntityID:   entityID,
			Change:     after.Health() - d.Health(),
			Health:     after.Health(),
			At:         e.Position(),
			Radius:     state.ReachOf(e),
			Visibility: state.VisibilityOf(e),
		},
	)
	if after.Health() > 0 {
		return false
	}
	s.events.Add(event.EntityDied{
		EntityID: entityID, At: e.Position(), Radius: state.ReachOf(e),
		Visibility: state.VisibilityOf(e),
	})
	return true
}

// HealAllEntities gives every living entity that can be damaged some health, up to its most.
func (s *State) HealAllEntities(amount int32) {
	if amount <= 0 {
		return
	}
	for _, entityID := range s.entities.Keys() {
		e, _ := s.entities.Get(entityID)
		d, ok := e.(state.DamageableEntity)
		if !ok || d.Health() <= 0 || d.Health() >= d.MaxHealth() {
			continue
		}
		after := d.OnHeal(amount)
		s.entities.Set(entityID, after)
		s.events.Add(
			event.EntityHealthChanged{
				EntityID:   entityID,
				Change:     after.Health() - d.Health(),
				Health:     after.Health(),
				At:         e.Position(),
				Radius:     state.ReachOf(e),
				Visibility: state.VisibilityOf(e),
			},
		)
	}
}

// SendMessage records a message that was sent in the zonelayer and tells the clients.
func (s *State) SendMessage(m ChatMessage) {
	s.chat.Add(m)
	s.events.Add(event.ChatMessageSent{FromID: m.fromID, Text: m.text, Tick: m.tick})
}

// ZoneID is the ID of the zone that the zonelayer is a copy of.
func (s *State) ZoneID() sim.StateID { return s.zoneID }

// WorldID is the ID of the world that the zonelayer is in.
func (s *State) WorldID() sim.StateID { return s.worldID }

// View returns what a viewer with the tags may see of the zonelayer: every entity in it, and the
// body of the character that the tags name when it is there. Nothing in a zonelayer is hidden from
// a viewer yet; what will be, is left out here.
func (s *State) View(tags state.Tags) ZoneLayerView {
	view := ZoneLayerView{ZoneID: s.zoneID}
	if id, ok := tags.IDOfKind(state.CharacterTagKind); ok {
		if entityID, found := s.bodies.GetByV1(state.CharacterID(id)); found {
			view.ViewerCharacterID, view.ViewerEntityID = state.CharacterID(id), entityID
			if c, ok := s.characters.Get(state.CharacterID(id)); ok {
				view.ViewerSight = c.sight
			}
		}
	}
	for _, id := range s.entityIDsSeenBy(tags, view.ViewerEntityID) {
		e, _ := s.entities.Get(id)
		view.Entities = append(view.Entities, s.entityView(e))
	}
	return view
}

// CharacterIDs returns the IDs of the characters in the zonelayer, in the stable order of the
// table.
func (s *State) CharacterIDs() []state.CharacterID { return s.characters.Keys() }

// CharacterIDsWithPlayer returns the IDs of the characters that a person plays, in the order of
// CharacterIDs.
func (s *State) CharacterIDsWithPlayer() []state.CharacterID {
	var played []state.CharacterID
	for _, id := range s.characters.Keys() {
		if c, _ := s.characters.Get(id); c.playerID != 0 {
			played = append(played, id)
		}
	}
	return played
}

// EntityCount is how many entities stand in the zonelayer.
func (s *State) EntityCount() int { return s.entities.Len() }

// EntityIDs returns the IDs of the entities in the zonelayer, in the stable order of the table,
// which is not the order they were added in.
func (s *State) EntityIDs() []state.EntityID { return s.entities.Keys() }

// EntityIDsOfKind returns the IDs of the entities of a kind, found by the column of kinds and not
// by walking every entity.
func (s *State) EntityIDsOfKind(kind state.KindID) []state.EntityID {
	var ids []state.EntityID
	for id := range s.entities.Lookup(kind) {
		ids = append(ids, id)
	}
	return ids
}

// EntityIDsInArea returns the IDs of the entities whose bounding box shares a position with the
// area, of the kinds given (of every kind when none is), found through the grid and not by walking
// every entity. They come in the order of the grid, which is the same for the same entities: by the
// cell of the entity that the area touches first, by row and then by column, and in a cell by ID.
// The state must not change while the IDs are read: an action that moves or removes what it finds
// reads them all first.
func (s *State) EntityIDsInArea(area state.Rect, kinds ...state.KindID) iter.Seq[state.EntityID] {
	return func(yield func(state.EntityID) bool) {
		for id := range s.grid.Within(gridBox(area)) {
			if len(kinds) > 0 {
				e, _ := s.entities.Get(id)
				if !slices.Contains(kinds, e.KindID()) {
					continue
				}
			}
			if !yield(id) {
				return
			}
		}
	}
}

// CharacterEntityIDsNear returns the IDs of the bodies of the characters whose nearest unit is at
// most `radius` units from the position, the way the range of an attack is measured, in the order
// of EntityIDsInArea. A negative radius reaches nothing.
func (s *State) CharacterEntityIDsNear(center state.Vec, radius int32) iter.Seq[state.EntityID] {
	return func(yield func(state.EntityID) bool) {
		if radius < 0 {
			return
		}
		reach := int64(radius)
		for id := range s.EntityIDsInArea(
			state.Rect{Min: center, Max: center}.Grown(radius), state.CharacterKindID,
		) {
			e, _ := s.entities.Get(id)
			if e.BoundingBox().DistanceSquaredFrom(center) <= reach*reach && !yield(id) {
				return
			}
		}
	}
}

// ChatMessageCount is how many chat messages the zonelayer keeps.
func (s *State) ChatMessageCount() int { return s.chat.Len() }

// Encode writes the data of the state: the IDs of its zone and world and its tick, its entities,
// its characters, what was said, which character has which body, and the number the next entity
// gets. The events are not data
// (R9) and are not written. It returns an error, and the writer holds a partial state, when an
// entity cannot be written.
func (s *State) Encode(w *binary.Writer) error {
	w.Uvarint(uint64(s.zoneID))
	w.Uvarint(uint64(s.worldID))
	w.Uvarint(s.tick)
	w.Uvarint(uint64(s.tickMs))
	w.Uvarint(uint64(s.entities.Len()))
	for _, e := range s.entities.All() {
		if err := entity.Encode(w, e); err != nil {
			return err
		}
	}
	w.Uvarint(uint64(s.characters.Len()))
	for id, c := range s.characters.All() {
		w.Uvarint(uint64(id))
		c.Encode(w)
	}
	rows := s.chat.Rows()
	w.Uvarint(uint64(len(rows)))
	for _, m := range rows {
		w.Uvarint(uint64(m.fromID))
		w.String(m.text)
		w.Uvarint(m.tick)
	}
	w.Uvarint(uint64(s.bodies.Len()))
	for characterID, entityID := range s.bodies.AllV1() {
		w.Uvarint(uint64(characterID))
		w.Uvarint(uint64(entityID))
	}
	w.Uvarint(s.lastEntityID)
	var cellCols, cellRows int32
	if s.occupancy != nil {
		cellCols, cellRows = s.occupancy.Size()
	}
	w.Varint(int64(cellCols))
	w.Varint(int64(cellRows))
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else: a replay runs
// an engine again on the inputs that were recorded and compares it with the one taken the first
// time. It walks the containers in their own order, which is fixed.
func (s *State) Hash() uint64 {
	h := sim.NewHasher()
	h.U64(uint64(s.zoneID))
	h.U64(uint64(s.worldID))
	h.U64(s.tick)
	h.U64(uint64(s.tickMs))
	h.U64(s.lastEntityID)
	for _, e := range s.entities.All() {
		e.Hash(&h)
	}
	for characterID, entityID := range s.bodies.AllV1() {
		h.U64(uint64(characterID))
		entityID.Hash(&h)
	}
	for _, c := range s.characters.All() {
		h.U64(uint64(c.characterID))
		h.String(c.name)
		h.U64(uint64(c.playerID))
		h.U64(uint64(uint32(c.speed)))
		h.U64(uint64(uint32(c.sight)))
		h.U64(c.orderNumber)
		for key, until := range c.cooldowns.All() {
			h.U64(uint64(key))
			h.U64(until)
		}
	}
	return h.Sum()
}

// clone returns a copy of the data, with an empty event. The copy shares nothing with the state.
func (s *State) clone() *State {
	return &State{
		zoneID: s.zoneID, worldID: s.worldID, tick: s.tick, tickMs: s.tickMs,
		entities:     s.entities.Clone(),
		characters:   s.characters.Clone(),
		chat:         s.chat.Clone(),
		bodies:       s.bodies.Clone(),
		lastEntityID: s.lastEntityID,
		grid:         s.grid.Clone(),
		occupancy:    s.occupancy.Clone(),
	}
}

func (s *State) removeCharacterEntity(
	characterID state.CharacterID, leftTheWorld bool,
) (Character, bool) {
	c, ok := s.CharacterByID(characterID)
	if !ok {
		return Character{}, false
	}
	entityID, _ := s.bodies.GetByV1(characterID)
	body, _ := s.entities.Get(entityID)
	s.entities.Delete(entityID)
	s.grid.Remove(entityID)
	s.characters.Delete(characterID)
	s.bodies.UnlinkByV1(characterID)
	s.events.Add(
		event.CharacterLeft{
			EntityID: entityID, CharacterID: characterID,
			At: body.Position(), Radius: state.ReachOf(body), LeftTheWorld: leftTheWorld,
			Visibility: state.VisibilityOf(body),
		},
	)
	return c, true
}

// fileEntity files an entity under the cells of the grid that its bounding box touches, or moves it
// there. A box that cannot be filed (a mistake of the caller: the bodies and things of the game
// are small) is logged and the entity is left out of the grid.
func (s *State) fileEntity(e state.Entity) {
	if err := s.grid.Set(e.ID(), gridBox(e.BoundingBox())); err != nil {
		logging.Error("zonelayer: an entity was not put in the grid", "entity", e.ID(), "err", err)
	}
}

// entityView is what a viewer is told of an entity.
func (s *State) entityView(e state.Entity) state.EntityView {
	view := state.EntityView{ID: e.ID(), Kind: e.KindID(), Pos: e.Position()}
	if fillView, ok := entityViewFillerByKind[e.KindID()]; ok {
		fillView(s, e, &view)
	}
	return view
}

// entityIDsSeenBy returns the IDs of the entities that a viewer with the tags is told of, by ID:
// the ones that everyone is told of, the ones in the cells that the tags say it subscribes to, and
// its own body. A viewer with no cell in its tags is told of the first and the last.
func (s *State) entityIDsSeenBy(tags state.Tags, own state.EntityID) []state.EntityID {
	var ids []state.EntityID
	for id := range s.entities.Lookup(state.VisibleToAll) {
		ids = append(ids, id)
	}
	if packed, ok := tags.IDOfKind(state.CellTagKind); ok {
		sight, _ := tags.IDOfKind(state.SightTagKind)
		area := SightArea(state.UnpackCellRef(packed), int32(sight))
		for id := range s.EntityIDsInArea(area) {
			ids = append(ids, id)
		}
	}
	if own != 0 {
		ids = append(ids, own)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// tellCellsChanged tells the clients that an entity that is seen only by the ones in sight went
// from the cells it touched to others: the cells that it left, and the whole entity in the cells it
// touches now. It tells nothing when the cells are the same.
func (s *State) tellCellsChanged(before, after state.Entity) {
	if state.VisibilityOf(after) == state.VisibleToAll {
		return
	}
	// the cells are a rectangle of cells: most moves leave it as it is, and cost no allocation
	boxBefore, boxAfter := before.BoundingBox(), after.BoundingBox()
	sameCells := CellOf(boxBefore.Min) == CellOf(boxAfter.Min) &&
		CellOf(boxBefore.Max) == CellOf(boxAfter.Max)
	if sameCells {
		return
	}
	was, now := CellsOfArea(boxBefore), CellsOfArea(boxAfter)
	var left []state.CellRef
	for _, cell := range was {
		if !slices.Contains(now, cell) {
			left = append(left, cell)
		}
	}
	if len(left) > 0 {
		s.events.Add(event.EntityLeftCells{EntityID: after.ID(), Cells: left})
	}
	s.events.Add(event.EntityEnteredCells{Entity: s.entityView(after), Cells: now})
}

// SetCharacterSight sets how far a character sees, in units, and tells the character. It reports
// whether the character is in the zonelayer.
func (s *State) SetCharacterSight(characterID state.CharacterID, sight int32) bool {
	c := s.characters.Ptr(characterID)
	if c == nil {
		return false
	}
	c.SetSightUnits(sight)
	s.events.Add(event.CharacterSightChanged{CharacterID: characterID, Sight: c.sight})
	return true
}

// PrepareOccupancy tells the zonelayer how big the map is, in cells, so that it can keep which
// cells the static entities block. It is done once, before the first static entity is added.
func (s *State) PrepareOccupancy(cols, rows int32) {
	s.occupancy = tilemap.NewOccupancy(cols, rows)
	for _, e := range s.entities.All() {
		if static, ok := e.(entity.StaticEntity); ok {
			s.occupy(static, 1)
		}
	}
}

// OccupancyReady reports whether the zonelayer knows the size of its map, which is when it has
// been populated.
func (s *State) OccupancyReady() bool { return s.occupancy != nil }

// Occupancy is the cells that the static entities block, for a body that walks on the map with
// them (tilemap.TileMap.WithOccupancy). It is nil until the zonelayer is populated, and it is not
// to be changed.
func (s *State) Occupancy() *tilemap.Occupancy { return s.occupancy }

// CellBlocked reports whether a static entity blocks the cell.
func (s *State) CellBlocked(c tilemap.Cell) bool { return s.occupancy.Blocked(c) }

// occupy adds one (or takes one away, with -1) to the count of every cell the entity blocks that
// is on the map.
func (s *State) occupy(e entity.StaticEntity, by int) {
	if s.occupancy != nil {
		s.occupancy.Add(e.Cells(), by)
	}
}

// AddStaticEntity puts a static entity of a type on the map, with its origin, its size in cells and
// the cells that it blocks, and tells the clients. The collision is kept as it is given and must
// not be changed afterwards. It returns the ID of the entity.
func (s *State) AddStaticEntity(spec state.StaticSpec) state.EntityID {
	s.lastEntityID++
	e := entity.NewStaticEntity(state.EntityID(s.lastEntityID), spec)
	s.entities.Set(e.ID(), e)
	s.fileEntity(e)
	s.occupy(e, 1)
	s.events.Add(event.StaticEntityAppeared{EntityID: e.ID(), Spec: spec})
	return e.ID()
}

// StaticEntityByID returns the entity with the ID when it is a static entity.
func (s *State) StaticEntityByID(entityID state.EntityID) (entity.StaticEntity, bool) {
	e, ok := s.entities.Get(entityID)
	if !ok {
		return entity.StaticEntity{}, false
	}
	static, ok := e.(entity.StaticEntity)
	return static, ok
}

// MoveStaticEntity puts a static entity with its origin at another position: the cells that it
// blocks follow it. It reports whether the entity is there and moved.
func (s *State) MoveStaticEntity(entityID state.EntityID, origin state.Vec) bool {
	e, ok := s.StaticEntityByID(entityID)
	if !ok || e.Position() == origin {
		return false
	}
	s.occupy(e, -1)
	moved := e.MovedTo(origin).(entity.StaticEntity)
	s.entities.Set(entityID, moved)
	s.fileEntity(moved)
	s.occupy(moved, 1)
	s.events.Add(event.EntityMoved{
		EntityID: entityID, From: e.Position(), Path: state.Path{origin},
		Radius: state.ReachOf(moved), Visibility: state.VisibilityOf(moved),
	})
	s.tellCellsChanged(e, moved)
	return true
}

// ChangeStaticCollision gives a static entity another collision, and tells the clients: a gate
// that opens or a tree that is cut. It reports whether the entity is there.
func (s *State) ChangeStaticCollision(entityID state.EntityID, collision []state.CellOffset) bool {
	e, ok := s.StaticEntityByID(entityID)
	if !ok {
		return false
	}
	s.occupy(e, -1)
	changed := e.WithCollision(collision)
	s.entities.Set(entityID, changed)
	s.occupy(changed, 1)
	s.events.Add(event.StaticEntityChanged{EntityID: entityID, Spec: changed.Spec()})
	return true
}

// RemoveStaticEntity takes a static entity off the map and tells the clients. It reports whether
// the entity was there.
func (s *State) RemoveStaticEntity(entityID state.EntityID) bool {
	e, ok := s.StaticEntityByID(entityID)
	if !ok {
		return false
	}
	s.occupy(e, -1)
	s.entities.Delete(entityID)
	s.grid.Remove(entityID)
	s.events.Add(event.StaticEntityRemoved{
		EntityID: entityID, Box: e.BoundingBox(), Visibility: e.Visibility(),
	})
	return true
}

var _ ReadOnlyZoneLayerState = (*State)(nil)

// ReadOnlyZoneLayerState is the read methods of the state of a zonelayer: what an action may use of
// a copy that another engine published, which it must never change (R5, R12).
type ReadOnlyZoneLayerState interface {
	CharacterCount() int
	// EntityIDsInArea returns the IDs of the entities in an area, of the kinds given.
	EntityIDsInArea(area state.Rect, kinds ...state.KindID) iter.Seq[state.EntityID]
	// CharacterEntityIDsNear returns the IDs of the bodies of the characters near a position.
	CharacterEntityIDsNear(center state.Vec, radius int32) iter.Seq[state.EntityID]
	// CellBlocked reports whether a static entity blocks the cell.
	CellBlocked(c tilemap.Cell) bool
}

// gridBox is the box of the grid of a rectangle of the state.
func gridBox(r state.Rect) spatialgrid.Box {
	return spatialgrid.Box{MinX: r.Min.X, MinY: r.Min.Y, MaxX: r.Max.X, MaxY: r.Max.Y}
}
