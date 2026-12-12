import type { Catalog } from '../render/catalog.js';

// StartChoice is a zone that the login offers to start in: its number, counted from 1, and the key
// of its name, from the world map (none for a world whose world map does not name it).
export interface StartChoice {
  zone: number;
  nameKey: string | undefined;
}

// startChoicesOf is every zone of the catalog that a new character starts in, in the order of the
// configuration, each with the key of its name.
export function startChoicesOf(catalog: Catalog): StartChoice[] {
  const names = new Map((catalog.worldMap()?.zones ?? []).map((place) => [place.zone, place.name]));
  return catalog.startZones().map((zone) => {
    const name = names.get(zone);
    return { zone, nameKey: name === undefined ? undefined : `zone.${name}.name` };
  });
}
