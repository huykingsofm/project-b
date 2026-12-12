import { fromBinary } from '@bufbuild/protobuf';
import {
  BubbleKind,
  ChatScope,
  EngineViewSchema,
  type EngineView,
  EntityKind,
  Gait,
  ItemGroup as ItemGroupMessage,
  ServerMessageSchema,
  type Activity as ActivityMessage,
  type InventorySlot as InventorySlotMessage,
  type SkillDetail as SkillDetailMessage,
  type SkillEntityDetail as SkillEntityDetailMessage,
  type Vec as VecMessage,
  type SkillSlot as SkillSlotMessage,
  type CharacterProgress as CharacterProgressMessage,
  type CharacterStats as CharacterStatsMessage,
  type Entity as EntityMessage,
  type StaticDetail as StaticDetailMessage,
  type ServerMessage,
} from '../proto/game/v1/game_pb.js';
import type { Text, TextValue } from '../i18n/text.js';
import type { Text as ProtoText, TextValue as ProtoTextValue } from '../proto/game/v1/game_pb.js';
import { cooldownOf } from './cooldown.js';
import { isShownEffectKind } from './characterEffect.js';
import { BUBBLE_KIND_NAMES, bubbleTextOf, type SpokenKind } from './speech.js';
import { wholePoints } from '../ui/points.js';
import type { Event } from '../proto/transport/v1/transport_pb.js';
import type { SyncFailure, SyncSink } from '../sync/engineSync.js';
import { engineType, StateType } from '../world/engineId.js';
import { Occupancy } from '../world/occupancy.js';
import {
  EMPTY_INVENTORY_SLOT, EMPTY_SKILL_SLOT, type InventorySlot, type SkillSlot,
} from '../world/ownItems.js';
import {
  NORMAL_ATTACK_SKILL_ID,
  ZoneLayerModel,
  ZoneModel,
  type CharacterProgress,
  type CharacterStats,
  type Entity,
  type ItemGroup,
  type ShownActivity,
  type SkillEntityDetail,
  type SkillDetail,
  type StaticDetail,
  type WorldModel,
  SPECIES_DEER,
  SPECIES_RABBIT,
  STEPS_KEPT,
} from '../world/model.js';

// What the decoder tells whoever runs the client, besides changing the model.
interface DecoderEvents {
  // failed says that an engine can no longer be followed: the client enters the world again
  failed(engine: bigint, failure: SyncFailure): void;
}

// Decoder is the sink of Sync for this game: it reads the bytes of a state and of an event as the
// messages of game.v1, and changes the model by them.
// How many steps of the trail of the player's character, and how many resolved commands, are kept.
const TRAIL_KEPT = 256;
const RESOLVED_KEPT = 64;
// The readers of the state of an engine and the handlers of the events of a zonelayer, by the case
// of the message that they take: a new message is a new entry.
type Body = NonNullable<ServerMessage['body']>;
type Value<K extends string, B extends { case: string | undefined }> = Extract<B, { case: K }> extends {
  value: infer V;
}
  ? V
  : never;
type ZoneLayerView = Value<'zonelayer', NonNullable<EngineView['body']>>;
type ZoneView = Value<'zone', NonNullable<EngineView['body']>>;
type WorldView = Value<'world', NonNullable<EngineView['body']>>;
type StateReader<V> = (decoder: Decoder, engine: bigint, value: V, tick: bigint) => void;

interface EventContext {
  layer: ZoneLayerModel;
  tick: number;
  now: number;
  world: WorldModel;
}
type ZoneLayerEvent<V> = (context: EventContext, value: V) => void;

const STATE_READERS: {
  [K in NonNullable<EngineView['body']>['case'] & string]?: StateReader<Value<K, NonNullable<EngineView['body']>>>;
} = {
  zonelayer: (decoder, engine, value, tick) => decoder.takeZoneLayer(engine, value, tick),
  zone: (decoder, engine, value) => decoder.takeZone(engine, value),
  world: (decoder, _engine, value) => decoder.takeWorld(value),
};

