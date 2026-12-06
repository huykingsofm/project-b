import { itemLanded } from '../game/items.js';
import { STRIDE } from '../render/pose.js';
import type { Entity, ZoneLayerModel } from '../world/model.js';
import { AUDIO_SOUNDS, type AudioCatalog } from './audioCatalog.js';
import type { SoundCue } from './soundMixer.js';

// STEP_UNITS is how far, in units of the ground, a character walks between two steps that are heard:
// one for each turn of the walk that is drawn, on the same foot, so that a walk is heard calm.
export const STEP_UNITS = STRIDE;
// JUMP_UNITS is how far a character moves at once, in units, for it to be taken as a jump (an exit)
// and not a walk: no step is heard.
const JUMP_UNITS = 200;
// STILL_MS is how long a character stays where it is, in milliseconds, for its next move to start a
// walk, whose first step is heard at once: longer than a tick, between whose moves a frame can see
// none.
export const STILL_MS = 200;

// What is remembered of an entity, to tell what changed since the last frame.
interface EntityMemory {
  x: number;
  y: number;
  // walked is how far it walked since its last step was heard
  walked: number;
  // movedAt is when it last moved, in milliseconds of the clock of the client
  movedAt: number;
  swingAt: number | undefined;
  hitAt: number | undefined;
  dead: boolean;
  // landed is whether it is not an item flying to where it lies
  landed: boolean;
}

// SoundCues finds, frame after frame, what in the zonelayer of the player makes a sound: a step when
// a character starts to walk and for each STEP_UNITS that it walks after, the cast and the hit of a skill (the swing of a character,
// a thing of a skill that another cast, a loss of health), a death, an item that falls on the
// ground (when it lands, after it flew from where a monster died), and, for the player alone, an
// item that comes into the bag and one that is used. What a zonelayer holds when the player first
// sees it, or that comes into sight, makes no sound, but for a thing of a skill or an item that appears.
export class SoundCues {
  private layer: ZoneLayerModel | undefined;
  private readonly memories = new Map<bigint, EntityMemory>();
  // ownCounts is how many of each kind of item the player holds, in the bag and worn
  private ownCounts = new Map<number, number>();
  private readonly ownReadyAt = new Map<number, number>();

  constructor(private readonly catalog: AudioCatalog) {}

  // cuesOf is the sounds that happened in the zonelayer since the last frame, at the time; none the
  // first time that it is seen.
  cuesOf(layer: ZoneLayerModel | undefined, now: number): SoundCue[] {
    const fresh = layer !== this.layer;
    if (fresh) {
      this.layer = layer;
      this.memories.clear();
      this.ownReadyAt.clear();
    }
    if (layer === undefined) return [];
    const cues: SoundCue[] = [];
    for (const entity of layer.entities.values()) {
      const own = entity.id === layer.viewerEntityId;
      const memory = this.memories.get(entity.id);
      if (memory === undefined) {
        const appeared = memoryOf(entity, now);
        this.memories.set(entity.id, appeared);
        if (!fresh) cues.push(...this.appearanceCues(layer, entity, appeared));
        continue;
      }
      cues.push(...this.changeCues(entity, memory, own, now));
    }
    for (const id of this.memories.keys()) {
      if (!layer.entities.has(id)) this.memories.delete(id);
    }
    const self = layer.entities.get(layer.viewerEntityId);
    if (self !== undefined) cues.push(...this.ownCues(layer, self, fresh));
    return cues;
  }

  // appearanceCues are the sounds of an entity that the player sees for the first time: a thing of a
  // skill that another cast, and an item that lies on the ground (one that flies is heard when it
  // lands).
  private appearanceCues(layer: ZoneLayerModel, entity: Entity, memory: EntityMemory): SoundCue[] {
    const at = { x: entity.x, y: entity.y };
    if (entity.skillEntity !== undefined) {
      const castByPlayer = layer.resolved.some((command) => command.entityIds.includes(entity.id));
      const cast = this.catalog.soundsOfSkill(entity.skillEntity.skillId).cast;
      return castByPlayer || cast === undefined ? [] : [{ soundId: cast, at, own: false }];
    }
    if (entity.item !== undefined && memory.landed) return [{ soundId: AUDIO_SOUNDS.itemLand, at, own: false }];
    return [];
  }

