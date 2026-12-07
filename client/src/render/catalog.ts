// The catalog of the pictures (plan/en/art-storage.md): the URL of each picture by its ID, how a
// picture is cut, the atlas of each species, what each type of static entity is drawn with, the
// layers of the ground of each zone, and the pictures of each kind of item and skill. A picture is told by an ID whose first parts are its kind
// (`ui/…`, `actor/<look>/<tier>/<heading>`, `character/human/…`, `character/monster/<species>`, `effect/…`, `ground/tileset/…`,
// `ground/sprite/…`, `minimap/zone-<n>`). The client holds no path of a picture, only these IDs.

import { catalogUrlOf } from '../media/mediaUrl.js';

// CATALOG_URL is where the catalog of the pictures is, in the folder `images/` of the media.
export const CATALOG_URL: string = catalogUrlOf('images/');

// Atlas is how a picture is cut into square cells: cell pixels wide and high, columns of them to a
// row. A sheet of animations also says the line of the cell that the feet are on, the row of each
// view and the frames of each clip. A sheet that draws all sixteen facings (`facings` is 16) has a
// row for each, by the index of the facing, and nothing of it is mirrored. `scale` is how large a
// cell is drawn, and a clip with `fps` plays that fast, and the clip `run` plays while the
// server says that the character runs.
export interface Atlas {
  cell: number;
  columns: number;
  baseline?: number;
  top?: number;
  facings?: number;
  scale?: number;
  rows?: Record<string, number>;
  clips?: Record<string, { column: number; frames: number; fps?: number }>;
}

export interface CatalogPicture {
  url: string;
  // tileSize, columns and padding cut a tileset into its tiles
  tileSize?: number;
  columns?: number;
  padding?: number;
  // anchorX and anchorY are the point of a sprite that stands on the ground, in its pixels
  anchorX?: number;
  anchorY?: number;
  atlas?: Atlas;
  // frames cut a sheet into frames of any size, each [x, y, width, height, offsetX, offsetY] in
  // pixels: its rectangle in the picture, and where its top left corner is drawn from the point that
  // the frame is drawn at
  frames?: Array<[number, number, number, number, number, number]>;
}

// ItemArt is how a kind of item is drawn: the IDs of its icon (in the inventory and the slots) and
// of its picture on the ground, and, for an item that changes the look, its cell of the gear.
export interface ItemArt {
  name: string;
  icon: string;
  ground: string;
  gearCell?: number;
}

// ActorClip is a clip of an atlas of a person: its frames are in a row from a column, each cell wide
// and high, each shown for its time. A clip that loops plays again; one that does not stops on its
// last frame, or on `holdFrame` when its `end` is `hold`. `impactMs` is when a blow lands, `stride`
// the distance in units that one turn of a gait covers, and `sockets` (when the sword is drawn
// over the clip) one for each frame: the x and y of the grip in the cell, the rotation in degrees,
// 1 when the sword is flipped, and 1 when it is drawn under the body instead of over it.
export interface ActorClip {
  row: number;
  column: number;
  frames: number;
  durationsMs: number[];
  loop?: boolean;
  end?: string;
  holdFrame?: number;
  impactMs?: number;
  stride?: number;
  sockets?: Array<[number, number, number, number, number]>;
}

// ActorAtlas is the ID of the picture of one atlas (a look at a tier, seen from a heading) and how
// each clip of it is played.
export interface ActorAtlas {
  picture: string;
  clips: Record<string, ActorClip>;
}

// WeaponArt is the sword that is drawn over a person: the name of its item, the point of its picture
// that the hand holds, how much its picture is scaled, and the circle where the front hand is drawn
// over it again.
export interface WeaponArt {
  item: string;
  sourceGrip: [number, number];
  uniformScale: number;
  maskRadius: number;
  maskFeather: number;
}

// LookArt is how a look that a player chooses is drawn: the IDs of its portraits (the avatar, one
// for each tier), the cell of its atlases, the foot in it and the scale that a cell is drawn at,
// its sword, and its atlases for each tier (one for each major realm from 0, a realm past the last
// takes the last) and each of the sixteen headings, in the order of the facings of the server.
export interface LookArt {
  name: string;
  portraits: string[];
  cell: number;
  anchor: [number, number];
  scale: number;
  weapon: WeaponArt;
  tiers: ActorAtlas[][];
}