// ITEM_GROUPS is the group of the client of each group of the protocol.
const ITEM_GROUPS: ReadonlyMap<ItemGroupMessage, ItemGroup> = new Map([
  [ItemGroupMessage.EQUIPMENT, 'equipment'],
  [ItemGroupMessage.ACTIVE_SKILL, 'activeSkill'],
  [ItemGroupMessage.PASSIVE_SKILL, 'passiveSkill'],
  [ItemGroupMessage.USABLE, 'usable'],
  [ItemGroupMessage.MATERIAL, 'material'],
  [ItemGroupMessage.BREAKTHROUGH_PILL, 'breakthroughPill'],
]);

// STAT_FIELDS is the stat of each bit of the stats that the server names in a change of one stat,
// in the order of the bits (the visibility is not a number and has none).
const STAT_FIELDS: readonly (keyof CharacterStats)[] = [
  'maxHealth', 'maxEnergy', 'physicalAttack', 'magicAttack', 'physicalDefense', 'magicDefense',
  'criticalRateBasisPoints', 'criticalDamageBasisPoints', 'accuracy', 'dodge', 'walkSpeedPerSecond',
  'sightUnits', 'radius', 'enlightenment', 'luck', 'runSpeedBonusPerSecond', 'maxStamina',
];

const ZONE_LAYER_EVENTS: { [K in Body['case'] & string]?: ZoneLayerEvent<Value<K, Body>> } = {
  entityAppeared: ({ layer, world, now }, value) => {
    const incoming = value.entity === undefined ? undefined : entityOf(value.entity, now);
    if (incoming === undefined) return;
    if (value.from !== undefined) incoming.appeared = { from: { x: value.from.x, y: value.from.y }, at: now };
    giveKnown(layer, incoming);
    // the player's own character that appears again (it came back after it died) is at a place that the
    // steps it took before do not lead to: they are of the body that was
    if (incoming.id === layer.viewerEntityId) layer.trail.length = 0;
    layer.entities.set(incoming.id, incoming);
    if (incoming.static !== undefined) refreshOccupancy(world, layer);
  },
  publicChanged: ({ layer }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity?.character === undefined || value.stats === undefined) return;
    // what everyone knows is told whole, and the rest of what is known stays as it was
    const stats = statsOf(value.stats);
    entity.character.stats = { ...entity.character.stats, ...publicStatsOf(stats) };
    entity.character.energy = value.energy;
    entity.character.weaponItemId = value.weaponItemId;
    entity.character.formId = value.formId;
    entity.character.majorRealm = value.majorRealm;
    entity.radius = entity.character.stats.radius;
  },
  gaitChanged: ({ layer }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity?.character !== undefined) entity.character.running = value.gait === Gait.RUN;
  },
  staminaChanged: ({ layer }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity?.character !== undefined) entity.character.stamina = value.stamina;
  },
  groupChanged: ({ layer }, value) => {
    if (value.stats === undefined) return;
    takeKnown(layer, value.characterId, statsOf(value.stats), progressOf(value.progress));
  },
  groupLeft: ({ layer }, value) => {
    layer.known.delete(value.characterId);
  },
  ownChanged: ({ layer }, value) => {
    if (value.stats === undefined) return;
    takeKnown(layer, layer.viewerCharacterId, statsOf(value.stats), progressOf(value.progress));
    if (layer.viewerCharacterId !== 0n) layer.sight = statsOf(value.stats).sightUnits;
  },
  statChanged: ({ layer }, value) => {
    const field = STAT_FIELDS[Math.log2(value.stat)];
    const known = layer.known.get(layer.viewerCharacterId);
    if (field === undefined || known === undefined) return;
    takeKnown(layer, layer.viewerCharacterId, { ...known.stats, [field]: value.after }, known.progress);
    if (field === 'sightUnits') layer.sight = value.after;
  },
  entityDisappeared: ({ layer, world, now }, value) => {
    const gone = layer.entities.get(value.entityId);
    layer.entities.delete(value.entityId);
    if (gone?.item !== undefined && value.intoEntityId !== 0n) {
      layer.pickedUp.push({
        itemId: gone.item.itemId, count: gone.item.count, from: { x: gone.x, y: gone.y },
        intoEntityId: value.intoEntityId, at: now,
      });
    }
    if (gone?.static !== undefined) refreshOccupancy(world, layer);
  },
  staticChanged: ({ layer, world }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity === undefined || value.static === undefined) return;
    entity.static = staticOf(value.static, entity.static?.typeId ?? 0);
    refreshOccupancy(world, layer);
  },
  entityMoved: ({ layer, tick, now, world }, value) => {
    const entity = layer.entities.get(value.entityId);
    const from = value.from;
    const path = value.path;
    const to = path[path.length - 1];
    if (entity === undefined || from === undefined || to === undefined) return;
    entity.motion = {
      points: [{ x: from.x, y: from.y }, ...path.map((p) => ({ x: p.x, y: p.y }))],
      startedAt: now,
      tick,
      facing: value.facing,
    };
    const steps = entity.steps ?? [];
    steps.push(entity.motion);
    if (steps.length > STEPS_KEPT) steps.shift();
    entity.steps = steps;
    entity.x = to.x;
    entity.y = to.y;
    if (entity.id === layer.viewerEntityId) {
      layer.trail.push({ tick, x: to.x, y: to.y, fromX: from.x, fromY: from.y });
      if (layer.trail.length > TRAIL_KEPT) layer.trail.shift();
    }
    entity.facing = value.facing;
    if (entity.static !== undefined) refreshOccupancy(world, layer);
  },
  commandResolved: ({ layer, tick }, value) => {
    // what the client predicted for the command is the server's to tell now: an activity that it
    // started comes in its own event, in the same tick
    const self = layer.entities.get(layer.viewerEntityId);
    if (self?.activities !== undefined) {
      self.activities = self.activities.filter((activity) => activity.predictedSeq !== value.seq);
    }
    layer.resolved.push({
      seq: value.seq, tick, entityIds: [...value.entityIds],
      refusedByActivityKind: value.refusedByActivityKind,
    });
    layer.resolvedCount++;
    if (layer.resolved.length > RESOLVED_KEPT) layer.resolved.shift();
  },
  activityStarted: ({ layer, now }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity === undefined || value.activity === undefined) return;
    entity.facing = value.facing;
    entity.activities = [...(entity.activities ?? []), activityOf(value.activity, now)];
  },
  activityEnded: ({ layer }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity === undefined) return;
    entity.activities = entity.activities?.filter((activity) => activity.number !== value.number);
  },
  inventoryFull: ({ layer, now }) => {
    layer.inventoryFull = { count: (layer.inventoryFull?.count ?? 0) + 1, at: now };
  },
  attackStarted: ({ layer, now }, value) => {
    const attacker = layer.entities.get(value.attackerEntityId);
    if (attacker === undefined) return;
    attacker.facing = value.facing;
    if (attacker.id === layer.viewerEntityId) {
      // the client of the attacker played the swing when it sent the attack, unless the server is
      // the one that attacks for it
      if (layer.swingsOfOwnFromServer) attacker.swing = { at: now, skillId: NORMAL_ATTACK_SKILL_ID };
      layer.ownAttack = {
        count: (layer.ownAttack?.count ?? 0) + 1,
        at: now,
        hit: value.hit,
      };
    } else {
      attacker.swing = { at: now, skillId: NORMAL_ATTACK_SKILL_ID };
    }
    const target = layer.entities.get(value.targetEntityId);
    if (value.hit && target !== undefined) {
      target.struckAt = now;
      target.struckBy = attacker.id;
    }
  },
  healthChanged: ({ layer, now }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity?.character === undefined) return;
    const before = entity.character.health;
    entity.character.health = value.health;
    // a person that respawns lives again
    if (value.health > 0) entity.dead = false;
    // a heal is shown only when it changes the whole points that the bars show, and not the health
    // that a character heals by itself as time goes
    if (value.change > 0 && (value.regen || wholePoints(before) === wholePoints(value.health))) return;
    entity.hit = { at: now, change: value.change, skillId: value.skillId };
  },
  entityDied: ({ layer }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity !== undefined) entity.dead = true;
  },
  inventorySlotChanged: ({ layer }, value) => {
    layer.own.setSlot(layer.own.inventory, value.slotIndex, inventorySlotOf(value.slot));
  },
  equipmentSlotChanged: ({ layer }, value) => {
    layer.own.setSlot(layer.own.equipment, value.slotIndex, inventorySlotOf(value.slot));
  },
  skillSlotChanged: ({ layer }, value) => {
    layer.own.setSlot(layer.own.skillSlots, value.slotIndex, skillSlotOf(value.slot));
  },
  usableItemSlotChanged: ({ layer }, value) => {
    layer.own.setSlot(layer.own.usableItemSlots, value.slotIndex, value.itemId);
  },
  itemCooldownStarted: ({ layer, now }, value) => {
    if (value.cooldown === undefined) return;
    layer.own.itemCooldowns.set(value.cooldown.itemId, cooldownOf(now, Number(value.cooldown.millisecondsLeft)));
    layer.own.version++;
  },
  breakthroughResult: ({ layer, now }, value) => {
    layer.own.breakthroughCooldown = cooldownOf(now, Number(value.cooldownMillisecondsLeft));
    layer.own.lastBreakthrough = { success: value.success, at: now };
    layer.own.version++;
  },
  respawnScheduled: ({ layer, now }, value) => {
    layer.own.respawnCooldown = cooldownOf(now, Number(value.millisecondsLeft));
    layer.own.version++;
  },
  skillCooldownStarted: ({ layer, now }, value) => {
    if (value.cooldown === undefined) return;
    layer.own.skillCooldowns.set(value.cooldown.skillId, cooldownOf(now, Number(value.cooldown.millisecondsLeft)));
    layer.own.version++;
  },
  said: ({ layer, now }, value) => {
    if (value.kind === BubbleKind.UNSPECIFIED || !(value.kind in BUBBLE_KIND_NAMES)) return;
    layer.speech.push({
      entityId: value.entityId, at: now, line: { kind: value.kind as SpokenKind, variant: value.variant },
    });
  },
  characterEffect: ({ layer, now }, value) => {
    if (!isShownEffectKind(value.kind)) return;
    layer.effects.push({ entityId: value.entityId, kind: value.kind, at: now });
  },
  chatMessage: ({ layer, world, now }, value) => {
    speakChat(layer, value.fromCharacterId, value.text, now);
    world.chat.push({
      scope: scopeOf(value.scope),
      fromName: world.nameOf(value.fromCharacterId),
      text: value.text,
      receivedAt: now,
    });
  },
};

