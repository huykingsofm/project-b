import { appearanceOf } from '../render/appearance.js';
import type { Catalog } from '../render/catalog.js';
import { HUD_REALMS } from './hudModel.js';

// LookChoice is a look that the login offers: its number, its name in the content, the URL of its
// portrait, and the body that it has at the first realm and at the highest one, so that the player
// sees what it grows into.
export interface LookChoice {
  lookId: number;
  name: string;
  portraitUrl: string;
  bodies: readonly ShownBody[];
}

// ShownBody is a body that the login shows: a cell of the picture of the bodies seen from the front,
// cellPixels wide and high, with the icon of its realm.
export interface ShownBody {
  pictureUrl: string;
  row: number;
  column: number;
  cellPixels: number;
  realmIconUrl: string;
}

// FRONT_BODIES is the atlas of the bodies seen from the front, which the login shows.
const FRONT_BODIES = 'character/human/body/south';

// lookChoicesOf is every look of the catalog that a player chooses from, in the order of their
// numbers, each with its body at the first realm and at the highest one that the HUD shows.
export function lookChoicesOf(catalog: Catalog): LookChoice[] {
  const bodies = catalog.picture(FRONT_BODIES);
  const cellPixels = bodies.atlas?.cell ?? 0;
  const shownRealms = [0, HUD_REALMS.length - 1];
  return catalog.lookIds().flatMap((lookId) => {
    const art = catalog.lookArt(lookId);
    if (art === undefined) return [];
    return [{
      lookId,
      name: art.name,
      portraitUrl: catalog.url(art.portrait),
      bodies: shownRealms.map((realm) => {
        const { body } = appearanceOf(art, realm);
        return {
          pictureUrl: bodies.url, row: body.row, column: body.column, cellPixels,
          realmIconUrl: catalog.url(`ui/icon/realm/${HUD_REALMS[realm]?.id ?? 'mortal'}`),
        };
      }),
    }];
  });
}
