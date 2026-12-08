// The catalog of the pictures (plan/en/art-storage.md): the URL of each picture by its ID, how a
// picture is cut, the atlas of each species, what each type of static entity is drawn with, the
// layers of the ground of each zone, and the pictures of each kind of item and skill. A picture is told by an ID whose first parts are its kind
// (`ui/…`, `actor/<look>/<action>`, `character/monster/<species>`, `effect/…`, `ground/tileset/…`,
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
// of its picture on the ground.
export interface ItemArt {
  name: string;
  icon: string;
  ground: string;
}

// The layers that the sword of an action is drawn on: before the body, so under it, or after it.
export const WEAPON_UNDER_BODY = 0;
export const WEAPON_OVER_BODY = 1;

// WEAPON_COLUMNS is how many cells of the picture of the sword are in a row: the cell of the heading
// h is the column h % WEAPON_COLUMNS of the row floor(h / WEAPON_COLUMNS).
export const WEAPON_COLUMNS = 8;

// WeaponPlace is where the sword is in a frame: its layer and the six numbers [a, b, c, d, tx, ty]
// of the transform that puts a cell of the picture of the sword in the pixels of the cell of the
// frame, as a canvas takes them.
export type WeaponPlace = [number, number, number, number, number, number, number];

// ActorAction is an action of a look: the ID of the picture of its atlas (a row for each heading, in
// the order of the facings of the server, and a column for each frame, each a cell wide and high),
// how long each frame is shown, and how it plays. An action that loops plays again; one that does
// not stops on its last frame. `impactMs` is when a blow lands (0 for an action with none), and
// `distancePerCycle` the distance in units that one turn of a gait covers. `weapons` is the place of
// the sword for each heading and each frame.
export interface ActorAction {
  picture: string;
  frames: number;
  durationsMs: number[];
  loop?: boolean;
  holdLastFrame?: boolean;
  impactMs?: number;
  distancePerCycle?: number;
  weapons: WeaponPlace[][];
}

// WeaponArt is the sword that is drawn on a person: the name of its item, the ID of the picture of
// its cells (one for each heading) and the width and height of a cell.
export interface WeaponArt {
  item: string;
  picture: string;
  cell: [number, number];
}

// LookArt is how a look that a player chooses is drawn: the ID of its portrait (the avatar), the
// cell of its atlases and the foot in it, how high it stands, its sword, and its actions by name.
export interface LookArt {
  name: string;
  portrait: string;
  cell: number;
  anchor: [number, number];
  restHeight: number;
  weapon: WeaponArt;
  actions: Record<string, ActorAction>;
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
