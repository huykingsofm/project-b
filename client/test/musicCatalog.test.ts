import { describe, expect, it } from 'vitest';
import { MusicCatalog } from '../src/audio/musicCatalog.js';

describe('the catalog of the music', () => {
  it('gives the URLs of the songs of a zone, and none for a zone that is silent', () => {
    const catalog = new MusicCatalog({
      songs: { 'music/a': { url: 'https://cdn/a.ogg' }, 'music/b': { url: 'https://cdn/b.ogg' } },
      zones: { 1: ['music/b', 'music/a'] },
    });

    expect(catalog.songsOfZone(1)).toEqual(['https://cdn/b.ogg', 'https://cdn/a.ogg']);
    expect(catalog.songsOfZone(2)).toEqual([]);
  });

  it('refuses a playlist that names a song that it has not, with its ID', () => {
    expect(() => new MusicCatalog({ songs: {}, zones: { 1: ['music/z'] } })).toThrow('music/z');
  });
});
