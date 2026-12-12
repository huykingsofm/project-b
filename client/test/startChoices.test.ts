import { describe, expect, it } from 'vitest';
import { Catalog, type CatalogDocument } from '../src/render/catalog.js';
import { startChoicesOf } from '../src/ui/startChoices.js';

const emptyDocument: CatalogDocument = {
  pictures: {}, forms: {}, types: {}, zones: {}, items: {}, skills: {}, looks: {},
};

describe('startChoicesOf', () => {
  it('offers each zone to start in, in the order of the catalog, named by the world map', () => {
    const catalog = new Catalog({
      ...emptyDocument,
      startZones: [3, 1],
      worldMap: {
        width: 100, height: 100, links: [],
        zones: [{ zone: 1, name: 'willow_landing', x: 1, y: 1 }, { zone: 2, name: 'town', x: 2, y: 2 }],
      },
    });
    expect(startChoicesOf(catalog)).toEqual([
      { zone: 3, nameKey: undefined },
      { zone: 1, nameKey: 'zone.willow_landing.name' },
    ]);
  });

  it('offers none for a catalog that tells none', () => {
    expect(startChoicesOf(new Catalog(emptyDocument))).toEqual([]);
  });
});
