import { describe, expect, it } from 'vitest';
import { Catalog } from '../src/render/catalog.js';
import { aLook } from './looks.js';

const catalog = new Catalog({
  pictures: {
    'ui/auto/on': { url: 'https://cdn.example/images/ui/auto/on.0123456789ab.webp' },
    'ui/cursor': { url: 'https://cdn.example/images/ui/cursor.0123456789ab.png' },
    'character/monster/rabbit': { url: 'https://cdn.example/images/character/monster/rabbit.webp' },
    'minimap/zone-1': { url: 'https://cdn.example/images/minimap/zone-1.webp' },
  },
  forms: { '256': 'character/monster/rabbit' },
  types: {},
  zones: { '1': { layers: null, minimap: 'minimap/zone-1' }, '2': { layers: null } },
  items: {
    '1': { name: 'sword', icon: 'ui/icon/item/sword', ground: 'ui/icon/item-ground/equipment', gearCell: 0 },
  },
  skills: { '3': { name: 'dragon_flight', icon: 'ui/icon/skill/dragon-flight' } },
  looks: {
    '2': aLook('look_2'),
    '1': aLook('look_1'),
  },
});

describe('Catalog', () => {
  it('gives the looks in the order of their numbers, and nothing for a look that it does not know', () => {
    expect(catalog.lookIds()).toEqual([1, 2]);
    expect(catalog.lookArt(2)?.name).toBe('look_2');
    expect(catalog.lookArt(3)).toBeUndefined();
  });

  it('tells the tier of a look for a major realm, and the last tier for a realm past the last', () => {
    const look = aLook('look_1');
    expect(catalog.tierOf(look, 0)).toBe(0);
    expect(catalog.tierOf(look, 3)).toBe(3);
    expect(catalog.tierOf(look, 99)).toBe(5);
    expect(catalog.tierOf(look, -1)).toBe(0);
  });

  it('gives the URL that the catalog tells for an ID', () => {
    expect(catalog.url('ui/auto/on')).toBe('https://cdn.example/images/ui/auto/on.0123456789ab.webp');
  });

  it('fails with the ID when the catalog tells no picture for it', () => {
    expect(() => catalog.url('ui/auto/off')).toThrow('ui/auto/off');
  });

  it('lists the IDs of a branch', () => {
    expect(catalog.idsUnder('ui/').sort()).toEqual(['ui/auto/on', 'ui/cursor']);
  });

  it('tells the atlas of a species, and fails with the number of one that it has not', () => {
    expect(catalog.atlasOfForm(1, 0)).toBe('character/monster/rabbit');
    expect(() => catalog.atlasOfForm(2, 0)).toThrow('species 2');
  });

  it('tells the pictures of a kind of item, and fails with the number of one that it has not', () => {
    expect(catalog.itemArt(1).gearCell).toBe(0);
    expect(() => catalog.itemArt(2)).toThrow('item 2');
  });

  it('tells the icon of a skill, or nothing for a skill with none', () => {
    expect(catalog.skillIcon(3)).toBe('ui/icon/skill/dragon-flight');
    expect(catalog.skillIcon(1)).toBeUndefined();
  });

  it('tells the URL of the map of a zone, or nothing for a zone with none', () => {
    expect(catalog.minimapOf(1)).toBe('https://cdn.example/images/minimap/zone-1.webp');
    expect(catalog.minimapOf(2)).toBeUndefined();
    expect(catalog.minimapOf(3)).toBeUndefined();
  });
});
