import { BubbleKind } from '../proto/game/v1/game_pb.js';
import type { ZoneLayerModel } from '../world/model.js';
import { activityTagged } from '../skills/activities.js';
import type { SpokenKind } from './speech.js';

// When the character of the player says a line over its head (plan/en/chat-bubbles.md): at random
// once it has stood idle for long, and for each event of its life. The client decides, and tells the
// server, which tells whoever sees the character.

// IDLE_FIRST_MS is how long the character stands idle before it says its first line at random, and
// IDLE_REPEAT_MS how long after each line it says another, while it stays idle.
export const IDLE_FIRST_MS = 60_000;
export const IDLE_REPEAT_MS = 10_000;
// SAME_KIND_GAP_MS is the least time between two lines of one kind.
export const SAME_KIND_GAP_MS = 5_000;
// LOW_HEALTH_RATIO is the part of its health under which a character says that it is low.
export const LOW_HEALTH_RATIO = 0.25;
// SAY_CHANCE is the chance that an event makes the character say a line, by kind: the events that
// happen often in a fight say little (the more often, the smaller the chance), so that the bubbles
// are not noise; the rare ones always say.
export const SAY_CHANCE: Readonly<Record<SpokenKind, number>> = {
  [BubbleKind.IDLE]: 1,
  [BubbleKind.ATTACK]: 0.01,
  [BubbleKind.HURT]: 0.01,
  [BubbleKind.KILL]: 0.1,
  [BubbleKind.LOW_HEALTH]: 1,
  [BubbleKind.DEATH]: 1,
  [BubbleKind.RESPAWN]: 1,
  [BubbleKind.LEARN_SKILL]: 1,
  [BubbleKind.BREAKTHROUGH_SUCCESS]: 1,
  [BubbleKind.BREAKTHROUGH_FAILURE]: 1,
};
// VARIANT_RANGE is how many numbers a variant is drawn from: each kind takes it round its lines.
export const VARIANT_RANGE = 1 << 16;
// FIGHT_MS is how long after its last attack the character is taken to be fighting, and a monster that
// dies in that time to be killed by it; MOVE_MS how long after its last step it is taken to walk.
const FIGHT_MS = 2_000;
const MOVE_MS = 500;

// SpeechInput is what the character is and what happened to it, as the lines are decided from.
export interface SpeechInput {
  alive: boolean;
  // healthRatio is its health over its greatest, from 0 to 1
  healthRatio: number;
  // busy is whether it walks, fights, casts or is in seclusion: a character that is not idle
  busy: boolean;
  // attackCount, killCount and skillCount go up with each attack that it made, each monster that
  // died by its hand and each skill that it came to own; hurtAt is when it last lost health
  attackCount: number;
  killCount: number;
  skillCount: number;
  hurtAt: number | undefined;
  // breakthrough is the last that it tried: whether it went through, and when
  breakthrough: { success: boolean; at: number } | undefined;
}

// SpeechRequest is a line that the character says: its kind and the variant that was picked.
export interface SpeechRequest {
  kind: SpokenKind;
  variant: number;
}

// OwnSpeech decides, frame after frame, what the character says. It says at most one line for each
// look, of the first of what happened in the order of the list below (a death before a hurt) that
// wins its chance (SAY_CHANCE), and no kind twice within SAME_KIND_GAP_MS; the first look says nothing, and a character that does
// something other than idle starts its idle again.
export class OwnSpeech {
  private before: SpeechInput | undefined;
  private idleSince = 0;
  private nextIdleAt = 0;
  private readonly saidAt = new Map<SpokenKind, number>();

  constructor(private readonly random: () => number) {}

  update(input: SpeechInput, now: number): SpeechRequest[] {
    const before = this.before;
    this.before = input;
    if (before === undefined) {
      this.restartIdle(now);
      return [];
    }
    const happened = happenedTo(before, input);
    if (!input.alive || input.busy || happened.length > 0) this.restartIdle(now);
    let kind = happened.find((each) => this.mayBeSaid(each, now) && this.random() < SAY_CHANCE[each]);
    if (kind === undefined && input.alive && !input.busy && now >= this.nextIdleAt) {
      kind = BubbleKind.IDLE;
      this.nextIdleAt = now + IDLE_REPEAT_MS;
    }
    if (kind === undefined) return [];
    this.saidAt.set(kind, now);
    return [{ kind, variant: Math.floor(this.random() * VARIANT_RANGE) }];
  }

