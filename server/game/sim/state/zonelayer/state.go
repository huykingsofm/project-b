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

// GridCellUnits is how many units a cell of the grids of a zonelayer is wide and high: a power of
// two. The grids only find what may be in an area, so that what is seen is chosen among a few
// entities and not all of them; they are never what a client is told about.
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
				view.Species = c.species
				view.Skills = c.skills.Clone()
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

	// spawners are where monsters appear, and lastSpawnerID the number that the last was given
	spawners      stablemap.Map[state.SpawnerID, Spawner]
	lastSpawnerID state.SpawnerID

	// bodies links each character to the entity that is its body, and back.
	bodies stablebimap.BiMap[state.CharacterID, state.EntityID]
	// lastEntityID is the number that the last entity of the zonelayer was given, counted up from
	// 1: it is never given again.
	lastEntityID uint64

	// grid files each entity in the one cell that its position is in, however large its box is, and
	// viewers files each character in the cell of its body: to find the entities in an area, and
	// the characters whose sight may reach it, without looking at all of them. They are made from
	// the entities and the characters and kept with them, so they are not written: Decode makes
	// them again.
	grid    spatialgrid.Points[state.EntityID, struct{}]
	viewers Viewers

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
	var err error
	if s.grid, err = spatialgrid.NewPoints[state.EntityID, struct{}](GridCellUnits); err != nil {
		logging.Error("zonelayer: the grid of the entities was not made", "err", err)
	}
	if s.viewers, err = NewViewers(); err != nil {
		logging.Error("zonelayer: the grid of the viewers was not made", "err", err)
	}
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
		c.health, c.stats.MaxHealth, c.radius = body.Health(), body.MaxHealth(), body.Radius()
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

// NearestCharacter is the character whose body is nearest to a position, within `within` units of
// it from the middle of the body, among the ones that `accept` says yes to (it is given the
// character and where its body is); of two at the same distance, the one with the lower ID.
func (s *State) NearestCharacter(
	at state.Vec, within int32, accept func(c Character, bodyAt state.Vec) bool,
) (state.CharacterID, bool) {
	var best state.CharacterID
	bestDistance, found := int64(within)*int64(within), false
	for cell, list := range s.grid.Cells(gridBox(SightSquare(at, within))) {
		if !SeesSome(at, within, rectOf(cell)) {
			continue
		}
		for _, point := range list {
			characterID, isBody := s.bodies.GetByV2(point.Key)
			if !isBody {
				continue
			}
			bodyAt := state.Vec{X: point.X, Y: point.Y}
			dx, dy := int64(bodyAt.X)-int64(at.X), int64(bodyAt.Y)-int64(at.Y)
			distance := dx*dx + dy*dy
			if distance > bestDistance ||
				(found && distance == bestDistance && characterID > best) {
				continue
			}
			if c, ok := s.CharacterByID(characterID); ok && accept(c, bodyAt) {
				best, bestDistance, found = characterID, distance, true
			}
		}
	}
	return best, found
}

// SetAutoFocus sets the character that a character goes after in auto mode, 0 for none. It reports
// whether the character is in the zonelayer.
func (s *State) SetAutoFocus(characterID, focus state.CharacterID) bool {
	c := s.characters.Ptr(characterID)
	if c == nil {
		return false
	}
	c.auto.Focus = focus
	return true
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
	e := entity.NewCharacterEntity(id, at, c.radius, c.health, c.stats.MaxHealth)
	s.entities.Set(e.ID(), e)
	s.addToGrid(e)
	c.health, c.stats.MaxHealth, c.radius = 0, 0, 0 // from here on they are the body's
	s.characters.Set(c.characterID, c)
	s.bodies.Link(c.characterID, e.ID())
	s.fileViewer(c.characterID)
	s.monsterArrived(c.spawnerID)
	s.events.Add(
		event.CharacterEntered{
			EntityID: e.ID(), CharacterID: c.characterID, ZoneID: s.zoneID, Name: c.name,
			Pos: at, Radius: e.Radius(), Health: e.Health(), MaxHealth: e.MaxHealth(),
			Facing: e.Facing(), Speed: s.SpeedPerTick(c), Sight: c.sight, Group: c.group,
			Species:    c.species,
			Skills:     c.skills.Clone(),
			Visibility: state.VisibilityOf(e),
		},
	)
	if c.group.IsSharing() {
		// the group sees what this character sees; a character by itself is given its view
		s.tellSightMoved(c.characterID, sightCircle{}, circleAt(at, c.sight))
	}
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
	s.addToGrid(e)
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
	s.dropFromGrid(item)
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
	s.addToGrid(moved)
	if characterID, isBody := s.bodies.GetByV2(entityID); isBody {
		s.fileViewer(characterID)
	}
	s.events.Add(event.EntityMoved{
		EntityID: entityID, From: from, Path: path,
		Facing: facing, Visibility: state.VisibilityOf(e),
	})
	s.tellSightChanged(e, moved)
	return true
}

