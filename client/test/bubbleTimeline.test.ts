import { describe, expect, it } from 'vitest';
import {
  BLIP_GAP_MS, BubbleTimeline, FADE_MS, FINISH_MS, HOLD_MS, LETTER_MS, QUEUE_LINES,
} from '../src/render/bubbleTimeline.js';

describe('the time of a bubble', () => {
  it('writes a line letter by letter and begins with one letter at once', () => {
    const timeline = new BubbleTimeline();
    timeline.say('abcd', 1000);

    expect(timeline.step(1000)).toMatchObject({ began: 'abcd', shown: 'a', alpha: 1, alive: true });
    expect(timeline.step(1000 + LETTER_MS * 2).shown).toBe('abc');
    expect(timeline.step(1000 + LETTER_MS * 3)).toMatchObject({ began: undefined, shown: 'abcd' });
  });

  it('stays five seconds after the last letter, fades in the last half second, and goes', () => {
    const timeline = new BubbleTimeline();
    timeline.say('ab', 0);
    timeline.step(0);
    const lastLetterAt = LETTER_MS;

    expect(timeline.step(lastLetterAt + HOLD_MS - FADE_MS - 1)).toMatchObject({ shown: 'ab', alpha: 1, alive: true });
    expect(timeline.step(lastLetterAt + HOLD_MS - FADE_MS / 2).alpha).toBeCloseTo(0.5);
    expect(timeline.step(lastLetterAt + HOLD_MS).alive).toBe(false);
  });

  it('ticks for the letters that come, not for spaces, and not twice within a short time', () => {
    const timeline = new BubbleTimeline();
    timeline.say('abc d', 0);

    expect(timeline.step(0).blip).toBe(true);
    expect(timeline.step(LETTER_MS).blip).toBe(false);
    expect(timeline.step(LETTER_MS * 2).blip).toBe(true);
    expect(timeline.step(LETTER_MS * 3).blip).toBe(false);
    expect(timeline.step(LETTER_MS * 3 + BLIP_GAP_MS).blip).toBe(true);

    const spaces = new BubbleTimeline();
    spaces.say('a   b', 0);
    spaces.step(0);
    expect(spaces.step(LETTER_MS * 3).blip).toBe(false);
  });

  it('shows a line that is on whole in a moment when another comes, and then writes the other', () => {
    const timeline = new BubbleTimeline();
    timeline.say('abcdefgh', 0);
    timeline.step(0);
    timeline.say('xy', LETTER_MS);

    const midway = timeline.step(LETTER_MS + FINISH_MS / 2);
    expect(midway.shown.length).toBeGreaterThan(1);
    expect(midway.shown).toBe('abcdefgh'.slice(0, midway.shown.length));
    const next = timeline.step(LETTER_MS + FINISH_MS);
    expect(next).toMatchObject({ began: 'xy', shown: 'x' });
  });

  it('puts a line that comes after one that is all written in its place at once', () => {
    const timeline = new BubbleTimeline();
    timeline.say('ab', 0);
    timeline.step(LETTER_MS);
    timeline.say('cd', 1000);

    expect(timeline.step(1000)).toMatchObject({ began: 'cd', shown: 'c', alpha: 1 });
  });

  it('keeps the newest lines of a burst, no more than the queue holds', () => {
    const timeline = new BubbleTimeline();
    timeline.say('first', 0);
    timeline.step(0);
    for (let each = 0; each < QUEUE_LINES + 2; each++) timeline.say(`line${each}`, 1);
    const began: string[] = [];
    for (let now = 1; now < 3000; now += 10) {
      const frame = timeline.step(now);
      if (frame.began !== undefined) began.push(frame.began);
    }

    expect(began).toEqual(['line2', 'line3', 'line4']);
  });
});