export class Decoder implements SyncSink {
  constructor(
    private readonly world: WorldModel,
    private readonly now: () => number,
    private readonly events_: DecoderEvents,
    // cellUnit is how many units a cell of the walls is, which the server tells in Welcome
    private readonly cellUnit: number,
    // speedDeltas is how many units for each second each kind of ground adds to the speed
    private readonly speedDeltas: ReadonlyMap<number, number> = new Map(),
  ) {}

  state(engine: bigint, _generation: bigint, tick: bigint, bytes: Uint8Array): void {
    const view = fromBinary(EngineViewSchema, bytes);
    const body = view.body;
    if (body.case === undefined) return;
    (STATE_READERS[body.case] as StateReader<typeof body.value> | undefined)?.(this, engine, body.value, tick);
  }

  // takeZoneLayer makes the model of a zonelayer from its state, which the client is given once, when
  // it subscribes to the engine: what comes into its sight and leaves it after is told by events. The
  // tick of the state is the first the client knows of the zonelayer: a zonelayer where nothing
  // happens tells no event, so no other tick may come.
  takeZoneLayer(engine: bigint, state: ZoneLayerView, tick: bigint): void {
    const layer = new ZoneLayerModel();
    layer.tick = Number(tick);
    layer.tickAt = this.now();
    layer.zoneId = state.zoneId;
    layer.viewerCharacterId = state.viewerCharacterId;
    layer.viewerEntityId = state.viewerEntityId;
    layer.sight = state.viewerSightUnits;
    if (state.ownStats !== undefined) {
      layer.known.set(state.viewerCharacterId, {
        stats: statsOf(state.ownStats), progress: progressOf(state.ownProgress),
      });
    }
    for (const member of state.groupMembers) {
      layer.known.set(member.characterId, { stats: statsOf(member.stats), progress: progressOf(member.progress) });
    }
    for (const message of state.entities) {
      const incoming = entityOf(message, this.now());
      if (incoming === undefined) continue;
      giveKnown(layer, incoming);
      layer.entities.set(incoming.id, incoming);
    }
    const own = layer.own;
    own.inventory = state.ownInventory.map(inventorySlotOf);
    own.equipment = state.ownEquipment.map(inventorySlotOf);
    own.skillSlots = state.ownSkillSlots.map(skillSlotOf);
    own.usableItemSlots = [...state.ownUsableItemSlots];
    const now = this.now();
    for (const cooldown of state.ownItemCooldowns) {
      own.itemCooldowns.set(cooldown.itemId, cooldownOf(now, Number(cooldown.millisecondsLeft)));
    }
    for (const cooldown of state.ownSkillCooldowns) {
      own.skillCooldowns.set(cooldown.skillId, cooldownOf(now, Number(cooldown.millisecondsLeft)));
    }
    own.breakthroughCooldown = cooldownOf(now, Number(state.ownBreakthroughMillisecondsLeft));
    this.world.zoneLayers.set(engine, layer);
    refreshOccupancy(this.world, layer);
  }

