import { Content } from './content.js';
import type { Point } from './geometry.js';
import type { Occupancy } from './occupancy.js';
import type { CharacterEffect } from '../game/characterEffect.js';
import type { Speech } from '../game/speech.js';
import { OwnItems } from './ownItems.js';

// The model of the world as the client knows it: for each engine that it follows, what the server
// told it. It is changed only by applying a state or an event (see game/decoder.ts), and read by
// whoever draws or shows it. A position is in units of the ground, as the server says it.


export interface Motion {
  // points are the positions that the entity went through in the tick, from where it was to where
  // it is: two for a straight step, more when it went round a point of its way
  points: readonly Point[];
  // startedAt is the time, in milliseconds of the clock of the client, when the server said it
  startedAt: number;
  // tick is the tick of the server that the step was made in: it went from the first point to the last
  // over the time from the end of the tick before to the end of this one
  tick: number;
  // facing is the way that the entity looked at the end of the step
  facing: number;
}

// STEPS_KEPT is how many of the last steps of an entity are kept, for the ones of the ticks that are
// drawn a little after they came.
export const STEPS_KEPT = 8;

// zoneNumberOf is the number of a zone in the world, counted from 1: the number that its map and
// its art are told by, from the ID of the zone engine (the low 56 bits).
export function zoneNumberOf(zoneId: bigint): number {
  return Number(zoneId & ((1n << 56n) - 1n));
}

// SPECIES_PERSON is the species of a person, which the server tells; any other but a townsfolk is a
// monster, drawn with the atlas that the catalog tells for its number.
export const SPECIES_PERSON = 0;
// SPECIES_RABBIT is the species of a rabbit, which the corpse of a rabbit is told as.
export const SPECIES_RABBIT = 1;
// SPECIES_DEER is the species of a deer, which the corpse of a deer is told as.
export const SPECIES_DEER = 3;
// SPECIES_TOWNSFOLK is the species of a townsfolk: a person or an animal of the world that no player
// plays and nobody fights, drawn with its look of the townsfolk, and talked to.
export const SPECIES_TOWNSFOLK = 4;

// isTownsfolk says whether the entity is the body of a townsfolk.
export function isTownsfolk(entity: { character?: { species: number } }): boolean {
  return entity.character?.species === SPECIES_TOWNSFOLK;
}

// VISIBLE_TO_ALL is the visibility of a body that everyone who watches the zonelayer is told of,
// wherever they are; 0 is the ones that see it.
const VISIBLE_TO_ALL = 1;

// CharacterStats are the numbers that a character is by, as the server tells them, and anything can
// change them while it plays.
export interface CharacterStats {
  maxHealth: number;
  maxEnergy: number;
  physicalAttack: number;
  magicAttack: number;
  physicalDefense: number;
  magicDefense: number;
  criticalRateBasisPoints: number;
  criticalDamageBasisPoints: number;
  accuracy: number;
  dodge: number;
  // how far the character goes in a second, in units: how far that is in a tick is worked out by the
  // zone (Collision.stepAt), since the zones have ticks of their own
  walkSpeedPerSecond: number;
  // how many units a second more the character goes while it runs
  runSpeedBonusPerSecond: number;
  // the most stamina, in units; 0 for a character that has none
  maxStamina: number;
  // how far the character sees, in units, from the middle of its body
  sightUnits: number;
  // how far its body reaches from its middle, in units
  radius: number;
  enlightenment: number;
  luck: number;
  // who is told of its body: 0 the ones that see it, VISIBLE_TO_ALL
  visibility: number;
}

// CharacterProgress is how far a character has come: the spiritual qi and the experience, which the
// game adds up, and the cultivation level and the level that they raise.
export interface CharacterProgress {
  spiritualQi: number;
  // the major realm and the minor one in it, as the server counts them from 0
  majorRealm: number;
  minorRealm: number;
  experience: number;
  level: number;
  // the points of potential to spend, and the ones that were spent
  potentialPoints: number;
  potentialSpentPoints: number;
}

// KnownOfCharacter is what the viewer knows of a character beyond what everyone who sees it knows:
// all of it for the character of the viewer, and what the group shares for another of its group
// (the stats it does not know are 0). The server tells it wherever the character is, in sight or not.
interface KnownOfCharacter {
  stats: CharacterStats;
  progress: CharacterProgress;
}

