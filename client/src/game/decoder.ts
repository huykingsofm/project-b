import { fromBinary } from '@bufbuild/protobuf';
import {
  ChatScope,
  EngineViewSchema,
  type EngineView,
  EntityKind,
  ServerMessageSchema,
  type Entity as EntityMessage,
  type StaticDetail as StaticDetailMessage,
  type ServerMessage,
} from '../proto/game/v1/game_pb.js';
import type { Event } from '../proto/transport/v1/transport_pb.js';
import type { SyncFailure, SyncSink } from '../sync/engineSync.js';
import { engineType, StateType } from '../world/engineId.js';
import { Occupancy } from '../world/occupancy.js';
import {
  ZoneLayerModel,
  ZoneModel,
  type Entity,
  type StaticDetail,
  type WorldModel,
} from '../world/model.js';

// What the decoder tells whoever runs the client, besides changing the model.
export interface DecoderEvents {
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
};

const ZONE_LAYER_EVENTS: { [K in Body['case'] & string]?: ZoneLayerEvent<Value<K, Body>> } = {
  entityAppeared: ({ layer, world }, value) => {
    const incoming = value.entity === undefined ? undefined : entityOf(value.entity);
    if (incoming === undefined) return;
    // an entity that the client knows is told again when it comes into another cell: what the
    // client keeps of it for the screen stays
    const entity = mergeEntity(layer.entities.get(incoming.id) ?? layer.gone.get(incoming.id), incoming);
    layer.gone.delete(entity.id);
    layer.entities.set(entity.id, entity);
    if (entity.static !== undefined) refreshOccupancy(world, layer);
  },
  sightChanged: ({ layer }, value) => {
    layer.sight = value.sightUnits;
  },
  entityDisappeared: ({ layer, world }, value) => {
    const gone = layer.entities.get(value.entityId);
    layer.entities.delete(value.entityId);
    if (gone !== undefined) layer.gone.set(gone.id, gone);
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
    };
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
    layer.resolved.push({ seq: value.seq, tick });
    layer.resolvedCount++;
    if (layer.resolved.length > RESOLVED_KEPT) layer.resolved.shift();
  },
  attackStarted: ({ layer, now }, value) => {
    const attacker = layer.entities.get(value.attackerEntityId);
    if (attacker === undefined) return;
    attacker.facing = value.facing;
    if (attacker.id === layer.viewerEntityId) {
      // the client of the attacker played the swing when it sent the attack
      layer.ownAttack = {
        count: (layer.ownAttack?.count ?? 0) + 1,
        at: now,
        hit: value.hit,
        cooldown: value.cooldown,
      };
    } else {
      attacker.swungAt = now;
    }
    const target = layer.entities.get(value.targetEntityId);
    if (value.hit && target !== undefined) target.struckAt = now;
  },
  healthChanged: ({ layer, now }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity?.character === undefined) return;
    entity.character.health = value.health;
    entity.hit = { at: now, change: value.change };
  },
  entityDied: ({ layer }, value) => {
    const entity = layer.entities.get(value.entityId);
    if (entity !== undefined) entity.dead = true;
  },
  chatMessage: ({ world, now }, value) => {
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
  ) {}

  state(engine: bigint, _generation: bigint, tick: bigint, bytes: Uint8Array): void {
    const view = fromBinary(EngineViewSchema, bytes);
    // the items of the character are not shown yet
    const body = view.body;
    if (body.case === undefined) return;
    (STATE_READERS[body.case] as StateReader<typeof body.value> | undefined)?.(this, engine, body.value, tick);
  }

  // takeZoneLayer makes the model of a zonelayer from its state. A zonelayer that the client already
  // follows keeps what the client has made of it (the tick, the trail of its own character, the
  // commands that were resolved) and the entities that are in the state: the state replaces the
  // entities, and an entity that is not in it is gone from the sight of the client. A state is
  // asked for again whenever what the client subscribes to changes, which happens while the
  // character walks.
  takeZoneLayer(engine: bigint, state: ZoneLayerView, tick: bigint): void {
    const previous = this.world.zoneLayers.get(engine);
    const layer = previous ?? new ZoneLayerModel();
    const known = layer.entities;
    layer.zoneId = state.zoneId;
    layer.viewerCharacterId = state.viewerCharacterId;
    layer.viewerEntityId = state.viewerEntityId;
    layer.sight = state.viewerSightUnits;
    layer.entities = new Map();
    layer.gone.clear();
    for (const message of state.entities) {
      const incoming = entityOf(message);
      if (incoming !== undefined) layer.entities.set(incoming.id, mergeEntity(known.get(incoming.id), incoming));
    }
    this.world.zoneLayers.set(engine, layer);
    if (previous !== undefined) rememberStateStep(layer, tick);
    // what the static entities block is made again, and what is made from it (the grid of the way
    // finder, the sprites of the ground), only when it is not what it was: a state is given again
    // whenever the subscription of the client moves, and the static entities do not
    const zone = this.world.zones.get(layer.zoneId);
    if (zone?.occupancy === undefined || staticsSignature(known) !== staticsSignature(layer.entities)) {
      refreshOccupancy(this.world, layer);
    }
  }

  // takeZone makes the model of a zone from its state.
  takeZone(engine: bigint, state: ZoneView): void {
    const zone = new ZoneModel();
    zone.tickMs = state.tickPeriodMs;
    zone.widthCells = state.widthCells;
    zone.heightCells = state.heightCells;
    zone.cellUnit = this.cellUnit;
    zone.walls = state.walls;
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

  events(engine: bigint, tick: bigint, events: readonly Event[]): void {
    const type = engineType(engine);
    const layer = type === StateType.ZoneLayer ? this.world.zoneLayers.get(engine) : undefined;
    if (layer !== undefined && Number(tick) > layer.tick) {
      layer.gone.clear();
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
      this.world.chat.push({
        scope: 'zone',
        fromName: this.world.nameOf(message.body.value.fromCharacterId),
        text: message.body.value.text,
        receivedAt: this.now(),
      });
    }
  }

  private worldEvent(message: ServerMessage): void {
    // the items and the private messages are not shown yet; PlayerJoined is the answer to EnterWorld,
    // and the character of the player is read from the state of its zonelayer
    void message;
  }
}

