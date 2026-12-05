// The catalog of the music (plan/en/art-storage.md#music): the URL of each song by its ID
// (`music/<id>`), and the playlist of each zone by its number. The client names no song in its
// code, only the zones.

// MUSIC_CATALOG_URL is where the catalog is: the CDN of the music in a build
// (`VITE_MUSIC_CATALOG_URL`), and the one that `npm run dev` serves from the songs on the disk
// otherwise.
export const MUSIC_CATALOG_URL: string =
  import.meta.env.VITE_MUSIC_CATALOG_URL ?? '/music/catalog.json';

// MusicCatalogDocument is the catalog as tools/musicpush writes it.
export interface MusicCatalogDocument {
  songs: Record<string, { url: string }>;
  zones: Record<string, string[]>;
}

// MusicCatalog is the catalog of the music, checked: every song of a playlist is in it.
export class MusicCatalog {
  private readonly playlists = new Map<number, readonly string[]>();

  // the constructor throws an error that names the first song of a playlist that the catalog has not
  constructor(document: MusicCatalogDocument) {
    for (const [zone, songIds] of Object.entries(document.zones)) {
      this.playlists.set(Number(zone), songIds.map((songId) => {
        const song = document.songs[songId];
        if (song === undefined) {
          throw new Error(`the playlist of the zone ${zone} names the song ${songId}, which the catalog has not`);
        }
        return song.url;
      }));
    }
  }

  // songsOfZone is the URLs of the songs of the playlist of the zone with the number, in the order of
  // the catalog; none for a zone that is silent.
  songsOfZone(zoneNumber: number): readonly string[] {
    return this.playlists.get(zoneNumber) ?? [];
  }
}

// loadMusicCatalog reads the catalog of the music at the URL.
export async function loadMusicCatalog(url: string): Promise<MusicCatalog> {
  const response = await fetch(url, { cache: 'no-cache' });
  if (!response.ok) throw new Error(`the catalog of the music at ${url} was not loaded: ${response.status}`);
  return new MusicCatalog((await response.json()) as MusicCatalogDocument);
}
