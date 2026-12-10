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

// ShownBody is a body that the login shows: the frame of the clip `stand` of the atlas seen from the
// front, in a cell of cellPixels wide and high that is drawn at `scale`, with the icon of its realm.
export interface ShownBody {
  pictureUrl: string;
  row: number;
  column: number;
  cellPixels: number;
  scale: number;
  realmIconUrl: string;
}

// FRONT_HEADING is the index of the heading that looks at the player: south.
const FRONT_HEADING = 4;

// lookChoicesOf is every look of the catalog that a player chooses from, in the order of their
// numbers, each with its body at the first realm and at the highest one that the HUD shows.
export function lookChoicesOf(catalog: Catalog): LookChoice[] {
  const shownRealms = [0, HUD_REALMS.length - 1];
  return catalog.lookIds().flatMap((lookId) => {
    const art = catalog.lookArt(lookId);
    if (art === undefined) return [];
    return [{
      lookId,
      name: art.name,
      portraitUrl: catalog.url(art.portraits[0] ?? ''),
      bodies: shownRealms.map((realm) => {
        const atlas = art.tiers[catalog.tierOf(art, realm)]?.[FRONT_HEADING];
        const stand = atlas?.clips.stand;
        return {
          pictureUrl: atlas === undefined ? '' : catalog.url(atlas.picture),
          row: stand?.row ?? 0,
          column: stand?.column ?? 0,
          cellPixels: art.cell,
          scale: art.scale,
          realmIconUrl: catalog.url(`ui/icon/realm/${HUD_REALMS[realm]?.id ?? 'mortal'}`),
        };
      }),
    }];
  });
}
