import { create, toBinary } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { ZoneGrid } from '../src/world/zoneGrid.js';
import { Collision } from '../src/world/collision.js';
import { Decoder } from '../src/game/decoder.js';
import { ZoneReady } from '../src/app/zoneReady.js';
import {
  EngineViewSchema,
  EntityDisappearedSchema,
  EntityMovedSchema,
  ServerMessageSchema,
  StaticChangedSchema,
  StaticDetailSchema,
  VecSchema,
  ZoneViewSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import { WorldModel } from '../src/world/model.js';
import { aStatic, CELL, character, event, ZONE, ZONELAYER, zoneLayerView } from './helpers.js';

const message = (body: ServerMessage['body']) => create(ServerMessageSchema, { body });

// a map of 40 by 20 cells with no wall, and a layer with a character and a tree of 2 by 2 cells at
// the cell (10, 6) (origin (160, 96))
function started() {
  const world = new WorldModel();
  const decoder = new Decoder(world, () => 1000, { failed: () => undefined }, CELL);
  decoder.state(
    ZONE, 1n, 5n,
    toBinary(EngineViewSchema, create(EngineViewSchema, {
      body: {
        case: 'zone',
        value: create(ZoneViewSchema, {
          widthCells: 40, heightCells: 20, tickPeriodMs: 50, walls: new Uint8Array(100),
        }),
      },
    })),
  );
  decoder.state(
    ZONELAYER, 1n, 5n,
    zoneLayerView(7n, 11n, [character(11n, 7n, 'An', 96, 160), aStatic(20n, 160, 96)]),
  );
  return { world, decoder };
}

describe('static entities', () => {
  it('are told with their origin, their size, their scale and the cells that they block', () => {
    const { world } = started();

    const tree = world.zoneLayerOfSelf()?.entities.get(20n);
    expect(tree?.static).toEqual({
      typeId: 4, widthCells: 2, heightCells: 2, scale: 1.25, collision: [0, 0, 1, 0, 0, 1, 1, 1],
    });
    expect([tree?.x, tree?.y]).toEqual([160, 96]);
  });

  it('block the cells of their collision in the zone, counted from the cell of the origin', () => {
    const { world } = started();
    const zone = world.zoneOfSelf();

    expect([zone?.isWall(10, 6), zone?.isWall(11, 7)]).toEqual([true, true]);
    expect([zone?.isWall(9, 6), zone?.isWall(12, 7), zone?.isWall(10, 8)]).toEqual([false, false, false]);
    expect(zone?.isGroundWall(10, 6)).toBe(false);
  });

  it('stop a body that walks, and a body is free again where one is gone', () => {
    const { world, decoder } = started();
    const zone = world.zoneOfSelf();
    if (zone === undefined) throw new Error('no zone');
    const body = { x: 9 * CELL + 8, y: 6 * CELL + 8 };

    // the body reaches 4 units: at the middle of the cell before the tree, 8 units on, it touches it
    const near = { x: body.x + 2, y: body.y };
    const into = { x: body.x + 8, y: body.y };
    expect(new Collision(zone).go(body, near, 4).moved).toBe(true);
    expect(new Collision(zone).go(near, into, 4).moved).toBe(false);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 20n }) })),
    ]);
    expect(zone.isWall(10, 6)).toBe(false);
    expect(new Collision(zone).go(near, into, 4).moved).toBe(true);
  });

  it('follow the cells that they block when they are moved or given another collision', () => {
    const { world, decoder } = started();
    const zone = world.zoneOfSelf();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({
        case: 'entityMoved',
        value: create(EntityMovedSchema, {
          entityId: 20n, from: create(VecSchema, { x: 160, y: 96 }), path: [create(VecSchema, { x: 320, y: 96 })],
        }),
      })),
    ]);
    expect([zone?.isWall(10, 6), zone?.isWall(20, 6)]).toEqual([false, true]);

    decoder.events(ZONELAYER, 7n, [
      event(1, message({
        case: 'staticChanged',
        value: create(StaticChangedSchema, {
          entityId: 20n,
          static: create(StaticDetailSchema, { widthCells: 2, heightCells: 2, collision: [1, 1] }),
        }),
      })),
    ]);
    expect([zone?.isWall(20, 6), zone?.isWall(21, 7)]).toEqual([false, true]);
    expect(world.zoneLayerOfSelf()?.entities.get(20n)?.static?.typeId).toBe(4);
  });

  it('make the grid of the way finder again, and have it prepared again, when they change', () => {
    const { world, decoder } = started();
    const zone = world.zoneOfSelf();
    if (zone === undefined) throw new Error('no zone');
    const ready = new ZoneReady();
    const before = ZoneGrid.of(zone);

    expect(before.fits(10, 6, 8)).toBe(false); // the place is in the tree
    expect(ready.prepare(world)).toBe(true);
    expect(ready.prepare(world)).toBe(false);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 20n }) })),
    ]);
    const after = ZoneGrid.of(zone);

    expect(after).not.toBe(before);
    expect(after.fits(10, 6, 8)).toBe(true);
    expect(ready.prepare(world)).toBe(true);
  });

  it('are the walls of the zone of the player and not of another zonelayer', () => {
    const { world, decoder } = started();
    const other = engineAt(2n);
    decoder.state(other, 1n, 5n, zoneLayerView(0n, 0n, [aStatic(30n, 400, 200)]));

    expect(world.zoneOfSelf()?.isWall(25, 12)).toBe(false);
  });
});

// engineAt is another zonelayer engine, of the same zone.
function engineAt(local: bigint): bigint {
  return ZONELAYER + local;
}