export interface CharacterDetail {
  id: bigint;
  name: string;
  health: number;
  energy: number;
  // stamina is in units, like health: wholePoints (ui/points.ts) says how many points; running is
  // whether the server says the character runs, and the clip that is drawn follows it
  stamina: number;
  running: boolean;
  // stats are all that the viewer knows of them: the public ones for any character, and more for its
  // own and for the characters of its group
  stats: CharacterStats;
  // progress is 0 for a character that is not the viewer's and not of its group
  progress: CharacterProgress;
  // what the character is: 0 a person, 1 a rabbit
  species: number;
  // the form of its species that it is in, from 0: a character may change shape where it stands
  formId: number;
  // the skills that the character owns: it can use a skill only when it owns it
  skills: readonly SkillDetail[];
  // the group that it is in, 0 when it is in none: characters of one group are allies
  groupId: bigint;
  // whether its group shares its sight: the characters of the group see what it sees
  sharesSight: boolean;
  // weaponItemId is the kind of the weapon that it wears, 0 for none: the only thing it wears that is
  // drawn
  weaponItemId: number;
  // lookId is the look that its player chose, 0 for none, and majorRealm its major realm: what it
  // looks like is the two together
  lookId: number;
  majorRealm: number;
}

// NORMAL_ATTACK_SKILL_ID is the kind of skill that is hitting one character within reach.
export const NORMAL_ATTACK_SKILL_ID = 1;
// DRAGON_FLIGHT_SKILL_ID is the kind of skill that charges, then throws dragons at a point, through
// what they hit.
export const DRAGON_FLIGHT_SKILL_ID = 3;

// SkillDetail is a skill that a character owns: its kind alone. What it reaches, its cooldown and
// what it hits, the client works out from the numbers of the configuration (skills/).
export interface SkillDetail {
  skillId: number;
}

// ItemGroup is what a kind of item is for: it is worn, it teaches a skill that is cast or one that
// works by being learned, it is used, or it is only held.
export type ItemGroup = 'equipment' | 'activeSkill' | 'passiveSkill' | 'usable' | 'material' | 'breakthroughPill';

// ItemKind is what the server tells of a kind of item: its group, the slot of the equipment that it
// is worn in (for equipment), the skill that it teaches (0 for none) and the level of a breakthrough
// pill (0 for any other item).
export interface ItemKind {
  itemId: number;
  group: ItemGroup;
  equipmentSlotIndex: number;
  skillId: number;
  pillLevel: number;
}

export interface ItemDetail {
  itemId: number;
  count: number;
}

// StaticDetail is what is known of a static entity (a tree, a rock, a gate): its position is the top
// left corner of its rectangle, and what it blocks is counted from the cell that the position is in.
export interface StaticDetail {
  typeId: number;
  widthCells: number;
  heightCells: number;
  // scale is how big its picture is drawn: 1 is its size
  scale: number;
  // collision is the cells that it blocks as dx, dy, dx, dy, ...
  collision: readonly number[];
}

// Flight is how a thing flies: on the line from origin toward a point, from startUnits to
// rangeUnits from the origin, at speedPerSecond units a second (game/flight.ts works out where).
export interface Flight {
  origin: Point;
  toward: Point;
  startUnits: number;
  rangeUnits: number;
  speedPerSecond: number;
}

// SkillEntityShape is what the skill of a thing in the world told of it, the message of its skill:
// the dragons of dragon flight, flying with the reach of their body.
type SkillEntityShape = { skill: 'dragonFlight'; flight: Flight; radiusUnits: number };

// SkillEntityDetail is a thing that a skill put in the world: its skill, the body of its caster (0n
// when it is gone), when it started on the clock of the client, and what its skill told of it.
export interface SkillEntityDetail {
  skillId: number;
  casterEntityId: bigint;
  startedAt: number;
  shape?: SkillEntityShape;
}

// ShownActivity is something that a character does that lasts (a walk, the charge of a skill, a
// channel), as the server told it, or as the client of the player predicts it at a press of its own.
export interface ShownActivity {
  // number is what the server numbered it by among the activities of the character, 0n for one
  // that the client predicts and the server has not told yet
  number: bigint;
  // kind is the kind of the activity, as skills/activities.ts names them
  kind: number;
  // startedAt is when it started, and endsAt when it ends by itself (none for none), in milliseconds
  // of the clock of the client
  startedAt: number;
  endsAt?: number;
  // predictedSeq is the number of the command that the client predicted it for, which the server
  // answers in its CommandResolved; 0 for one that the server told
  predictedSeq: number;
}

