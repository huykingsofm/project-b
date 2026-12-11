import { describe, expect, it } from 'vitest';
import { BLA_BLA, BUBBLE_KIND_NAMES, bubbleTextOf, cutToLetters, MAX_BUBBLE_LETTERS, SPOKEN_KINDS } from '../src/game/speech.js';
import { BUBBLE_LINES, bubbleLineKeyOf, bubbleLineTextOf, bubbleTextOfSpeech } from '../src/i18n/bubbleLines.js';
import { CLIENT_WORDS } from '../src/i18n/clientWords.js';

describe('the text of a bubble', () => {
  it('is a typed text trimmed, bla bla when it is too long, and nothing when it is empty', () => {
    expect(bubbleTextOf('  hi there ')).toBe('hi there');
    expect(bubbleTextOf('a'.repeat(MAX_BUBBLE_LETTERS))).toBe('a'.repeat(MAX_BUBBLE_LETTERS));
    expect(bubbleTextOf('a'.repeat(MAX_BUBBLE_LETTERS + 1))).toBe(BLA_BLA);
    expect(bubbleTextOf('   ')).toBeUndefined();
  });

  it('counts the letters of a text, not the units of its encoding', () => {
    const letters = 'ạ'.repeat(MAX_BUBBLE_LETTERS);

    expect(bubbleTextOf(letters)).toBe(letters);
    expect(cutToLetters(`${letters}ạạ`)).toBe(letters);
  });
});

describe('the lines that characters say', () => {
  it('are at least three for each kind, in each language, and none longer than a bubble shows', () => {
    for (const kind of SPOKEN_KINDS) {
      const keys = BUBBLE_LINES[kind];
      expect(keys.length, BUBBLE_KIND_NAMES[kind]).toBeGreaterThanOrEqual(3);
      for (const words of Object.values(CLIENT_WORDS)) {
        for (const key of keys) {
          expect(Array.from(words[key]).length, key).toBeLessThanOrEqual(MAX_BUBBLE_LETTERS);
        }
      }
    }
  });

  it('are picked by the variant, taken round the lines that the kind has', () => {
    const [kind] = SPOKEN_KINDS;
    if (kind === undefined) throw new Error('no kind');
    const keys = BUBBLE_LINES[kind];

    expect(bubbleLineKeyOf(kind, 0)).toBe(keys[0]);
    expect(bubbleLineKeyOf(kind, keys.length + 1)).toBe(keys[1]);
    expect(bubbleLineTextOf(kind, 1, (key) => `<${key}>`)).toBe(`<${keys[1]}>`);
  });

  it('are written in the language of the words, and a typed text is shown as it is', () => {
    const words = { t: (key: string) => key.toUpperCase() };

    expect(bubbleTextOfSpeech({ entityId: 1n, at: 0, line: { text: 'hello' } }, words)).toBe('hello');
    const [kind] = SPOKEN_KINDS;
    if (kind === undefined) throw new Error('no kind');
    expect(bubbleTextOfSpeech({ entityId: 1n, at: 0, line: { kind, variant: 0 } }, words)).toBe(
      BUBBLE_LINES[kind][0]?.toUpperCase(),
    );
  });
});
