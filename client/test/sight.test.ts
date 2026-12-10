import { create } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Decoder } from '../src/game/decoder.js';
import {
  EntityAppearedSchema,
  EntityDisappearedSchema,
  ServerMessageSchema,
  GroupChangedSchema,
  GroupLeftSchema,
  OwnChangedSchema,
  PublicChangedSchema,
  StatChangedSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import { WorldModel } from '../src/world/model.js';
import { aStats } from './stats.js';
import { CELL, aStatic, character, event, ZONELAYER, zoneLayerView } from './helpers.js';

const message = (body: ServerMessage['body']) => create(ServerMessageSchema, { body });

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

describe('what the client holds when its sight is what the server tells', () => {
  it('knows how far the character sees from the state, and from the event that changes it', () => {
    const { world, decoder } = started(1024);
    expect(layerOf(world)?.sight).toBe(1024);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({
        case: 'ownChanged',
        value: create(OwnChangedSchema, { stats: { sightUnits: 2000, radius: 30, luck: 4 }, progress: { level: 9 } }),
      })),
      event(0, message({
        case: 'publicChanged',
        value: create(PublicChangedSchema, { entityId: 11n, stats: { radius: 30, maxHealth: 80 }, energy: 5 }),
      })),
    ]);
    expect(layerOf(world)?.sight).toBe(2000);
    const self = layerOf(world)?.entities.get(11n);
    expect(self?.radius).toBe(30);
    expect(self?.character?.stats.sightUnits).toBe(2000);
    expect(self?.character?.stats.luck).toBe(4);
    expect(self?.character?.stats.maxHealth).toBe(80);
    expect(self?.character?.energy).toBe(5);
    expect(self?.character?.progress.level).toBe(9);
  });

  it('holds the new final stats when the public change comes before the own change, as the server tells', () => {
    const { world, decoder } = started();
    const own = (physicalAttack: number) => event(0, message({
      case: 'ownChanged', value: create(OwnChangedSchema, { stats: { physicalAttack, maxHealth: 100 } }),
    }));
    const common = event(0, message({
      case: 'publicChanged',
      value: create(PublicChangedSchema, { entityId: 11n, stats: { maxHealth: 100 }, energy: 5 }),
    }));
    decoder.events(ZONELAYER, 6n, [own(500)]);
    decoder.events(ZONELAYER, 7n, [common, own(1500)]);
    expect(layerOf(world)?.entities.get(11n)?.character?.stats.physicalAttack).toBe(1500);
  });

  it('knows of a character of its group what the group shares, in sight or not, until it leaves', () => {
    const { world, decoder } = started();
    decoder.events(ZONELAYER, 6n, [
      event(0, message({
        case: 'groupChanged',
        value: create(GroupChangedSchema, {
          characterId: 8n, groupId: 2n, stats: { luck: 3, maxHealth: 50 }, progress: { majorRealm: 2 },
        }),
      })),
    ]);
    const layer = layerOf(world)!;
    expect(layer.known.get(8n)?.progress.majorRealm).toBe(2);
    expect(layer.entities.get(12n)?.character?.stats.luck).toBe(3);
    expect(layer.entities.get(12n)?.character?.progress.majorRealm).toBe(2);

    decoder.events(ZONELAYER, 7n, [
      event(0, message({ case: 'groupLeft', value: create(GroupLeftSchema, { characterId: 8n }) })),
    ]);
    expect(layer.known.has(8n)).toBe(false);
  });

  it('builds what the static entities block again when an event changes them', () => {
    const { world, decoder } = started();
    const before = layerOf(world)!.staticsVersion;
    decoder.events(ZONELAYER, 8n, [
      event(0, message({
        case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: aStatic(50n, 800, 800) }),
      })),
    ]);
    expect(layerOf(world)!.staticsVersion).toBe(before + 1);
    decoder.events(ZONELAYER, 9n, [
      event(0, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 50n }) })),
    ]);
    expect(layerOf(world)!.entities.has(50n)).toBe(false);
    expect(layerOf(world)!.staticsVersion).toBe(before + 2);
  });
});

describe('what the client holds when the server tells a stat that changed', () => {
  const changed = (stat: number, after: number) => event(0, message({
    case: 'statChanged', value: create(StatChangedSchema, { stat, before: 0, after }),
  }));

  it('puts the new value in the stat of the bit, and keeps all the others', () => {
    const { world, decoder } = started();
    decoder.events(ZONELAYER, 6n, [event(0, message({
      case: 'ownChanged', value: create(OwnChangedSchema, { stats: { dodge: 0, luck: 4, maxHealth: 100 } }),
    }))]);
    decoder.events(ZONELAYER, 7n, [changed(1 << 9, 500)]);
    const stats = layerOf(world)?.entities.get(11n)?.character?.stats;
    expect(stats?.dodge).toBe(500);
    expect(stats?.luck).toBe(4);
    expect(stats?.maxHealth).toBe(100);
  });

  it('follows the sight, and ignores a bit that is no stat', () => {
    const { world, decoder } = started(1024);
    decoder.events(ZONELAYER, 6n, [event(0, message({
      case: 'ownChanged', value: create(OwnChangedSchema, { stats: { sightUnits: 1024, luck: 4 } }),
    }))]);
    decoder.events(ZONELAYER, 7n, [changed(1 << 11, 2048), changed(1 << 17, 7), changed(3, 7)]);
    expect(layerOf(world)?.sight).toBe(2048);
    expect(layerOf(world)?.entities.get(11n)?.character?.stats.sightUnits).toBe(2048);
    expect(layerOf(world)?.entities.get(11n)?.character?.stats.luck).toBe(4);
  });
});