export interface Entity {
  id: bigint;
  x: number;
  y: number;
  radius: number;
  // facing is the way a body looks, 0 to 15: 0 is east and the numbers go round clockwise on the
  // screen, so 4 is south, 8 west and 12 north
  facing: number;
  character?: CharacterDetail;
  item?: ItemDetail;
  static?: StaticDetail;
  // skillEntity is a thing that a skill put in the world
  skillEntity?: SkillEntityDetail;
  // corpse is what a monster left where it died, for a while: what the monster was
  corpse?: { species: number };
  // appeared, for an entity that the server made while the client looked, is the point that it came
  // from and when it came, in milliseconds of the clock of the client: a corpse that was just laid
  // (from its own place) falls over, and an item of loot flies from where its monster died
  appeared?: { from: Point; at: number };
  motion?: Motion;
  // steps are the last steps that the server told of it, the oldest first, the last being motion
  steps?: Motion[];
  // swing is when it last started to cast a skill, in milliseconds of the clock of the client, and
  // the skill
  swing?: { at: number; skillId: number };
  // struckAt is when an attack last hit it, in milliseconds of the clock of the client, for the
  // effect of the hit to show
  struckAt?: number;
  // struckBy is the entity that last hit it with an attack, for the push of the blow to go away from it
  struckBy?: bigint;
  dead: boolean;
  // activities are what the character does that lasts, in the order that they started; none for an
  // entity that is not a character
  activities?: ShownActivity[];
  // hit is the last damage or heal that it got, for an effect to show
  hit?: { at: number; change: number; skillId: number };
}

export interface Exit {
  entityId: bigint;
  minX: number;
  minY: number;
  maxX: number;
  maxY: number;
  toZoneId: bigint;
}

export class ZoneLayerModel {
  zoneId = 0n;
  // staticsVersion goes up each time a static entity of the zonelayer comes, goes, moves or changes
  // what it blocks, so a reader knows to look again
  staticsVersion = 0;
  // viewerCharacterId is 0 when the viewer holds no character in the zonelayer
  viewerCharacterId = 0n;
  viewerEntityId = 0n;
  // sight is how far the character of the viewer sees, in units, as the server tells it: the area
  // around the character that the client holds entities of. 0 when it is not known.
  sight = 0;
  entities = new Map<bigint, Entity>();
  // known is what the viewer knows of the characters beyond what everyone knows, by character ID: its
  // own and the ones of its group, in sight or not, so that a character that comes into sight is
  // given what is known of it
  readonly known = new Map<bigint, KnownOfCharacter>();
  // swingsOfOwnFromServer is true while the server attacks for the player's character (its auto
  // mode): the client did not play those swings when it sent an attack, so the event plays them
  swingsOfOwnFromServer = false;
  // ownAttack is the last attack of the player's character that the server told: whether it hit (a
  // miss begins no cooldown); `count` goes up with each, so a reader knows a new one
  ownAttack?: { count: number; at: number; hit: boolean };
  // tick is the latest tick of the zonelayer that the server told of, with or without events, and
  // tickAt the time on the clock of the client when it came
  tick = 0;
  tickAt = 0;
  // trail is where the player's character was at the end of each tick that it moved in, the newest
  // last: what the server said of it, for what the client predicts to be put right by
  readonly trail: TrailStep[] = [];
  // resolved is the commands of the player that the server said took effect, with the tick they
  // did, the newest last; `resolvedCount` goes up with each, so a reader knows the new ones
  readonly resolved: ResolvedCommand[] = [];
  resolvedCount = 0;
  // own is what the character of the viewer holds, as the server tells the viewer alone
  readonly own = new OwnItems();
  // pickedUp are the items that were just picked up, which fly into the character that picked
  // them; the scene takes each out when it has flown
  readonly pickedUp: PickedUpItem[] = [];
  // inventoryFull is the last time that the server told the viewer that what its character picked
  // up did not all fit: `count` goes up with each, so a reader knows a new one
  inventoryFull?: { count: number; at: number };
  // speech are the lines that characters said and that the scene has not shown yet, the oldest
  // first: the scene takes each out when it shows it
  readonly speech: Speech[] = [];
  // effects are the effects that characters showed and that the scene has not drawn yet, the oldest
  // first: the scene takes each out when it draws it
  readonly effects: CharacterEffect[] = [];
}

// PickedUpItem is an item that was taken off the ground by a character: its kind and count, where
// it lay, the entity that it flies into and the time it was picked, in milliseconds of the clock of
// the client.
export interface PickedUpItem {
  itemId: number;
  count: number;
  from: Point;
  intoEntityId: bigint;
  at: number;
}

interface TrailStep {
  tick: number;
  // where the character was at the end of the tick, and where it was before it
  x: number;
  y: number;
  fromX: number;
  fromY: number;
}

interface ResolvedCommand {
  seq: number;
  tick: number;
  // the entities that it made (dragons, a ring), none when it made nothing
  entityIds: readonly bigint[];
  // refusedByActivityKind is the kind of the activity of the character that refused the command, 0
  // when it took effect
  refusedByActivityKind: number;
}

