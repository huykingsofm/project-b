import { describe, expect, it } from 'vitest';
import { Catalog } from '../src/render/catalog.js';
import { lookChoicesOf } from '../src/ui/lookChoices.js';

const catalog = new Catalog({
  pictures: {
    'character/human/body/south': { url: '/bodies-south.webp', atlas: { cell: 96, columns: 5 } },
    'ui/portrait/style-1-base-2': { url: '/portrait-1-2.webp' },
    'ui/icon/realm/mortal': { url: '/mortal.webp' },
    'ui/icon/realm/spirit-transformation': { url: '/highest.webp' },
  },
  species: {}, types: {}, zones: {}, items: {}, skills: {},
  looks: {
    '1': { name: 'look_1', portrait: 'ui/portrait/style-1-base-2', bodies: [
      { row: 1, column: 2 }, { row: 3, column: 2 },
    ] },
  },
});

describe('lookChoicesOf', () => {
  it('offers each look with its portrait, and its body at the first realm and at the highest one', () => {
    expect(lookChoicesOf(catalog)).toEqual([{
      lookId: 1, name: 'look_1', portraitUrl: '/portrait-1-2.webp',
      bodies: [
        { pictureUrl: '/bodies-south.webp', row: 1, column: 2, cellPixels: 96, realmIconUrl: '/mortal.webp' },
        { pictureUrl: '/bodies-south.webp', row: 3, column: 2, cellPixels: 96, realmIconUrl: '/highest.webp' },
      ],
    }]);
  });
});
