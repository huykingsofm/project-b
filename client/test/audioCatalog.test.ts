import { describe, expect, it } from 'vitest';
import { AUDIO_SOUNDS, AudioCatalog, type AudioCatalogDocument } from '../src/audio/audioCatalog.js';

// aDocument is a catalog that has every sound that the client names, with what is given over it.
function aDocument(over: Partial<AudioCatalogDocument> = {}): AudioCatalogDocument {
  const sounds = Object.fromEntries(Object.values(AUDIO_SOUNDS).map((soundId) => [soundId, { url: `https://cdn/${soundId}.ogg` }]));
  return { songs: {}, zones: {}, sounds, skills: {}, items: {}, ...over };
}

describe('the catalog of the audio', () => {
  it('gives the URLs of the songs of a zone, and none for a zone that is silent', () => {
    const catalog = new AudioCatalog(aDocument({
      songs: { 'music/a': { url: 'https://cdn/a.ogg' }, 'music/b': { url: 'https://cdn/b.ogg' } },
      zones: { 1: ['music/b', 'music/a'] },
    }));

    expect(catalog.songsOfZone(1)).toEqual(['https://cdn/b.ogg', 'https://cdn/a.ogg']);
    expect(catalog.songsOfZone(2)).toEqual([]);
  });

  it('refuses a playlist that names a song that it has not, with its ID', () => {
    expect(() => new AudioCatalog(aDocument({ zones: { 1: ['music/z'] } }))).toThrow('music/z');
  });

  it('gives the sounds of a skill and an item by their numbers, and none for one that is silent', () => {
    const document = aDocument();
    document.sounds['sfx/swing'] = { url: 'https://cdn/swing.ogg' };
    document.skills = { 1: { cast: 'sfx/swing' } };
    document.items = { 11: { use: 'sfx/swing' } };
    const catalog = new AudioCatalog(document);

    expect(catalog.soundsOfSkill(1)).toEqual({ cast: 'sfx/swing' });
    expect(catalog.soundsOfSkill(2)).toEqual({});
    expect(catalog.useSoundOfItem(11)).toBe('sfx/swing');
    expect(catalog.useSoundOfItem(12)).toBeUndefined();
    expect(catalog.soundUrls().get('sfx/swing')).toBe('https://cdn/swing.ogg');
  });

  it('refuses a sound that a skill or the client names and that it has not, with its ID', () => {
    expect(() => new AudioCatalog(aDocument({ skills: { 1: { hit: 'sfx/boom' } } }))).toThrow('sfx/boom');
    const document = aDocument();
    delete document.sounds[AUDIO_SOUNDS.step];
    expect(() => new AudioCatalog(document)).toThrow(AUDIO_SOUNDS.step);
  });
});