  // takeZone makes the model of a zone from its state.
  takeZone(engine: bigint, state: ZoneView): void {
    const zone = new ZoneModel();
    zone.tickMs = state.tickPeriodMs;
    zone.widthCells = state.widthCells;
    zone.heightCells = state.heightCells;
    zone.cellUnit = this.cellUnit;
    zone.walls = state.walls;
    for (const ground of state.terrain) zone.terrain.set(ground.kind, ground.cells);
    zone.speedDeltas = new Map(this.speedDeltas);
    zone.exits = state.exits.map((exit) => ({
      entityId: exit.entityId,
      minX: exit.area?.min?.x ?? 0,
      minY: exit.area?.min?.y ?? 0,
      maxX: exit.area?.max?.x ?? 0,
      maxY: exit.area?.max?.y ?? 0,
      toZoneId: exit.toZoneId,
    }));
    this.world.zones.set(engine, zone);
    for (const layer of this.world.zoneLayers.values()) {
      if (layer.zoneId === engine) refreshOccupancy(this.world, layer);
    }
  }

  // takeWorld keeps the kinds of item, the things of the content and the character of the player
  // that the world tells.
  takeWorld(state: WorldView): void {
    this.world.ownCharacterId = state.ownCharacterId;
    this.world.content.set((state.content?.things ?? []).map((thing) => ({
      kind: thing.kind, number: thing.number, name: thing.name,
      properties: thing.properties.map((property) => ({
        name: property.name, value: textValueOf(property.value), shown: property.shown,
      })),
    })));
    this.world.itemKinds.clear();
    for (const kind of state.itemKinds) {
      const group = ITEM_GROUPS.get(kind.group);
      if (group === undefined) continue;
      this.world.itemKinds.set(kind.itemId, {
        itemId: kind.itemId, group, equipmentSlotIndex: kind.equipmentSlotIndex,
        skillId: kind.skillId, pillLevel: kind.pillLevel,
      });
    }
  }

