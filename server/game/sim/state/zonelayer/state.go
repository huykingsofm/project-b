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
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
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
	state.CharacterKindID: func(
		zoneLayerState *State, placed state.Entity, view *state.EntityView,
	) {
		body := placed.(entity.CharacterEntity)
		view.Radius = body.Radius()
		view.Health = body.Health()
		view.Energy = body.Energy()
		if characterID, ok := zoneLayerState.bodies.GetByV2(body.ID()); ok {
			view.CharacterID = characterID
			if character, found := zoneLayerState.characters.Get(characterID); found {
				view.Name = character.name
				view.Stamina, view.Gait = character.stamina, character.gait
				view.Stats = zoneLayerState.statsOf(character).Only(state.PublicStats)
				view.LookID = character.lookID
				view.MajorRealm = character.progress.MajorRealm
				view.WeaponItemID = character.WeaponItemID()
				view.Group = character.group.ID
				view.SharesSight = character.group.IsSharing()
				view.Species = character.species
				view.Form = character.formID
				view.Skills = character.skills.Clone()
				view.Activities = zoneLayerState.activityViewsOf(characterID)
			}
		}
	},
	state.StaticKindID: func(_ *State, placed state.Entity, view *state.EntityView) {
		static := placed.(entity.StaticEntity)
		view.Static = static.Spec()
	},
	state.ItemKindID: func(_ *State, placed state.Entity, view *state.EntityView) {
		item := placed.(entity.ItemEntity)
		view.Radius = item.Radius()
		view.ItemID, view.Count = item.ItemID(), item.Count()
	},
	state.SkillEntityKindID: func(
		zoneLayerState *State, placed state.Entity, view *state.EntityView,
	) {
		skillEntity := placed.(entity.SkillEntity)
		view.Radius = skillEntity.Radius()
		view.SkillID = skillEntity.SkillID()
		view.CasterEntityID, _ = zoneLayerState.bodies.GetByV1(skillEntity.CasterID())
		view.SkillEntityDetail = skillEntity.Detail()
		view.SkillEntityMilliseconds = (zoneLayerState.tick - min(
			skillEntity.StartTick(), zoneLayerState.tick,
		)) * uint64(zoneLayerState.tickMs)
	},
}

// State is the state of a zonelayer.
type State struct {
	// Data.
	zoneID     sim.StateID
	worldID    sim.StateID
	tick       uint64
	tickMs     uint32      // how long a tick of the engine is, in milliseconds (0: not told)
	clock      state.Clock // the real time of a tick, which what is outside the game sets
	entities   table.Table[state.EntityID, state.Entity]
	characters stablemap.Map[state.CharacterID, Character]
	chat       ring.Ring[ChatMessage]

	// spawners are where monsters appear, by the ID that its zone gave each
	spawners stablemap.Map[state.EntityID, Spawner]

	// activities are what each character does now that lasts, in the order they started: a
	// character that does nothing has no entry
	activities stablemap.Map[state.CharacterID, CharacterActivities]

	// bodies links each character to the entity that is its body, and back.
	bodies stablebimap.BiMap[state.CharacterID, state.EntityID]
	// lastEntityID is the number that the last entity of the zonelayer was given, counted up from
	// 1: it is never given again.
	lastEntityID uint64

	// grid files the footprint of each entity in every cell that it touches, and viewers files each
	// character in the cell of its body: to find the entities in an area, and the characters whose
	// sight may reach it, without looking at all of them. They are made from the entities and the
	// characters and kept with them, so they are not written: Decode makes them again.
	grid    spatialgrid.Boxes[state.EntityID]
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
	zoneLayerState := &State{
		zoneID: zoneID, worldID: worldID, chat: ring.New[ChatMessage](chatKeep),
	}
	// the column of kinds finds the entities of a kind
	if err := zoneLayerState.entities.Index(func(entity state.Entity) (state.KindID, bool) {
		return entity.KindID(), true
	}); err != nil {
		logging.Error("zonelayer: the column of kinds was not declared", "err", err)
	}
	// the column of visibilities finds the entities that everyone is told of
	if err := zoneLayerState.entities.Index(func(entity state.Entity) (state.Visibility, bool) {
		return state.VisibilityOf(entity), true
	}); err != nil {
		logging.Error("zonelayer: the column of visibilities was not declared", "err", err)
	}
	var err error
	if zoneLayerState.grid, err = spatialgrid.NewBoxes[state.EntityID](GridCellUnits); err != nil {
		logging.Error("zonelayer: the grid of the entities was not made", "err", err)
	}
	if zoneLayerState.viewers, err = NewViewers(); err != nil {
		logging.Error("zonelayer: the grid of the viewers was not made", "err", err)
	}
	return zoneLayerState
}

// statsOf is the stats of a character that the rules read now: with its modifiers
// (Character.FinalStats).
func (zoneLayerState *State) statsOf(character Character) state.CharacterStats {
	return character.FinalStats(zoneLayerState.tick)
}

// SpeedPerTick is how far the character moves in a tick of this zonelayer, in units: the speed
// that it has in a second, over the ticks in a second, rounded to the nearest unit, a half up
// (state.RoundedPerTick). It is 0 for a character that has no speed.
func (zoneLayerState *State) SpeedPerTick(character Character) int32 {
	return state.RoundedPerTick(
		zoneLayerState.speedPerSecondOf(character), zoneLayerState.tickMs,
	)
}

// SpeedPerTickWith is how far the character moves in a tick when what it does keeps `percent` of
// its speed (100: all of it; the whole units a second, the rest dropped) and the ground it stands
// on adds `extraPerSecond` units a second to that (a negative number takes some away): the speed
// with that, over the ticks in a second, rounded the same way, and at least 1 and less than a
// cell, since a step is always shorter than a cell. A character that has no speed has none still.
func (zoneLayerState *State) SpeedPerTickWith(
	character Character, percent, extraPerSecond int32,
) int32 {
	speed := zoneLayerState.speedPerSecondOf(character)
	if speed <= 0 {
		return 0
	}
	speed = int32(int64(speed) * int64(percent) / 100)
	perTick := state.RoundedPerTick(speed+extraPerSecond, zoneLayerState.tickMs)
	return max(1, min(perTick, tilemap.CellSize-1))
}

// TickLengthMs is how many milliseconds a tick of the zonelayer is, for what is told in time to be
// worked out in ticks: a zonelayer that was given no tick counts it as a second.
func (zoneLayerState *State) TickLengthMs() int64 { return state.LengthMs(zoneLayerState.tickMs) }

// AdvanceTick takes the state to the next tick.
func (zoneLayerState *State) AdvanceTick() { zoneLayerState.tick++ }

// Type is the type of the state of a zonelayer.
func (zoneLayerState *State) Type() sim.StateType { return state.ZoneLayerType }

// Tick is the tick that the state is at.
func (zoneLayerState *State) Tick() uint64 { return zoneLayerState.tick }

// TickPeriod is how long a tick of the engine of this state is, or 0 when the state was given none
// and its engine ticks at the period of the cluster.
func (
	zoneLayerState *State,
) TickPeriod() time.Duration {
	return state.PeriodOf(zoneLayerState.tickMs)
}

// TickMs is the length of a tick in milliseconds: 0 when the state was given none.
func (zoneLayerState *State) TickMs() uint32 { return zoneLayerState.tickMs }

// WithTickMs gives the state the length of a tick of its engine, in milliseconds, and returns it.
func (zoneLayerState *State) WithTickMs(milliseconds uint32) *State {
	zoneLayerState.tickMs = milliseconds
	return zoneLayerState
}

// SyncClock sets the clock of the state: now, at its tick, it is unixMs milliseconds since 1970.
func (zoneLayerState *State) SyncClock(unixMs uint64) {
	zoneLayerState.clock = state.Clock{UnixMs: unixMs, Tick: zoneLayerState.tick}
}

// WithClock gives the state a clock, and returns it: what an engine is made with, from the clock
// of the engine that asked for it.
func (zoneLayerState *State) WithClock(clock state.Clock) *State {
	zoneLayerState.clock = clock
	return zoneLayerState
}

// UnixMsAt is the real time of a tick of the state, in milliseconds since 1970, by its clock: 0
// when it was never set.
func (zoneLayerState *State) UnixMsAt(tick uint64) uint64 {
	return zoneLayerState.clock.UnixMsAt(tick, zoneLayerState.tickMs)
}

// Clone returns a copy of the data that shares nothing with the state, and has no event: what the
// engine publishes for the other engines to read.
func (zoneLayerState *State) Clone() sim.State { return zoneLayerState.clone() }

// TakeEvents returns the events of the tick and empties them.
func (zoneLayerState *State) TakeEvents() []sim.Event { return zoneLayerState.events.Take() }

// CharacterCount returns how many characters have a body in the zonelayer.
func (zoneLayerState *State) CharacterCount() int { return zoneLayerState.characters.Len() }

// CharacterByID returns what the zonelayer knows of a character. The health it says is the health
// of the body of the character, which is where it lives while the character is in the zonelayer.
func (zoneLayerState *State) CharacterByID(characterID state.CharacterID) (Character, bool) {
	character, ok := zoneLayerState.characters.Get(characterID)
	if !ok {
		return Character{}, false
	}
	if body, ok := zoneLayerState.CharacterEntityByCharacterID(characterID); ok {
		character.health = body.Health()
		character.energy = body.Energy()
	}
	return character, true
}

// EntityByID returns the entity with the ID.
func (zoneLayerState *State) EntityByID(entityID state.EntityID) (state.Entity, bool) {
	return zoneLayerState.entities.Get(entityID)
}

// ItemEntityByID returns the entity with the ID when it is an item.
func (zoneLayerState *State) ItemEntityByID(entityID state.EntityID) (entity.ItemEntity, bool) {
	item, ok := zoneLayerState.entities.Get(entityID)
	if !ok {
		return entity.ItemEntity{}, false
	}
	itemEntity, ok := item.(entity.ItemEntity)
	return itemEntity, ok
}

// CharacterEntityByCharacterID returns the body of a character.
func (zoneLayerState *State) CharacterEntityByCharacterID(
	characterID state.CharacterID,
) (entity.CharacterEntity, bool) {
	entityID, ok := zoneLayerState.bodies.GetByV1(characterID)
	if !ok {
		return entity.CharacterEntity{}, false
	}
	body, ok := zoneLayerState.entities.Get(entityID)
	if !ok {
		return entity.CharacterEntity{}, false
	}
	characterEntity, ok := body.(entity.CharacterEntity)
	return characterEntity, ok
}

// NearestCharacter is the character whose body is nearest to a position, within `within` units of
// it from the middle of the body, among the ones that `accept` says yes to (it is given the
// character and where its body is); of two at the same distance, the one with the lower ID.
func (zoneLayerState *State) NearestCharacter(
	at state.Vec, within int32, accept func(c Character, bodyAt state.Vec) bool,
) (state.CharacterID, bool) {
	var best state.CharacterID
	bestDistance, found := int64(within)*int64(within), false
	for cell, list := range zoneLayerState.grid.Cells(gridBox(SightSquare(at, within))) {
		if !SeesSome(at, within, rectOf(cell)) {
			continue
		}
		for _, filed := range list {
			characterID, isBody := zoneLayerState.bodies.GetByV2(filed.Key)
			if !isBody {
				continue
			}
			body, _ := zoneLayerState.entities.Get(filed.Key)
			bodyAt := body.Position()
			deltaX, deltaY := int64(bodyAt.X)-int64(at.X), int64(bodyAt.Y)-int64(at.Y)
			distance := deltaX*deltaX + deltaY*deltaY
			if distance > bestDistance ||
				(found && distance == bestDistance && characterID > best) {
				continue
			}
			if character, ok := zoneLayerState.CharacterByID(characterID); ok && accept(
				character, bodyAt,
			) {
				best, bestDistance, found = characterID, distance, true
			}
		}
	}
	return best, found
}

// NearestItemEntity is the item on the ground nearest to a position, within `within` units of it
// from the middle of the item, among the ones that `accept` says yes to; of two at the same
// distance, the one with the lower ID.
func (zoneLayerState *State) NearestItemEntity(
	at state.Vec, within int32, accept func(item entity.ItemEntity) bool,
) (entity.ItemEntity, bool) {
	var best entity.ItemEntity
	bestDistance, found := int64(within)*int64(within), false
	for cell, list := range zoneLayerState.grid.Cells(gridBox(SightSquare(at, within))) {
		if !SeesSome(at, within, rectOf(cell)) {
			continue
		}
		for _, filed := range list {
			item, isItem := zoneLayerState.ItemEntityByID(filed.Key)
			if !isItem {
				continue
			}
			itemAt := item.Position()
			deltaX, deltaY := int64(itemAt.X)-int64(at.X), int64(itemAt.Y)-int64(at.Y)
			distance := deltaX*deltaX + deltaY*deltaY
			if distance > bestDistance ||
				(found && distance == bestDistance && item.ID() > best.ID()) {
				continue
			}
			if accept(item) {
				best, bestDistance, found = item, distance, true
			}
		}
	}
	return best, found
}

// SetAutoFocus sets the character that a character goes after in auto mode, 0 for none. It reports
// whether the character is in the zonelayer.
func (zoneLayerState *State) SetAutoFocus(characterID, focus state.CharacterID) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	character.auto.Focus = focus
	return true
}

// AdvanceCharacterWay makes the point after the next one of the way of a townsfolk its next
// (state.Way.Advanced), and returns the way. It reports whether the character is in the zonelayer.
func (zoneLayerState *State) AdvanceCharacterWay(characterID state.CharacterID) (state.Way, bool) {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return state.Way{}, false
	}
	character.way = character.way.Advanced()
	return character.way, true
}

