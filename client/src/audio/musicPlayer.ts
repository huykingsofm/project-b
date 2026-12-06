import { Playlist } from './playlist.js';

// FADE_OUT_MS is how long the song that plays takes to fade out when the zone changes, in
// milliseconds, before the playlist of the new zone starts.
export const FADE_OUT_MS = 1500;

// SongOutput is what plays one song at a time: an <audio> of the page (audioElementOutput), or a
// stand-in in a test.
export interface SongOutput {
  // play starts the song at the URL, in place of the one that played
  play(url: string): void;
  stop(): void;
  // setVolume sets how loud it plays, from 0 to 1
  setVolume(volume: number): void;
  // onEnded calls the listener when a song has played to its end, and onFailed when a song cannot
  // be played
  onEnded(listener: () => void): void;
  onFailed(listener: (url: string, error: unknown) => void): void;
}

// MusicPlayer plays the playlist of the zone that the player's character is in, shuffled, song after
// song. When the zone changes, the song that plays fades out over FADE_OUT_MS and the playlist of the
// new zone starts; a zone with no playlist is silent, and coming back to the zone that plays changes
// nothing. A song that cannot be played is logged and the next plays; when no song of the playlist
// can be played, the zone is silent. It has no song until it is given the playlists (useSongs), which
// come with the catalog of the music, after it may have been asked to play.
export class MusicPlayer {
  // zone is the zone whose playlist is wanted, and playingZone the one whose song sounds
  private zone: number | undefined;
  private playingZone: number | undefined;
  private playlist: Playlist | undefined;
  private songCount = 0;
  private failedInARow = 0;
  private fadingSince: number | undefined;
  private volume = 0;
  private songsOfZone: (zoneNumber: number) => readonly string[] = () => [];

  constructor(
    private readonly output: SongOutput,
    private readonly random: () => number,
    private readonly log: (message: string, error: unknown) => void,
  ) {
    output.onEnded(() => {
      this.failedInARow = 0;
      this.playNext();
    });
    output.onFailed((url, error) => {
      this.log(`the song at ${url} cannot be played`, error);
      this.failedInARow++;
      if (this.failedInARow >= this.songCount) {
        this.output.stop();
        this.playingZone = undefined;
        return;
      }
      this.playNext();
    });
  }

  // useSongs gives the playlists of the zones, by the number of a zone: the URLs of its songs. The
  // playlist of the zone that is wanted starts at once when nothing plays.
  useSongs(songsOfZone: (zoneNumber: number) => readonly string[]): void {
    this.songsOfZone = songsOfZone;
    if (this.playingZone === undefined && this.zone !== undefined) this.startZone();
  }

  // setVolume sets how loud the music is, from 0 to 1, or silent when it is muted; it is heard at
  // once.
  setVolume(volume: number, muted: boolean): void {
    this.volume = muted ? 0 : Math.min(1, Math.max(0, volume));
    if (this.fadingSince === undefined) this.output.setVolume(this.volume);
  }

  // playZone plays the playlist of the zone with the number, from the time: at once when nothing
  // plays, and after the song that plays has faded out otherwise.
  playZone(zoneNumber: number, now: number): void {
    if (zoneNumber === this.zone) return;
    this.zone = zoneNumber;
    if (this.playingZone === undefined) {
      this.startZone();
    } else if (zoneNumber === this.playingZone) {
      // back to the zone that still plays, while it faded: it plays on
      this.fadingSince = undefined;
      this.output.setVolume(this.volume);
    } else {
      this.fadingSince ??= now;
    }
  }

  // update fades the song that plays out, at the time, and starts the playlist of the new zone once
  // it has.
  update(now: number): void {
    if (this.fadingSince === undefined) return;
    const left = 1 - (now - this.fadingSince) / FADE_OUT_MS;
    if (left > 0) {
      this.output.setVolume(this.volume * left);
      return;
    }
    this.fadingSince = undefined;
    this.output.stop();
    this.output.setVolume(this.volume);
    this.startZone();
  }

  private startZone(): void {
    const songs = this.zone === undefined ? [] : this.songsOfZone(this.zone);
    this.playlist = new Playlist(songs, this.random);
    this.songCount = songs.length;
    this.failedInARow = 0;
    this.playNext();
  }

  private playNext(): void {
    const song = this.playlist?.next();
    if (song === undefined) {
      this.playingZone = undefined;
      return;
    }
    this.playingZone = this.zone;
    this.output.play(song);
  }
}

// GESTURE_EVENTS are the presses that let a page play: a browser that refused a song before any of
// them plays it after one.
const GESTURE_EVENTS = ['pointerdown', 'keydown'] as const;

// audioElementOutput plays the songs with an <audio> of the page, which plays a song of another
// origin without CORS. A song that the browser does not let the page play yet (NotAllowedError: a
// player who came back with a cookie entered with no press) is played again at the first press on
// the page, and is not a failure.
export function audioElementOutput(
  audio: HTMLAudioElement = new Audio(),
  presses: EventTarget = document,
): SongOutput {
  let failed: (url: string, error: unknown) => void = () => undefined;
  let waitingForPress: (() => void) | undefined;
  const stopWaiting = () => {
    if (waitingForPress === undefined) return;
    for (const name of GESTURE_EVENTS) presses.removeEventListener(name, waitingForPress);
    waitingForPress = undefined;
  };
  const start = () => {
    stopWaiting();
    audio.play().catch((error: unknown) => {
      // a song that cannot be loaded is told by the event `error`
      if (!(error instanceof DOMException) || error.name !== 'NotAllowedError') return;
      stopWaiting();
      const url = audio.getAttribute('src');
      waitingForPress = () => {
        if (audio.getAttribute('src') === url) start();
        else stopWaiting();
      };
      for (const name of GESTURE_EVENTS) presses.addEventListener(name, waitingForPress);
    });
  };
  // an <audio> that was stopped has no source, and is told of no failure
  audio.addEventListener('error', () => {
    if (audio.getAttribute('src') !== null) failed(audio.src, audio.error);
  });
  return {
    play: (url) => {
      audio.src = url;
      start();
    },
    stop: () => {
      stopWaiting();
      audio.pause();
      audio.removeAttribute('src');
      audio.load();
    },
    setVolume: (volume) => {
      audio.volume = volume;
    },
    onEnded: (listener) => audio.addEventListener('ended', listener),
    onFailed: (listener) => {
      failed = listener;
    },
  };
}