  events(engine: bigint, tick: bigint, events: readonly Event[]): void {
    const type = engineType(engine);
    const layer = type === StateType.ZoneLayer ? this.world.zoneLayers.get(engine) : undefined;
    if (layer !== undefined && Number(tick) > layer.tick) {
      layer.tick = Number(tick);
      layer.tickAt = this.now();
    }
    for (const event of events) {
      const message = fromBinary(ServerMessageSchema, event.message);
      if (type === StateType.ZoneLayer) this.zoneLayerEvent(engine, Number(tick), message);
      else if (type === StateType.Zone) this.zoneEvent(message);
      else if (type === StateType.World) this.worldEvent(message);
    }
  }

  forget(engine: bigint): void {
    this.world.zoneLayers.delete(engine);
    this.world.zones.delete(engine);
  }

  failed(engine: bigint, failure: SyncFailure): void {
    this.events_.failed(engine, failure);
  }

  private zoneLayerEvent(engine: bigint, tick: number, message: ServerMessage): void {
    const layer = this.world.zoneLayers.get(engine);
    const body = message.body;
    if (layer === undefined || body.case === undefined) return;
    (ZONE_LAYER_EVENTS[body.case] as ZoneLayerEvent<typeof body.value> | undefined)?.(
      { layer, tick, now: this.now(), world: this.world },
      body.value,
    );
  }