function scopeOf(scope: ChatScope): 'zonelayer' | 'zone' {
  return scope === ChatScope.ZONE ? 'zone' : 'zonelayer';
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

// rememberStateStep puts where the player's character is, in a state of tick `tick`, in the trail of
// what the server told of it. The events that the state holds are not given (they came before it),
// so without this the trail would have a hole where the state was asked for.
function rememberStateStep(layer: ZoneLayerModel, tick: bigint): void {
  const self = layer.entities.get(layer.viewerEntityId);
  const last = layer.trail[layer.trail.length - 1];
  if (self === undefined || (last !== undefined && last.tick >= Number(tick))) return;
  layer.trail.push({ tick: Number(tick), x: self.x, y: self.y, fromX: last?.x ?? self.x, fromY: last?.y ?? self.y });
  if (layer.trail.length > TRAIL_KEPT) layer.trail.shift();
}

// staticsSignature is a number that tells the static entities of a set of entities, with where they
// stand and what they block, from any others: two sets with the same signature have the same ones.
function staticsSignature(entities: ReadonlyMap<bigint, Entity>): string {
  let low = 0x811c9dc5;
  let high = 0x01000193;
  let count = 0;
  const mix = (n: number): void => {
    low = Math.imul(low ^ n, 0x01000193) >>> 0;
    high = Math.imul(high + (n | 0), 0x85ebca6b) >>> 0;
  };
  for (const entity of entities.values()) {
    const detail = entity.static;
    if (detail === undefined) continue;
    count++;
    mix(Number(entity.id & 0xffffffffn));
    mix(entity.x);
    mix(entity.y);
    mix(detail.typeId);
    mix(detail.widthCells);
    mix(detail.heightCells);
    mix(Math.round(detail.scale * 1000));
    mix(detail.collision.length);
    for (const n of detail.collision) mix(n);
  }
  return `${count}:${low}:${high}`;
}

// mergeEntity is the entity as the server tells it now, with what the client made of the one it
// knew: how it moved, when it attacked and was struck, and the effect of the last damage. A motion
// that does not end where the server says the entity is is dropped.
function mergeEntity(known: Entity | undefined, incoming: Entity): Entity {
  if (known === undefined) return incoming;
  const merged: Entity = { ...incoming, dead: known.dead };
  const end = known.motion?.points[known.motion.points.length - 1];
  if (known.motion !== undefined && end !== undefined && end.x === incoming.x && end.y === incoming.y) {
    merged.motion = known.motion;
  }
  if (known.swungAt !== undefined) merged.swungAt = known.swungAt;
  if (known.struckAt !== undefined) merged.struckAt = known.struckAt;
  if (known.hit !== undefined) merged.hit = known.hit;
  return merged;
}

// entityOf is the entity of a message, or none for one of a kind that the client does not know.
function entityOf(message: EntityMessage): Entity | undefined {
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
      maxHealth: detail.maxHealth,
      speed: detail.speed,
    };
    return entity;
  }
  if (message.kind === EntityKind.STATIC && message.detail.case === 'static') {
    entity.static = staticOf(message.detail.value, message.detail.value.typeId);
    return entity;
  }
  if (message.kind === EntityKind.ITEM && message.detail.case === 'item') {
    entity.item = { itemId: message.detail.value.itemId, count: message.detail.value.count };
    return entity;
  }
  return undefined;
}
