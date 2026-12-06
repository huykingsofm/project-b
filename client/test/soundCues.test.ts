import { describe, expect, it } from 'vitest';
import { AUDIO_SOUNDS, AudioCatalog } from '../src/audio/audioCatalog.js';
import { SoundCues, STEP_UNITS, STILL_MS } from '../src/audio/soundCues.js';
import { ITEM_FALL_MS } from '../src/game/items.js';
import { ZoneLayerModel, type Entity } from '../src/world/model.js';

const SWORD = 1;
const PILL = 11;
const NOW = 1000;

function aCatalog(): AudioCatalog {
  const sounds = Object.fromEntries(
    [...Object.values(AUDIO_SOUNDS), 'sfx/swing', 'sfx/hit', 'sfx/flight', 'sfx/drink']
      .map((soundId) => [soundId, { url: `/${soundId}.ogg` }]),
  );
  return new AudioCatalog({
    songs: {}, zones: {}, sounds,
    skills: { 1: { cast: 'sfx/swing', hit: 'sfx/hit' }, 3: { cast: 'sfx/flight' } },
    items: { [PILL]: { use: 'sfx/drink' } },
  });
}

// aLayer is a zonelayer whose viewer is the entity 1, at (100, 100), beside the entity 2.
function aLayer(): { layer: ZoneLayerModel; self: Entity; other: Entity } {
  const layer = new ZoneLayerModel();
  layer.viewerEntityId = 1n;
  const self: Entity = { id: 1n, x: 100, y: 100, radius: 12, facing: 0, dead: false };
  const other: Entity = { id: 2n, x: 300, y: 100, radius: 12, facing: 0, dead: false };
  for (const entity of [self, other]) {
    entity.character = {} as Entity['character'];
    layer.entities.set(entity.id, entity);
  }
  return { layer, self, other };
}

const soundsOf = (cues: { soundId: string }[]) => cues.map((cue) => cue.soundId);