// SetAutoMode sets what a character does by itself. It reports whether the character is in the
// zonelayer.
func (zoneLayerState *State) SetAutoMode(characterID state.CharacterID, auto state.AutoMode) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	character.auto = auto
	return true
}

// SetCharacterSkill puts usedSkill in the place of the skill of the same kind that the character
// owns, as it is after a use, and tells the character when the use began a cooldown: the skill is
// ready at a later tick than before. It does nothing when the character is not in the zonelayer or
// does not own a skill of the kind.
func (zoneLayerState *State) SetCharacterSkill(
	characterID state.CharacterID, usedSkill state.Skill,
) {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return
	}
	before, owned := character.skills.ByID(usedSkill.ID)
	if !owned {
		return
	}
	character.skills = character.skills.Replaced(usedSkill)
	readyAt := usedSkill.ReadyAtTick
	if readyAt <= zoneLayerState.tick || before.ReadyAtTick == readyAt {
		return
	}
	zoneLayerState.events.Add(event.CharacterSkillCooldownStarted{
		CharacterID: characterID, SkillID: usedSkill.ID,
		Milliseconds: state.MillisecondsLeft(readyAt, zoneLayerState.tick, zoneLayerState.tickMs),
	})
}

// AddCharacterEntity gives a character a body at a position, and returns the entity. The body of a
// townsfolk faces the facing of its way.
func (zoneLayerState *State) AddCharacterEntity(character Character, at state.Vec) state.EntityID {
	zoneLayerState.lastEntityID++
	id := state.EntityID(zoneLayerState.lastEntityID)
	stats := zoneLayerState.statsOf(character)
	heldEntity := entity.NewCharacterEntity(
		id, at, stats.Radius, character.health, stats.MaxHealth, character.energy, stats.MaxEnergy,
	).
		SeenBy(stats.Visibility)
	if character.species == state.SpeciesTownsfolk {
		heldEntity = heldEntity.FacedTo(character.way.Facing)
	}
	zoneLayerState.entities.Set(heldEntity.ID(), heldEntity)
	zoneLayerState.addToGrid(heldEntity)
	character.health, character.energy = 0, 0 // from here on they are the body's
	zoneLayerState.characters.Set(character.characterID, character)
	zoneLayerState.bodies.Link(character.characterID, heldEntity.ID())
	zoneLayerState.fileViewer(character.characterID)
	zoneLayerState.monsterArrived(character.spawnerID)
	zoneLayerState.events.Add(
		event.CharacterEntered{
			EntityID: heldEntity.ID(), CharacterID: character.characterID,
			ZoneID: zoneLayerState.zoneID, Name: character.name,
			Pos: at, Radius: heldEntity.Radius(), Health: heldEntity.Health(),
			Energy: heldEntity.Energy(), Stamina: character.stamina, Gait: character.gait,
			Stats: stats.Only(state.PublicStats), WeaponItemID: character.WeaponItemID(),
			LookID: character.lookID, MajorRealm: character.progress.MajorRealm,
			Facing: heldEntity.Facing(), Group: character.group,
			Species:    character.species,
			Form:       character.formID,
			Skills:     character.skills.Clone(),
			Footprint:  state.FootprintOf(heldEntity),
			Visibility: state.VisibilityOf(heldEntity),
		},
	)
	zoneLayerState.tellKnown(character.characterID)
	zoneLayerState.tellGroupOfNewcomer(character.characterID)
	if character.group.IsSharing() {
		// the group sees what this character sees; a character by itself is given its view
		zoneLayerState.tellSightMoved(
			character.characterID, sightCircle{}, circleAt(at, stats.SightUnits),
		)
	}
	return heldEntity.ID()
}

// RemoveCharacterEntityToMove takes a character and its body out of the zonelayer, on its way to
// another one, and returns the character, whole.
func (zoneLayerState *State) RemoveCharacterEntityToMove(
	characterID state.CharacterID,
) (Character, bool) {
	return zoneLayerState.removeCharacterEntity(characterID, false)
}

// RemoveCharacterEntityFromWorld takes a character and its body out of the zonelayer for good, and
// returns the character, whole: it is not on its way anywhere.
func (zoneLayerState *State) RemoveCharacterEntityFromWorld(
	characterID state.CharacterID,
) (Character, bool) {
	return zoneLayerState.removeCharacterEntity(characterID, true)
}

// AddItemEntity puts count items of a kind on the ground at a position, to be taken off at the tick
// expiry (0: never), and returns its entity. `from` is where the items fell from, which the clients
// show them fly from (the place of a monster that dropped them as loot, or of the character whose
// inventory was full); it is `at` for items that are put down where they lie. It is told, not
// kept.
func (zoneLayerState *State) AddItemEntity(
	itemID state.ItemID, count uint32, at, from state.Vec, expiry uint64,
) state.EntityID {
	zoneLayerState.lastEntityID++
	id := state.EntityID(zoneLayerState.lastEntityID)
	itemEntity := entity.NewItemEntity(id, at, itemID, count, expiry)
	zoneLayerState.entities.Set(itemEntity.ID(), itemEntity)
	zoneLayerState.addToGrid(itemEntity)
	zoneLayerState.events.Add(event.ItemAppeared{
		EntityID: itemEntity.ID(), ItemID: itemID, Count: count, Pos: at, From: from,
		Footprint: state.FootprintOf(itemEntity), Visibility: state.VisibilityOf(itemEntity),
	})
	return itemEntity.ID()
}

// RemoveItemEntity takes an item off the ground and returns it.
func (zoneLayerState *State) RemoveItemEntity(entityID state.EntityID) (entity.ItemEntity, bool) {
	return zoneLayerState.RemoveItemEntityInto(entityID, 0)
}

// RemoveItemEntityInto takes an item off the ground, picked up by the entity, which the clients
// show it fly into, and returns it. The entity is 0 for an item that is taken off for no one.
func (zoneLayerState *State) RemoveItemEntityInto(
	entityID, pickedBy state.EntityID,
) (entity.ItemEntity, bool) {
	item, ok := zoneLayerState.ItemEntityByID(entityID)
	if !ok {
		return entity.ItemEntity{}, false
	}
	zoneLayerState.entities.Delete(entityID)
	zoneLayerState.dropFromGrid(item)
	zoneLayerState.events.Add(event.ItemDisappeared{
		EntityID: entityID, At: item.Position(), PickedBy: pickedBy,
		Footprint: state.FootprintOf(item), Visibility: state.VisibilityOf(item),
	})
	return item, true
}

// AddSkillEntity puts a thing of the skill of the caster in the world at the position, reaching
// radius from it, with its detail, tells whoever sees a part of it, and returns its entity.
func (zoneLayerState *State) AddSkillEntity(
	skillID state.SkillID, casterID state.CharacterID, at state.Vec, radius int32,
	detail state.SkillEntityDetail,
) state.EntityID {
	zoneLayerState.lastEntityID++
	id := state.EntityID(zoneLayerState.lastEntityID)
	skillEntity := entity.NewSkillEntity(
		id, skillID, casterID, zoneLayerState.tick, at, radius, detail,
	)
	zoneLayerState.entities.Set(id, skillEntity)
	zoneLayerState.addToGrid(skillEntity)
	zoneLayerState.events.Add(event.SkillEntityAppeared{
		Entity: zoneLayerState.entityView(skillEntity), Footprint: skillEntity.Footprint(),
		Visibility: state.VisibilityOf(skillEntity),
	})
	return id
}

// SkillEntityByID is the thing of a skill with the ID, and false when there is none.
func (zoneLayerState *State) SkillEntityByID(entityID state.EntityID) (entity.SkillEntity, bool) {
	heldEntity, ok := zoneLayerState.entities.Get(entityID)
	if !ok {
		return entity.SkillEntity{}, false
	}
	skillEntity, isSkillEntity := heldEntity.(entity.SkillEntity)
	return skillEntity, isSkillEntity
}

// ChangeSkillEntity makes a thing of a skill what an action of its skill made of it at the tick:
// at the position, reaching radius, with the detail. A thing that went to another position is told
// as a move there; whoever newly sees a part of it is told all of it, and whoever no longer sees
// any part is told that it left. Its clients work out what changes by time alone from what they
// were told, so nothing else is told. It reports whether the entity is a thing of a skill.
func (zoneLayerState *State) ChangeSkillEntity(
	entityID state.EntityID, at state.Vec, radius int32, detail state.SkillEntityDetail,
) bool {
	before, ok := zoneLayerState.SkillEntityByID(entityID)
	if !ok {
		return false
	}
	after := before.Changed(at, radius, detail)
	if at != before.Position() {
		facing, _ := state.FacingOf(before.Position(), at)
		zoneLayerState.placeMovedEntity(before, after, []state.Vec{at}, facing)
		return true
	}
	zoneLayerState.entities.Set(entityID, after)
	zoneLayerState.addToGrid(after)
	zoneLayerState.tellSightChanged(
		before, after, state.FootprintOf(before), state.FootprintOf(after),
	)
	return true
}

// RemoveSkillEntity takes a thing of a skill out, and tells whoever sees a part of it. It reports
// whether the entity was one.
func (zoneLayerState *State) RemoveSkillEntity(entityID state.EntityID) bool {
	skillEntity, ok := zoneLayerState.SkillEntityByID(entityID)
	if !ok {
		return false
	}
	zoneLayerState.entities.Delete(entityID)
	zoneLayerState.dropFromGrid(skillEntity)
	zoneLayerState.events.Add(event.SkillEntityDisappeared{
		EntityID: entityID, At: skillEntity.Position(), Footprint: skillEntity.Footprint(),
		Visibility: state.VisibilityOf(skillEntity),
	})
	return true
}

// CharacterIDsTouchedAlong are the characters, by ID, whose body has health and is within `radius`
// units of a point of the line from `origin` toward `toward`, between the distances from and to
// from the origin, both included. The points are taken one unit apart (state.PointAlong), so the
// client finds the same ones.
func (zoneLayerState *State) CharacterIDsTouchedAlong(
	origin, toward state.Vec, fromUnits, toUnits, radius int32,
) []state.CharacterID {
	first := state.PointAlong(origin, toward, fromUnits)
	last := state.PointAlong(origin, toward, toUnits)
	reach := state.RectCovering(first, last).Grown(radius)
	radiusSquared := int64(radius) * int64(radius)
	var touched []state.CharacterID
	for characterID, entityID := range zoneLayerState.bodies.AllV1() {
		heldEntity, ok := zoneLayerState.entities.Get(entityID)
		body, isBody := heldEntity.(entity.CharacterEntity)
		if !ok || !isBody || body.Health() <= 0 || !body.BoundingBox().Intersects(reach) {
			continue
		}
		for distance := fromUnits; distance <= toUnits; distance++ {
			point := state.PointAlong(origin, toward, distance)
			if body.BoundingBox().DistanceSquaredFrom(point) <= radiusSquared {
				touched = append(touched, characterID)
				break
			}
		}
	}
	slices.Sort(touched)
	return touched
}

// AddItemToCharacter puts count items of a kind in the inventory of a character, at most stackLimit
// in a slot, and tells the character of each slot that changed. The items fill the stacks of the
// kind first and then the empty slots, in order. It returns how many did not fit: all of them when
// the character is not in the zonelayer.
func (zoneLayerState *State) AddItemToCharacter(
	characterID state.CharacterID, itemID state.ItemID, count, stackLimit uint32,
) uint32 {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return count
	}
	left, changed := character.inventory.add(itemID, count, stackLimit, nil)
	for _, index := range changed {
		zoneLayerState.tellInventorySlot(characterID, character.inventory, index)
	}
	return left
}

// DeleteCharacterInventoryItem takes the whole stack out of the inventory of a character, and tells
// the character. It reports false when the character is not in the zonelayer, holds no such stack,
// or has a skill that the stack taught (UnlearnCharacterSkill first).
func (zoneLayerState *State) DeleteCharacterInventoryItem(
	characterID state.CharacterID, inventoryItemID state.InventoryItemID,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil || character.teaches(inventoryItemID) {
		return false
	}
	index, deleted := character.inventory.delete(inventoryItemID)
	if deleted {
		zoneLayerState.tellInventorySlot(characterID, character.inventory, index)
	}
	return deleted
}

// SplitCharacterInventoryItem takes count items off a stack of the inventory of a character, fewer
// than it holds, to the empty slot at toSlotIndex, as a new stack with a new ID, and tells the
// character of both slots. It reports false, and changes nothing, when the character is not in the
// zonelayer, holds no such stack, the count is 0 or not fewer than the stack, or that slot is not
// an empty slot.
func (zoneLayerState *State) SplitCharacterInventoryItem(
	characterID state.CharacterID, inventoryItemID state.InventoryItemID, count uint32,
	toSlotIndex int,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	fromIndex, split := character.inventory.split(inventoryItemID, count, toSlotIndex)
	if split {
		zoneLayerState.tellInventorySlot(characterID, character.inventory, fromIndex)
		zoneLayerState.tellInventorySlot(characterID, character.inventory, toSlotIndex)
	}
	return split
}

// MoveCharacterInventoryItem puts a stack of the inventory of a character in the slot at
// toSlotIndex, and what that slot held in the slot that the stack left (a swap); both keep their
// IDs. It tells the character of both slots. It reports false, and changes nothing, when the
// character is not in the zonelayer, holds no such stack, or toSlotIndex is no slot or the slot of
// the stack.
func (zoneLayerState *State) MoveCharacterInventoryItem(
	characterID state.CharacterID, inventoryItemID state.InventoryItemID, toSlotIndex int,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	fromIndex, moved := character.inventory.move(inventoryItemID, toSlotIndex)
	if moved {
		zoneLayerState.tellInventorySlot(characterID, character.inventory, fromIndex)
		zoneLayerState.tellInventorySlot(characterID, character.inventory, toSlotIndex)
	}
	return moved
}

