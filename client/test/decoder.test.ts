import { create, toBinary } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Decoder } from '../src/game/decoder.js';
import {
  BubbleKind,
  CharacterEffectKind,
  CharacterEffectSchema,
  ChatMessageSchema,
  SaidSchema,
  AttackStartedSchema,
  ChatScope,
  EngineViewSchema,
  EntityAppearedSchema,
  EntityDiedSchema,
  EntityDisappearedSchema,
  InventoryFullSchema,
  EntityKind,
  EntitySchema,
  ItemDetailSchema,
  EntityMovedSchema,
  Gait,
  GaitChangedSchema,
  StaminaChangedSchema,
  HealthChangedSchema,
  InventorySlotChangedSchema,
  InventorySlotSchema,
  ItemCooldownSchema,
  ItemCooldownStartedSchema, SkillCooldownSchema, SkillCooldownStartedSchema,
  ItemGroup,
  ItemKindSchema,
  PublicChangedSchema,
  CharacterStatsSchema,
  SkillDetailSchema,
  SkillSlotChangedSchema,
  SkillSlotSchema,
  UsableItemSlotChangedSchema,
  WorldViewSchema,
  ContentViewSchema,
  ContentThingSchema,
  ContentPropertySchema,
  QuantitySchema,
  TextParamSchema,
  TextSchema,
  TextThingSchema,
  TextValueSchema,
  type TextValue,
  ServerMessageSchema,
  VecSchema,
  ZoneViewSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import { WorldModel } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';
import { CELL, character, event, WORLD, ZONE, ZONELAYER, zoneLayerView } from './helpers.js';

function started() {
  const world = new WorldModel();
  let clock = 1000;
  const failures: string[] = [];
  const decoder = new Decoder(world, () => clock, { failed: (_e, f) => failures.push(f) }, CELL);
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
    expect(layer?.entities.get(12n)?.character).toEqual({
      id: 8n, name: 'Binh', health: 100, energy: 0, stamina: 0, running: false, progress: aProgress(), species: 0, formId: 0, groupId: 9n, sharesSight: true,
      weaponItemId: 0, lookId: 0, majorRealm: 0,
      stats: aStats({
        maxHealth: 100, walkSpeedPerSecond: 60, physicalAttack: 17, physicalDefense: 4, sightUnits: 640,
        radius: 12,
      }),
      skills: [{ skillId: 1 }],
    });
  });

  it('moves an entity: where it was, where it is, and when the server said it', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityMoved', value: create(EntityMovedSchema, { entityId: 12n, from: create(VecSchema, { x: 3500, y: 2500 }), path: [create(VecSchema, { x: 3600, y: 2500 })] }) })),
    ]);

    const entity = world.zoneLayers.get(ZONELAYER)?.entities.get(12n);
    expect(entity?.x).toBe(3600);
    expect(entity?.motion).toEqual({
      points: [{ x: 3500, y: 2500 }, { x: 3600, y: 2500 }], startedAt: 1000, tick: 6, facing: 0,
    });
    expect(entity?.steps).toEqual([entity?.motion]);
  });

  it('forgets the steps of the viewer when its character appears again at another place', () => {
    const { world, decoder } = started();
    const layer = world.zoneLayers.get(ZONELAYER);
    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityMoved', value: create(EntityMovedSchema, { entityId: 11n, from: create(VecSchema, { x: 1500, y: 2500 }), path: [create(VecSchema, { x: 1600, y: 2500 })] }) })),
      event(1, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 11n }) })),
    ]);
    expect(layer?.trail.length).toBeGreaterThan(0);

    decoder.events(ZONELAYER, 7n, [
      event(0, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: character(11n, 7n, 'An', 400, 400) }) })),
    ]);

    expect(layer?.trail).toEqual([]);
    expect(layer?.entities.get(11n)?.x).toBe(400);
  });

  it('turns an entity the way the server says, when it moves and when it attacks', () => {
    const { world, decoder, tick } = started();
    const layer = world.zoneLayers.get(ZONELAYER);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityMoved', value: create(EntityMovedSchema, { entityId: 12n, from: create(VecSchema, { x: 3500, y: 2500 }), path: [create(VecSchema, { x: 3497, y: 2500 })], facing: 8 }) })),
    ]);
    expect(layer?.entities.get(12n)?.facing).toBe(8);

    tick(10);
    decoder.events(ZONELAYER, 7n, [
      event(1, message({ case: 'attackStarted', value: create(AttackStartedSchema, { attackerEntityId: 12n, targetEntityId: 11n, facing: 12 }) })),
    ]);
    expect(layer?.entities.get(12n)?.facing).toBe(12);
    expect(layer?.entities.get(12n)?.swing?.at).toBe(1010);
  });

  it('keeps what the server says of the attack of the viewer, and marks the target that is hit', () => {
    const { world, decoder, tick } = started();
    const layer = world.zoneLayers.get(ZONELAYER);
    tick(5);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'attackStarted', value: create(AttackStartedSchema, { attackerEntityId: 11n, targetEntityId: 12n, facing: 0, hit: true }) })),
    ]);
    expect(layer?.ownAttack).toEqual({ count: 1, at: 1005, hit: true });
    expect(layer?.entities.get(12n)?.struckAt).toBe(1005);

    decoder.events(ZONELAYER, 7n, [
      event(1, message({ case: 'attackStarted', value: create(AttackStartedSchema, { attackerEntityId: 11n, targetEntityId: 12n, facing: 0, hit: false }) })),
    ]);
    expect(layer?.ownAttack).toMatchObject({ count: 2, hit: false });
  });

  it('plays the swing of the viewer when the server attacks for it', () => {
    const { world, decoder } = started();
    const layer = world.zoneLayers.get(ZONELAYER);
    if (layer !== undefined) layer.swingsOfOwnFromServer = true;

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'attackStarted', value: create(AttackStartedSchema, { attackerEntityId: 11n, targetEntityId: 12n, facing: 0 }) })),
    ]);

    expect(layer?.entities.get(11n)?.swing?.at).toBe(1000);
  });

  it('marks no target for an attack that missed', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'attackStarted', value: create(AttackStartedSchema, { attackerEntityId: 12n, targetEntityId: 11n, facing: 8, hit: false }) })),
    ]);

    expect(world.zoneLayers.get(ZONELAYER)?.entities.get(11n)?.struckAt).toBeUndefined();
  });

  it('does not play the swing of the viewer again: its own client played it when it sent the attack', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'attackStarted', value: create(AttackStartedSchema, { attackerEntityId: 11n, targetEntityId: 12n, facing: 0 }) })),
    ]);

    const self = world.zoneLayers.get(ZONELAYER)?.entities.get(11n);
    expect(self?.facing).toBe(0);
    expect(self?.swing?.at).toBeUndefined();
  });

  it('keeps the health that it is told, and what hit the entity, and marks a death', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'healthChanged', value: create(HealthChangedSchema, { entityId: 12n, change: -1, health: 99 }) })),
      event(1, message({ case: 'entityDied', value: create(EntityDiedSchema, { entityId: 12n }) })),
    ]);

    const entity = world.zoneLayers.get(ZONELAYER)?.entities.get(12n);
    expect(entity?.character?.health).toBe(99);
    expect(entity?.hit).toEqual({ at: 1000, change: -1, skillId: 0 });
    expect(entity?.dead).toBe(true);
  });

  it('keeps where an item came from and when, only when the server tells it', () => {
    const { world, decoder } = started();
    const item = (entityId: bigint) => create(EntitySchema, {
      entityId, kind: EntityKind.ITEM, pos: create(VecSchema, { x: 30, y: 40 }), radius: 8,
      detail: { case: 'item', value: create(ItemDetailSchema, { itemId: 4, count: 1 }) },
    });

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: item(20n), from: create(VecSchema, { x: 10, y: 20 }) }) })),
      event(1, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: item(21n) }) })),
    ]);

    const entities = world.zoneLayers.get(ZONELAYER)?.entities;
    expect(entities?.get(20n)?.appeared).toEqual({ from: { x: 10, y: 20 }, at: 1000 });
    expect(entities?.get(21n)?.appeared).toBeUndefined();
  });

  it('keeps an item that was picked up to fly into the character, and an item whose time was up not', () => {
    const { world, decoder } = started();
    const layer = world.zoneLayers.get(ZONELAYER);
    const item = (entityId: bigint) => create(EntitySchema, {
      entityId, kind: EntityKind.ITEM, pos: create(VecSchema, { x: 30, y: 40 }), radius: 8,
      detail: { case: 'item', value: create(ItemDetailSchema, { itemId: 4, count: 3 }) },
    });
    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: item(20n) }) })),
      event(1, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, { entity: item(21n) }) })),
    ]);

    decoder.events(ZONELAYER, 7n, [
      event(0, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 20n, intoEntityId: 11n }) })),
      event(1, message({ case: 'entityDisappeared', value: create(EntityDisappearedSchema, { entityId: 21n }) })),
    ]);

    expect(layer?.entities.has(20n)).toBe(false);
    expect(layer?.pickedUp).toEqual([{ itemId: 4, count: 3, from: { x: 30, y: 40 }, intoEntityId: 11n, at: 1000 }]);
  });

  it('counts the times that the server told the inventory is full', () => {
    const { world, decoder } = started();
    const layer = world.zoneLayers.get(ZONELAYER);

    decoder.events(ZONELAYER, 6n, [event(0, message({ case: 'inventoryFull', value: create(InventoryFullSchema, {}) }))]);
    decoder.events(ZONELAYER, 7n, [event(0, message({ case: 'inventoryFull', value: create(InventoryFullSchema, {}) }))]);

    expect(layer?.inventoryFull).toEqual({ count: 2, at: 1000 });
  });

  it('names whoever chatted, from the characters it knows', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONELAYER, fromCharacterId: 8n, text: 'hello' }) })),
    ]);
    decoder.events(ZONE, 6n, [
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONE, fromCharacterId: 7n, text: 'hi' }) })),
    ]);

    expect(world.chat).toEqual([
      { scope: 'zonelayer', fromName: 'Binh', text: 'hello', receivedAt: 1000 },
      { scope: 'zone', fromName: 'An', text: 'hi', receivedAt: 1000 },
    ]);
  });

  it('keeps the lines that characters said, and the chat of the ones it sees, for the scene to show', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'said', value: create(SaidSchema, { entityId: 12n, kind: BubbleKind.HURT, variant: 9 }) })),
      event(0, message({ case: 'said', value: create(SaidSchema, { entityId: 12n, kind: BubbleKind.UNSPECIFIED, variant: 1 }) })),
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONELAYER, fromCharacterId: 8n, text: 'hello' }) })),
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONELAYER, fromCharacterId: 8n, text: 'this text is much too long to show' }) })),
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONELAYER, fromCharacterId: 99n, text: 'unseen' }) })),
    ]);
    decoder.events(ZONE, 6n, [
      event(0, message({ case: 'chatMessage', value: create(ChatMessageSchema, { scope: ChatScope.ZONE, fromCharacterId: 7n, text: '  hi  ' }) })),
    ]);

    expect(world.zoneLayerOfSelf()?.speech).toEqual([
      { entityId: 12n, at: 1000, line: { kind: BubbleKind.HURT, variant: 9 } },
      { entityId: 12n, at: 1000, line: { text: 'hello' } },
      { entityId: 12n, at: 1000, line: { text: 'bla bla' } },
      { entityId: 11n, at: 1000, line: { text: 'hi' } },
    ]);
  });

  it('keeps the effects that characters showed, and drops a kind it does not know', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'characterEffect', value: create(CharacterEffectSchema, { entityId: 12n, kind: CharacterEffectKind.BREAKTHROUGH_FAILURE }) })),
      event(0, message({ case: 'characterEffect', value: create(CharacterEffectSchema, { entityId: 12n, kind: CharacterEffectKind.UNSPECIFIED }) })),
    ]);

    expect(world.zoneLayerOfSelf()?.effects).toEqual([
      { entityId: 12n, kind: CharacterEffectKind.BREAKTHROUGH_FAILURE, at: 1000 },
    ]);
  });

  it('finds the zonelayer and the entity of the player from the viewer of the state', () => {
    const { world } = started();

    expect(world.zoneLayerOfSelf()).toBe(world.zoneLayers.get(ZONELAYER));
    expect(world.selfEntity()?.character?.name).toBe('An');
  });

  it('reads the walls of a zone, one bit for each cell, the first in the lowest bit', () => {
    const { world, decoder } = started();
    // 4 by 2 cells (a tile of the zone is four by four cells): the cells 0 and 5 are walls
    const walls = new Uint8Array([0b0010_0001]);

    decoder.state(ZONE, 1n, 5n, toBinary(EngineViewSchema, create(EngineViewSchema, {
      body: { case: 'zone', value: create(ZoneViewSchema, { widthCells: 4, heightCells: 2, walls }) },
    })));

    const zone = world.zones.get(ZONE);
    expect([zone?.isWall(0, 0), zone?.isWall(1, 0), zone?.isWall(1, 1), zone?.isWall(0, 1)]).toEqual([true, false, true, false]);
    expect(zone?.isWall(9, 0)).toBe(true); // outside the map
  });

  it('reads the cells of each kind of ground and how much of the speed each adds', () => {
    const world = new WorldModel();
    const decoder = new Decoder(world, () => 0, { failed: () => undefined }, CELL, new Map([[1, 20]]));
    // 4 by 2 cells: the cells 1 and 6 are a road
    const cells = new Uint8Array([0b0100_0010]);

    decoder.state(ZONE, 1n, 5n, toBinary(EngineViewSchema, create(EngineViewSchema, {
      body: {
        case: 'zone',
        value: create(ZoneViewSchema, { widthCells: 4, heightCells: 2, terrain: [{ kind: 1, cells }] }),
      },
    })));

    const zone = world.zones.get(ZONE);
    expect([0, 1, 2, 3].map((x) => zone?.speedDeltaAt(x, 0))).toEqual([0, 20, 0, 0]);
    expect([0, 1, 2, 3].map((x) => zone?.speedDeltaAt(x, 1))).toEqual([0, 0, 20, 0]);
    expect(zone?.speedDeltaAt(9, 0)).toBe(0); // outside the map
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
  it('keeps the kinds of item that the world tells, by their numbers', () => {
    const { world, decoder } = started();
    const view = create(EngineViewSchema, {
      body: {
        case: 'world',
        value: create(WorldViewSchema, {
          itemKinds: [
            create(ItemKindSchema, { itemId: 1, group: ItemGroup.EQUIPMENT, equipmentSlotIndex: 2 }),
            create(ItemKindSchema, { itemId: 9, group: ItemGroup.ACTIVE_SKILL, skillId: 3 }),
          ],
        }),
      },
    });

    decoder.state(WORLD, 1n, 1n, toBinary(EngineViewSchema, view));

    expect(world.itemKinds.get(1)).toEqual({ itemId: 1, group: 'equipment', equipmentSlotIndex: 2, skillId: 0, pillLevel: 0 });
    expect(world.itemKinds.get(9)).toEqual({ itemId: 9, group: 'activeSkill', equipmentSlotIndex: 0, skillId: 3, pillLevel: 0 });
  });

  it('keeps every thing of the content with its properties, each value by its kind', () => {
    const { world, decoder } = started();
    const value = (body: TextValue['value']) => create(TextValueSchema, { value: body });
    const view = create(EngineViewSchema, {
      body: {
        case: 'world',
        value: create(WorldViewSchema, {
          content: create(ContentViewSchema, {
            things: [
              create(ContentThingSchema, {
                kind: 'item', number: 1, name: 'sword',
                properties: [
                  create(ContentPropertySchema, {
                    name: 'physical_attack', shown: true,
                    value: value({ case: 'quantity', value: create(QuantitySchema, { amount: -5n, unit: 'flat' }) }),
                  }),
                  create(ContentPropertySchema, {
                    name: 'slot',
                    value: value({ case: 'thing', value: create(TextThingSchema, { kind: 'equipment_slot', name: 'weapon' }) }),
                  }),
                  create(ContentPropertySchema, { name: 'maker', value: value({ case: 'raw', value: 'Ann' }) }),
                  create(ContentPropertySchema, {
                    name: 'note',
                    value: value({
                      case: 'text',
                      value: create(TextSchema, {
                        key: 'note.old',
                        params: [create(TextParamSchema, { name: 'by', value: value({ case: 'raw', value: 'Bo' }) })],
                      }),
                    }),
                  }),
                ],
              }),
              create(ContentThingSchema, { kind: 'species', number: 1, name: 'rabbit' }),
            ],
          }),
        }),
      },
    });

    decoder.state(WORLD, 1n, 1n, toBinary(EngineViewSchema, view));

    expect(world.content.nameOf('species', 1)).toBe('rabbit');
    expect(world.content.nameOf('species', 2)).toBeUndefined();
    expect(world.content.thingOf('item', 1)?.properties).toEqual([
      { name: 'physical_attack', shown: true, value: { kind: 'quantity', amount: -5, unit: 'flat' } },
      { name: 'slot', shown: false, value: { kind: 'thing', thingKind: 'equipment_slot', name: 'weapon' } },
      { name: 'maker', shown: false, value: { kind: 'raw', word: 'Ann' } },
      {
        name: 'note', shown: false,
        value: { kind: 'text', text: { key: 'note.old', params: [{ name: 'by', value: { kind: 'raw', word: 'Bo' } }] } },
      },
    ]);
  });

  it('puts in each slot of the viewer what the server tells it holds, and counts each change', () => {
    const { world, decoder, tick } = started();
    const own = world.zoneLayers.get(ZONELAYER)?.own;
    if (own === undefined) throw new Error('no zonelayer');
    own.inventory = [{ inventoryItemId: 0n, itemId: 0, count: 0 }, { inventoryItemId: 0n, itemId: 0, count: 0 }];
    own.equipment = [{ inventoryItemId: 0n, itemId: 0, count: 0 }];
    own.skillSlots = [{ inventoryItemId: 0n, skill: undefined }];
    own.usableItemSlots = [0, 0];
    const before = own.version;
    tick(500);

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'inventorySlotChanged', value: create(InventorySlotChangedSchema, { slotIndex: 1, slot: create(InventorySlotSchema, { inventoryItemId: 4n, itemId: 7, count: 3 }) }) })),
      event(1, message({ case: 'skillSlotChanged', value: create(SkillSlotChangedSchema, { slotIndex: 0, slot: create(SkillSlotSchema, { inventoryItemId: 5n, skill: create(SkillDetailSchema, { skillId: 2 }) }) }) })),
      event(2, message({ case: 'usableItemSlotChanged', value: create(UsableItemSlotChangedSchema, { slotIndex: 1, itemId: 7 }) })),
      event(3, message({ case: 'itemCooldownStarted', value: create(ItemCooldownStartedSchema, { cooldown: create(ItemCooldownSchema, { itemId: 7, millisecondsLeft: 2000n }) }) })),
      event(4, message({ case: 'inventorySlotChanged', value: create(InventorySlotChangedSchema, { slotIndex: 9, slot: create(InventorySlotSchema, { inventoryItemId: 6n, itemId: 7, count: 1 }) }) })),
      event(5, message({ case: 'skillCooldownStarted', value: create(SkillCooldownStartedSchema, { cooldown: create(SkillCooldownSchema, { skillId: 3, millisecondsLeft: 3000n }) }) })),
    ]);

    expect(own.inventory).toEqual([{ inventoryItemId: 0n, itemId: 0, count: 0 }, { inventoryItemId: 4n, itemId: 7, count: 3 }]);
    expect(own.skillSlots[0]).toEqual({ inventoryItemId: 5n, skill: { skillId: 2 } });
    expect(own.usableItemSlots).toEqual([0, 7]);
    expect(own.itemCooldowns.get(7)).toEqual({ readyAt: 3500, milliseconds: 2000 });
    expect(own.skillCooldowns.get(3)).toEqual({ readyAt: 4500, milliseconds: 3000 });
    expect(own.version).toBe(before + 5);
  });

  it('keeps what a character wears, from what everyone is told of it', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'publicChanged', value: create(PublicChangedSchema, { entityId: 12n, stats: create(CharacterStatsSchema, { maxHealth: 100, radius: 12 }), weaponItemId: 3 }) })),
    ]);

    expect(world.zoneLayers.get(ZONELAYER)?.entities.get(12n)?.character?.weaponItemId).toBe(3);
  });

  it('keeps the gait and the stamina that the server tells of a character', () => {
    const { world, decoder } = started();

    decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'gaitChanged', value: create(GaitChangedSchema, { entityId: 12n, gait: Gait.RUN }) })),
      event(0, message({ case: 'staminaChanged', value: create(StaminaChangedSchema, { entityId: 12n, stamina: 7_300 }) })),
    ]);

    const detail = world.zoneLayers.get(ZONELAYER)?.entities.get(12n)?.character;
    expect(detail?.running).toBe(true);
    expect(detail?.stamina).toBe(7_300);
  });

  it('shows a heal only when it changes the whole points, and never the one that a character heals by itself', () => {
    const { world, decoder } = started();
    const entity = () => world.zoneLayers.get(ZONELAYER)?.entities.get(12n);
    const heal = (health: number, regen: boolean) => decoder.events(ZONELAYER, 6n, [
      event(0, message({ case: 'healthChanged', value: create(HealthChangedSchema, { entityId: 12n, change: 1, health, regen }) })),
    ]);

    heal(10_050, true);
    expect(entity()?.hit).toBeUndefined();
    expect(entity()?.character?.health).toBe(10_050);
    heal(10_099, false);
    expect(entity()?.hit).toBeUndefined();
    heal(10_300, false);
    expect(entity()?.hit?.change).toBe(1);
  });
});
