// The catalog of the audio (plan/en/art-storage.md#music): the URL of each song (`music/<id>`) and
// sound (`sfx/<id>`) by its ID, the playlist of each zone by its number, and the sounds of each
// skill and item by its number. The client names no song in its code, and of the sounds only the
// ones that belong to no skill or item (AUDIO_SOUNDS).

import { catalogUrlOf } from '../media/mediaUrl.js';

// AUDIO_CATALOG_URL is where the catalog of the audio is, in the folder `audio/` of the media.
export const AUDIO_CATALOG_URL: string = catalogUrlOf('audio/');

// AUDIO_SOUNDS are the IDs of the sounds that the client names itself, by what they are for.
export const AUDIO_SOUNDS = {
  step: 'sfx/step',
  death: 'sfx/death',
  pickup: 'sfx/pickup',
  itemLand: 'sfx/item-land',
  panelOpen: 'sfx/ui-open',
  panelClose: 'sfx/ui-close',
  talismanUse: 'sfx/talisman-use',
  bubble: 'sfx/ui-bubble',
  levelUp: 'sfx/level-up',
  breakthroughSuccess: 'sfx/breakthrough-success',
  breakthroughFailure: 'sfx/breakthrough-failure',
} as const;

// SkillSounds are the IDs of the sounds of a skill: when it is cast and when it hits; either may be
// none.
export interface SkillSounds {
  cast?: string;
  hit?: string;
}

// AudioCatalogDocument is the catalog as tools/worldpush writes it.
export interface AudioCatalogDocument {
  songs: Record<string, { url: string }>;
  zones: Record<string, string[]>;
  sounds: Record<string, { url: string }>;
  skills: Record<string, SkillSounds>;
  items: Record<string, { use?: string }>;
}

// AudioCatalog is the catalog of the audio, checked: every song of a playlist, every sound that a
// skill or an item names and every sound that the client names is in it.
export class AudioCatalog {
  private readonly playlists = new Map<number, readonly string[]>();

  // the constructor throws an error that names the first song or sound that the catalog has not
  constructor(private readonly document: AudioCatalogDocument) {
    for (const [zone, songIds] of Object.entries(document.zones)) {
      this.playlists.set(Number(zone), songIds.map((songId) => {
        const song = document.songs[songId];
        if (song === undefined) {
          throw new Error(`the playlist of the zone ${zone} names the song ${songId}, which the catalog has not`);
        }
        return song.url;
      }));
    }
    const named = [
      ...Object.values(AUDIO_SOUNDS),
      ...Object.values(document.skills).flatMap((sounds) => [sounds.cast, sounds.hit]),
      ...Object.values(document.items).map((sounds) => sounds.use),
    ];
    for (const soundId of named) {
      if (soundId !== undefined && document.sounds[soundId] === undefined) {
        throw new Error(`the sound ${soundId} is named, but the catalog has not`);
      }
    }
  }

  // songsOfZone is the URLs of the songs of the playlist of the zone with the number, in the order of
  // the catalog; none for a zone that is silent.
  songsOfZone(zoneNumber: number): readonly string[] {
    return this.playlists.get(zoneNumber) ?? [];
  }

  // soundUrls are the URLs of every sound, by its ID.
  soundUrls(): ReadonlyMap<string, string> {
    return new Map(Object.entries(this.document.sounds).map(([soundId, sound]) => [soundId, sound.url]));
  }

  // soundsOfSkill are the sounds of the skill with the number: none for a skill that is silent.
  soundsOfSkill(skillId: number): SkillSounds {
    return this.document.skills[String(skillId)] ?? {};
  }

  // useSoundOfItem is the sound of using the item with the number, if it has one.
  useSoundOfItem(itemId: number): string | undefined {
    return this.document.items[String(itemId)]?.use;
  }
}

// loadAudioCatalog reads the catalog of the audio at the URL.
export async function loadAudioCatalog(url: string): Promise<AudioCatalog> {
  const response = await fetch(url, { cache: 'no-cache' });
  if (!response.ok) throw new Error(`the catalog of the audio at ${url} was not loaded: ${response.status}`);
  return new AudioCatalog((await response.json()) as AudioCatalogDocument);
}