  private restartIdle(now: number): void {
    this.idleSince = now;
    this.nextIdleAt = this.idleSince + IDLE_FIRST_MS;
  }

  private mayBeSaid(kind: SpokenKind, now: number): boolean {
    const last = this.saidAt.get(kind);
    return last === undefined || now - last >= SAME_KIND_GAP_MS;
  }
}

// happenedTo is the kinds of line that what changed between two looks calls for, the ones that
// matter more first.
function happenedTo(before: SpeechInput, input: SpeechInput): SpokenKind[] {
  const kinds: SpokenKind[] = [];
  if (before.alive && !input.alive) kinds.push(BubbleKind.DEATH);
  if (!before.alive && input.alive) kinds.push(BubbleKind.RESPAWN);
  if (!input.alive) return kinds;
  const tried = input.breakthrough;
  if (tried !== undefined && tried.at !== before.breakthrough?.at) {
    kinds.push(tried.success ? BubbleKind.BREAKTHROUGH_SUCCESS : BubbleKind.BREAKTHROUGH_FAILURE);
  }
  if (input.skillCount > before.skillCount) kinds.push(BubbleKind.LEARN_SKILL);
  if (input.killCount > before.killCount) kinds.push(BubbleKind.KILL);
  if (before.healthRatio >= LOW_HEALTH_RATIO && input.healthRatio < LOW_HEALTH_RATIO) {
    kinds.push(BubbleKind.LOW_HEALTH);
  }
  if (input.hurtAt !== undefined && input.hurtAt !== before.hurtAt) kinds.push(BubbleKind.HURT);
  if (input.attackCount > before.attackCount) kinds.push(BubbleKind.ATTACK);
  return kinds;
}

// OwnSpeechReader reads a SpeechInput from the zonelayer of the player, frame after frame: it holds
// what it needs to see what is new (a monster that died, each attack counted once).
export class OwnSpeechReader {
  private layer: ZoneLayerModel | undefined;
  private readonly seenDead = new Set<bigint>();
  private killCount = 0;

  // read is the input of the character of the player at the time, or nothing while it has none here.
  read(layer: ZoneLayerModel | undefined, now: number): SpeechInput | undefined {
    if (layer !== this.layer) {
      this.layer = layer;
      this.seenDead.clear();
    }
    const self = layer?.entities.get(layer.viewerEntityId);
    const detail = self?.character;
    if (layer === undefined || self === undefined || detail === undefined) return undefined;
    const fighting = layer.ownAttack !== undefined && now - layer.ownAttack.at < FIGHT_MS;
    for (const entity of layer.entities.values()) {
      if (!entity.dead || entity.id === self.id || entity.character === undefined) continue;
      if (this.seenDead.has(entity.id)) continue;
      this.seenDead.add(entity.id);
      if (fighting) this.killCount++;
    }
    const lastStep = self.motion === undefined ? undefined : now - self.motion.startedAt;
    const walking = lastStep !== undefined && lastStep < MOVE_MS;
    const casting = self.swing !== undefined && now - self.swing.at < FIGHT_MS;
    const inSeclusion = activityTagged(self.activities, 'seclusion') !== undefined;
    const maxHealth = detail.stats.maxHealth;
    return {
      alive: !self.dead && detail.health > 0,
      healthRatio: maxHealth > 0 ? detail.health / maxHealth : 1,
      busy: walking || fighting || casting || inSeclusion || (self.activities?.length ?? 0) > 0,
      attackCount: layer.ownAttack?.count ?? 0,
      killCount: this.killCount,
      skillCount: detail.skills.length,
      hurtAt: self.hit !== undefined && self.hit.change < 0 ? self.hit.at : undefined,
      breakthrough: layer.own.lastBreakthrough,
    };
  }
}
