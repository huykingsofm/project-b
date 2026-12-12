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
// cell is drawn, and a clip with `fps` plays that fast, the clip `run` plays while the server says
// that the character runs, and the clip `hurt` plays once when the character is hit (`loop` is false
// for a clip that plays once).
export interface Atlas {
  cell: number;
  columns: number;
  baseline?: number;
  top?: number;
  facings?: number;
  scale?: number;
  rows?: Record<string, number>;
  clips?: Record<string, { column: number; frames: number; fps?: number; loop?: boolean }>;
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

// ActorAction is an action of a look: the IDs of the pictures of its atlas of the body alone and of
// the body holding the sword (a row for each heading, in the order of the facings of the server,
// and a column for each frame, each a cell wide and high), how long each frame is shown, and how it
// plays. An action that loops plays again; one that does
// not stops on its last frame. `impactMs` is when a blow lands (0 for an action with none), and
// `distancePerCycle` the distance in units that one turn of a gait covers.
export interface ActorAction {
  picture: string;
  equippedPicture: string;
  frames: number;
  durationsMs: number[];
  loop?: boolean;
  holdLastFrame?: boolean;
  impactMs?: number;
  distancePerCycle?: number;
}

// ActorOutfit is the dress of a look from a major realm on: the cell of its atlases and the foot in
// it, how high it stands, and its actions by name.
interface ActorOutfit {
  fromMajorRealm: number;
  cell: number;
  anchor: [number, number];
  restHeight: number;
  // scale is how large it is drawn: 1 draws a pixel of the atlas as a unit of the ground
  scale: number;
  actions: Record<string, ActorAction>;
}

// LookDocument is a look as the catalog tells it: the ID of its portrait (the avatar), the name of
// the item whose wearer holds the sword, and its outfits, the first from major realm 0.
export interface LookDocument {
  name: string;
  portrait: string;
  weaponItem: string;
  outfits: ActorOutfit[];
}

// LookArt is how a look that a player chooses is drawn at a major realm: its portrait, the name of
// the item whose wearer holds the sword, and the outfit that the realm picks, flat.
export interface LookArt {
  name: string;
  portrait: string;
  cell: number;
  anchor: [number, number];
  restHeight: number;
  // scale is how large it is drawn: 1 draws a pixel of the atlas as a unit of the ground
  scale: number;
  weaponItem: string;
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

// WorldMapPlace is the point of a zone on the world map: its number, the name that its words are
// found by (`zone.<name>.name`), and where it is on the plane of the world map.
interface WorldMapPlace {
  zone: number;
  name: string;
  x: number;
  y: number;
}

// WorldMapDocument is the world map: the size of its plane, in its own units, the point of each
// zone, and a link for each pair of zones that a tunnel joins, by their numbers.
export interface WorldMapDocument {
  width: number;
  height: number;
  zones: WorldMapPlace[];
  links: Array<{ a: number; b: number }>;
}

export interface CatalogDocument {
  pictures: Record<string, CatalogPicture>;
  // forms is the ID of the atlas of each form of a species, by its number (formNumberOf)
  forms: Record<string, string>;
  types: Record<string, ArtType>;
  // minimap is the ID of the picture of the whole map; pictures are the IDs of the pictures that
  // its ground is drawn with, which are loaded when the character goes to the zone
  zones: Record<string, { layers: ArtLayer[] | null; minimap?: string; pictures?: string[] }>;
  // items are the pictures of each kind of item, by its number; skills the icon of each skill that
  // has one, by its number
  items: Record<string, ItemArt>;
  skills: Record<string, { name: string; icon: string }>;
  // looks are the pictures of each look that a player chooses, by its number from 1
  looks: Record<string, LookDocument>;
  // townsfolkLooks are the pictures of each look of the townsfolk, by its number from 1: one outfit,
  // no portrait and no sword
  townsfolkLooks?: Record<string, LookDocument>;
  // worldMap is the world map, left out for a world with none
  worldMap?: WorldMapDocument;
  // startZones are the numbers of the zones, counted from 1, that a new character starts in
  startZones?: number[];
}

// Catalog answers what the catalog tells; an ID that it does not tell is an error that names it.
export class Catalog {
  private readonly looksDrawn = new Map<string, LookArt>();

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

  // lookArt is the pictures of the look with the number as they are at the major realm: the outfit
  // that begins at the highest realm that is not above it. It is one object for each outfit, so a
  // reader sees an outfit change as another object. Nothing for a look that it does not know.
  lookArt(lookId: number, majorRealm = 0): LookArt | undefined {
    return this.artOfLook('person', this.document.looks[String(lookId)], lookId, majorRealm);
  }

  // townsfolkLookArt is the pictures of the look of the townsfolk with the number, nothing for one
  // that it does not know.
  townsfolkLookArt(lookId: number): LookArt | undefined {
    return this.artOfLook('townsfolk', this.document.townsfolkLooks?.[String(lookId)], lookId, 0);
  }

  // artOfLook is the look as it is drawn at the major realm, one object for each outfit of each
  // look of the list.
  private artOfLook(
    list: 'person' | 'townsfolk', look: LookDocument | undefined, lookId: number, majorRealm: number,
  ): LookArt | undefined {
    if (look === undefined) return undefined;
    let outfit = look.outfits[0];
    for (const candidate of look.outfits) if (candidate.fromMajorRealm <= majorRealm) outfit = candidate;
    if (outfit === undefined) return undefined;
    const key = `${list}/${lookId}/${outfit.fromMajorRealm}`;
    let art = this.looksDrawn.get(key);
    if (art === undefined) {
      art = {
        name: look.name, portrait: look.portrait, weaponItem: look.weaponItem, cell: outfit.cell,
        anchor: outfit.anchor, restHeight: outfit.restHeight, scale: outfit.scale, actions: outfit.actions,
      };
      this.looksDrawn.set(key, art);
    }
    return art;
  }

  // lookIds are the numbers of the looks that a player chooses from, in order.
  lookIds(): number[] {
    return Object.keys(this.document.looks).map(Number).sort((a, b) => a - b);
  }

  // worldMap is the world map of the world, or nothing for a world with none.
  worldMap(): WorldMapDocument | undefined {
    return this.document.worldMap;
  }

  // startZones is the numbers of the zones, counted from 1, that a new character starts in.
  startZones(): number[] {
    return this.document.startZones ?? [];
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
