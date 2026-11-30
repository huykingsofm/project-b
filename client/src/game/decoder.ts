import { fromBinary } from '@bufbuild/protobuf';
import {
  ChatScope,
  EngineViewSchema,
  EntityKind,
  ServerMessageSchema,
  type Entity as EntityMessage,
  type ServerMessage,
} from '../proto/game/v1/game_pb.js';
import type { Event } from '../proto/transport/v1/transport_pb.js';
import type { SyncFailure, SyncSink } from '../sync/engineSync.js';
import { engineType, StateType } from '../world/engineId.js';
import { ZoneLayerModel, ZoneModel, type Entity, type WorldModel } from '../world/model.js';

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

export class Decoder implements SyncSink {
  constructor(
    private readonly world: WorldModel,
    private readonly now: () => number,
    private readonly events_: DecoderEvents,
    // cellUnit is how many units a cell of the walls is, which the server tells in Welcome
    private readonly cellUnit: number,
  ) {}

  state(engine: bigint, _generation: bigint, _tick: bigint, bytes: Uint8Array): void {
    const view = fromBinary(EngineViewSchema, bytes);
    switch (view.body.case) {
      case 'zonelayer': {
        const layer = new ZoneLayerModel();
        layer.zoneId = view.body.value.zoneId;
        layer.viewerCharacterId = view.body.value.viewerCharacterId;
        layer.viewerEntityId = view.body.value.viewerEntityId;
        for (const message of view.body.value.entities) {
          const entity = entityOf(message);
          if (entity !== undefined) layer.entities.set(entity.id, entity);
        }
        this.world.zoneLayers.set(engine, layer);
        return;
      }
      case 'zone': {
        const zone = new ZoneModel();
        zone.widthTiles = view.body.value.widthTiles;
        zone.heightTiles = view.body.value.heightTiles;
        zone.widthCells = view.body.value.widthCells;
        zone.heightCells = view.body.value.heightCells;
        zone.cellUnit = this.cellUnit;
        zone.walls = view.body.value.walls;
        zone.exits = view.body.value.exits.map((exit) => ({
          entityId: exit.entityId,
          minX: exit.area?.min?.x ?? 0,
          minY: exit.area?.min?.y ?? 0,
          maxX: exit.area?.max?.x ?? 0,
          maxY: exit.area?.max?.y ?? 0,
          toZoneId: exit.toZoneId,
        }));
        this.world.zones.set(engine, zone);
        return;
      }
      default:
        return; // the items of the character are not shown yet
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
    if (layer === undefined) return;
    switch (message.body.case) {
      case 'entityAppeared': {
        const entity = message.body.value.entity === undefined ? undefined : entityOf(message.body.value.entity);
        if (entity !== undefined) layer.entities.set(entity.id, entity);
        return;
      }
      case 'entityDisappeared':
        layer.entities.delete(message.body.value.entityId);
        return;
      case 'entityMoved': {
        const entity = layer.entities.get(message.body.value.entityId);
        const from = message.body.value.from;
        const path = message.body.value.path;
        const to = path[path.length - 1];
        if (entity === undefined || from === undefined || to === undefined) return;
        entity.motion = {
          points: [{ x: from.x, y: from.y }, ...path.map((p) => ({ x: p.x, y: p.y }))],
          startedAt: this.now(),
        };
        entity.x = to.x;
        entity.y = to.y;
        if (entity.id === layer.viewerEntityId) {
          layer.trail.push({ tick, x: to.x, y: to.y, fromX: from.x, fromY: from.y });
          if (layer.trail.length > TRAIL_KEPT) layer.trail.shift();
        }
        entity.facing = message.body.value.facing;
        return;
      }
      case 'commandResolved': {
        layer.resolved.push({ seq: message.body.value.seq, tick });
        layer.resolvedCount++;
        if (layer.resolved.length > RESOLVED_KEPT) layer.resolved.shift();
        return;
      }
      case 'attackStarted': {
        const attacker = layer.entities.get(message.body.value.attackerEntityId);
        if (attacker === undefined) return;
        attacker.facing = message.body.value.facing;
        const now = this.now();
        if (attacker.id === layer.viewerEntityId) {
          // the client of the attacker played the swing when it sent the attack
          layer.ownAttack = {
            count: (layer.ownAttack?.count ?? 0) + 1,
            at: now,
            hit: message.body.value.hit,
            cooldown: message.body.value.cooldown,
          };
        } else {
          attacker.swungAt = now;
        }
        const target = layer.entities.get(message.body.value.targetEntityId);
        if (message.body.value.hit && target !== undefined) target.struckAt = now;
        return;
      }
      case 'healthChanged': {
        const entity = layer.entities.get(message.body.value.entityId);
        if (entity?.character === undefined) return;
        entity.character.health = message.body.value.health;
        entity.hit = { at: this.now(), change: message.body.value.change };
        return;
      }
      case 'entityDied': {
        const entity = layer.entities.get(message.body.value.entityId);
        if (entity !== undefined) entity.dead = true;
        return;
      }
      case 'chatMessage':
        this.world.chat.push({
          scope: scopeOf(message.body.value.scope),
          fromName: this.world.nameOf(message.body.value.fromCharacterId),
          text: message.body.value.text,
          receivedAt: this.now(),
        });
        return;
      default:
        return;
    }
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
    entity.character = { id: detail.characterId, name: detail.name, health: detail.health, maxHealth: detail.maxHealth };
    return entity;
  }
  if (message.kind === EntityKind.ITEM && message.detail.case === 'item') {
    entity.item = { itemId: message.detail.value.itemId, count: message.detail.value.count };
    return entity;
  }
  return undefined;
}
