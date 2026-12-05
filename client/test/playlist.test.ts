import { describe, expect, it } from 'vitest';
import { Playlist } from '../src/audio/playlist.js';

// randomOf hands out the numbers in turn, again and again.
function randomOf(numbers: number[]): () => number {
  let index = 0;
  return () => numbers[index++ % numbers.length] as number;
}

describe('a playlist', () => {
  it('plays every song once in a round, in the order of the random numbers', () => {
    const playlist = new Playlist(['a', 'b', 'c'], randomOf([0, 0]));
    const round = [playlist.next(), playlist.next(), playlist.next()];

    expect([...round].sort()).toEqual(['a', 'b', 'c']);
    expect(round).toEqual(['b', 'c', 'a']);
  });

  it('never plays a song twice in a row, not even from one round to the next', () => {
    for (let seed = 0; seed < 50; seed++) {
      let state = seed + 1;
      const random = () => {
        state = (state * 16807) % 2147483647;
        return (state - 1) / 2147483646;
      };
      const playlist = new Playlist(['a', 'b', 'c', 'd'], random);
      let last: string | undefined;
      for (let played = 0; played < 40; played++) {
        const song = playlist.next();
        expect(song).not.toBe(last);
        last = song;
      }
    }
  });

  it('turns a round whose first song played last', () => {
    // the first round is b, a; the second would start with a, the one that played last
    const playlist = new Playlist(['a', 'b'], randomOf([0, 0.99, 0]));

    expect([playlist.next(), playlist.next(), playlist.next(), playlist.next()]).toEqual(['b', 'a', 'b', 'a']);
  });

  it('plays the one song again and again, and nothing when it has none', () => {
    const one = new Playlist(['a'], Math.random);

    expect([one.next(), one.next()]).toEqual(['a', 'a']);
    expect(new Playlist([], Math.random).next()).toBeUndefined();
  });
});
