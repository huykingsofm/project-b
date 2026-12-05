// How the body of a character looks: a style of body, a school (which gives the base and the tint),
// and a realm (which gives the size and the ring). The server knows none of it, so the client works
// it out from the ID of the character: the same character looks the same to every client. What it
// wears (the weapon, the hat, the cape) is what the server tells (gearOfLook).

export interface Appearance {
  // base is the column of the sheet of bodies, and style its row
  base: number;
  style: number;
  // hue is the turn of the tint in degrees, and color the color of the ring of the realm
  hue: number;
  color: number;
  realm: number;
}

// Gear is what a character wears that is drawn: a cell of the sheet of gear for the weapon, the hat
// and the cape, or -1 for none.
export interface Gear {
  weapon: number;
  hat: number;
  cape: number;
}

interface School {
  base: number;
  hue: number;
  color: number;
}

const SCHOOLS: readonly School[] = [
  { base: 0, hue: 0, color: 0x85e4a0 },
  { base: 1, hue: 0, color: 0x70d4ff },
  { base: 2, hue: 0, color: 0xffc274 },
  { base: 1, hue: 65, color: 0xf1e6a0 },
  { base: 3, hue: 312, color: 0xff648f },
  { base: 2, hue: 49, color: 0xb6e273 },
  { base: 4, hue: 283, color: 0x8af7ec },
  { base: 0, hue: 31, color: 0xa6ffd1 },
  { base: 4, hue: 0, color: 0xe99bff },
];
const STYLES = 4;
const REALMS = 3;

export function appearanceOf(characterId: bigint): Appearance {
  const id = Number(characterId % BigInt(SCHOOLS.length * STYLES * REALMS));
  const school = SCHOOLS[id % SCHOOLS.length] as School;
  const style = Math.floor(id / SCHOOLS.length) % STYLES;
  const realm = Math.floor(id / (SCHOOLS.length * STYLES)) % REALMS;
  return {
    base: school.base,
    style,
    hue: school.hue,
    color: school.color,
    realm,
  };
}

// gearOfLook is what a character is drawn wearing: the cell of the gear of each kind of item that the
// server tells it wears in the weapon, the hat and the cape (the look), with cellOf the cell of a
// kind, or -1 for a kind that is drawn with none.
export function gearOfLook(look: readonly number[], cellOf: (itemId: number) => number): Gear {
  const cell = (itemId: number | undefined) =>
    itemId === undefined || itemId === 0 ? -1 : cellOf(itemId);
  return { weapon: cell(look[0]), hat: cell(look[1]), cape: cell(look[2]) };
}