// tellInventorySlot tells a character what a slot of its inventory now holds.
func (zoneLayerState *State) tellInventorySlot(
	characterID state.CharacterID, inventory Inventory, index int,
) {
	slot, _ := inventory.Slot(index)
	zoneLayerState.events.Add(event.CharacterInventorySlotChanged{
		CharacterID: characterID, SlotIndex: uint32(index),
		InventoryItemID: slot.inventoryItemID, ItemID: slot.itemID, Count: slot.count,
	})
}

// MoveEntityAlong moves an entity through the positions that the action has found it can reach in
// a tick, the last of which is where it ends, and turns a character body the way the action says:
// the direction of the whole stretch that it is on, since the direction of one short step is
// rounded to whole units and flickers between two facings. It reports whether the entity moved.
func (zoneLayerState *State) MoveEntityAlong(
	entityID state.EntityID, path []state.Vec, facing state.Facing,
) bool {
	heldEntity, ok := zoneLayerState.entities.Get(entityID)
	if !ok || len(path) == 0 {
		return false
	}
	from := heldEntity.Position()
	to := path[len(path)-1]
	if to == from {
		return false
	}
	moved := heldEntity.MovedTo(to)
	if body, isBody := moved.(entity.CharacterEntity); isBody {
		moved = body.FacedTo(facing)
	}
	zoneLayerState.placeMovedEntity(heldEntity, moved, path, facing)
	return true
}

// placeMovedEntity puts an entity where it moved to, through the path, and tells whoever sees it.
func (zoneLayerState *State) placeMovedEntity(
	before, moved state.Entity, path []state.Vec, facing state.Facing,
) {
	entityID := moved.ID()
	zoneLayerState.entities.Set(entityID, moved)
	zoneLayerState.addToGrid(moved)
	if characterID, isBody := zoneLayerState.bodies.GetByV2(entityID); isBody {
		zoneLayerState.fileViewer(characterID)
	}
	from, to := state.FootprintOf(before), state.FootprintOf(moved)
	zoneLayerState.events.Add(event.EntityMoved{
		EntityID: entityID, From: before.Position(), Path: path, Facing: facing,
		FromFootprint: from, Footprint: to, Visibility: state.VisibilityOf(before),
	})
	zoneLayerState.tellSightChanged(before, moved, from, to)
}

// ResolveCharacterCommand tells the character that its command with the number seq was dealt with
// in this tick: it took effect and made the entities, or the activity of the kind refusedBy (not
// 0) that the character does refused it. The client uses it to keep what it predicted of the
// command or to put it right.
func (zoneLayerState *State) ResolveCharacterCommand(
	characterID state.CharacterID, seq uint32, entityIDs []state.EntityID,
	refusedBy state.ActivityKindID,
) {
	zoneLayerState.events.Add(event.CommandResolved{
		CharacterID: characterID, Seq: seq, EntityIDs: entityIDs, RefusedBy: refusedBy,
	})
}

// TellInventoryFull tells the character that what it picked up did not all fit in its inventory.
func (zoneLayerState *State) TellInventoryFull(characterID state.CharacterID) {
	zoneLayerState.events.Add(event.CharacterInventoryFull{CharacterID: characterID})
}

// StartEntityAttack turns the attacker toward the target and tells the clients that its attack
// started, and whether it hit. The damage is another event, when it lands.
func (zoneLayerState *State) StartEntityAttack(
	attackerID, targetID state.EntityID, hit bool,
) {
	attacker, ok := zoneLayerState.entities.Get(attackerID)
	target, found := zoneLayerState.entities.Get(targetID)
	if !ok || !found {
		return
	}
	body, isBody := attacker.(entity.CharacterEntity)
	if !isBody {
		return
	}
	if turned, ok := state.FacingOf(body.Position(), target.Position()); ok {
		body = body.FacedTo(turned)
		zoneLayerState.entities.Set(attackerID, body)
	}
	zoneLayerState.events.Add(event.AttackStarted{
		AttackerID: attackerID, TargetID: targetID, Facing: body.Facing(),
		Footprint:  append(state.FootprintOf(body), state.FootprintOf(target)...),
		Hit:        hit,
		Visibility: state.MoreVisible(state.VisibilityOf(body), state.VisibilityOf(target)),
	})
}

// StartCharacterActivity gives the activity the next number of the character, adds it to what the
// character does, turns the body toward the point `toward` (a body that is at that point keeps the
// way it looks), and tells whoever sees the body. It returns the number, and 0 when the character
// has no body here.
func (zoneLayerState *State) StartCharacterActivity(
	characterID state.CharacterID, activity state.Activity, toward state.Vec,
) uint64 {
	return zoneLayerState.startCharacterActivity(characterID, activity, toward, true)
}

// StartCharacterActivityInPlace is StartCharacterActivity for an activity in which the body keeps
// the way it looks (a seclusion).
func (zoneLayerState *State) StartCharacterActivityInPlace(
	characterID state.CharacterID, activity state.Activity,
) uint64 {
	return zoneLayerState.startCharacterActivity(characterID, activity, state.Vec{}, false)
}

func (zoneLayerState *State) startCharacterActivity(
	characterID state.CharacterID, activity state.Activity, toward state.Vec, turns bool,
) uint64 {
	character := zoneLayerState.characters.Ptr(characterID)
	body, found := zoneLayerState.CharacterEntityByCharacterID(characterID)
	if character == nil || !found {
		return 0
	}
	character.lastActivityNumber++
	number := character.lastActivityNumber
	running, _ := zoneLayerState.activities.Get(characterID)
	running = append(running, RunningActivity{
		Number: number, StartTick: zoneLayerState.tick, Activity: activity,
	})
	zoneLayerState.activities.Set(characterID, running)
	if turned, ok := state.FacingOf(body.Position(), toward); turns && ok {
		body = body.FacedTo(turned)
		zoneLayerState.entities.Set(body.ID(), body)
	}
	zoneLayerState.events.Add(event.ActivityStarted{
		EntityID: body.ID(), Number: number, Activity: activity.Clone(), Facing: body.Facing(),
		Footprint: state.FootprintOf(body), Visibility: state.VisibilityOf(body),
		Milliseconds: state.MillisecondsLeft(
			activity.EndTick(), zoneLayerState.tick, zoneLayerState.tickMs,
		),
	})
	return number
}

// CharacterActivity is a copy of the activity with the number that the character does, and false
// when it ended or the character is not here.
func (zoneLayerState *State) CharacterActivity(
	characterID state.CharacterID, number uint64,
) (state.Activity, bool) {
	running, _ := zoneLayerState.activities.Get(characterID)
	for _, activity := range running {
		if activity.Number == number {
			return activity.Activity.Clone(), true
		}
	}
	return nil, false
}

// CharacterActivities are a copy of the activities that the character does, in the order they
// started.
func (zoneLayerState *State) CharacterActivities(
	characterID state.CharacterID,
) CharacterActivities {
	running, _ := zoneLayerState.activities.Get(characterID)
	return running.Clone()
}

// SetCharacterActivity keeps what the activity with the number holds now (a channel with a pulse
// less), and tells no one. It reports false when the activity does not run.
func (zoneLayerState *State) SetCharacterActivity(
	characterID state.CharacterID, number uint64, activity state.Activity,
) bool {
	running, _ := zoneLayerState.activities.Get(characterID)
	for index := range running {
		if running[index].Number == number {
			running[index].Activity = activity
			return true
		}
	}
	return false
}

// EndCharacterActivity takes the activity with the number out of what the character does, and tells
// whoever sees the body why it ended. It returns the activity as it was, and false when it did not
// run.
func (zoneLayerState *State) EndCharacterActivity(
	characterID state.CharacterID, number uint64, reason state.ActivityEndReason,
) (state.Activity, bool) {
	running, _ := zoneLayerState.activities.Get(characterID)
	index := slices.IndexFunc(running, func(activity RunningActivity) bool {
		return activity.Number == number
	})
	if index < 0 {
		return nil, false
	}
	ended := running[index].Activity
	running = slices.Delete(running, index, index+1)
	if len(running) == 0 {
		zoneLayerState.activities.Delete(characterID)
	} else {
		zoneLayerState.activities.Set(characterID, running)
	}
	if body, found := zoneLayerState.CharacterEntityByCharacterID(characterID); found {
		zoneLayerState.events.Add(event.ActivityEnded{
			EntityID: body.ID(), Number: number, Kind: ended.Kind(), Reason: reason,
			Footprint: state.FootprintOf(body), Visibility: state.VisibilityOf(body),
		})
	}
	return ended, true
}

// DamageEntity takes health from an entity that can be damaged by the skill, never below zero, and
// reports whether it died. A character that dies stops every activity that it does.
func (zoneLayerState *State) DamageEntity(
	entityID state.EntityID, amount int32, skillID state.SkillID,
) bool {
	heldEntity, ok := zoneLayerState.entities.Get(entityID)
	if !ok || amount <= 0 {
		return false
	}
	damageableEntity, ok := heldEntity.(state.DamageableEntity)
	if !ok || damageableEntity.Health() <= 0 {
		return false
	}
	after := damageableEntity.OnDamage(amount)
	zoneLayerState.entities.Set(entityID, after)
	zoneLayerState.events.Add(
		event.EntityHealthChanged{
			EntityID:   entityID,
			Change:     after.Health() - damageableEntity.Health(),
			Health:     after.Health(),
			SkillID:    skillID,
			Footprint:  state.FootprintOf(heldEntity),
			Visibility: state.VisibilityOf(heldEntity),
		},
	)
	if after.Health() > 0 {
		return false
	}
	zoneLayerState.events.Add(event.EntityDied{
		EntityID: entityID, At: heldEntity.Position(), Footprint: state.FootprintOf(heldEntity),
		Visibility: state.VisibilityOf(heldEntity),
	})
	if characterID, isBody := zoneLayerState.bodies.GetByV2(entityID); isBody {
		zoneLayerState.loseSightOfDead(characterID, heldEntity)
		running, _ := zoneLayerState.activities.Get(characterID)
		for _, activity := range slices.Clone(running) {
			zoneLayerState.EndCharacterActivity(characterID, activity.Number, state.ActivityBroken)
		}
	}
	return true
}

// loseSightOfDead takes away what a character that has just died saw by itself (its body, `body`,
// is as it was alive): it and its group are told what only that sight reached, and nothing is seen
// from where it fell. The character goes on seeing what the other characters of its group see.
func (zoneLayerState *State) loseSightOfDead(characterID state.CharacterID, body state.Entity) {
	character, known := zoneLayerState.characters.Get(characterID)
	if !known {
		return
	}
	zoneLayerState.viewers.Remove(characterID)
	zoneLayerState.tellSightMoved(
		characterID, circleAt(body.Position(), zoneLayerState.statsOf(character).SightUnits),
		sightCircle{},
	)
}

// bodyCircle is the circle that a character sees by from its body: none for a body that is dead.
func bodyCircle(body state.Entity, sight int32) sightCircle {
	if damageable, ok := body.(state.DamageableEntity); ok && damageable.Health() <= 0 {
		return sightCircle{}
	}
	return circleAt(body.Position(), sight)
}

// HideDeadBody takes the body of a dead character off the ground for the others: whoever sees it
// is told that it left (its character too), and it is no more where a skill or a viewer looks for
// it. It reports false, and changes nothing, when the character has no body here, lives, or has its
// body hidden already.
func (zoneLayerState *State) HideDeadBody(characterID state.CharacterID) bool {
	body, found := zoneLayerState.CharacterEntityByCharacterID(characterID)
	character, known := zoneLayerState.characters.Get(characterID)
	if !found || !known || body.Health() > 0 || character.bodyHidden {
		return false
	}
	seenBy := append(zoneLayerState.ownersSeeing(state.FootprintOf(body)), character.SightOwner())
	seenBy = state.SightOwners(seenBy).Distinct()
	character.bodyHidden = true
	zoneLayerState.characters.Set(characterID, character)
	zoneLayerState.dropFromGrid(body)
	if len(seenBy) > 0 {
		zoneLayerState.events.Add(event.EntityLeftSight{EntityID: body.ID(), Owners: seenBy})
	}
	return true
}

// Say lets a character say a line of the kind (the variant is the client's number of it) and
// tells whoever sees its body, and whoever sees by the owner of its sight. It sets the tick before
// which the character may not say another. It reports false, and changes nothing, for a character
// with no body here, for a kind that is none, and for one that said a line too lately ago.
func (zoneLayerState *State) Say(
	characterID state.CharacterID, kind state.BubbleKind, variant uint32, tick, nextTick uint64,
) bool {
	body, found := zoneLayerState.CharacterEntityByCharacterID(characterID)
	character := zoneLayerState.characters.Ptr(characterID)
	if !found || character == nil || !kind.IsKnown() || tick < character.sayReadyTick {
		return false
	}
	character.sayReadyTick = nextTick
	zoneLayerState.events.Add(event.CharacterSaid{
		CharacterID: characterID, EntityID: body.ID(), Kind: kind, Variant: variant,
		Owners: zoneLayerState.ownersTold(*character, body),
	})
	return true
}

