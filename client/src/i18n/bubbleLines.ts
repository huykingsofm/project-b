import { BUBBLE_KIND_NAMES, cutToLetters, SPOKEN_KINDS, type Speech, type SpokenKind } from '../game/speech.js';
import vi from './vi.json';
import type { ClientKey } from './clientWords.js';

// BUBBLE_LINES are the keys of the lines that a character says for each kind, in order
// (`ui.bubble.<kind>.<n>`, n from 1): the lines are words of the client, in each language.
export const BUBBLE_LINES = ((): Record<SpokenKind, readonly ClientKey[]> => {
  const lines = {} as Record<SpokenKind, readonly ClientKey[]>;
  for (const kind of SPOKEN_KINDS) {
    const prefix = `ui.bubble.${BUBBLE_KIND_NAMES[kind]}.`;
    lines[kind] = (Object.keys(vi) as ClientKey[]).filter((key) => key.startsWith(prefix))
      .sort((a, b) => Number(a.slice(prefix.length)) - Number(b.slice(prefix.length)));
  }
  return lines;
})();

// bubbleLineKeyOf is the key of the line of the kind that the variant names: the variant counted
// round the lines that the kind has; none for a kind that has no line.
export function bubbleLineKeyOf(kind: SpokenKind, variant: number): ClientKey | undefined {
  const keys = BUBBLE_LINES[kind];
  return keys[variant % keys.length];
}

// bubbleLineTextOf is the line of the kind and the variant written by `write`, cut to the letters that a
// bubble shows; nothing for a kind that has no line.
export function bubbleLineTextOf(
  kind: SpokenKind, variant: number, write: (key: ClientKey) => string,
): string | undefined {
  const key = bubbleLineKeyOf(kind, variant);
  return key === undefined ? undefined : cutToLetters(write(key));
}

// bubbleTextOfSpeech is the text that a bubble shows for a line that was said: the typed text, or the
// line of its kind and variant in the language of the words.
export function bubbleTextOfSpeech(
  speech: Speech, words: { t(key: ClientKey): string },
): string | undefined {
  const { line } = speech;
  if ('text' in line) return line.text;
  return bubbleLineTextOf(line.kind, line.variant, (key) => words.t(key));
}