  private zoneEvent(message: ServerMessage): void {
    if (message.body.case === 'chatMessage') {
      const layer = this.world.zoneLayerOfSelf();
      if (layer !== undefined) speakChat(layer, message.body.value.fromCharacterId, message.body.value.text, this.now());
      this.world.chat.push({
        scope: 'zone',
        fromName: this.world.nameOf(message.body.value.fromCharacterId),
        text: message.body.value.text,
        receivedAt: this.now(),
      });
    }
  }

  private worldEvent(message: ServerMessage): void {
    // the private messages are not shown yet; PlayerCharacterCreated is the answer to
    // CreateCharacter, and what is in the world of the character is read from its zonelayer
    if (message.body.case === 'playerCharacterCreated') {
      this.world.ownCharacterId = message.body.value.characterId;
    }
  }
}

// speakChat puts the text that a character typed in the chat in a bubble over it, when the viewer
// sees the character: a long text is shown as "bla bla" (game/speech.ts).
function speakChat(layer: ZoneLayerModel, characterId: bigint, typed: string, now: number): void {
  const text = bubbleTextOf(typed);
  if (text === undefined) return;
  for (const entity of layer.entities.values()) {
    if (entity.character?.id === characterId) {
      layer.speech.push({ entityId: entity.id, at: now, line: { text } });
      return;
    }
  }
}

function scopeOf(scope: ChatScope): 'zonelayer' | 'zone' {
  return scope === ChatScope.ZONE ? 'zone' : 'zonelayer';
}

// inventorySlotOf is a slot of the inventory or of the equipment of a message; none is an empty slot.
function inventorySlotOf(message: InventorySlotMessage | undefined): InventorySlot {
  if (message === undefined || message.count === 0) return EMPTY_INVENTORY_SLOT;
  return { inventoryItemId: message.inventoryItemId, itemId: message.itemId, count: message.count };
}

// skillSlotOf is a slot of the skills of a message; none is an empty slot.
function skillSlotOf(message: SkillSlotMessage | undefined): SkillSlot {
  if (message?.skill === undefined) return EMPTY_SKILL_SLOT;
  return { inventoryItemId: message.inventoryItemId, skill: skillOf(message.skill) };
}

function skillOf(message: SkillDetailMessage): SkillDetail {
  return { skillId: message.skillId };
}

// activityOf is an activity that the server told at the time, in milliseconds of the clock of the
// client: it started as long before as it has run.
function activityOf(message: ActivityMessage, now: number): ShownActivity {
  return {
    number: message.number,
    kind: message.kind,
    startedAt: now - Number(message.millisecondsRun),
    endsAt: message.millisecondsLeft === 0n ? undefined : now + Number(message.millisecondsLeft),
    predictedSeq: 0,
  };
}

