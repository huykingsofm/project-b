import { create, toBinary } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Decoder } from '../src/game/decoder.js';
import {
  ChatMessageSchema,
  ChatScope,
  EngineViewSchema,
  EntityDiedSchema,
  EntityMovedSchema,
  HealthChangedSchema,
  ServerMessageSchema,
  VecSchema,
  ZoneViewSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import { WorldModel } from '../src/world/model.js';
import { character, event, ZONE, ZONELAYER, zoneLayerView } from './helpers.js';

function started() {
  const world = new WorldModel();
  let clock = 1000;
  const failures: string[] = [];
  const decoder = new Decoder(world, () => clock, { failed: (_e, f) => failures.push(f) });
  decoder.state(ZONELAYER, 1n, 5n, zoneLayerView(7n, 11n, [character(11n, 7n, 'An', 1500, 2500), character(12n, 8n, 'Binh', 3500, 2500)]));
  return { world, decoder, failures, tick: (ms: number) => (clock += ms) };
}

const message = (body: ServerMessage['body']) => create(ServerMessageSchema, { body });

describe('Decoder', () => {
  it('makes the zonelayer of a state, with its viewer and its characters', () => {
    const { world } = started();

    const layer = world.zoneLayers.get(ZONELAYER);
    expect(layer?.viewerCharacterId).toBe(7n);
    expect(layer?.viewerEntityId).toBe(11n);
    expect(layer?.entities.get(12n)?.character).toEqual({ id: 8n, name: 'Binh', health: 100, maxHealth: 100 });
  });

  it('moves an entity: where it was, where it is, and when the server said it', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityMoved', value: create(EntityMovedSchema, { entityId: 12n, from: create(VecSchema, { x: 3500, y: 2500 }), to: create(VecSchema, { x: 3600, y: 2500 }) }) })),
    ]);

    const entity = world.zoneLayers.get(ZONELAYER)?.entities.get(12n);
    expect(entity?.x).toBe(3600);
    expect(entity?.motion).toEqual({ fromX: 3500, fromY: 2500, toX: 3600, toY: 2500, startedAt: 1000 });
  });

  it('keeps the health that it is told, and what hit the entity, and marks a death', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'healthChanged', value: create(HealthChangedSchema, { entityId: 12n, change: -1, health: 99 }) })),
      event(1, message({ case: 'entityDied', value: create(EntityDiedSchema, { entityId: 12n }) })),
    ]);

    const entity = world.zoneLayers.get(ZONELAYER)?.entities.get(12n);
    expect(entity?.character?.health).toBe(99);
    expect(entity?.hit).toEqual({ at: 1000, change: -1 });
    expect(entity?.dead).toBe(true);
  });

  it('names whoever chatted, from the characters it knows', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONELAYER, fromCharacterId: 8n, text: 'xin chào' }) })),
    ]);
    decoder.events(ZONE, 6n, [
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONE, fromCharacterId: 7n, text: 'hi' }) })),
    ]);

    expect(world.chat).toEqual([
      { scope: 'zonelayer', fromName: 'Binh', text: 'xin chào', receivedAt: 1000 },
      { scope: 'zone', fromName: 'An', text: 'hi', receivedAt: 1000 },
    ]);
  });

  it('finds the zonelayer and the entity of the player from the viewer of the state', () => {
    const { world } = started();

    expect(world.zoneLayerOfSelf()).toBe(world.zoneLayers.get(ZONELAYER));
    expect(world.selfEntity()?.character?.name).toBe('An');
  });

  it('reads the walls of a zone, one bit for each tile, the first in the lowest bit', () => {
    const { world, decoder } = started();
    // 4 by 2 tiles: the tiles 0 and 5 are walls
    const walls = new Uint8Array([0b0010_0001]);

    decoder.state(ZONE, 1n, 5n, toBinary(EngineViewSchema, create(EngineViewSchema, {
      body: { case: 'zone', value: create(ZoneViewSchema, { widthTiles: 4, heightTiles: 2, walls }) },
    })));

    const zone = world.zones.get(ZONE);
    expect([zone?.isWall(0, 0), zone?.isWall(1, 0), zone?.isWall(1, 1), zone?.isWall(0, 1)]).toEqual([true, false, true, false]);
    expect(zone?.isWall(9, 0)).toBe(true); // outside the map
  });

  it('drops an entity that disappears, and forgets an engine', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityDisappeared', value: { entityId: 12n } as never })),
    ]);
    expect(world.zoneLayers.get(ZONELAYER)?.entities.has(12n)).toBe(false);
    decoder.forget(ZONELAYER);

    expect(world.zoneLayers.has(ZONELAYER)).toBe(false);
  });
});
