// How a character looks: a style of body, a school (which gives the base, the tint and a weapon),
// and a realm (which gives the size, the ring and the cape and crown). The server knows none of
// it, so the client works it out from the ID of the character: the same character looks the same
// to every client. The tables are those of the draft of the art (clientdraft/src/content.js).

export interface Appearance {
  // base is the column of the sheet of bodies, and style its row
  base: number;
  style: number;
  // hue is the turn of the tint in degrees, and color the color of the ring of the realm
  hue: number;
  color: number;
  realm: number;
  // weapon, cape and crown are an index of the sheet of gear, or -1 for none
  weapon: number;
  cape: number;
  crown: number;
}

interface School {
  base: number;
  hue: number;
  color: number;
  weapon: number;
}

const SCHOOLS: readonly School[] = [
  { base: 0, hue: 0, color: 0x85e4a0, weapon: 0 },
  { base: 1, hue: 0, color: 0x70d4ff, weapon: 3 },
  { base: 2, hue: 0, color: 0xffc274, weapon: -1 },
  { base: 1, hue: 65, color: 0xf1e6a0, weapon: 2 },
  { base: 3, hue: 312, color: 0xff648f, weapon: 1 },
  { base: 2, hue: 49, color: 0xb6e273, weapon: -1 },
  { base: 4, hue: 283, color: 0x8af7ec, weapon: 2 },
  { base: 0, hue: 31, color: 0xa6ffd1, weapon: -1 },
  { base: 4, hue: 0, color: 0xe99bff, weapon: 3 },
];
const STYLES = 4;
const REALMS = 3;
const FIRST_CAPE = 4;
const FIRST_CROWN = 6;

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
    weapon: school.weapon,
    cape: realm > 0 ? FIRST_CAPE + realm - 1 : -1,
    crown: realm > 0 ? FIRST_CROWN + realm - 1 : -1,
  };
}
