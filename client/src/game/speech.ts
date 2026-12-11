import { BubbleKind } from '../proto/game/v1/game_pb.js';

// The lines that show in a bubble over a character (plan/en/chat-bubbles.md): said at random by a
// character that has stood idle, said for an event of its life, or typed in the chat. The server
// tells only which kind of line and the number of its variant, and each client writes the line in its
// own language.

// MAX_BUBBLE_LETTERS is the most letters that a bubble shows: a text that is longer is shown as
// BLA_BLA, and a line of the table of the words is not longer.
export const MAX_BUBBLE_LETTERS = 24;
export const BLA_BLA = 'bla bla';

// SpokenKind is a kind of line that a character says, which is every kind but the one that is none.
export type SpokenKind = Exclude<BubbleKind, BubbleKind.UNSPECIFIED>;

// BUBBLE_KIND_NAMES is the name of each kind in the keys of the words (`ui.bubble.<name>.<n>`).
export const BUBBLE_KIND_NAMES: Readonly<Record<SpokenKind, string>> = {
  [BubbleKind.IDLE]: 'idle',
  [BubbleKind.ATTACK]: 'attack',
  [BubbleKind.HURT]: 'hurt',
  [BubbleKind.KILL]: 'kill',
  [BubbleKind.LOW_HEALTH]: 'low_health',
  [BubbleKind.DEATH]: 'death',
  [BubbleKind.RESPAWN]: 'respawn',
  [BubbleKind.LEARN_SKILL]: 'learn_skill',
  [BubbleKind.BREAKTHROUGH_SUCCESS]: 'breakthrough_success',
  [BubbleKind.BREAKTHROUGH_FAILURE]: 'breakthrough_failure',
};

// SPOKEN_KINDS are the kinds of line, in the order of the register.
export const SPOKEN_KINDS = (Object.keys(BUBBLE_KIND_NAMES) as unknown as string[])
  .map(Number) as SpokenKind[];

// Speech is a line that a character said, as the zonelayer tells it to the scene: of the entity,
// at the time on the clock of the client, and either a line of a kind and a variant (written in the
// language of whoever reads) or the text that was typed (already short).
export interface Speech {
  entityId: bigint;
  at: number;
  line: { kind: SpokenKind; variant: number } | { text: string };
}

// bubbleTextOf is what a text typed in the chat shows in a bubble: itself, trimmed, when it is short
// enough, else BLA_BLA; nothing for a text with no letters.
export function bubbleTextOf(typed: string): string | undefined {
  const text = typed.trim();
  if (text === '') return undefined;
  return Array.from(text).length > MAX_BUBBLE_LETTERS ? BLA_BLA : text;
}

// cutToLetters keeps the first MAX_BUBBLE_LETTERS letters of a text.
export function cutToLetters(text: string): string {
  return Array.from(text).slice(0, MAX_BUBBLE_LETTERS).join('');
}