// ShowCharacterEffect tells whoever sees the body of the character, and whoever sees by the owner
// of its sight, that it shows an effect at its feet. It does nothing for a character with no body
// here and for a kind that is none.
func (zoneLayerState *State) ShowCharacterEffect(
	characterID state.CharacterID, kind state.CharacterEffectKind,
) {
	body, found := zoneLayerState.CharacterEntityByCharacterID(characterID)
	character, known := zoneLayerState.characters.Get(characterID)
	if !found || !known || !kind.IsKnown() {
		return
	}
	zoneLayerState.events.Add(event.CharacterEffectShown{
		CharacterID: characterID, EntityID: body.ID(), Kind: kind,
		Owners: zoneLayerState.ownersTold(character, body),
	})
}

// ownersTold are the owners of the sight that is told of something that a character does at its
// body: the ones that see the body and the owner of the character's own sight; none for a body that
// is off the ground, which only its character is told of.
func (zoneLayerState *State) ownersTold(
	character Character, body entity.CharacterEntity,
) []state.SightOwner {
	if character.bodyHidden {
		return nil
	}
	return state.SightOwners(append(
		zoneLayerState.ownersSeeing(state.FootprintOf(body)), character.SightOwner(),
	)).Distinct()
}

// TellRespawnScheduled tells a character that died that it comes back after the milliseconds.
func (zoneLayerState *State) TellRespawnScheduled(
	characterID state.CharacterID, milliseconds uint64,
) {
	zoneLayerState.events.Add(event.CharacterRespawnScheduled{
		CharacterID: characterID, Milliseconds: milliseconds,
	})
}

// RespawnCharacter gives a dead character all its health again and puts its body at the place,
// and tells whoever sees it. It reports false, and changes nothing, when the character has no
// body here or is alive.
func (zoneLayerState *State) RespawnCharacter(characterID state.CharacterID, at state.Vec) bool {
	body, found := zoneLayerState.CharacterEntityByCharacterID(characterID)
	if !found || body.Health() > 0 {
		return false
	}
	zoneLayerState.HideDeadBody(characterID)
	healed := body.OnHeal(body.MaxHealth()).(entity.CharacterEntity)
	character, _ := zoneLayerState.characters.Get(characterID)
	zoneLayerState.bringHiddenBodyBack(character, healed.MovedTo(at).(entity.CharacterEntity))
	return true
}

// bringHiddenBodyBack puts the body of a character, healed and at its new place, on the ground
// again: whoever sees it there is told the whole entity, and its character sees from there.
func (zoneLayerState *State) bringHiddenBodyBack(character Character, back entity.CharacterEntity) {
	character.bodyHidden = false
	zoneLayerState.characters.Set(character.characterID, character)
	zoneLayerState.entities.Set(back.ID(), back)
	zoneLayerState.addToGrid(back)
	zoneLayerState.fileViewer(character.characterID)
	zoneLayerState.events.Add(event.EntityEnteredSight{
		Entity: zoneLayerState.entityView(back),
		Owners: zoneLayerState.ownersSeeing(state.FootprintOf(back)),
	})
	zoneLayerState.tellSightMoved(
		character.characterID, sightCircle{},
		circleAt(back.Position(), zoneLayerState.statsOf(character).SightUnits),
	)
}

// HealAllEntities gives every living entity that can be damaged some health, up to its most.
func (zoneLayerState *State) HealAllEntities(amount int32) {
	for _, entityID := range zoneLayerState.entities.Keys() {
		zoneLayerState.healEntity(entityID, amount, true)
	}
}

// HealEntity gives a living entity that can be damaged some health, up to its most, and tells
// whoever sees it. It reports false, and tells nothing, when the entity is none, cannot be damaged,
// is dead or has all its health, or the amount is not above 0.
func (zoneLayerState *State) HealEntity(entityID state.EntityID, amount int32) bool {
	return zoneLayerState.healEntity(entityID, amount, false)
}

// healEntity is HealEntity, with whether the health is what the entity heals by itself (regen).
func (zoneLayerState *State) healEntity(
	entityID state.EntityID, amount int32, regen bool,
) bool {
	heldEntity, found := zoneLayerState.entities.Get(entityID)
	damageableEntity, ok := heldEntity.(state.DamageableEntity)
	if amount <= 0 || !found || !ok || damageableEntity.Health() <= 0 ||
		damageableEntity.Health() >= damageableEntity.MaxHealth() {
		return false
	}
	after := damageableEntity.OnHeal(amount)
	zoneLayerState.entities.Set(entityID, after)
	zoneLayerState.events.Add(
		event.EntityHealthChanged{
			EntityID:   entityID,
			Change:     after.Health() - damageableEntity.Health(),
			Health:     after.Health(),
			Regen:      regen,
			Footprint:  state.FootprintOf(heldEntity),
			Visibility: state.VisibilityOf(heldEntity),
		},
	)
	return true
}

// SendMessage records a message that was sent in the zonelayer and tells the clients.
func (zoneLayerState *State) SendMessage(chatMessage ChatMessage) {
	zoneLayerState.chat.Add(chatMessage)
	zoneLayerState.events.Add(
		event.ChatMessageSent{FromID: chatMessage.fromID, Text: chatMessage.text,
			SentAtUnixMs: zoneLayerState.UnixMsAt(chatMessage.tick)},
	)
}

// ZoneID is the ID of the zone that the zonelayer is a copy of.
func (zoneLayerState *State) ZoneID() sim.StateID { return zoneLayerState.zoneID }

// WorldID is the ID of the world that the zonelayer is in.
func (zoneLayerState *State) WorldID() sim.StateID { return zoneLayerState.worldID }

// View returns what a viewer with the tags may see of the zonelayer: every entity in it, and the
// body of the character that the tags name when it is there. Nothing in a zonelayer is hidden from
// a viewer yet; what will be, is left out here.
func (zoneLayerState *State) View(tags state.Tags) ZoneLayerView {
	view := ZoneLayerView{ZoneID: zoneLayerState.zoneID}
	var circles []sightCircle
	if id, ok := tags.IDOfKind(state.CharacterTagKind); ok {
		if entityID, found := zoneLayerState.bodies.GetByV1(state.CharacterID(id)); found {
			view.ViewerCharacterID, view.ViewerEntityID = state.CharacterID(id), entityID
			if character, ok := zoneLayerState.characters.Get(state.CharacterID(id)); ok {
				stats := zoneLayerState.statsOf(character)
				view.ViewerSight = stats.SightUnits
				view.OwnStats, view.OwnProgress = stats, character.progress
				view.OwnInventory = character.inventory.Slots()
				view.OwnEquipment = character.Equipment()
				view.OwnModifiers = character.modifierViews(
					zoneLayerState.tick, zoneLayerState.tickMs,
				)
				view.OwnSkillSlots = character.skillSlotViews()
				view.OwnUsableItemSlots = character.UsableItemSlots()
				view.OwnItemCooldowns = character.itemCooldownViews(
					zoneLayerState.tick, zoneLayerState.tickMs,
				)
				view.OwnSkillCooldowns = character.skillCooldownViews(
					zoneLayerState.tick, zoneLayerState.tickMs,
				)
				view.OwnBreakthroughMillisecondsLeft = character.BreakthroughMillisecondsLeft(
					zoneLayerState.tick, zoneLayerState.tickMs,
				)
				view.GroupMembers = zoneLayerState.groupMembersKnown(character)
				circles = zoneLayerState.circlesOfSightOf(character)
			}
		}
	}
	for _, id := range zoneLayerState.entityIDsSeenBy(view.ViewerEntityID, circles) {
		if zoneLayerState.isHiddenBody(id) {
			continue
		}
		heldEntity, _ := zoneLayerState.entities.Get(id)
		view.Entities = append(view.Entities, zoneLayerState.entityView(heldEntity))
	}
	return view
}

// isHiddenBody says whether the entity is the body of a character whose body is off the ground.
func (zoneLayerState *State) isHiddenBody(entityID state.EntityID) bool {
	characterID, isBody := zoneLayerState.bodies.GetByV2(entityID)
	character, known := zoneLayerState.characters.Get(characterID)
	return isBody && known && character.bodyHidden
}

// CharacterIDs returns the IDs of the characters in the zonelayer, in the stable order of the
// table.
func (zoneLayerState *State) CharacterIDs() []state.CharacterID {
	return zoneLayerState.characters.Keys()
}

// CharacterIDsWithPlayer returns the IDs of the characters that a person plays, in the order of
// CharacterIDs.
func (zoneLayerState *State) CharacterIDsWithPlayer() []state.CharacterID {
	var played []state.CharacterID
	for _, id := range zoneLayerState.characters.Keys() {
		if character, _ := zoneLayerState.characters.Get(id); character.playerID != 0 {
			played = append(played, id)
		}
	}
	return played
}

// EntityCount is how many entities stand in the zonelayer.
func (zoneLayerState *State) EntityCount() int { return zoneLayerState.entities.Len() }

// EntityIDs returns the IDs of the entities in the zonelayer, in the stable order of the table,
// which is not the order they were added in.
func (zoneLayerState *State) EntityIDs() []state.EntityID { return zoneLayerState.entities.Keys() }

// EntityIDsOfKind returns the IDs of the entities of a kind, found by the column of kinds and not
// by walking every entity.
func (zoneLayerState *State) EntityIDsOfKind(kind state.KindID) []state.EntityID {
	var ids []state.EntityID
	for id := range zoneLayerState.entities.Lookup(kind) {
		ids = append(ids, id)
	}
	return ids
}

// ChatMessageCount is how many chat messages the zonelayer keeps.
func (zoneLayerState *State) ChatMessageCount() int { return zoneLayerState.chat.Len() }

// Encode writes the data of the state: the IDs of its zone and world and its tick, its entities,
// its characters, what was said, which character has which body, the number the next entity
// gets, the spawners and the activities that run. The events are not data
// (R9) and are not written. It returns an error, and the writer holds a partial state, when an
// entity cannot be written.
func (zoneLayerState *State) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(zoneLayerState.zoneID))
	writer.Uvarint(uint64(zoneLayerState.worldID))
	writer.Uvarint(zoneLayerState.tick)
	writer.Uvarint(uint64(zoneLayerState.tickMs))
	zoneLayerState.clock.Encode(writer)
	writer.Uvarint(uint64(zoneLayerState.entities.Len()))
	for _, heldEntity := range zoneLayerState.entities.All() {
		if err := entity.Encode(writer, heldEntity); err != nil {
			return err
		}
	}
	writer.Uvarint(uint64(zoneLayerState.characters.Len()))
	for id, character := range zoneLayerState.characters.All() {
		writer.Uvarint(uint64(id))
		character.Encode(writer)
	}
	rows := zoneLayerState.chat.Rows()
	writer.Uvarint(uint64(len(rows)))
	for _, row := range rows {
		writer.Uvarint(uint64(row.fromID))
		writer.String(row.text)
		writer.Uvarint(row.tick)
	}
	writer.Uvarint(uint64(zoneLayerState.bodies.Len()))
	for characterID, entityID := range zoneLayerState.bodies.AllV1() {
		writer.Uvarint(uint64(characterID))
		writer.Uvarint(uint64(entityID))
	}
	writer.Uvarint(zoneLayerState.lastEntityID)
	var cellCols, cellRows int32
	if zoneLayerState.occupancy != nil {
		cellCols, cellRows = zoneLayerState.occupancy.Size()
	}
	writer.Varint(int64(cellCols))
	writer.Varint(int64(cellRows))
	writer.Uvarint(uint64(zoneLayerState.spawners.Len()))
	for _, spawner := range zoneLayerState.spawners.All() {
		spawner.encode(writer)
	}
	writer.Uvarint(uint64(zoneLayerState.activities.Len()))
	for characterID, activities := range zoneLayerState.activities.All() {
		writer.Uvarint(uint64(characterID))
		activities.encode(writer)
	}
	return nil
}

// Hash returns a number that depends on the data of the state and on nothing else: a replay runs
// an engine again on the inputs that were recorded and compares it with the one taken the first
// time. It walks the containers in their own order, which is fixed.
func (zoneLayerState *State) Hash() uint64 {
	hasher := sim.NewHasher()
	hasher.U64(uint64(zoneLayerState.zoneID))
	hasher.U64(uint64(zoneLayerState.worldID))
	hasher.U64(zoneLayerState.tick)
	hasher.U64(uint64(zoneLayerState.tickMs))
	zoneLayerState.clock.Hash(&hasher)
	hasher.U64(zoneLayerState.lastEntityID)
	for _, heldEntity := range zoneLayerState.entities.All() {
		heldEntity.Hash(&hasher)
	}
	for characterID, entityID := range zoneLayerState.bodies.AllV1() {
		hasher.U64(uint64(characterID))
		entityID.Hash(&hasher)
	}
	for _, character := range zoneLayerState.characters.All() {
		character.Hash(&hasher)
	}
	for _, spawner := range zoneLayerState.spawners.All() {
		spawner.entity.Hash(&hasher)
		hasher.U64(uint64(spawner.alive))
		hasher.U64(uint64(spawner.pending))
		hasher.U64(spawner.pendingSince)
	}
	for characterID, activities := range zoneLayerState.activities.All() {
		hasher.U64(uint64(characterID))
		activities.hash(&hasher)
	}
	return hasher.Sum()
}

// AddCorpseEntity lays the corpse of a kind on the ground at a position, to be removed at the tick
// expiry, seen by those that visibility says, and returns its entity.
func (zoneLayerState *State) AddCorpseEntity(
	kind state.KindID, at state.Vec, expiry uint64, visibility state.Visibility,
) state.EntityID {
	zoneLayerState.lastEntityID++
	id := state.EntityID(zoneLayerState.lastEntityID)
	heldEntity := entity.NewCorpseEntity(id, at, kind, expiry).SeenBy(visibility)
	zoneLayerState.entities.Set(id, heldEntity)
	zoneLayerState.addToGrid(heldEntity)
	zoneLayerState.events.Add(event.CorpseAppeared{
		EntityID: id, Kind: kind, Pos: at, Footprint: state.FootprintOf(heldEntity),
		Visibility: state.VisibilityOf(heldEntity),
	})
	return id
}

