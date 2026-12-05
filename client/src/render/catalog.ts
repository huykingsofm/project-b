// The catalog of the pictures (plan/en/art-storage.md): the URL of each picture by its ID, how a
// picture is cut, the atlas of each species, what each type of static entity is drawn with, the
// layers of the ground of each zone, and the pictures of each kind of item and skill. A picture is told by an ID whose first parts are its kind
// (`ui/…`, `character/human/…`, `character/monster/<species>`, `effect/…`, `ground/tileset/…`,
// `ground/sprite/…`, `minimap/zone-<n>`). The client holds no path of a picture, only these IDs.

// CATALOG_URL is where the catalog is: the CDN of the pictures in a build (`VITE_CATALOG_URL`), and
// the one that `npm run dev` serves from the pictures on the disk otherwise.
export const CATALOG_URL: string = import.meta.env.VITE_CATALOG_URL ?? '/art/catalog.json';

// Atlas is how a picture is cut into square cells: cell pixels wide and high, columns of them to a
// row. A sheet of animations also says the line of the cell that the feet are on, the row of each
// view and the frames of each clip.
export interface Atlas {
  cell: number;
  columns: number;
  baseline?: number;
  rows?: Record<string, number>;
  clips?: Record<string, { column: number; frames: number }>;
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

export interface ArtLayer {
  name: string;
  // tileset is the ID of the picture of the tileset
  tileset: string;
  // cells are [x, y, index in the picture]
  cells: Array<[number, number, number]>;
}

export interface CatalogDocument {
  pictures: Record<string, CatalogPicture>;
  // species is the ID of the atlas of each species, by its number
  species: Record<string, string>;
  types: Record<string, ArtType>;
  // minimap is the ID of the picture of the whole map
  zones: Record<string, { layers: ArtLayer[] | null; minimap?: string }>;
  // items are the pictures of each kind of item, by its number; skills the icon of each skill that
  // has one, by its number
  items: Record<string, ItemArt>;
  skills: Record<string, { name: string; icon: string }>;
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

  // atlasOfSpecies is the ID of the atlas of the species with the number
  atlasOfSpecies(species: number): string {
    const id = this.document.species[String(species)];
    if (id === undefined) throw new Error(`the catalog has no atlas for the species ${species}`);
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