  // changeCues are the sounds of what changed in an entity since the last frame, which it remembers.
  private changeCues(entity: Entity, memory: EntityMemory, own: boolean, now: number): SoundCue[] {
    const cues: SoundCue[] = [];
    const at = { x: entity.x, y: entity.y };
    const moved = Math.hypot(entity.x - memory.x, entity.y - memory.y);
    const startsWalk = moved > 0 && moved < JUMP_UNITS && now - memory.movedAt >= STILL_MS;
    memory.walked = moved >= JUMP_UNITS || startsWalk ? 0 : memory.walked + moved;
    if (moved > 0) memory.movedAt = now;
    memory.x = entity.x;
    memory.y = entity.y;
    if (entity.character !== undefined && (startsWalk || memory.walked >= STEP_UNITS)) {
      memory.walked %= STEP_UNITS;
      cues.push({ soundId: AUDIO_SOUNDS.step, at, own });
    }
    if (entity.swing !== undefined && entity.swing.at !== memory.swingAt) {
      memory.swingAt = entity.swing.at;
      const cast = this.catalog.soundsOfSkill(entity.swing.skillId).cast;
      if (cast !== undefined) cues.push({ soundId: cast, at, own });
    }
    if (entity.hit !== undefined && entity.hit.at !== memory.hitAt) {
      memory.hitAt = entity.hit.at;
      const hit = this.catalog.soundsOfSkill(entity.hit.skillId).hit;
      if (entity.hit.change < 0 && hit !== undefined) cues.push({ soundId: hit, at, own });
    }
    if (entity.dead && !memory.dead) cues.push({ soundId: AUDIO_SOUNDS.death, at, own });
    memory.dead = entity.dead;
    if (!memory.landed && itemLanded(entity, now)) {
      memory.landed = true;
      cues.push({ soundId: AUDIO_SOUNDS.itemLand, at, own: false });
    }
    return cues;
  }

  // ownCues are the sounds of the player's own items: one that came into the bag (picked up), and
  // one that was used.
  private ownCues(layer: ZoneLayerModel, self: Entity, fresh: boolean): SoundCue[] {
    const cues: SoundCue[] = [];
    const at = { x: self.x, y: self.y };
    const counts = new Map<number, number>();
    for (const slot of [...layer.own.inventory, ...layer.own.equipment]) {
      if (slot.count > 0) counts.set(slot.itemId, (counts.get(slot.itemId) ?? 0) + slot.count);
    }
    const cameIn = [...counts].some(([itemId, count]) => count > (this.ownCounts.get(itemId) ?? 0));
    if (!fresh && cameIn) cues.push({ soundId: AUDIO_SOUNDS.pickup, at, own: true });
    this.ownCounts = counts;
    for (const [itemId, { readyAt }] of layer.own.itemCooldowns) {
      const before = this.ownReadyAt.get(itemId);
      this.ownReadyAt.set(itemId, readyAt);
      if (fresh || (before !== undefined && readyAt <= before)) continue;
      const use = this.catalog.useSoundOfItem(itemId);
      if (use !== undefined) cues.push({ soundId: use, at, own: true });
    }
    return cues;
  }
}

// memoryOf is what is remembered of an entity as it is at the time.
function memoryOf(entity: Entity, now: number): EntityMemory {
  return {
    x: entity.x, y: entity.y, walked: 0, movedAt: -Infinity, swingAt: entity.swing?.at, hitAt: entity.hit?.at,
    dead: entity.dead, landed: entity.item === undefined || itemLanded(entity, now),
  };
}
