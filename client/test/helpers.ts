import { create, toBinary } from '@bufbuild/protobuf';
import {
  EngineViewSchema,
  EntityKind,
  EntitySchema,
  CharacterDetailSchema,
  ServerMessageSchema,
  VecSchema,
  ZoneLayerViewSchema,
  type Entity as EntityMessage,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import {
  EventBatchSchema,
  EventSchema,
  StateRefusalSchema,
  StateResponseSchema,
  SubscribedSchema,
  type Event,
  type EventBatch,
  type StateRefusal,
  type StateResponse,
  type Subscribed,
} from '../src/proto/transport/v1/transport_pb.js';
import { StateType } from '../src/world/engineId.js';
import { CELL, pointAlong, type Collision } from '../src/world/collision.js';
import { CELLS_PER_TILE, ZoneModel } from '../src/world/model.js';

// engineOf is the ID of an engine of the type with the number.
export function engineOf(type: number, local: bigint): bigint {
  return (BigInt(type) << 56n) | local;
}

export const ZONELAYER = engineOf(StateType.ZoneLayer, 1n);
export const ZONE = engineOf(StateType.Zone, 1n);
export const WORLD = engineOf(StateType.World, 1n);

export function subscribed(engine: bigint, generation: bigint): Subscribed {
  return create(SubscribedSchema, { engineId: engine, generation });
}

export function event(number: number, message: ServerMessage): Event {
  return create(EventSchema, { number, message: toBinary(ServerMessageSchema, message) });
}

export function batch(engine: bigint, tick: bigint, generation: bigint, events: Event[] = []): EventBatch {
  return create(EventBatchSchema, { engineId: engine, tick, generation, events });
}

export function stateResponse(engine: bigint, generation: bigint, tick: bigint, view: Uint8Array = new Uint8Array()): StateResponse {
  return create(StateResponseSchema, { engineId: engine, generation, tick, view });
}

export function stateRefusal(engine: bigint, generation: bigint, reason: number): StateRefusal {
  return create(StateRefusalSchema, { engineId: engine, generation, reason });
}

export function character(entityId: bigint, characterId: bigint, name: string, x: number, y: number): EntityMessage {
  return create(EntitySchema, {
    entityId,
    kind: EntityKind.CHARACTER,
    pos: create(VecSchema, { x, y }),
    radius: 12,
    detail: { case: 'character', value: create(CharacterDetailSchema, { characterId, name, health: 100, maxHealth: 100 }) },
  });
}

export function zoneLayerView(viewerCharacterId: bigint, viewerEntityId: bigint, entities: EntityMessage[]): Uint8Array {
  return toBinary(
    EngineViewSchema,
    create(EngineViewSchema, {
      body: {
        case: 'zonelayer',
        value: create(ZoneLayerViewSchema, { zoneId: ZONE, viewerCharacterId, viewerEntityId, entities }),
      },
    }),
  );
}

// zoneOf is a zone of width by height tiles with walls at the tiles given.
export function zoneOf(width: number, height: number, walls: Array<[number, number]>): ZoneModel {
  const zone = new ZoneModel();
  zone.widthTiles = width;
  zone.heightTiles = height;
  zone.widthCells = width * CELLS_PER_TILE;
  zone.heightCells = height * CELLS_PER_TILE;
  zone.walls = new Uint8Array(Math.ceil((zone.widthCells * zone.heightCells) / 8));
  for (const [x, y] of walls) {
    for (let cy = 0; cy < CELLS_PER_TILE; cy++) {
      for (let cx = 0; cx < CELLS_PER_TILE; cx++) {
        const index = (y * CELLS_PER_TILE + cy) * zone.widthCells + x * CELLS_PER_TILE + cx;
        zone.walls[index >> 3] = (zone.walls[index >> 3] ?? 0) | (1 << (index & 7));
      }
    }
  }
  return zone;
}

// walk is what the server does with the points of a move: from the position the character has
// when the command reaches it, a stretch to each point along the line from where the stretch began,
// `speed` units farther each tick, and it ends at the last point or where a step is blocked.
export function walk(
  collision: Collision,
  start: { x: number; y: number },
  points: Array<{ x: number; y: number }>,
  speed = 3,
  radius = 12,
): { at: { x: number; y: number }; blocked: boolean } {
  let at = start;
  for (const point of points) {
    const began = at;
    let traveled = 0;
    while (at.x !== point.x || at.y !== point.y) {
      traveled += Math.min(speed, CELL - 1);
      const went = collision.go(at, pointAlong(began, point, traveled), radius);
      if (!went.moved) return { at, blocked: true };
      at = went.at;
    }
  }
  return { at, blocked: false };
}