describe('SoundCues', () => {
  it('makes no sound of what a zonelayer holds when it is first seen', () => {
    const { layer, other } = aLayer();
    other.dead = true;
    other.swing = { at: 5, skillId: 1 };

    expect(new SoundCues(aCatalog()).cuesOf(layer, NOW)).toEqual([]);
  });

  it('steps when a character starts to walk and once for each stretch after, and not when it jumps', () => {
    const { layer, other } = aLayer();
    const cues = new SoundCues(aCatalog());
    cues.cuesOf(layer, NOW);

    other.x += 1;
    expect(cues.cuesOf(layer, NOW)).toEqual([{ soundId: AUDIO_SOUNDS.step, at: { x: other.x, y: 100 }, own: false }]);
    other.x += STEP_UNITS / 2;
    expect(cues.cuesOf(layer, NOW + 50)).toEqual([]);
    expect(cues.cuesOf(layer, NOW + 100)).toEqual([]);
    other.x += STEP_UNITS / 2;
    expect(soundsOf(cues.cuesOf(layer, NOW + 150))).toEqual([AUDIO_SOUNDS.step]);
    other.x += STEP_UNITS / 2;
    expect(soundsOf(cues.cuesOf(layer, NOW + 150 + STILL_MS))).toEqual([AUDIO_SOUNDS.step]);
    other.x += 1000;
    expect(cues.cuesOf(layer, NOW + 200 + STILL_MS)).toEqual([]);
  });

  it('plays the cast and the hit of the skill, and a death, as the player own when it is the player', () => {
    const { layer, self, other } = aLayer();
    const cues = new SoundCues(aCatalog());
    cues.cuesOf(layer, NOW);

    self.swing = { at: 10, skillId: 1 };
    other.hit = { at: 10, change: -5, skillId: 1 };
    other.dead = true;
    const heard = cues.cuesOf(layer, NOW);

    expect(heard.map((cue) => [cue.soundId, cue.own])).toEqual([
      ['sfx/swing', true], ['sfx/hit', false], [AUDIO_SOUNDS.death, false],
    ]);
    expect(cues.cuesOf(layer, NOW)).toEqual([]);
    other.hit = { at: 20, change: 5, skillId: 0 };
    expect(cues.cuesOf(layer, NOW)).toEqual([]);
  });

  it('plays the cast of a thing of a skill that another cast, and not of one that the player cast', () => {
    const { layer } = aLayer();
    const cues = new SoundCues(aCatalog());
    cues.cuesOf(layer, NOW);
    const flight = { origin: { x: 0, y: 0 }, toward: { x: 1, y: 0 }, startUnits: 0, rangeUnits: 400, speedPerSecond: 400 };
    const dragons = {
      skillId: 3, casterEntityId: 1n, startedAt: NOW, shape: { skill: 'dragonFlight' as const, flight, radiusUnits: 42 },
    };
    layer.resolved.push({ seq: 1, tick: 1, entityIds: [9n], refusedByActivityKind: 0 });
    layer.entities.set(8n, { id: 8n, x: 300, y: 100, radius: 42, facing: 0, dead: false, skillEntity: dragons });
    layer.entities.set(9n, { id: 9n, x: 100, y: 100, radius: 42, facing: 0, dead: false, skillEntity: dragons });
    layer.entities.set(10n, { id: 10n, x: 120, y: 100, radius: 8, facing: 0, dead: false, item: { itemId: SWORD, count: 1 } });

    expect(soundsOf(cues.cuesOf(layer, NOW))).toEqual(['sfx/flight', AUDIO_SOUNDS.itemLand]);
  });

  it('plays the landing of an item of loot when it lands, not when it starts to fly', () => {
    const { layer } = aLayer();
    const cues = new SoundCues(aCatalog());
    cues.cuesOf(layer, NOW);
    layer.entities.set(10n, {
      id: 10n, x: 120, y: 100, radius: 8, facing: 0, dead: false, item: { itemId: SWORD, count: 1 },
      appeared: { from: { x: 200, y: 100 }, at: NOW },
    });

    expect(cues.cuesOf(layer, NOW)).toEqual([]);
    expect(cues.cuesOf(layer, NOW + ITEM_FALL_MS - 1)).toEqual([]);
    expect(cues.cuesOf(layer, NOW + ITEM_FALL_MS)).toEqual([{ soundId: AUDIO_SOUNDS.itemLand, at: { x: 120, y: 100 }, own: false }]);
    expect(cues.cuesOf(layer, NOW + ITEM_FALL_MS + 100)).toEqual([]);
  });

  it('plays a pickup when an item comes into the bag, and the sound of an item that is used', () => {
    const { layer } = aLayer();
    const cues = new SoundCues(aCatalog());
    layer.own.inventory = [{ inventoryItemId: 1n, itemId: PILL, count: 2 }, { inventoryItemId: 0n, itemId: 0, count: 0 }];
    cues.cuesOf(layer, NOW);

    layer.own.inventory = [{ inventoryItemId: 0n, itemId: 0, count: 0 }, { inventoryItemId: 1n, itemId: PILL, count: 2 }];
    expect(cues.cuesOf(layer, NOW)).toEqual([]);
    layer.own.inventory = [{ inventoryItemId: 1n, itemId: PILL, count: 3 }, { inventoryItemId: 0n, itemId: 0, count: 0 }];
    expect(soundsOf(cues.cuesOf(layer, NOW))).toEqual([AUDIO_SOUNDS.pickup]);
    layer.own.inventory = [{ inventoryItemId: 1n, itemId: PILL, count: 2 }, { inventoryItemId: 0n, itemId: 0, count: 0 }];
    layer.own.itemCooldowns.set(PILL, { readyAt: 5000, milliseconds: 4000 });
    expect(soundsOf(cues.cuesOf(layer, NOW))).toEqual(['sfx/drink']);
    expect(cues.cuesOf(layer, NOW)).toEqual([]);
  });
});