export class ZoneModel {
  // tickMs is how long a tick of the zone is, in milliseconds, as the server tells it: each zone has
  // its own
  tickMs = 0;
  // widthCells and heightCells are the size in cells, the grain of the walls
  widthCells = 0;
  heightCells = 0;
  // cellUnit is how many units a cell is wide and high, as the server tells it: what the walls are
  // told in, so what a position is looked up in
  cellUnit = 0;
  // walls is one bit for each cell, row by row, the first cell in the lowest bit of the first byte
  walls: Uint8Array = new Uint8Array();
  exits: Exit[] = [];
  // terrain is the cells of each kind of ground (the number of the kind, 1 a road), one bit for each
  // cell like the walls: the kinds add up, a cell may be of several
  terrain = new Map<number, Uint8Array>();
  // speedDeltas is how many units for each second a kind of ground adds to the speed of whoever
  // stands on it, as the server tells in its configuration
  speedDeltas = new Map<number, number>();
  // occupancy is what the static entities of the zonelayer of the player block, besides the walls
  occupancy: Occupancy | undefined;

  // isWall says whether a cell cannot be stood on: it is a wall, a static entity blocks it, or it is
  // outside the map.
  isWall(cellX: number, cellY: number): boolean {
    if (cellX < 0 || cellY < 0 || cellX >= this.widthCells || cellY >= this.heightCells) return true;
    const index = cellY * this.widthCells + cellX;
    if (((this.walls[index >> 3] ?? 0) >> (index & 7)) & 1) return true;
    return this.occupancy?.blocked(cellX, cellY) ?? false;
  }

  // speedDeltaAt is how many units for each second the ground of the cell adds to the speed: the
  // sum of the kinds of ground that it is, 0 outside the map.
  speedDeltaAt(cellX: number, cellY: number): number {
    if (cellX < 0 || cellY < 0 || cellX >= this.widthCells || cellY >= this.heightCells) return 0;
    const index = cellY * this.widthCells + cellX;
    let sum = 0;
    for (const [kind, bits] of this.terrain) {
      if (((bits[index >> 3] ?? 0) >> (index & 7)) & 1) sum += this.speedDeltas.get(kind) ?? 0;
    }
    return sum;
  }

  // isGroundWall says whether a cell is a wall of the map, whatever stands on it.
  isGroundWall(cellX: number, cellY: number): boolean {
    if (cellX < 0 || cellY < 0 || cellX >= this.widthCells || cellY >= this.heightCells) return true;
    const index = cellY * this.widthCells + cellX;
    return ((this.walls[index >> 3] ?? 0) >> (index & 7)) & 1 ? true : false;
  }
}

export interface ChatLine {
  scope: 'zonelayer' | 'zone';
  fromName: string;
  text: string;
  // receivedAt is in milliseconds of the clock of the client
  receivedAt: number;
}

export class WorldModel {
  readonly zoneLayers = new Map<bigint, ZoneLayerModel>();
  readonly zones = new Map<bigint, ZoneModel>();
  readonly chat: ChatLine[] = [];
  // itemKinds are the kinds of item, by their numbers, as the world tells them
  readonly itemKinds = new Map<number, ItemKind>();
  // content is every thing of the content with its properties, as the world tells it
  readonly content = new Content();
  // ownCharacterId is the character that the player plays, as the world tells it (0n: none yet):
  // the client brings it into the world once it is known
  ownCharacterId = 0n;

  // zoneLayerOfSelf is the zonelayer where the character of the player stands: the one whose state
  // names a viewer. The character of the player is known from the state and not from the event
  // PlayerJoined of the world: when what the player subscribes to in the world changes, the
  // client gets a new state and drops the frames that came before it, and that event with them.
  zoneLayerOfSelf(): ZoneLayerModel | undefined {
    for (const layer of this.zoneLayers.values()) {
      if (layer.viewerCharacterId !== 0n) return layer;
    }
    return undefined;
  }

  // selfEntity is the entity of the character of the player.
  selfEntity(): Entity | undefined {
    const layer = this.zoneLayerOfSelf();
    return layer?.entities.get(layer.viewerEntityId);
  }

  zoneOfSelf(): ZoneModel | undefined {
    const layer = this.zoneLayerOfSelf();
    return layer === undefined ? undefined : this.zones.get(layer.zoneId);
  }

  // nameOf is the name of a character that is in a zonelayer that the client follows.
  nameOf(characterId: bigint): string {
    for (const layer of this.zoneLayers.values()) {
      for (const entity of layer.entities.values()) {
        if (entity.character?.id === characterId) return entity.character.name;
      }
    }
    return '?';
  }
}
