import { create } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Decoder } from '../src/game/decoder.js';
import {
  EntityAppearedSchema,
  EntityDisappearedSchema,
  EntityMovedSchema,
  ServerMessageSchema,
  SightChangedSchema,
  VecSchema,
  ZoneViewSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import { ZOOM_MAX, ZOOM_MIN, leastZoomFor, zoomedBy } from '../src/render/zoom.js';
import { WorldModel } from '../src/world/model.js';
import { CELL, ZONE, aStatic, character, event, ZONELAYER, zoneLayerView } from './helpers.js';

const message = (body: ServerMessage['body']) => create(ServerMessageSchema, { body });
const at = (x: number, y: number) => create(VecSchema, { x, y });

function started(viewerSight = 1024) {
  const world = new WorldModel();
  let clock = 1000;
  const failures: string[] = [];
  const decoder = new Decoder(world, () => clock, { failed: (_e, f) => failures.push(f) }, CELL);
  const view = (...entities: ReturnType<typeof character>[]) =>
    zoneLayerView(7n, 11n, [character(11n, 7n, 'An', 1500, 2500), ...entities], viewerSight);
  decoder.state(ZONELAYER, 1n, 5n, view(character(12n, 8n, 'Binh', 3500, 2500)));
  return { world, decoder, failures, view, tick: (ms: number) => (clock += ms) };
}

const layerOf = (world: WorldModel) => world.zoneLayers.get(ZONELAYER);

function zoneView() {
  return create(ZoneViewSchema, { widthCells: 100, heightCells: 100, tickPeriodMs: 50 });
}

describe('what the client holds when its sight is what the server tells', () => {
  it('knows how far the character sees from the state, and from the event that changes it', () => {
    const { world, decoder } = started(1024);
    expect(layerOf(world)?.sight).toBe(1024);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'sightChanged', value: create(SightChangedSchema, { sightUnits: 2000 }) })),
    ]);
    expect(layerOf(world)?.sight).toBe(2000);
  });

  it('keeps what it made of the zonelayer when it is given a state again, and the entities of the state replace the old', () => {
    const { world, decoder, view } = started();
    const layer = layerOf(world);
    layer!.tick = 9;
    layer!.tickAt = 1234;
    layer!.trail.push({ tick: 8, x: 1500, y: 2500, fromX: 1490, fromY: 2500 });
    layer!.resolved.push({ seq: 3, tick: 8 });
    layer!.resolvedCount = 1;
    layer!.ownAttack = { count: 2, at: 900, hit: true, cooldown: true };

    // a new state: Binh is out of sight, Cuong came into it
    decoder.state(ZONELAYER, 2n, 10n, view(character(13n, 9n, 'Cuong', 2000, 2500)));

    expect(layerOf(world)).toBe(layer);
    expect(layer?.tick).toBe(9);
    expect(layer?.tickAt).toBe(1234);
    // the trail has the step that the state gives: where the character is at the tick of the state
    expect(layer?.trail).toEqual([
      { tick: 8, x: 1500, y: 2500, fromX: 1490, fromY: 2500 },
      { tick: 10, x: 1500, y: 2500, fromX: 1500, fromY: 2500 },
    ]);
    expect(layer?.resolvedCount).toBe(1);
    expect(layer?.ownAttack?.count).toBe(2);
    expect([...layer!.entities.keys()].sort()).toEqual([11n, 13n]);
  });

  it('keeps how an entity moved and attacked when the state tells it again where it is', () => {
    const { world, decoder, view, tick } = started();
    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityMoved', value: create(EntityMovedSchema, { entityId: 12n, from: at(3500, 2500), path: [at(3510, 2500)] }) })),
    ]);
    const binh = layerOf(world)!.entities.get(12n)!;
    binh.swungAt = 1111;
    tick(5);

    // the state says Binh is where the last move ended: the motion goes on
    decoder.state(ZONELAYER, 2n, 7n, view(character(12n, 8n, 'Binh', 3510, 2500)));
    const again = layerOf(world)!.entities.get(12n)!;
    expect(again.swungAt).toBe(1111);
    expect(again.motion?.points).toEqual([{ x: 3500, y: 2500 }, { x: 3510, y: 2500 }]);

    // the state says Binh is somewhere else: there is no motion to go on with
    decoder.state(ZONELAYER, 3n, 8n, view(character(12n, 8n, 'Binh', 3000, 2500)));
    expect(layerOf(world)!.entities.get(12n)?.motion).toBeUndefined();
    expect(layerOf(world)!.entities.get(12n)?.x).toBe(3000);
  });

  it('keeps the motion of an entity that leaves a cell and comes into the next in the same tick', () => {
    const { world, decoder } = started();
    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityMoved', value: create(EntityMovedSchema, { entityId: 12n, from: at(3500, 2500), path: [at(3510, 2500)] }) })),
      event(1, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 12n }) })),
      event(2, message({
        case: 'entityAppeared',
        value: create(EntityAppearedSchema, { entity: character(12n, 8n, 'Binh', 3510, 2500) }),
      })),
    ]);

    const binh = layerOf(world)!.entities.get(12n);
    expect(binh?.x).toBe(3510);
    expect(binh?.motion?.points).toEqual([{ x: 3500, y: 2500 }, { x: 3510, y: 2500 }]);
  });

  it('does not give back an entity that left in an earlier tick as it was', () => {
    const { world, decoder } = started();
    layerOf(world)!.entities.get(12n)!.swungAt = 777;
    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 12n }) })),
    ]);
    expect(layerOf(world)!.entities.has(12n)).toBe(false);

    decoder.events(ZONELAYER, 7n, [
      event(0, message({
        case: 'entityAppeared',
        value: create(EntityAppearedSchema, { entity: character(12n, 8n, 'Binh', 3510, 2500) }),
      })),
    ]);
    expect(layerOf(world)!.entities.get(12n)?.swungAt).toBeUndefined();
  });

  it('keeps what it made of an entity that is told again while it stays', () => {
    const { world, decoder, tick } = started();
    layerOf(world)!.entities.get(12n)!.struckAt = 1005;
    tick(10);
    decoder.events(ZONELAYER, 6n, [
      event(0, message({
        case: 'entityAppeared',
        value: create(EntityAppearedSchema, { entity: character(12n, 8n, 'Binh', 3500, 2500) }),
      })),
    ]);
    expect(layerOf(world)!.entities.get(12n)?.struckAt).toBe(1005);
  });

  it('does not make again what the static entities block when a state tells the same ones', () => {
    const world = new WorldModel();
    const decoder = new Decoder(world, () => 0, { failed: () => undefined }, CELL);
    const view = (...extra: ReturnType<typeof aStatic>[]) =>
      zoneLayerView(7n, 11n, [character(11n, 7n, 'An', 1500, 2500), aStatic(50n, 800, 800), ...extra], 1024);
    decoder.takeZone(ZONE, zoneView());
    decoder.state(ZONELAYER, 1n, 5n, view());
    const layer = world.zoneLayers.get(ZONELAYER)!;
    const occupancy = world.zones.get(ZONE)!.occupancy;
    const version = layer.staticsVersion;
    expect(occupancy).toBeDefined();

    decoder.state(ZONELAYER, 2n, 6n, view());
    expect(world.zones.get(ZONE)!.occupancy).toBe(occupancy);
    expect(layer.staticsVersion).toBe(version);

    // a static entity more, or one that moved, is another thing that blocks
    decoder.state(ZONELAYER, 3n, 7n, view(aStatic(51n, 1200, 800)));
    expect(world.zones.get(ZONE)!.occupancy).not.toBe(occupancy);
    expect(layer.staticsVersion).toBe(version + 1);
  });

  it('builds what the static entities block again when a state or an event changes them', () => {
    const { world, decoder, view } = started();
    decoder.state(ZONELAYER, 2n, 7n, view(character(12n, 8n, 'Binh', 3500, 2500)));
    const before = layerOf(world)!.staticsVersion;
    decoder.events(ZONELAYER, 8n, [
      event(0, message({
        case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: aStatic(50n, 800, 800) }),
      })),
    ]);
    expect(layerOf(world)!.staticsVersion).toBe(before + 1);
    decoder.state(ZONELAYER, 3n, 9n, view());
    expect(layerOf(world)!.entities.has(50n)).toBe(false);
  });
});

describe('the zoom that the sight allows', () => {
  it('limits nothing for a character that has no sight told', () => {
    expect(leastZoomFor(0, 1920, 1080)).toBe(ZOOM_MIN);
    expect(zoomedBy(1, 0.001)).toBe(ZOOM_MIN);
  });

  it('does not let the screen show more than half of the sight on each side', () => {
    // a screen of 1920 pixels shows 960 units each way of the middle at the zoom 1
    expect(leastZoomFor(1024, 1920, 1080)).toBeCloseTo(0.9375);
    expect(leastZoomFor(2048, 1920, 1080)).toBeCloseTo(0.469, 2);
    expect(leastZoomFor(100_000, 1920, 1080)).toBe(ZOOM_MIN);
    expect(leastZoomFor(100, 1920, 1080)).toBe(ZOOM_MAX);
  });

  it('keeps the zoom out at the limit that it is given', () => {
    expect(zoomedBy(1, 0.001, 0.9)).toBe(0.9);
    expect(zoomedBy(1, 1.28, 0.9)).toBeCloseTo(1.28);
    expect(zoomedBy(1, 100, 0.9)).toBe(ZOOM_MAX);
  });
});