// skillEntityOf is a thing of a skill that the server told at the time, with what its skill told of
// it: it started as long before as it has lasted.
function skillEntityOf(message: SkillEntityDetailMessage, now: number): SkillEntityDetail {
  const skillEntity: SkillEntityDetail = {
    skillId: message.skillId,
    casterEntityId: message.casterEntityId,
    startedAt: now - Number(message.millisecondsSinceStart),
  };
  const detail = message.detail;
  switch (detail.case) {
    case 'dragonFlight':
      skillEntity.shape = {
        skill: 'dragonFlight',
        flight: {
          origin: pointOf(detail.value.origin),
          toward: pointOf(detail.value.toward),
          startUnits: detail.value.startUnits,
          rangeUnits: detail.value.rangeUnits,
          speedPerSecond: detail.value.speedPerSecond,
        },
        radiusUnits: detail.value.radiusUnits,
      };
      break;
  }
  return skillEntity;
}

function pointOf(message: VecMessage | undefined): { x: number; y: number } {
  return { x: message?.x ?? 0, y: message?.y ?? 0 };
}

// staticOf is what is known of a static entity from what the server told of it.
function staticOf(detail: StaticDetailMessage, typeId: number): StaticDetail {
  return {
    typeId,
    widthCells: detail.widthCells,
    heightCells: detail.heightCells,
    scale: detail.scalePermille / 1000,
    collision: detail.collision,
  };
}

// refreshOccupancy tells that the static entities of the zonelayer changed, and makes again what
// they block in the zone, when the zonelayer is the one of the player.
function refreshOccupancy(world: WorldModel, layer: ZoneLayerModel): void {
  layer.staticsVersion++;
  const zone = world.zones.get(layer.zoneId);
  if (zone === undefined || layer.viewerCharacterId === 0n) return;
  const any = [...layer.entities.values()].some((entity) => entity.static !== undefined);
  zone.occupancy = any
    ? Occupancy.of(zone.widthCells, zone.heightCells, zone.cellUnit, layer.entities.values())
    : undefined;
}

// takeKnown keeps what the viewer knows of a character, and gives it to its entity when it is in sight.
function takeKnown(layer: ZoneLayerModel, characterId: bigint, stats: CharacterStats, progress: CharacterProgress): void {
  layer.known.set(characterId, { stats, progress });
  for (const entity of layer.entities.values()) {
    if (entity.character?.id === characterId) giveKnown(layer, entity);
  }
}

// giveKnown puts into an entity what the viewer knows of its character beyond what everyone knows.
function giveKnown(layer: ZoneLayerModel, entity: Entity): void {
  const character = entity.character;
  const known = character === undefined ? undefined : layer.known.get(character.id);
  if (character === undefined || known === undefined) return;
  character.stats = { ...known.stats, ...publicStatsOf(character.stats) };
  character.progress = known.progress;
  entity.radius = character.stats.radius;
}

// publicStatsOf is the stats that everyone who sees a character knows.
function publicStatsOf(stats: CharacterStats): Pick<CharacterStats, 'maxHealth' | 'maxEnergy' | 'maxStamina' | 'radius' | 'visibility'> {
  return {
    maxHealth: stats.maxHealth, maxEnergy: stats.maxEnergy, maxStamina: stats.maxStamina,
    radius: stats.radius, visibility: stats.visibility,
  };
}

// progressOf is the progress of a message; a character that came with none has the progress of nothing.
function progressOf(message: CharacterProgressMessage | undefined): CharacterProgress {
  return {
    spiritualQi: message?.spiritualQi ?? 0,
    majorRealm: message?.majorRealm ?? 0,
    minorRealm: message?.minorRealm ?? 0,
    experience: message?.experience ?? 0,
    level: message?.level ?? 0,
    potentialPoints: message?.potentialPoints ?? 0,
    potentialSpentPoints: message?.potentialSpentPoints ?? 0,
  };
}

