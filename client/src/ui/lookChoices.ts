import type { Catalog } from '../render/catalog.js';

// LookChoice is a look that the login offers: its number, its name in the content, the URL of its
// portrait, and the body that it stands with.
export interface LookChoice {
  lookId: number;
  name: string;
  portraitUrl: string;
  body: ShownBody;
}

// ShownBody is the body that the login shows: the frame of the action `stand` of the atlas seen
// from the front, in a cell of cellPixels wide and high, at the row and column of the atlas.
export interface ShownBody {
  pictureUrl: string;
  row: number;
  column: number;
  cellPixels: number;
}

// FRONT_HEADING is the index of the heading that looks at the player: south.
const FRONT_HEADING = 4;

// lookChoicesOf is every look of the catalog that a player chooses from, in the order of their
// numbers, each with its portrait and its standing body.
export function lookChoicesOf(catalog: Catalog): LookChoice[] {
  return catalog.lookIds().flatMap((lookId) => {
    const art = catalog.lookArt(lookId);
    const stand = art?.actions.stand;
    if (art === undefined || stand === undefined) return [];
    return [{
      lookId,
      name: art.name,
      portraitUrl: catalog.url(art.portrait),
      body: { pictureUrl: catalog.url(stand.picture), row: FRONT_HEADING, column: 0, cellPixels: art.cell },
    }];
  });
}