// RemoveCorpseEntity takes a corpse off the ground. It reports whether the entity was one.
func (zoneLayerState *State) RemoveCorpseEntity(entityID state.EntityID) bool {
	heldEntity, ok := zoneLayerState.entities.Get(entityID)
	if !ok {
		return false
	}
	corpse, isCorpse := heldEntity.(entity.CorpseEntity)
	if !isCorpse {
		return false
	}
	zoneLayerState.entities.Delete(entityID)
	zoneLayerState.dropFromGrid(corpse)
	zoneLayerState.events.Add(event.CorpseDisappeared{
		EntityID: entityID, At: corpse.Position(), Footprint: state.FootprintOf(corpse),
		Visibility: state.VisibilityOf(corpse),
	})
	return true
}

// AddSpawner makes a spawner of the one that the zone sent, with no monster yet. It reports false,
// and changes nothing, when the zonelayer has the spawner already: the zone sends each once, and a
// message that is sent again must not make a second one.
func (zoneLayerState *State) AddSpawner(made entity.SpawnerEntity) bool {
	if zoneLayerState.spawners.Has(made.ID()) {
		return false
	}
	zoneLayerState.spawners.Set(made.ID(), Spawner{entity: made})
	return true
}

// SpawnerByID returns the spawner with the number.
func (zoneLayerState *State) SpawnerByID(id state.EntityID) (Spawner, bool) {
	return zoneLayerState.spawners.Get(id)
}