// statsOf is the stats of a message; a character that came with none has the stats of nothing.
function statsOf(message: CharacterStatsMessage | undefined): CharacterStats {
  return {
    maxHealth: message?.maxHealth ?? 0,
    maxEnergy: message?.maxEnergy ?? 0,
    physicalAttack: message?.physicalAttack ?? 0,
    magicAttack: message?.magicAttack ?? 0,
    physicalDefense: message?.physicalDefense ?? 0,
    magicDefense: message?.magicDefense ?? 0,
    criticalRateBasisPoints: message?.criticalRateBasisPoints ?? 0,
    criticalDamageBasisPoints: message?.criticalDamageBasisPoints ?? 0,
    accuracy: message?.accuracy ?? 0,
    dodge: message?.dodge ?? 0,
    walkSpeedPerSecond: message?.walkSpeedPerSecond ?? 0,
    sightUnits: message?.sightUnits ?? 0,
    radius: message?.radius ?? 0,
    enlightenment: message?.enlightenment ?? 0,
    luck: message?.luck ?? 0,
    runSpeedBonusPerSecond: message?.runSpeedBonusPerSecond ?? 0,
    maxStamina: message?.maxStamina ?? 0,
    visibility: message?.visibility ?? 0,
  };
}

// entityOf is the entity of a message, or none for one of a kind that the client does not know.
function entityOf(message: EntityMessage, now: number): Entity | undefined {
  const entity: Entity = {
    id: message.entityId,
    x: message.pos?.x ?? 0,
    y: message.pos?.y ?? 0,
    radius: message.radius,
    facing: message.facing,
    dead: false,
  };
  if (message.kind === EntityKind.CHARACTER && message.detail.case === 'character') {
    const detail = message.detail.value;
    entity.character = {
      id: detail.characterId,
      name: detail.name,
      health: detail.health,
      energy: detail.energy,
      stamina: detail.stamina,
      running: detail.gait === Gait.RUN,
      stats: statsOf(detail.stats),
      progress: progressOf(undefined),
      species: detail.species,
      formId: detail.formId,
      groupId: detail.groupId,
      sharesSight: detail.sharesSight,
      skills: detail.skills.map(skillOf),
      weaponItemId: detail.weaponItemId,
      lookId: detail.lookId,
      majorRealm: detail.majorRealm,
    };
    entity.activities = detail.activities.map((activity) => activityOf(activity, now));
    return entity;
  }
  if (message.kind === EntityKind.RABBIT_CORPSE) {
    entity.corpse = { species: SPECIES_RABBIT };
    return entity;
  }
  if (message.kind === EntityKind.DEER_CORPSE) {
    entity.corpse = { species: SPECIES_DEER };
    return entity;
  }
  if (message.kind === EntityKind.STATIC && message.detail.case === 'static') {
    entity.static = staticOf(message.detail.value, message.detail.value.typeId);
    return entity;
  }
  if (message.kind === EntityKind.SKILL_ENTITY && message.detail.case === 'skillEntity') {
    entity.skillEntity = skillEntityOf(message.detail.value, now);
    return entity;
  }
  if (message.kind === EntityKind.ITEM && message.detail.case === 'item') {
    entity.item = { itemId: message.detail.value.itemId, count: message.detail.value.count };
    return entity;
  }
  return undefined;
}

// textValueOf is a value of a Text or of a property as the client holds it; a value of no kind is
// an empty word.
function textValueOf(value: ProtoTextValue | undefined): TextValue {
  const body = value?.value;
  switch (body?.case) {
    case 'raw':
      return { kind: 'raw', word: body.value };
    case 'quantity':
      return { kind: 'quantity', amount: Number(body.value.amount), unit: body.value.unit };
    case 'thing':
      return { kind: 'thing', thingKind: body.value.kind, name: body.value.name };
    case 'text':
      return { kind: 'text', text: textOf(body.value) };
    default:
      return { kind: 'raw', word: '' };
  }
}

// textOf is a Text as the client holds it.
function textOf(text: ProtoText): Text {
  return { key: text.key, params: text.params.map((param) => ({ name: param.name, value: textValueOf(param.value) })) };
}
