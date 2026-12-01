import { create } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Decoder } from '../src/game/decoder.js';
import {
  EntityAppearedSchema,
  EntityDisappearedSchema,
  ServerMessageSchema,
  SightChangedSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import { WorldModel } from '../src/world/model.js';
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
      event(0, message({ case: 'sightChanged', value: create(SightChangedSchema, { sightUnits: 2000 }) })),
    ]);
    expect(layerOf(world)?.sight).toBe(2000);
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