export interface ArtType {
  name: string;
  // sprite is the ID of the picture that draws the type, or nothing for a type that is not drawn
  sprite?: string;
  // ground says that characters walk over it (a bridge) rather than behind or in front of it
  ground: boolean;
  // footX and footY are where the picture stands, counted from the top left corner of the
  // rectangle of the entity, in units, at the size of the picture
  footX: number;
  footY: number;
}

// formNumberOf is the number that tells a form of a species: the species in the high bits, the
// form in the low eight, as the server numbers the forms of the content.
export function formNumberOf(species: number, form: number): number {
  return species * 256 + form;
}

export interface ArtLayer {
  name: string;
  // tileset is the ID of the picture of the tileset
  tileset: string;
  // cells are [x, y, index in the picture]
  cells: Array<[number, number, number]>;
}

export interface CatalogDocument {
  pictures: Record<string, CatalogPicture>;
  // forms is the ID of the atlas of each form of a species, by its number (formNumberOf)
  forms: Record<string, string>;
  types: Record<string, ArtType>;
  // minimap is the ID of the picture of the whole map
  zones: Record<string, { layers: ArtLayer[] | null; minimap?: string }>;
  // items are the pictures of each kind of item, by its number; skills the icon of each skill that
  // has one, by its number
  items: Record<string, ItemArt>;
  skills: Record<string, { name: string; icon: string }>;
  // looks are the pictures of each look that a player chooses, by its number from 1
  looks: Record<string, LookArt>;
}

// Catalog answers what the catalog tells; an ID that it does not tell is an error that names it.
export class Catalog {
  constructor(readonly document: CatalogDocument) {}

  // picture is the picture with the ID
  picture(id: string): CatalogPicture {
    const picture = this.document.pictures[id];
    if (picture === undefined) throw new Error(`the catalog has no picture ${id}`);
    return picture;
  }

  // url is the URL of the picture with the ID
  url(id: string): string {
    return this.picture(id).url;
  }

  // idsUnder is the IDs of the pictures under the branch (`ui/`)
  idsUnder(branch: string): string[] {
    return Object.keys(this.document.pictures).filter((id) => id.startsWith(branch));
  }

  // atlasOfForm is the ID of the atlas of the form of the species with the numbers
  atlasOfForm(species: number, form: number): string {
    const id = this.document.forms[String(formNumberOf(species, form))];
    if (id === undefined) throw new Error(`the catalog has no atlas for the form ${form} of the species ${species}`);
    return id;
  }

  // itemArt is the pictures of the kind of item with the number
  itemArt(itemId: number): ItemArt {
    const art = this.document.items[String(itemId)];
    if (art === undefined) throw new Error(`the catalog has no pictures for the item ${itemId}`);
    return art;
  }

  // skillIcon is the ID of the icon of the skill with the number, or nothing when it has none
  skillIcon(skillId: number): string | undefined {
    return this.document.skills[String(skillId)]?.icon;
  }

  // lookArt is the pictures of the look with the number, or nothing for a look that it does not know
  lookArt(lookId: number): LookArt | undefined {
    return this.document.looks[String(lookId)];
  }

  // tierOf is the tier of a look that a major realm is drawn with: a realm past the last takes the last.
  tierOf(look: LookArt, majorRealm: number): number {
    return Math.min(Math.max(majorRealm, 0), look.tiers.length - 1);
  }

  // lookIds are the numbers of the looks that a player chooses from, in order.
  lookIds(): number[] {
    return Object.keys(this.document.looks).map(Number).sort((a, b) => a - b);
  }

  // minimapOf is the URL of the picture of the whole map of the zone with the number, counted from
  // 1, or nothing when the map has none
  minimapOf(zoneNumber: number): string | undefined {
    const minimap = this.document.zones[String(zoneNumber)]?.minimap;
    return minimap === undefined ? undefined : this.document.pictures[minimap]?.url;
  }
}

// loadCatalog reads the catalog at the URL.
export async function loadCatalog(url: string): Promise<Catalog> {
  const response = await fetch(url, { cache: 'no-cache' });
  if (!response.ok) throw new Error(`the catalog at ${url} was not loaded: ${response.status}`);
  return new Catalog((await response.json()) as CatalogDocument);
}
