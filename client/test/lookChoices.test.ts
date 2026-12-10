import { describe, expect, it } from 'vitest';
import { Catalog } from '../src/render/catalog.js';
import { lookChoicesOf } from '../src/ui/lookChoices.js';
import { aLook } from './looks.js';

const catalog = new Catalog({
  pictures: {
    'ui/portrait/look_1/mortal': { url: '/portrait-first.webp' },
    'actor/look_1/mortal/south': { url: '/south-first.webp' },
    'actor/look_1/spirit-transformation/south': { url: '/south-last.webp' },
    'ui/icon/realm/mortal': { url: '/mortal.webp' },
    'ui/icon/realm/spirit-transformation': { url: '/highest.webp' },
  },
  forms: {}, types: {}, zones: {}, items: {}, skills: {},
  looks: { '1': aLook('look_1') },
});

describe('lookChoicesOf', () => {
  it('offers each look with its portrait, and its standing body at the first realm and at the highest one', () => {
    expect(lookChoicesOf(catalog)).toEqual([{
      lookId: 1, name: 'look_1', portraitUrl: '/portrait-first.webp',
      bodies: [
        { pictureUrl: '/south-first.webp', row: 5, column: 0, cellPixels: 100, scale: 0.5, realmIconUrl: '/mortal.webp' },
        { pictureUrl: '/south-last.webp', row: 5, column: 0, cellPixels: 100, scale: 0.5, realmIconUrl: '/highest.webp' },
      ],
    }]);
  });
});