// AddPendingMonsters records that `count` monsters of the spawner were asked of the world at the
// tick. A request that has not been answered by `timeout` ticks after the last one is let go of
// first, since a message that was lost never answers.
func (zoneLayerState *State) AddPendingMonsters(
	id state.EntityID, count int32, tick, timeout uint64,
) {
	spawner := zoneLayerState.spawners.Ptr(id)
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
func (zoneLayerState *State) DropPendingMonster(id state.EntityID) {
	if spawner := zoneLayerState.spawners.Ptr(id); spawner != nil {
		spawner.pending = max(0, spawner.pending-1)
	}
}

// DropStalePendingMonsters lets go of the monsters that were asked of the world more than `timeout`
// ticks ago and have not come.
func (zoneLayerState *State) DropStalePendingMonsters(id state.EntityID, tick, timeout uint64) {
	spawner := zoneLayerState.spawners.Ptr(id)
	if spawner != nil && spawner.pending > 0 && tick-spawner.pendingSince > timeout {
		spawner.pending = 0
	}
}

// ReplaceMonsterWithCorpse takes the monster whose body is the entity out of the zonelayer, which
// tells the clients that it left, and lays its corpse where it died, when its species leaves one
// for a while: the corpse is removed at the tick that it returns. It reports whether the entity is
// the body of a monster.
func (zoneLayerState *State) ReplaceMonsterWithCorpse(
	bodyID state.EntityID, tick uint64,
) (corpseID state.EntityID, removeAt uint64, laid bool, ok bool) {
	characterID, isBody := zoneLayerState.bodies.GetByV2(bodyID)
	if !isBody {
		return 0, 0, false, false
	}
	character, found := zoneLayerState.CharacterByID(characterID)
	body, hasBody := zoneLayerState.entities.Get(bodyID)
	if !found || !hasBody || !character.species.IsMonster() {
		return 0, 0, false, false
	}
	at := body.Position()
	zoneLayerState.removeCharacterEntity(characterID, true)
	kind, leaves := state.CorpseKindOf(character.species)
	if !leaves || character.corpseTicks == 0 {
		return 0, 0, false, true
	}
	removeAt = tick + uint64(character.corpseTicks)
	return zoneLayerState.AddCorpseEntity(
		kind, at, removeAt, zoneLayerState.statsOf(character).Visibility,
	), removeAt, true, true
}

// clone returns a copy of the data, with an empty event. The copy shares nothing with the state.
func (zoneLayerState *State) clone() *State {
	return &State{
		zoneID: zoneLayerState.zoneID, worldID: zoneLayerState.worldID, tick: zoneLayerState.tick,
		tickMs:       zoneLayerState.tickMs,
		clock:        zoneLayerState.clock,
		entities:     zoneLayerState.entities.Clone(),
		characters:   zoneLayerState.characters.Clone(),
		chat:         zoneLayerState.chat.Clone(),
		bodies:       zoneLayerState.bodies.Clone(),
		lastEntityID: zoneLayerState.lastEntityID,
		spawners:     zoneLayerState.spawners.Clone(),
		activities:   zoneLayerState.activities.Clone(),
		grid:         zoneLayerState.grid.Clone(),
		viewers:      zoneLayerState.viewers.Clone(),
		occupancy:    zoneLayerState.occupancy.Clone(),
	}
}

// activityViewsOf is what a viewer is told of the activities that the character does.
func (zoneLayerState *State) activityViewsOf(characterID state.CharacterID) []state.ActivityView {
	running, _ := zoneLayerState.activities.Get(characterID)
	views := make([]state.ActivityView, 0, len(running))
	for _, activity := range running {
		views = append(views, state.ActivityView{
			Number: activity.Number, Activity: activity.Activity.Clone(),
			MillisecondsLeft: state.MillisecondsLeft(
				activity.Activity.EndTick(), zoneLayerState.tick, zoneLayerState.tickMs,
			),
			MillisecondsRun: (zoneLayerState.tick - min(activity.StartTick, zoneLayerState.tick)) *
				uint64(zoneLayerState.tickMs),
		})
	}
	return views
}

// monsterArrived counts a monster of the spawner that is in the zonelayer.
func (zoneLayerState *State) monsterArrived(id state.EntityID) {
	if spawner := zoneLayerState.spawners.Ptr(id); spawner != nil {
		spawner.alive++
		spawner.pending = max(0, spawner.pending-1)
	}
}

// monsterGone counts a monster of the spawner that is not in the zonelayer any more.
func (zoneLayerState *State) monsterGone(id state.EntityID) {
	if spawner := zoneLayerState.spawners.Ptr(id); spawner != nil {
		spawner.alive = max(0, spawner.alive-1)
	}
}

func (zoneLayerState *State) removeCharacterEntity(
	characterID state.CharacterID, leftTheWorld bool,
) (Character, bool) {
	character, ok := zoneLayerState.CharacterByID(characterID)
	if !ok {
		return Character{}, false
	}
	entityID, _ := zoneLayerState.bodies.GetByV1(characterID)
	body, _ := zoneLayerState.entities.Get(entityID)
	if character.group.IsSharing() {
		zoneLayerState.tellSightMoved(
			characterID, bodyCircle(body, zoneLayerState.statsOf(character).SightUnits),
			sightCircle{},
		)
	}
	// who sees the body is worked out while its character still sees: a group may see it by that
	// character alone, and would not be told after it is gone
	seenBy := zoneLayerState.ownersSeeing(state.FootprintOf(body))
	zoneLayerState.entities.Delete(entityID)
	zoneLayerState.dropFromGrid(body)
	zoneLayerState.viewers.Remove(characterID)
	zoneLayerState.characters.Delete(characterID)
	zoneLayerState.activities.Delete(characterID)
	zoneLayerState.bodies.UnlinkByV1(characterID)
	zoneLayerState.monsterGone(character.spawnerID)
	if members := zoneLayerState.groupMembers(character.group.ID, characterID); len(members) > 0 {
		zoneLayerState.events.Add(event.CharacterGroupLeft{
			CharacterID: characterID, GroupID: character.group.ID, Members: members,
		})
	}
	zoneLayerState.events.Add(
		event.CharacterLeft{
			EntityID: entityID, CharacterID: characterID,
			At: body.Position(), LeftTheWorld: leftTheWorld,
			Visibility: state.VisibilityOf(body), SeenBy: seenBy,
		},
	)
	return character, true
}

// ownersSeeing returns the owners of a sight that reach a part of the footprint, in order and each
// once.
func (zoneLayerState *State) ownersSeeing(footprint []state.Rect) state.SightOwners {
	var owners state.SightOwners
	for viewer := range zoneLayerState.viewers.Seeing(footprint...) {
		owners = append(owners, viewer.Owner())
	}
	return owners.Distinct()
}

// entityView is what a viewer is told of an entity.
func (zoneLayerState *State) entityView(entity state.Entity) state.EntityView {
	view := state.EntityView{ID: entity.ID(), Kind: entity.KindID(), Pos: entity.Position()}
	if fillView, ok := entityViewFillerByKind[entity.KindID()]; ok {
		fillView(zoneLayerState, entity, &view)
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

// seesEntity says whether the circle reaches a part of the footprint of the entity.
func (sightCircle sightCircle) seesEntity(entity state.Entity) bool {
	return sightCircle.present && SeesEntity(sightCircle.at, sightCircle.sight, entity)
}

// square is the square that holds the circle.
func (sightCircle sightCircle) square() state.Rect {
	return SightSquare(sightCircle.at, sightCircle.sight)
}

// entityIDsSeenBy returns the IDs of the entities that the viewer whose body is `own` is told of,
// by ID: the ones that everyone is told of, the ones whose footprint is touched by one of the
// circles of its sight (its own, and the ones of the characters of its group that share their
// sight with it), and its own body.
func (zoneLayerState *State) entityIDsSeenBy(
	own state.EntityID, circles []sightCircle,
) []state.EntityID {
	var ids []state.EntityID
	for id := range zoneLayerState.entities.Lookup(state.VisibleToAll) {
		ids = append(ids, id)
	}
	if _, ok := zoneLayerState.entities.Get(own); ok {
		for _, circle := range circles {
			for cell, list := range zoneLayerState.grid.Cells(gridBox(circle.square())) {
				rect := rectOf(cell)
				if !SeesSome(circle.at, circle.sight, rect) {
					continue
				}
				whole := SeesWhole(circle.at, circle.sight, rect)
				for _, filed := range list {
					if whole || SeesSome(circle.at, circle.sight, rectOf(filed.Box)) {
						ids = append(ids, filed.Key)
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
func (zoneLayerState *State) circlesOfSightOf(character Character) []sightCircle {
	body, found := zoneLayerState.bodies.GetByV1(character.characterID)
	if !found {
		return nil
	}
	own, _ := zoneLayerState.entities.Get(body)
	var circles []sightCircle
	if circle := bodyCircle(own, zoneLayerState.statsOf(character).SightUnits); circle.present {
		circles = append(circles, circle)
	}
	if !character.group.IsSharing() {
		return circles
	}
	for _, other := range zoneLayerState.characters.All() {
		if other.characterID == character.characterID || other.group.ID != character.group.ID {
			continue
		}
		if otherBody, ok := zoneLayerState.bodies.GetByV1(other.characterID); ok {
			heldEntity, _ := zoneLayerState.entities.Get(otherBody)
			sight := zoneLayerState.statsOf(other).SightUnits
			if circle := bodyCircle(heldEntity, sight); circle.present {
				circles = append(circles, circle)
			}
		}
	}
	return circles
}

// groupsSeeing returns the groups, each once and in order, that have a character whose own sight
// reaches a part of the footprint.
func (zoneLayerState *State) groupsSeeing(footprint []state.Rect) []state.GroupID {
	var groups []state.GroupID
	for viewer := range zoneLayerState.viewers.Seeing(footprint...) {
		if viewer.Group != 0 {
			groups = append(groups, viewer.Group)
		}
	}
	slices.Sort(groups)
	return slices.Compact(groups)
}

// otherCharacterOfGroupSees says whether a character of the group, other than `except`, sees a
// part of the footprint by its own sight.
func (zoneLayerState *State) otherCharacterOfGroupSees(
	group state.GroupID, except state.CharacterID, footprint []state.Rect,
) bool {
	for viewer := range zoneLayerState.viewers.Seeing(footprint...) {
		if viewer.Group == group && viewer.ID != except {
			return true
		}
	}
	return false
}

// tellSightChanged tells the clients that an entity that is seen only by the ones in sight went
// from one footprint to another (it moved, it grew): the owners whose sight reached a part of it
// before and no longer does are told that it left, and the ones whose sight reaches a part of it
// now and did not are told the whole entity. An owner is a character that sees by itself, or a
// group: a group sees a position when a character of it does. When the entity is the body of a
// character, the owner of that character is told in the same way of what its sight no longer
// reaches and what it newly reaches. Nothing is kept of what an owner was told: it is worked out
// from where both were, so a body that goes in and out of sight between two ticks is not told.
// from and to are the footprints of before and after (state.FootprintOf), which the caller told
// in its event already; they are only read.
func (zoneLayerState *State) tellSightChanged(
	before, after state.Entity, from, to state.Footprint,
) {
	bodyOf, isBody := zoneLayerState.bodies.GetByV2(after.ID())
	// the same footprint is seen by the same owners (a change of the stats but the radius)
	if state.VisibilityOf(after) != state.VisibleToAll && !slices.Equal(from, to) {
		var bodyGroup state.GroupID
		if isBody {
			character, _ := zoneLayerState.characters.Get(bodyOf)
			if character.group.IsSharing() {
				bodyGroup = character.group.ID
			}
		}
		var entered, left []state.SightOwner
		var groups []state.GroupID
		for viewer := range zoneLayerState.viewers.Crossing(from, to) {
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
			was := SeesFootprint(viewer.At, viewer.Sight, from)
			now := SeesFootprint(viewer.At, viewer.Sight, to)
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
			wasSeen, nowSeen := zoneLayerState.groupsSeeing(from), zoneLayerState.groupsSeeing(to)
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
			zoneLayerState.events.Add(event.EntityLeftSight{EntityID: after.ID(), Owners: left})
		}
		if len(entered) > 0 {
			zoneLayerState.events.Add(
				event.EntityEnteredSight{Entity: zoneLayerState.entityView(after), Owners: entered},
			)
		}
	}
	if !isBody {
		return
	}
	character, _ := zoneLayerState.characters.Get(bodyOf)
	zoneLayerState.tellSightMoved(
		bodyOf, bodyCircle(before, zoneLayerState.statsOf(character).SightUnits),
		bodyCircle(after, zoneLayerState.statsOf(character).SightUnits),
	)
}

// tellSightMoved tells the owner of a character what it newly sees and what it no longer sees, when
// the circle that the character sees by goes from the one before to the one after; a circle that
// is not present is where the character was not there yet (it appears) or is not any more (it is
// gone). A group does not newly see what another character of it saw already, and does not lose
// what another still sees.
func (zoneLayerState *State) tellSightMoved(
	characterID state.CharacterID, before, after sightCircle,
) {
	if before == after {
		return
	}
	bodyID, _ := zoneLayerState.bodies.GetByV1(characterID)
	character, _ := zoneLayerState.characters.Get(characterID)
	owner := character.SightOwner()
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
	var candidates []state.EntityID
	for cell, list := range zoneLayerState.grid.Cells(gridBox(covering)) {
		if zoneLayerState.sameSightOfCircles(rectOf(cell), before, after) {
			continue
		}
		for _, filed := range list {
			if filed.Key != bodyID {
				candidates = append(candidates, filed.Key)
			}
		}
	}
	slices.Sort(candidates)
	for _, entityID := range slices.Compact(candidates) {
		heldEntity, _ := zoneLayerState.entities.Get(entityID)
		wasSeen, nowSeen := before.seesEntity(heldEntity), after.seesEntity(heldEntity)
		if wasSeen == nowSeen || state.VisibilityOf(heldEntity) == state.VisibleToAll {
			continue
		}
		if owner.IsGroup() && zoneLayerState.otherCharacterOfGroupSees(
			owner.Group, characterID, state.FootprintOf(heldEntity),
		) {
			continue
		}
		if nowSeen {
			zoneLayerState.events.Add(
				event.EntityEnteredSight{
					Entity: zoneLayerState.entityView(heldEntity), Owners: owners,
				},
			)
		} else {
			zoneLayerState.events.Add(event.EntityLeftSight{EntityID: entityID, Owners: owners})
		}
	}
}

// sameSightOfCircles says whether whoever stands in the box has nothing to be told of what it sees
// when the character goes from one circle to the other.
func (zoneLayerState *State) sameSightOfCircles(box state.Rect, before, after sightCircle) bool {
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

// SetCharacterProgress gives a character other progress, and tells it and its group, and whoever
// sees its body when its major realm changed. It reports whether the character is in the
// zonelayer.
func (zoneLayerState *State) SetCharacterProgress(
	characterID state.CharacterID, progress state.CharacterProgress,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	majorRealmChanged := character.progress.MajorRealm != progress.MajorRealm
	character.progress = progress
	if _, hasBody := zoneLayerState.bodies.GetByV1(characterID); majorRealmChanged && hasBody {
		// everyone who sees the body is told its realm, with its public stats
		zoneLayerState.tellStatsChanged(characterID, zoneLayerState.statsOf(*character))
		zoneLayerState.tellOwnKnown(*character)
		return true
	}
	zoneLayerState.tellKnown(characterID)
	return true
}

// tellKnown tells a character all that it knows of itself, and the other characters of its group
// what they know of it.
func (zoneLayerState *State) tellKnown(characterID state.CharacterID) {
	character, ok := zoneLayerState.characters.Get(characterID)
	if !ok {
		return
	}
	zoneLayerState.tellOwnKnown(character)
	zoneLayerState.tellGroupKnown(character)
}

// tellOwnKnown tells a character all its stats and its progress.
func (zoneLayerState *State) tellOwnKnown(character Character) {
	zoneLayerState.events.Add(event.CharacterOwnChanged{
		CharacterID: character.characterID, Stats: zoneLayerState.statsOf(character),
		Progress: character.progress,
	})
}

// tellStatChanges tells a character each stat that is not what it was before, one event for each.
func (zoneLayerState *State) tellStatChanges(
	characterID state.CharacterID, before, now state.CharacterStats,
) {
	for _, change := range now.ChangesFrom(before) {
		zoneLayerState.events.Add(event.CharacterStatChanged{
			CharacterID: characterID, Stat: change.Stat, Before: change.Before, After: change.After,
		})
	}
}

// tellGroupKnown tells the other characters of the group of a character what they know of it.
func (zoneLayerState *State) tellGroupKnown(character Character) {
	characterID := character.characterID
	if members := zoneLayerState.groupMembers(character.group.ID, characterID); len(members) > 0 {
		zoneLayerState.events.Add(zoneLayerState.groupChanged(character, members))
	}
}

// groupChanged is what the members are told of a character of their group.
func (zoneLayerState *State) groupChanged(
	character Character, members []state.CharacterID,
) event.CharacterGroupChanged {
	return event.CharacterGroupChanged{
		CharacterID: character.characterID, GroupID: character.group.ID,
		Stats:    zoneLayerState.statsOf(character).Only(character.group.SharedStats()),
		Progress: character.progress, Members: members,
	}
}

// tellGroupOfNewcomer tells a character that has entered what its group knows of each of the
// others: the others are told of it by tellKnown.
func (zoneLayerState *State) tellGroupOfNewcomer(characterID state.CharacterID) {
	newcomer, ok := zoneLayerState.characters.Get(characterID)
	if !ok || newcomer.group.ID == 0 {
		return
	}
	for _, other := range zoneLayerState.characters.All() {
		if other.group.ID == newcomer.group.ID && other.characterID != characterID {
			zoneLayerState.events.Add(
				zoneLayerState.groupChanged(other, []state.CharacterID{characterID}),
			)
		}
	}
}

// groupMembers returns the characters of a group in the zonelayer, but `except`, in order. It is
// none for the group 0, which is no group.
func (zoneLayerState *State) groupMembers(
	group state.GroupID, except state.CharacterID,
) []state.CharacterID {
	if group == 0 {
		return nil
	}
	var members []state.CharacterID
	for _, other := range zoneLayerState.characters.All() {
		if other.group.ID == group && other.characterID != except {
			members = append(members, other.characterID)
		}
	}
	return members
}

// groupMembersKnown is what a character knows of each of the others of its group in the zonelayer.
func (zoneLayerState *State) groupMembersKnown(character Character) []GroupMemberView {
	var known []GroupMemberView
	for _, other := range zoneLayerState.characters.All() {
		if character.group.ID != 0 && other.group.ID == character.group.ID &&
			other.characterID != character.characterID {
			known = append(known, GroupMemberView{
				CharacterID: other.characterID,
				Stats:       zoneLayerState.statsOf(other).Only(other.group.SharedStats()),
				Progress:    other.progress,
			})
		}
	}
	return known
}

// SetCharacterStats gives a character other stats, and tells whoever sees it (tellStatsChanged).
// It reports whether the character is in the zonelayer. The sight is held to MaxSightUnits.
func (zoneLayerState *State) SetCharacterStats(
	characterID state.CharacterID, stats state.CharacterStats,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if _, hasBody := zoneLayerState.bodies.GetByV1(characterID); character == nil || !hasBody {
		return false
	}
	before := zoneLayerState.statsOf(*character)
	character.SetStats(stats)
	zoneLayerState.tellStatsChanged(characterID, before)
	return true
}

// tellStatsChanged makes the body of a character follow its final stats, which were `before`, and
// tells whoever sees it: the body takes the radius, the most health (the health it has is held to
// it) and who it is shown to, and what each of the characters of a group sees is worked out again
// for the sight. Everyone who sees the body is told its public stats and its look.
func (zoneLayerState *State) tellStatsChanged(
	characterID state.CharacterID, before state.CharacterStats,
) {
	character, _ := zoneLayerState.characters.Get(characterID)
	bodyID, _ := zoneLayerState.bodies.GetByV1(characterID)
	stats := zoneLayerState.statsOf(character)
	zoneLayerState.fileViewer(characterID)
	oldBody, _ := zoneLayerState.entities.Get(bodyID)
	body := oldBody.(entity.CharacterEntity).WithStats(stats)
	zoneLayerState.entities.Set(bodyID, body)
	zoneLayerState.addToGrid(body)
	footprint := state.FootprintOf(body)
	zoneLayerState.events.Add(event.CharacterPublicChanged{
		CharacterID: characterID, EntityID: bodyID, Footprint: footprint,
		Stats: stats.Only(state.PublicStats), Energy: body.Energy(),
		Form: character.formID, WeaponItemID: character.WeaponItemID(),
		MajorRealm: character.progress.MajorRealm,
		Visibility: state.MoreVisible(
			state.VisibilityOf(oldBody), state.VisibilityOf(body),
		),
	})
	zoneLayerState.tellStatChanges(characterID, before, stats)
	zoneLayerState.tellGroupKnown(character)
	zoneLayerState.tellSightChanged(oldBody, body, state.FootprintOf(oldBody), footprint)
	zoneLayerState.tellSightMoved(
		characterID, bodyCircle(body, before.SightUnits), bodyCircle(body, stats.SightUnits),
	)
}

// RecordCharacterHitTaken counts one more hit that the character took since it took its form, and
// returns the number. It returns 0, and counts nothing, for a character that is not in the
// zonelayer.
func (zoneLayerState *State) RecordCharacterHitTaken(characterID state.CharacterID) uint32 {
	character := zoneLayerState.characters.Ptr(characterID)
	if _, hasBody := zoneLayerState.bodies.GetByV1(characterID); character == nil || !hasBody {
		return 0
	}
	character.hitsTaken++
	return character.hitsTaken
}

// ChangeCharacterForm puts the template of another form on a character that stands in the
// zonelayer: its stats (the body follows, as SetCharacterStats makes it), its skills, its corpse
// time and what it does by itself, of which its home, its round and what it is doing now (its focus
// and its flight) are kept; the hits it took are 0 again. It keeps its ID, its body, its place and
// its facing, its inventory and its spawner. It tells whoever sees it its new form and stats
// (CharacterPublicChanged). It reports false, and changes nothing, when the character is not in the
// zonelayer.
func (zoneLayerState *State) ChangeCharacterForm(
	characterID state.CharacterID, template state.CharacterTemplate,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if _, hasBody := zoneLayerState.bodies.GetByV1(characterID); character == nil || !hasBody {
		return false
	}
	before := zoneLayerState.statsOf(*character)
	kept := character.auto
	character.SetStats(template.Stats)
	character.SetSkills(template.Skills.Clone())
	character.formID, character.hitsTaken = template.Form, 0
	character.corpseTicks = template.CorpseTicks
	character.auto = template.Auto
	character.auto.Home, character.auto.Round = kept.Home, kept.Round
	character.auto.Focus, character.auto.FleeFrom = kept.Focus, kept.FleeFrom
	character.auto.AlarmUntilTick = kept.AlarmUntilTick
	zoneLayerState.tellStatsChanged(characterID, before)
	return true
}

// StartCharacterAlarm alarms a character until the tick, with the place that it runs away from:
// a hit after another starts it again, from where the one that hit is now. It reports false, and
// changes nothing, when the character is not in the zonelayer.
func (zoneLayerState *State) StartCharacterAlarm(
	characterID state.CharacterID, from state.Vec, untilTick uint64,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if _, hasBody := zoneLayerState.bodies.GetByV1(characterID); character == nil || !hasBody {
		return false
	}
	character.auto.FleeFrom, character.auto.AlarmUntilTick = from, untilTick
	return true
}

// EquipCharacterItem puts a stack of the inventory of a character in its slot of equipment at
// slotIndex, with the modifiers that it gives (their IDs and their source are set here), and what
// the slot held in the slot of the inventory that the stack left, without its modifiers (a swap).
// It tells the character the two slots, the modifiers, and its stats, and everyone who sees it its
// look. It reports false, and changes nothing, when the character holds no such stack or slotIndex
// is no slot of its equipment.
func (zoneLayerState *State) EquipCharacterItem(
	characterID state.CharacterID, id state.InventoryItemID, slotIndex int,
	modifiers []state.Modifier,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil || slotIndex < 0 || slotIndex >= len(character.equipment) {
		return false
	}
	fromIndex, found := character.inventory.SlotIndexOf(id)
	if !found {
		return false
	}
	before := zoneLayerState.statsOf(*character)
	worn := character.equipment[slotIndex]
	character.equipment[slotIndex] = character.inventory.slots[fromIndex]
	character.inventory.slots[fromIndex] = worn
	zoneLayerState.tellInventorySlot(characterID, character.inventory, fromIndex)
	zoneLayerState.tellEquipmentSlot(characterID, slotIndex)
	if !worn.IsEmpty() {
		zoneLayerState.removeModifiersOf(characterID, worn.inventoryItemID)
	}
	for _, modifier := range modifiers {
		modifier.Source = id
		zoneLayerState.addModifier(characterID, modifier)
	}
	zoneLayerState.tellStatsChanged(characterID, before)
	return true
}

// UnequipCharacterItem puts what a character wears in the slot of equipment at slotIndex in the
// first empty slot of its inventory, and removes its modifiers. It tells as EquipCharacterItem. It
// reports false, and changes nothing, when the slot is no slot or is empty, or the inventory has no
// empty slot.
func (zoneLayerState *State) UnequipCharacterItem(
	characterID state.CharacterID, slotIndex int,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil || slotIndex < 0 || slotIndex >= len(character.equipment) ||
		character.equipment[slotIndex].IsEmpty() {
		return false
	}
	toIndex, found := character.inventory.firstEmptySlotIndex()
	if !found {
		return false
	}
	before := zoneLayerState.statsOf(*character)
	worn := character.equipment[slotIndex]
	character.inventory.slots[toIndex] = worn
	character.equipment[slotIndex] = InventorySlot{}
	zoneLayerState.tellInventorySlot(characterID, character.inventory, toIndex)
	zoneLayerState.tellEquipmentSlot(characterID, slotIndex)
	zoneLayerState.removeModifiersOf(characterID, worn.inventoryItemID)
	zoneLayerState.tellStatsChanged(characterID, before)
	return true
}

// AddCharacterModifier gives a character a modifier, with an ID of its own, which it returns, and
// tells who the modifier says and the stats that changed. The caller sets the action that ends it,
// when it ends. It reports false when the character is not in the zonelayer.
func (zoneLayerState *State) AddCharacterModifier(
	characterID state.CharacterID, modifier state.Modifier,
) (state.ModifierID, bool) {
	character, ok := zoneLayerState.characters.Get(characterID)
	if !ok {
		return 0, false
	}
	before := zoneLayerState.statsOf(character)
	id := zoneLayerState.addModifier(characterID, modifier)
	zoneLayerState.tellStatsChanged(characterID, before)
	return id, true
}

// ExpireCharacterModifier removes a modifier of a character that has ended by this tick, and tells
// as AddCharacterModifier. It reports false, and changes nothing, when the character has no such
// modifier or it has not ended: an action that was set to end it in a zonelayer that the character
// left, and came back to, finds it ends later.
func (zoneLayerState *State) ExpireCharacterModifier(
	characterID state.CharacterID, id state.ModifierID,
) bool {
	character, ok := zoneLayerState.characters.Get(characterID)
	if !ok {
		return false
	}
	index := slices.IndexFunc(character.modifiers, func(modifier state.Modifier) bool {
		return modifier.ID == id
	})
	if index < 0 || !character.modifiers[index].HasEndedAt(zoneLayerState.tick) {
		return false
	}
	before := zoneLayerState.statsOf(character)
	zoneLayerState.removeModifiers(characterID, func(modifier state.Modifier) bool {
		return modifier.ID == id
	}, event.ModifierExpired)
	zoneLayerState.tellStatsChanged(characterID, before)
	return true
}

// addModifier gives a character a modifier with the next ID, tells who it says, and returns the ID.
func (zoneLayerState *State) addModifier(
	characterID state.CharacterID, modifier state.Modifier,
) state.ModifierID {
	character := zoneLayerState.characters.Ptr(characterID)
	character.lastModifierID++
	modifier.ID = character.lastModifierID
	character.modifiers = append(character.modifiers, modifier)
	zoneLayerState.events.Add(event.CharacterModifierAdded{
		CharacterID: characterID, Modifier: modifier,
		MillisecondsLeft: modifierMillisecondsLeft(
			modifier, zoneLayerState.tick, zoneLayerState.tickMs,
		),
		Told: zoneLayerState.modifierAudienceOf(*character, modifier),
	})
	return modifier.ID
}

// removeModifiersOf removes the modifiers that a stack made, and returns how many.
func (zoneLayerState *State) removeModifiersOf(
	characterID state.CharacterID, source state.InventoryItemID,
) int {
	return zoneLayerState.removeModifiers(characterID, func(modifier state.Modifier) bool {
		return modifier.Source == source
	}, event.ModifierRemovedBySource)
}

// removeModifiers removes the modifiers of a character that match, tells who each says why, and
// returns how many.
func (zoneLayerState *State) removeModifiers(
	characterID state.CharacterID, matches func(state.Modifier) bool,
	reason event.ModifierRemovalReason,
) int {
	character := zoneLayerState.characters.Ptr(characterID)
	kept := character.modifiers[:0]
	for _, modifier := range character.modifiers {
		if !matches(modifier) {
			kept = append(kept, modifier)
			continue
		}
		zoneLayerState.events.Add(event.CharacterModifierRemoved{
			CharacterID: characterID, ModifierID: modifier.ID, Reason: reason,
			Told: zoneLayerState.modifierAudienceOf(*character, modifier),
		})
	}
	removed := len(character.modifiers) - len(kept)
	clear(character.modifiers[len(kept):])
	character.modifiers = kept
	return removed
}

// modifierAudienceOf is who is told of a modifier of a character, by its audience (R0): one that
// is none is told to the character alone.
func (zoneLayerState *State) modifierAudienceOf(
	character Character, modifier state.Modifier,
) state.Audience {
	if audienceOf, known := modifierAudiences[modifier.Audience]; known {
		return audienceOf(zoneLayerState, character)
	}
	return state.AudienceCharacters(character.characterID)
}

// modifierAudiences is who each audience of a modifier is: the character, the character and the
// others of its group in the zonelayer, or whoever sees its body.
var modifierAudiences = map[state.ModifierAudience]func(*State, Character) state.Audience{
	state.OwnModifierAudience: func(_ *State, character Character) state.Audience {
		return state.AudienceCharacters(character.characterID)
	},
	state.GroupModifierAudience: func(
		zoneLayerState *State, character Character,
	) state.Audience {
		members := zoneLayerState.groupMembers(character.group.ID, character.characterID)
		return state.AudienceCharacters(append(members, character.characterID)...)
	},
	state.PublicModifierAudience: func(
		zoneLayerState *State, character Character,
	) state.Audience {
		bodyID, _ := zoneLayerState.bodies.GetByV1(character.characterID)
		body, _ := zoneLayerState.entities.Get(bodyID)
		return state.AudienceSeenBy(state.VisibilityOf(body), state.FootprintOf(body)...)
	},
}

// tellEquipmentSlot tells a character what a slot of its equipment holds.
func (zoneLayerState *State) tellEquipmentSlot(characterID state.CharacterID, index int) {
	character, _ := zoneLayerState.characters.Get(characterID)
	slot := character.equipment[index]
	zoneLayerState.events.Add(event.CharacterEquipmentSlotChanged{
		CharacterID: characterID, SlotIndex: uint32(index),
		InventoryItemID: slot.inventoryItemID, ItemID: slot.itemID,
	})
}

// LearnCharacterSkill gives a character the skill that a stack of its inventory teaches, in the
// first empty slot of its skills, with the modifiers that it gives while the character has it
// (their IDs and their source are set here). The stack stays in the inventory. It tells the
// character the slot and the modifiers, and the stats when there are modifiers. It reports false,
// and changes nothing, when the character holds no such stack, the stack already taught a skill
// that it has, it already owns a skill of the kind, or no slot is empty.
func (zoneLayerState *State) LearnCharacterSkill(
	characterID state.CharacterID, id state.InventoryItemID, skill state.Skill,
	modifiers []state.Modifier,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	_, held := character.inventory.SlotIndexOf(id)
	_, owned := character.skills.ByID(skill.ID)
	slotIndex := slices.IndexFunc(character.skillSlots, SkillSlot.IsEmpty)
	if !held || owned || slotIndex < 0 || character.teaches(id) {
		return false
	}
	before := zoneLayerState.statsOf(*character)
	character.skills = append(character.skills, skill)
	character.skillSlots[slotIndex] = SkillSlot{inventoryItemID: id, skillID: skill.ID}
	zoneLayerState.tellSkillSlot(characterID, slotIndex)
	for _, modifier := range modifiers {
		modifier.Source = id
		zoneLayerState.addModifier(characterID, modifier)
	}
	if len(modifiers) > 0 {
		zoneLayerState.tellStatsChanged(characterID, before)
	}
	return true
}

// UnlearnCharacterSkill takes from a character the skill that a stack taught it, empties its slot
// and removes the modifiers of the stack, which can then be taught again or deleted. It tells as
// LearnCharacterSkill. It reports false, and changes nothing, when the stack taught no skill that
// the character has.
func (zoneLayerState *State) UnlearnCharacterSkill(
	characterID state.CharacterID, id state.InventoryItemID,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	slotIndex, found := character.skillSlotIndexOf(id)
	if !found {
		return false
	}
	before := zoneLayerState.statsOf(*character)
	skillID := character.skillSlots[slotIndex].skillID
	character.skills = slices.DeleteFunc(
		slices.Clone(character.skills),
		func(owned state.Skill) bool { return owned.ID == skillID },
	)
	character.skillSlots[slotIndex] = SkillSlot{}
	zoneLayerState.tellSkillSlot(characterID, slotIndex)
	if zoneLayerState.removeModifiersOf(characterID, id) > 0 {
		zoneLayerState.tellStatsChanged(characterID, before)
	}
	return true
}

// MoveCharacterSkillSlot puts the skill that a stack taught a character in the slot of its skills
// at toSlotIndex, and what that slot held in the slot that the skill left (a swap), and tells the
// character both slots. It reports false, and changes nothing, when the stack taught no skill that
// the character has, or toSlotIndex is no slot or the slot of the skill.
func (zoneLayerState *State) MoveCharacterSkillSlot(
	characterID state.CharacterID, id state.InventoryItemID, toSlotIndex int,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	fromIndex, found := character.skillSlotIndexOf(id)
	if !found || toSlotIndex < 0 || toSlotIndex >= len(character.skillSlots) ||
		toSlotIndex == fromIndex {
		return false
	}
	slots := character.skillSlots
	slots[fromIndex], slots[toSlotIndex] = slots[toSlotIndex], slots[fromIndex]
	zoneLayerState.tellSkillSlot(characterID, fromIndex)
	zoneLayerState.tellSkillSlot(characterID, toSlotIndex)
	return true
}

// SetCharacterUsableItemSlot names a kind of item in a slot of the items that a character uses, 0
// for none, and tells the character. The items stay in the inventory. It reports false when
// slotIndex is no slot.
func (zoneLayerState *State) SetCharacterUsableItemSlot(
	characterID state.CharacterID, slotIndex int, itemID state.ItemID,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil || slotIndex < 0 || slotIndex >= len(character.usableItemSlots) {
		return false
	}
	character.usableItemSlots[slotIndex] = itemID
	zoneLayerState.events.Add(event.CharacterUsableItemSlotChanged{
		CharacterID: characterID, SlotIndex: uint32(slotIndex), ItemID: itemID,
	})
	return true
}

// ConsumeCharacterItem takes one item off a stack of the inventory of a character, which uses it,
// and makes the kind wait cooldownMilliseconds, in ticks of the zonelayer rounded up, before the
// character can use one again. It tells the character the slot and the cooldown. It reports false,
// and changes nothing, when the character holds no such stack or cannot use the kind yet; what the
// item does is the business of the caller.
func (zoneLayerState *State) ConsumeCharacterItem(
	characterID state.CharacterID, id state.InventoryItemID, cooldownMilliseconds uint64,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return false
	}
	index, held := character.inventory.SlotIndexOf(id)
	if !held {
		return false
	}
	slot := &character.inventory.slots[index]
	if character.ItemReadyAtTick(slot.itemID) > zoneLayerState.tick {
		return false
	}
	itemID := slot.itemID
	if slot.count--; slot.count == 0 {
		*slot = InventorySlot{}
	}
	zoneLayerState.tellInventorySlot(characterID, character.inventory, index)
	character.itemCooldowns = slices.DeleteFunc(
		character.itemCooldowns, func(cooldown ItemCooldown) bool {
			return cooldown.itemID == itemID || cooldown.readyAtTick <= zoneLayerState.tick
		},
	)
	if cooldownMilliseconds == 0 {
		return true
	}
	character.itemCooldowns = append(character.itemCooldowns, ItemCooldown{
		itemID: itemID,
		readyAtTick: state.TickAfter(
			cooldownMilliseconds, zoneLayerState.tick, zoneLayerState.tickMs,
		),
	})
	zoneLayerState.events.Add(event.CharacterItemCooldownStarted{
		CharacterID: characterID, ItemID: itemID, Milliseconds: cooldownMilliseconds,
	})
	return true
}

// TakeCharacterItems takes one item off a stack of the inventory of a character for each time
// that the stack is named in ids (a stack may be named twice, for two items of it), and tells the
// character the slots. It returns the kinds of the items it took, in the order of ids. It reports
// false, and changes nothing, when the character holds no such stack or fewer items in it than
// the times it is named.
func (zoneLayerState *State) TakeCharacterItems(
	characterID state.CharacterID, ids []state.InventoryItemID,
) ([]state.ItemID, bool) {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil {
		return nil, false
	}
	named := map[state.InventoryItemID]uint32{}
	for _, id := range ids {
		named[id]++
		index, held := character.inventory.SlotIndexOf(id)
		if !held || character.inventory.slots[index].count < named[id] {
			return nil, false
		}
	}
	taken := make([]state.ItemID, 0, len(ids))
	for _, id := range ids {
		index, _ := character.inventory.SlotIndexOf(id)
		slot := &character.inventory.slots[index]
		taken = append(taken, slot.itemID)
		if slot.count--; slot.count == 0 {
			*slot = InventorySlot{}
		}
		zoneLayerState.tellInventorySlot(characterID, character.inventory, index)
	}
	return taken, true
}

// tellSkillSlot tells a character what a slot of its skills holds.
func (zoneLayerState *State) tellSkillSlot(characterID state.CharacterID, index int) {
	character, _ := zoneLayerState.characters.Get(characterID)
	zoneLayerState.events.Add(event.CharacterSkillSlotChanged{
		CharacterID: characterID, SlotIndex: uint32(index),
		InventoryItemID: character.skillSlots[index].inventoryItemID,
		Skill:           character.skillSlotView(index).Skill,
	})
}

// PrepareOccupancy tells the zonelayer how big the map is, in cells, so that it can keep which
// cells the static entities block. It is done once, before the first static entity is added.
func (zoneLayerState *State) PrepareOccupancy(cols, rows int32) {
	zoneLayerState.occupancy = tilemap.NewOccupancy(cols, rows)
	for _, heldEntity := range zoneLayerState.entities.All() {
		if static, ok := heldEntity.(entity.StaticEntity); ok {
			zoneLayerState.occupy(static, 1)
		}
	}
}

// OccupancyReady reports whether the zonelayer knows the size of its map, which is when it has
// been populated.
func (zoneLayerState *State) OccupancyReady() bool { return zoneLayerState.occupancy != nil }

// Occupancy is the cells that the static entities block, for a body that walks on the map with
// them (tilemap.TileMap.WithOccupancy). It is nil until the zonelayer is populated, and it is not
// to be changed.
func (zoneLayerState *State) Occupancy() *tilemap.Occupancy { return zoneLayerState.occupancy }

// CellBlocked reports whether a static entity blocks the cell.
func (zoneLayerState *State) CellBlocked(cell tilemap.Cell) bool {
	return zoneLayerState.occupancy.Blocked(cell)
}

// occupy adds one (or takes one away, with -1) to the count of every cell the entity blocks that
// is on the map.
func (zoneLayerState *State) occupy(staticEntity entity.StaticEntity, delta int) {
	if zoneLayerState.occupancy != nil {
		zoneLayerState.occupancy.Add(staticEntity.Cells(), delta)
	}
}

// AddStaticEntity puts a static entity of a type on the map, with its origin, its size in cells and
// the cells that it blocks, and tells the clients. The collision is kept as it is given and must
// not be changed afterwards. It returns the ID of the entity.
func (zoneLayerState *State) AddStaticEntity(spec state.StaticSpec) state.EntityID {
	zoneLayerState.lastEntityID++
	staticEntity := entity.NewStaticEntity(state.EntityID(zoneLayerState.lastEntityID), spec)
	zoneLayerState.entities.Set(staticEntity.ID(), staticEntity)
	zoneLayerState.addToGrid(staticEntity)
	zoneLayerState.occupy(staticEntity, 1)
	zoneLayerState.events.Add(event.StaticEntityAppeared{
		EntityID: staticEntity.ID(), Spec: spec, Footprint: state.FootprintOf(staticEntity),
	})
	return staticEntity.ID()
}

// StaticEntityByID returns the entity with the ID when it is a static entity.
func (zoneLayerState *State) StaticEntityByID(entityID state.EntityID) (entity.StaticEntity, bool) {
	heldEntity, ok := zoneLayerState.entities.Get(entityID)
	if !ok {
		return entity.StaticEntity{}, false
	}
	static, ok := heldEntity.(entity.StaticEntity)
	return static, ok
}

// MoveStaticEntity puts a static entity with its origin at another position: the cells that it
// blocks follow it. It reports whether the entity is there and moved.
func (zoneLayerState *State) MoveStaticEntity(entityID state.EntityID, origin state.Vec) bool {
	heldEntity, ok := zoneLayerState.StaticEntityByID(entityID)
	if !ok || heldEntity.Position() == origin {
		return false
	}
	zoneLayerState.occupy(heldEntity, -1)
	moved := heldEntity.MovedTo(origin).(entity.StaticEntity)
	zoneLayerState.entities.Set(entityID, moved)
	zoneLayerState.addToGrid(moved)
	zoneLayerState.occupy(moved, 1)
	from, to := state.FootprintOf(heldEntity), state.FootprintOf(moved)
	zoneLayerState.events.Add(event.EntityMoved{
		EntityID: entityID, From: heldEntity.Position(), Path: state.Path{origin},
		FromFootprint: from, Footprint: to, Visibility: state.VisibilityOf(moved),
	})
	zoneLayerState.tellSightChanged(heldEntity, moved, from, to)
	return true
}

// ChangeStaticCollision gives a static entity another collision, and tells the clients: a gate
// that opens or a tree that is cut. It reports whether the entity is there.
func (zoneLayerState *State) ChangeStaticCollision(
	entityID state.EntityID, collision []state.CellOffset,
) bool {
	heldEntity, ok := zoneLayerState.StaticEntityByID(entityID)
	if !ok {
		return false
	}
	zoneLayerState.occupy(heldEntity, -1)
	changed := heldEntity.WithCollision(collision)
	zoneLayerState.entities.Set(entityID, changed)
	zoneLayerState.occupy(changed, 1)
	zoneLayerState.events.Add(event.StaticEntityChanged{
		EntityID: entityID, Spec: changed.Spec(), Footprint: state.FootprintOf(changed),
	})
	return true
}

// RemoveStaticEntity takes a static entity off the map and tells the clients. It reports whether
// the entity was there.
func (zoneLayerState *State) RemoveStaticEntity(entityID state.EntityID) bool {
	heldEntity, ok := zoneLayerState.StaticEntityByID(entityID)
	if !ok {
		return false
	}
	zoneLayerState.occupy(heldEntity, -1)
	zoneLayerState.entities.Delete(entityID)
	zoneLayerState.dropFromGrid(heldEntity)
	zoneLayerState.events.Add(event.StaticEntityRemoved{
		EntityID: entityID, Box: heldEntity.BoundingBox(), Visibility: heldEntity.Visibility(),
	})
	return true
}

var _ ReadOnlyZoneLayerState = (*State)(nil)

// ReadOnlyZoneLayerState is the read methods of the state of a zonelayer: what an action may use of
// a copy that another engine published, which it must never change (R5, R12).
type ReadOnlyZoneLayerState interface {
	CharacterCount() int
	// ZoneID is the zone that the zonelayer is of.
	ZoneID() sim.StateID
	// CellBlocked reports whether a static entity blocks the cell.
	CellBlocked(c tilemap.Cell) bool
}

// addToGrid files the footprint of an entity in every cell that it touches, in place of what the
// entity had filed. A footprint that is the bounding box is filed without being made.
func (zoneLayerState *State) addToGrid(entity state.Entity) {
	footprinted, ok := entity.(state.Footprinted)
	if !ok {
		box := [1]spatialgrid.Box{gridBox(entity.BoundingBox())}
		zoneLayerState.grid.Set(entity.ID(), box[:])
		return
	}
	footprint := footprinted.Footprint()
	boxes := make([]spatialgrid.Box, len(footprint))
	for index, area := range footprint {
		boxes[index] = gridBox(area)
	}
	zoneLayerState.grid.Set(entity.ID(), boxes)
}

// dropFromGrid takes an entity out of the grid.
func (zoneLayerState *State) dropFromGrid(entity state.Entity) {
	zoneLayerState.grid.Remove(entity.ID())
}

// fileViewer files a character at the position of its body. A character with no body is not
// filed.
func (zoneLayerState *State) fileViewer(characterID state.CharacterID) {
	bodyID, ok := zoneLayerState.bodies.GetByV1(characterID)
	if !ok {
		return
	}
	body, found := zoneLayerState.entities.Get(bodyID)
	character, known := zoneLayerState.characters.Get(characterID)
	if !found || !known {
		return
	}
	if damageable, ok := body.(state.DamageableEntity); ok && damageable.Health() <= 0 {
		zoneLayerState.viewers.Remove(characterID)
		return
	}
	zoneLayerState.viewers.Set(
		characterID, body.Position(), zoneLayerState.statsOf(character).SightUnits,
		character.SightOwner().Group,
	)
}

// speedPerSecondOf is how many units a second the character goes now: its walk speed, and the run
// speed bonus too while it runs (each with its modifiers).
func (zoneLayerState *State) speedPerSecondOf(character Character) int32 {
	stats := zoneLayerState.statsOf(character)
	if character.gait == state.GaitRun {
		return stats.WalkSpeedPerSecond + stats.RunSpeedBonusPerSecond
	}
	return stats.WalkSpeedPerSecond
}

// SetCharacterGait sets how a character goes, and tells whoever sees it when that changed. A
// character that has stamina (MaxStamina above 0) and walks starts to run only with at least
// startStaminaUnits of it. It reports whether the character goes in the gait after the call, and
// false when it is not in the zonelayer or may not run.
func (zoneLayerState *State) SetCharacterGait(
	characterID state.CharacterID, gait state.Gait, startStaminaUnits int32,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	bodyID, hasBody := zoneLayerState.bodies.GetByV1(characterID)
	if character == nil || !hasBody {
		return false
	}
	if character.gait == gait {
		return true
	}
	if gait == state.GaitRun && zoneLayerState.statsOf(*character).MaxStamina > 0 &&
		character.stamina < startStaminaUnits {
		return false
	}
	character.gait = gait
	body, _ := zoneLayerState.entities.Get(bodyID)
	zoneLayerState.events.Add(event.CharacterGaitChanged{
		CharacterID: characterID, EntityID: bodyID, Footprint: state.FootprintOf(body),
		Gait: gait, Visibility: state.VisibilityOf(body),
	})
	return true
}

// SpendCharacterRunStamina takes the units that a tick of running costs from the stamina of a
// character, and makes it walk when it has none left. A character with no stamina (MaxStamina 0)
// pays nothing.
func (zoneLayerState *State) SpendCharacterRunStamina(characterID state.CharacterID, units int32) {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil || zoneLayerState.statsOf(*character).MaxStamina <= 0 {
		return
	}
	zoneLayerState.changeStamina(characterID, character, max(character.stamina-units, 0))
	if character.stamina == 0 {
		zoneLayerState.SetCharacterGait(characterID, state.GaitWalk, 0)
	}
}

// RegenAllStamina gives every character that walks and has not all its stamina some, up to its
// most.
func (zoneLayerState *State) RegenAllStamina(units int32) {
	for _, characterID := range zoneLayerState.characters.Keys() {
		character := zoneLayerState.characters.Ptr(characterID)
		most := zoneLayerState.statsOf(*character).MaxStamina
		if character.gait == state.GaitWalk && character.stamina < most {
			zoneLayerState.changeStamina(characterID, character, min(character.stamina+units, most))
		}
	}
}

// changeStamina sets the stamina of a character, and tells whoever sees it when the whole points
// that a client shows are not the same.
func (zoneLayerState *State) changeStamina(
	characterID state.CharacterID, character *Character, stamina int32,
) {
	before := character.stamina
	character.stamina = stamina
	bodyID, hasBody := zoneLayerState.bodies.GetByV1(characterID)
	if !hasBody || wholePointsOf(before) == wholePointsOf(stamina) {
		return
	}
	body, _ := zoneLayerState.entities.Get(bodyID)
	zoneLayerState.events.Add(event.CharacterStaminaChanged{
		CharacterID: characterID, EntityID: bodyID, Footprint: state.FootprintOf(body),
		Stamina: stamina, Visibility: state.VisibilityOf(body),
	})
}

// gridBox is the box of the grid of a rectangle of the state.
func gridBox(rect state.Rect) spatialgrid.Box {
	return spatialgrid.Box{MinX: rect.Min.X, MinY: rect.Min.Y, MaxX: rect.Max.X, MaxY: rect.Max.Y}
}

// hashAutoMode works what a character does by itself into the hash.
func hashAutoMode(hasher *sim.Hasher, autoMode state.AutoMode) {
	hasher.Bool(autoMode.Enabled)
	hasher.U64(uint64(uint32(autoMode.Home.X)))
	hasher.U64(uint64(uint32(autoMode.Home.Y)))
	hasher.U64(uint64(uint32(autoMode.PatrolRange)))
	hasher.U64(uint64(uint32(autoMode.PatrolMovePercent)))
	hasher.U64(uint64(uint32(autoMode.PatrolMaxDistance)))
	hasher.U64(uint64(uint32(autoMode.ActivityRange)))
	hasher.U64(uint64(uint32(autoMode.EngageRange)))
	hasher.U64(uint64(uint32(autoMode.ChaseRange)))
	hasher.U64(uint64(autoMode.TargetKinds))
	hasher.U64(uint64(autoMode.ReactionTicks))
	hasher.U64(uint64(autoMode.Focus))
	hasher.U64(uint64(autoMode.Round))
	hasher.U64(uint64(autoMode.HitReaction))
	hasher.U64(uint64(autoMode.AlarmTicks))
	hasher.U64(uint64(autoMode.RunWhen))
	hasher.U64(uint64(uint32(autoMode.ThreatRange)))
	hasher.U64(uint64(uint32(autoMode.FleeMinDistance)))
	hasher.U64(uint64(autoMode.PickupGroups))
	hasher.Bool(autoMode.SkipOwnedSkillBooks)
	hasher.Bool(autoMode.ItemsFirst)
	hasher.U64(uint64(uint32(autoMode.FleeFrom.X)))
	hasher.U64(uint64(uint32(autoMode.FleeFrom.Y)))
	hasher.U64(autoMode.AlarmUntilTick)
}

// wholePointsOf is how many whole points the units are, rounded up, as a client shows them.
func wholePointsOf(units int32) int32 {
	return (units + state.PointUnits - 1) / state.PointUnits
}

// TellBreakthroughResult tells a character that its breakthrough went through or did not, and
// how long it waits before it tries again.
func (zoneLayerState *State) TellBreakthroughResult(characterID state.CharacterID, success bool) {
	character, found := zoneLayerState.characters.Get(characterID)
	if !found {
		return
	}
	zoneLayerState.events.Add(event.CharacterBreakthroughResult{
		CharacterID: characterID, Success: success,
		Milliseconds: character.BreakthroughMillisecondsLeft(
			zoneLayerState.tick, zoneLayerState.tickMs,
		),
	})
}