// ResolveCharacterCommand tells the character that its command with the number seq took effect in
// this tick, and which entities it made. The client uses it to keep what it predicted of the
// command or to put it right.
func (s *State) ResolveCharacterCommand(
	characterID state.CharacterID, seq uint32, entityIDs []state.EntityID,
) {
	s.events.Add(event.CommandResolved{
		CharacterID: characterID, Seq: seq, EntityIDs: entityIDs,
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
		AttackerPos: body.Position(), TargetPos: target.Position(),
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
			Visibility: state.VisibilityOf(e),
		},
	)
	if after.Health() > 0 {
		return false
	}
	s.events.Add(event.EntityDied{
		EntityID: entityID, At: e.Position(), Visibility: state.VisibilityOf(e),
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
	var circles []sightCircle
	if id, ok := tags.IDOfKind(state.CharacterTagKind); ok {
		if entityID, found := s.bodies.GetByV1(state.CharacterID(id)); found {
			view.ViewerCharacterID, view.ViewerEntityID = state.CharacterID(id), entityID
			if c, ok := s.characters.Get(state.CharacterID(id)); ok {
				view.ViewerSight = c.sight
				circles = s.circlesOfSightOf(c)
			}
		}
	}
	for _, id := range s.entityIDsSeenBy(view.ViewerEntityID, circles) {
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
	w.Uvarint(uint64(s.lastSpawnerID))
	w.Uvarint(uint64(s.spawners.Len()))
	for _, spawner := range s.spawners.All() {
		spawner.encode(w)
	}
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
		h.U64(uint64(c.group.ID))
		h.Bool(c.group.ShareSight)
		h.U64(uint64(c.species))
		h.U64(uint64(c.spawnerID))
		h.U64(uint64(c.corpseTicks))
		hashAutoMode(&h, c.auto)
		h.U64(c.orderNumber)
		for key, until := range c.cooldowns.All() {
			h.U64(uint64(key))
			h.U64(until)
		}
	}
	h.U64(uint64(s.lastSpawnerID))
	for _, spawner := range s.spawners.All() {
		h.U64(uint64(spawner.id))
		h.U64(uint64(spawner.spec.Species))
		h.U64(uint64(spawner.alive))
		h.U64(uint64(spawner.pending))
		h.U64(spawner.pendingSince)
		h.U64(uint64(spawner.group.ID))
	}
	return h.Sum()
}

// AddCorpseEntity lays the corpse of a kind on the ground at a position, to be removed at the tick
// expiry, and returns its entity.
func (s *State) AddCorpseEntity(kind state.KindID, at state.Vec, expiry uint64) state.EntityID {
	s.lastEntityID++
	id := state.EntityID(s.lastEntityID)
	e := entity.NewCorpseEntity(id, at, kind, expiry)
	s.entities.Set(id, e)
	s.addToGrid(e)
	s.events.Add(event.CorpseAppeared{
		EntityID: id, Kind: kind, Pos: at, Visibility: state.VisibilityOf(e),
	})
	return id
}

// RemoveCorpseEntity takes a corpse off the ground. It reports whether the entity was one.
func (s *State) RemoveCorpseEntity(entityID state.EntityID) bool {
	e, ok := s.entities.Get(entityID)
	if !ok {
		return false
	}
	corpse, isCorpse := e.(entity.CorpseEntity)
	if !isCorpse {
		return false
	}
	s.entities.Delete(entityID)
	s.dropFromGrid(corpse)
	s.events.Add(event.CorpseDisappeared{
		EntityID: entityID, At: corpse.Position(), Visibility: state.VisibilityOf(corpse),
	})
	return true
}

// AddSpawner makes a spawner of the spec, with the template of its monsters and their group, and
// returns its number.
func (s *State) AddSpawner(
	spec state.SpawnerSpec, template state.CharacterTemplate, group state.Group,
) state.SpawnerID {
	s.lastSpawnerID++
	s.spawners.Set(s.lastSpawnerID, Spawner{
		id: s.lastSpawnerID, spec: spec, template: template, group: group,
	})
	return s.lastSpawnerID
}

// SpawnerByID returns the spawner with the number.
func (s *State) SpawnerByID(id state.SpawnerID) (Spawner, bool) { return s.spawners.Get(id) }

// AddPendingMonsters records that `count` monsters of the spawner were asked of the world at the
// tick. A request that has not been answered by `timeout` ticks after the last one is let go of
// first, since a message that was lost never answers.
func (s *State) AddPendingMonsters(id state.SpawnerID, count int32, tick, timeout uint64) {
	spawner := s.spawners.Ptr(id)
	if spawner == nil {
		return
	}
	if spawner.pending > 0 && tick-spawner.pendingSince > timeout {
		spawner.pending = 0
	}
	spawner.pending += count
	spawner.pendingSince = tick
}

// DropPendingMonster records that a monster that was asked of the world was not made (it had no
// place to stand on).
func (s *State) DropPendingMonster(id state.SpawnerID) {
	if spawner := s.spawners.Ptr(id); spawner != nil {
		spawner.pending = max(0, spawner.pending-1)
	}
}

// DropStalePendingMonsters lets go of the monsters that were asked of the world more than `timeout`
// ticks ago and have not come.
func (s *State) DropStalePendingMonsters(id state.SpawnerID, tick, timeout uint64) {
	spawner := s.spawners.Ptr(id)
	if spawner != nil && spawner.pending > 0 && tick-spawner.pendingSince > timeout {
		spawner.pending = 0
	}
}

// ReplaceMonsterWithCorpse takes the monster whose body is the entity out of the zonelayer, which
// tells the clients that it left, and lays its corpse where it died, when its species leaves one
// for a while: the corpse is removed at the tick that it returns. It reports whether the entity is
// the body of a monster.
func (s *State) ReplaceMonsterWithCorpse(
	bodyID state.EntityID, tick uint64,
) (corpseID state.EntityID, removeAt uint64, laid bool, ok bool) {
	characterID, isBody := s.bodies.GetByV2(bodyID)
	if !isBody {
		return 0, 0, false, false
	}
	c, found := s.CharacterByID(characterID)
	body, hasBody := s.entities.Get(bodyID)
	if !found || !hasBody || !c.species.IsMonster() {
		return 0, 0, false, false
	}
	at := body.Position()
	s.removeCharacterEntity(characterID, true)
	kind, leaves := state.CorpseKindOf(c.species)
	if !leaves || c.corpseTicks == 0 {
		return 0, 0, false, true
	}
	removeAt = tick + uint64(c.corpseTicks)
	return s.AddCorpseEntity(kind, at, removeAt), removeAt, true, true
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
		spawners:     s.spawners.Clone(), lastSpawnerID: s.lastSpawnerID,
		grid:      s.grid.Clone(),
		viewers:   s.viewers.Clone(),
		occupancy: s.occupancy.Clone(),
	}
}

// monsterArrived counts a monster of the spawner that is in the zonelayer.
func (s *State) monsterArrived(id state.SpawnerID) {
	if spawner := s.spawners.Ptr(id); spawner != nil {
		spawner.alive++
		spawner.pending = max(0, spawner.pending-1)
	}
}

// monsterGone counts a monster of the spawner that is not in the zonelayer any more.
func (s *State) monsterGone(id state.SpawnerID) {
	if spawner := s.spawners.Ptr(id); spawner != nil {
		spawner.alive = max(0, spawner.alive-1)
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
	if c.group.IsSharing() {
		s.tellSightMoved(characterID, circleAt(body.Position(), c.sight), sightCircle{})
	}
	// who sees the body is worked out while its character still sees: a group may see it by that
	// character alone, and would not be told after it is gone
	seenBy := s.ownersSeeing(body.Position())
	s.entities.Delete(entityID)
	s.dropFromGrid(body)
	s.viewers.Remove(characterID)
	s.characters.Delete(characterID)
	s.bodies.UnlinkByV1(characterID)
	s.monsterGone(c.spawnerID)
	s.events.Add(
		event.CharacterLeft{
			EntityID: entityID, CharacterID: characterID,
			At: body.Position(), LeftTheWorld: leftTheWorld,
			Visibility: state.VisibilityOf(body), SeenBy: seenBy,
		},
	)
	return c, true
}

// ownersSeeing returns the owners of a sight that reach the position, in order and each once.
func (s *State) ownersSeeing(at state.Vec) state.SightOwners {
	var owners state.SightOwners
	for viewer := range s.viewers.Seeing(at) {
		owners = append(owners, viewer.Owner())
	}
	return owners.Distinct()
}

// entityView is what a viewer is told of an entity.
func (s *State) entityView(e state.Entity) state.EntityView {
	view := state.EntityView{ID: e.ID(), Kind: e.KindID(), Pos: e.Position()}
	if fillView, ok := entityViewFillerByKind[e.KindID()]; ok {
		fillView(s, e, &view)
	}
	return view
}

// sightCircle is the circle that a character sees by, or none: a character that is not in the
// zonelayer yet, or is not any more, sees nothing.
type sightCircle struct {
	at      state.Vec
	sight   int32
	present bool
}

// circleAt is the circle of a character at a position, seeing `sight` units.
func circleAt(at state.Vec, sight int32) sightCircle {
	return sightCircle{at: at, sight: sight, present: true}
}

// sees says whether the circle reaches the position.
func (c sightCircle) sees(target state.Vec) bool {
	return c.present && Sees(c.at, c.sight, target)
}

// square is the square that holds the circle.
func (c sightCircle) square() state.Rect { return SightSquare(c.at, c.sight) }

// entityIDsSeenBy returns the IDs of the entities that the viewer whose body is `own` is told of,
// by ID: the ones that everyone is told of, the ones whose position is within one of the circles of
// its sight (its own, and the ones of the characters of its group that share their sight with it),
// and its own body.
func (s *State) entityIDsSeenBy(own state.EntityID, circles []sightCircle) []state.EntityID {
	var ids []state.EntityID
	for id := range s.entities.Lookup(state.VisibleToAll) {
		ids = append(ids, id)
	}
	if _, ok := s.entities.Get(own); ok {
		for _, circle := range circles {
			for cell, list := range s.grid.Cells(gridBox(circle.square())) {
				rect := rectOf(cell)
				if !SeesSome(circle.at, circle.sight, rect) {
					continue
				}
				whole := SeesWhole(circle.at, circle.sight, rect)
				for _, point := range list {
					if whole || circle.sees(state.Vec{X: point.X, Y: point.Y}) {
						ids = append(ids, point.Key)
					}
				}
			}
		}
		ids = append(ids, own)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// circlesOfSightOf are the circles that the character sees by: its own, and when its group shares
// its sight, the ones of the characters of the group that have a body.
func (s *State) circlesOfSightOf(c Character) []sightCircle {
	body, found := s.bodies.GetByV1(c.characterID)
	if !found {
		return nil
	}
	own, _ := s.entities.Get(body)
	circles := []sightCircle{circleAt(own.Position(), c.sight)}
	if !c.group.IsSharing() {
		return circles
	}
	for _, other := range s.characters.All() {
		if other.characterID == c.characterID || other.group.ID != c.group.ID {
			continue
		}
		if otherBody, ok := s.bodies.GetByV1(other.characterID); ok {
			e, _ := s.entities.Get(otherBody)
			circles = append(circles, circleAt(e.Position(), other.sight))
		}
	}
	return circles
}

// groupsSeeing returns the groups, each once and in order, that have a character whose own sight
// reaches the position.
func (s *State) groupsSeeing(at state.Vec) []state.GroupID {
	var groups []state.GroupID
	for viewer := range s.viewers.Seeing(at) {
		if viewer.Group != 0 {
			groups = append(groups, viewer.Group)
		}
	}
	slices.Sort(groups)
	return slices.Compact(groups)
}

// otherCharacterOfGroupSees says whether a character of the group, other than `except`, sees the
// position by its own sight.
func (s *State) otherCharacterOfGroupSees(
	group state.GroupID, except state.CharacterID, at state.Vec,
) bool {
	for viewer := range s.viewers.Seeing(at) {
		if viewer.Group == group && viewer.ID != except {
			return true
		}
	}
	return false
}

// tellSightChanged tells the clients that an entity that is seen only by the ones in sight went
// from one position to another: the owners whose sight reached its position before and no longer
// does are told that it left, and the ones whose sight reaches it now and did not are told the
// whole entity. An owner is a character that sees by itself, or a group: a group sees a position
// when a character of it does. When the entity is the body of a character, the owner of that
// character is told in the same way of what its sight no longer reaches and what it newly reaches.
// Nothing is kept of what an owner was told: it is worked out from where both were, so a body that
// goes in and out of sight between two ticks is not told.
func (s *State) tellSightChanged(before, after state.Entity) {
	from, to := before.Position(), after.Position()
	bodyOf, isBody := s.bodies.GetByV2(after.ID())
	if state.VisibilityOf(after) != state.VisibleToAll {
		var bodyGroup state.GroupID
		if isBody {
			c, _ := s.characters.Get(bodyOf)
			if c.group.IsSharing() {
				bodyGroup = c.group.ID
			}
		}
		var entered, left []state.SightOwner
		var groups []state.GroupID
		for viewer := range s.viewers.Crossing(from, to) {
			switch {
			case isBody && viewer.ID == bodyOf:
				continue
			case viewer.Group != 0:
				// its group sees the body of a character of the group wherever it goes
				if viewer.Group != bodyGroup {
					groups = append(groups, viewer.Group)
				}
				continue
			}
			was, now := Sees(viewer.At, viewer.Sight, from), Sees(viewer.At, viewer.Sight, to)
			switch {
			case now && !was:
				entered = append(entered, viewer.Owner())
			case was && !now:
				left = append(left, viewer.Owner())
			}
		}
		if len(groups) > 0 {
			slices.Sort(groups)
			groups = slices.Compact(groups)
			wasSeen, nowSeen := s.groupsSeeing(from), s.groupsSeeing(to)
			for _, group := range groups {
				was, now := slices.Contains(wasSeen, group), slices.Contains(nowSeen, group)
				switch {
				case now && !was:
					entered = append(entered, state.SightOwnerOfGroup(group))
				case was && !now:
					left = append(left, state.SightOwnerOfGroup(group))
				}
			}
		}
		if len(left) > 0 {
			s.events.Add(event.EntityLeftSight{EntityID: after.ID(), Owners: left})
		}
		if len(entered) > 0 {
			s.events.Add(event.EntityEnteredSight{Entity: s.entityView(after), Owners: entered})
		}
	}
	if !isBody {
		return
	}
	c, _ := s.characters.Get(bodyOf)
	s.tellSightMoved(bodyOf, circleAt(from, c.sight), circleAt(to, c.sight))
}

// tellSightMoved tells the owner of a character what it newly sees and what it no longer sees, when
// the circle that the character sees by goes from the one before to the one after; a circle that
// is not present is where the character was not there yet (it appears) or is not any more (it is
// gone). A group does not newly see what another character of it saw already, and does not lose
// what another still sees.
func (s *State) tellSightMoved(characterID state.CharacterID, before, after sightCircle) {
	bodyID, _ := s.bodies.GetByV1(characterID)
	c, _ := s.characters.Get(characterID)
	owner := c.SightOwner()
	owners := []state.SightOwner{owner}
	var covering state.Rect
	switch {
	case before.present && after.present:
		was, now := before.square(), after.square()
		covering = state.Rect{
			Min: state.Vec{X: min(was.Min.X, now.Min.X), Y: min(was.Min.Y, now.Min.Y)},
			Max: state.Vec{X: max(was.Max.X, now.Max.X), Y: max(was.Max.Y, now.Max.Y)},
		}
	case before.present:
		covering = before.square()
	case after.present:
		covering = after.square()
	default:
		return
	}
	for cell, list := range s.grid.Cells(gridBox(covering)) {
		rect := rectOf(cell)
		if s.sameSightOfCircles(rect, before, after) {
			continue
		}
		for _, point := range list {
			at := state.Vec{X: point.X, Y: point.Y}
			wasSeen, nowSeen := before.sees(at), after.sees(at)
			if wasSeen == nowSeen || point.Key == bodyID {
				continue
			}
			e, _ := s.entities.Get(point.Key)
			if state.VisibilityOf(e) == state.VisibleToAll {
				continue
			}
			if owner.IsGroup() && s.otherCharacterOfGroupSees(owner.Group, characterID, at) {
				continue
			}
			if nowSeen {
				s.events.Add(event.EntityEnteredSight{Entity: s.entityView(e), Owners: owners})
			} else {
				s.events.Add(event.EntityLeftSight{EntityID: point.Key, Owners: owners})
			}
		}
	}
}

// sameSightOfCircles says whether whoever stands in the box has nothing to be told of what it sees
// when the character goes from one circle to the other.
func (s *State) sameSightOfCircles(box state.Rect, before, after sightCircle) bool {
	switch {
	case before.present && after.present:
		return sameSight(
			box, before.at, before.sight, before.sight, after.at, after.sight, after.sight,
		)
	case before.present:
		return !SeesSome(before.at, before.sight, box)
	default:
		return !SeesSome(after.at, after.sight, box)
	}
}

// SetCharacterSight sets how far a character sees, in units, and tells the character. It reports
// whether the character is in the zonelayer.
func (s *State) SetCharacterSight(characterID state.CharacterID, sight int32) bool {
	c := s.characters.Ptr(characterID)
	if c == nil {
		return false
	}
	before := c.sight
	c.SetSightUnits(sight)
	s.fileViewer(characterID)
	s.events.Add(event.CharacterSightChanged{CharacterID: characterID, Sight: c.sight})
	if bodyID, ok := s.bodies.GetByV1(characterID); ok {
		body, _ := s.entities.Get(bodyID)
		s.tellSightMoved(
			characterID, circleAt(body.Position(), before), circleAt(body.Position(), c.sight),
		)
	}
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
	s.addToGrid(e)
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
	s.addToGrid(moved)
	s.occupy(moved, 1)
	s.events.Add(event.EntityMoved{
		EntityID: entityID, From: e.Position(), Path: state.Path{origin},
		Visibility: state.VisibilityOf(moved),
	})
	s.tellSightChanged(e, moved)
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
	s.dropFromGrid(e)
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
	// CellBlocked reports whether a static entity blocks the cell.
	CellBlocked(c tilemap.Cell) bool
}

// addToGrid puts an entity in the cell that its position is in.
func (s *State) addToGrid(e state.Entity) {
	at := e.Position()
	s.grid.Set(e.ID(), at.X, at.Y, struct{}{})
}

// dropFromGrid takes an entity out of the grid.
func (s *State) dropFromGrid(e state.Entity) { s.grid.Remove(e.ID()) }

// fileViewer files a character at the position of its body. A character with no body is not
// filed.
func (s *State) fileViewer(characterID state.CharacterID) {
	bodyID, ok := s.bodies.GetByV1(characterID)
	if !ok {
		return
	}
	body, found := s.entities.Get(bodyID)
	c, known := s.characters.Get(characterID)
	if !found || !known {
		return
	}
	s.viewers.Set(characterID, body.Position(), c.sight, c.SightOwner().Group)
}

// gridBox is the box of the grid of a rectangle of the state.
func gridBox(r state.Rect) spatialgrid.Box {
	return spatialgrid.Box{MinX: r.Min.X, MinY: r.Min.Y, MaxX: r.Max.X, MaxY: r.Max.Y}
}

// hashAutoMode works what a character does by itself into the hash.
func hashAutoMode(h *sim.Hasher, a state.AutoMode) {
	h.Bool(a.Enabled)
	h.U64(uint64(uint32(a.Home.X)))
	h.U64(uint64(uint32(a.Home.Y)))
	h.U64(uint64(uint32(a.PatrolRange)))
	h.U64(uint64(uint32(a.ActivityRange)))
	h.U64(uint64(uint32(a.EngageRange)))
	h.U64(uint64(uint32(a.ChaseRange)))
	h.U64(uint64(a.TargetKinds))
	h.U64(uint64(a.ReactionTicks))
	h.U64(uint64(a.Focus))
}
