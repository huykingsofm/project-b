import { readFileSync } from 'node:fs';
import path from 'node:path';
import { create, toBinary } from '@bufbuild/protobuf';
import {
  EngineViewSchema,
  EntityKind,
  EntitySchema,
  CharacterDetailSchema,
  CharacterStatsSchema,
  SkillDetailSchema,
  StaticDetailSchema,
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
import type { Collision } from '../src/world/collision.js';
import { newWalk, stepWalk, walkDone } from '../src/world/walk.js';
import { ZoneModel } from '../src/world/model.js';

// The sizes that the tests make their worlds with: a cell is 16 units, as a server tells in Welcome,
// and the tests lay a map out in blocks of 4 by 4 cells.
export const BLOCK = 64;
export const CELL = 16;
export const CELLS_PER_BLOCK = BLOCK / CELL;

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

// character is a person that owns the normal attack, which reaches 64 units and deals the whole attack.
export function character(entityId: bigint, characterId: bigint, name: string, x: number, y: number): EntityMessage {
  return create(EntitySchema, {
    entityId,
    kind: EntityKind.CHARACTER,
    pos: create(VecSchema, { x, y }),
    radius: 12,
    detail: { case: 'character', value: create(CharacterDetailSchema, { characterId, name, health: 100, stats: create(CharacterStatsSchema, { maxHealth: 100, speedPerSecond: 60, physicalAttack: 17, physicalDefense: 4, sightUnits: 640, radius: 12 }), groupId: 9n, sharesSight: true, skills: [create(SkillDetailSchema, { skillId: 1, rangeUnits: 64, cooldownMilliseconds: 800 })] }) },
  });
}

// aStatic is a static entity of 2 by 2 cells that blocks all of them, with its origin at (x, y) units.
export function aStatic(entityId: bigint, x: number, y: number): EntityMessage {
  return create(EntitySchema, {
    entityId,
    kind: EntityKind.STATIC,
    pos: create(VecSchema, { x, y }),
    detail: {
      case: 'static',
      value: create(StaticDetailSchema, {
        typeId: 4, widthCells: 2, heightCells: 2, scalePermille: 1250, collision: [0, 0, 1, 0, 0, 1, 1, 1],
      }),
    },
  });
}

export function zoneLayerView(
  viewerCharacterId: bigint, viewerEntityId: bigint, entities: EntityMessage[], viewerSightUnits = 0,
): Uint8Array {
  return toBinary(
    EngineViewSchema,
    create(EngineViewSchema, {
      body: {
        case: 'zonelayer',
        value: create(ZoneLayerViewSchema, {
          zoneId: ZONE, viewerCharacterId, viewerEntityId, entities, viewerSightUnits,
        }),
      },
    }),
  );
}

// zoneOf is a zone of width by height tiles with walls at the tiles given.
export function zoneOf(width: number, height: number, walls: Array<[number, number]>): ZoneModel {
  const zone = new ZoneModel();
  zone.cellUnit = CELL;
  zone.widthCells = width * CELLS_PER_BLOCK;
  zone.heightCells = height * CELLS_PER_BLOCK;
  zone.walls = new Uint8Array(Math.ceil((zone.widthCells * zone.heightCells) / 8));
  for (const [x, y] of walls) {
    for (let cy = 0; cy < CELLS_PER_BLOCK; cy++) {
      for (let cx = 0; cx < CELLS_PER_BLOCK; cx++) {
        const index = (y * CELLS_PER_BLOCK + cy) * zone.widthCells + x * CELLS_PER_BLOCK + cx;
        zone.walls[index >> 3] = (zone.walls[index >> 3] ?? 0) | (1 << (index & 7));
      }
    }
  }
  return zone;
}

// villageZone is the map of the big test world, 400 by 400 cells, as the world file of the server gives it.
export function villageZone(): ZoneModel {
  const root = path.resolve(import.meta.dirname, '../..');
  const rows: string[] = JSON.parse(readFileSync(path.join(root, 'test', 'configs', 'maps', 'big.json'), 'utf8')).wallRows;
  const zone = new ZoneModel();
  zone.cellUnit = CELL;
  zone.widthCells = 400;
  zone.heightCells = 400;
  zone.walls = new Uint8Array((400 * 400 + 7) >> 3);
  rows.forEach((row, y) => {
    for (let x = 0; x < row.length; x++) {
      if (row[x] === '#') {
        const i = y * 400 + x;
        zone.walls[i >> 3] = (zone.walls[i >> 3] ?? 0) | (1 << (i & 7));
      }
    }
  });
  return zone;
}

// walk is what the server does with the points of a move: from the position the character has
// when the command reaches it, ticks of `speed` units along the points, and it ends at the last
// point or where a step is blocked.
export function walk(
  collision: Collision,
  start: { x: number; y: number },
  points: Array<{ x: number; y: number }>,
  speed = 3,
  radius = 12,
): { at: { x: number; y: number }; blocked: boolean } {
  const last = points[points.length - 1] ?? start;
  let state = newWalk(points);
  let at = start;
  for (;;) {
    const step = stepWalk(collision, state, at, speed, radius);
    state = step.walk;
    at = step.path[step.path.length - 1] ?? at;
    if (walkDone(state) || step.path.length === 0) {
      return { at, blocked: at.x !== last.x || at.y !== last.y };
    }
  }
}

// random is a generator of numbers in [0, 1) from a seed: the same seed gives the same numbers.
export function random(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
