import { describe, expect, it } from 'vitest';
import { Catalog } from '../src/render/catalog.js';
import { lookChoicesOf } from '../src/ui/lookChoices.js';
import { aLookDocument } from './looks.js';

const catalog = new Catalog({
  pictures: {
    'ui/portrait/look_1': { url: '/portrait.webp' },
    'actor/look/stand': { url: '/stand.webp' },
  },
  forms: {}, types: {}, zones: {}, items: {}, skills: {},
  looks: { '1': aLookDocument('look_1') },
});

describe('lookChoicesOf', () => {
  it('offers each look with its portrait and its standing body seen from the front', () => {
    expect(lookChoicesOf(catalog)).toEqual([{
      lookId: 1, name: 'look_1', portraitUrl: '/portrait.webp',
      body: { pictureUrl: '/stand.webp', row: 4, column: 0, cellPixels: 100 },
    }]);
  });
});
