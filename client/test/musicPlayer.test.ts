import { describe, expect, it } from 'vitest';
import { FADE_OUT_MS, MusicPlayer, type SongOutput } from '../src/audio/musicPlayer.js';

// AnOutput stands for the <audio>: it keeps what it was told, and ends or fails the song that plays
// when the test says.
class AnOutput implements SongOutput {
  playing: string | undefined;
  played: string[] = [];
  volume = 1;
  private ended: () => void = () => undefined;
  private failed: (url: string, error: unknown) => void = () => undefined;

  play(url: string): void {
    this.playing = url;
    this.played.push(url);
  }
  stop(): void {
    this.playing = undefined;
  }
  setVolume(volume: number): void {
    this.volume = volume;
  }
  onEnded(listener: () => void): void {
    this.ended = listener;
  }
  onFailed(listener: (url: string, error: unknown) => void): void {
    this.failed = listener;
  }
  end(): void {
    this.ended();
  }
  fail(): void {
    this.failed(this.playing ?? '', new Error('no such song'));
  }
}

const SONGS: Record<number, string[]> = { 1: ['a1', 'b1'], 2: ['a2'], 3: [] };

// aPlayer is a player of SONGS on an output, whose random numbers keep the order of a playlist,
// and the messages that it logs.
function aPlayer(): { player: MusicPlayer; output: AnOutput; logged: string[] } {
  const output = new AnOutput();
  const logged: string[] = [];
  const player = new MusicPlayer(output, () => 0.99, (message) => logged.push(message));
  player.useSongs((zone) => SONGS[zone] ?? []);
  return { player, output, logged };
}

describe('the music player', () => {
  it('plays the playlist of the zone, song after song, at the volume', () => {
    const { player, output } = aPlayer();
    player.setVolume(0.48, false);
    player.playZone(1, 0);
    output.end();

    expect(output.played).toEqual(['a1', 'b1']);
    expect(output.volume).toBe(0.48);
  });

  it('plays nothing at the volume of a muted game, at once', () => {
    const { player, output } = aPlayer();
    player.playZone(1, 0);
    player.setVolume(0.5, true);

    expect(output.volume).toBe(0);
  });

  it('fades the song out when the zone changes, then plays the playlist of the new zone', () => {
    const { player, output } = aPlayer();
    player.setVolume(0.5, false);
    player.playZone(1, 0);
    player.playZone(2, 1000);
    player.update(1000 + FADE_OUT_MS / 2);

    expect(output.playing).toBe('a1');
    expect(output.volume).toBeCloseTo(0.25);

    player.update(1000 + FADE_OUT_MS);

    expect(output.playing).toBe('a2');
    expect(output.volume).toBe(0.5);
  });

  it('changes nothing for the zone that plays, and plays on when the character comes back while it fades', () => {
    const { player, output } = aPlayer();
    player.setVolume(0.5, false);
    player.playZone(1, 0);
    player.playZone(1, 500);
    player.playZone(2, 1000);
    player.update(1500);
    player.playZone(1, 1500);
    player.update(1000 + FADE_OUT_MS);

    expect(output.played).toEqual(['a1']);
    expect(output.playing).toBe('a1');
    expect(output.volume).toBe(0.5);
  });

  it('is silent in a zone with no playlist', () => {
    const { player, output } = aPlayer();
    player.playZone(1, 0);
    player.playZone(3, 0);
    player.update(FADE_OUT_MS);

    expect(output.playing).toBeUndefined();
  });

  it('logs a song that fails and plays the next, and is silent when none of the playlist plays', () => {
    const { player, output, logged } = aPlayer();
    player.playZone(1, 0);
    output.fail();

    expect(output.playing).toBe('b1');
    expect(logged).toEqual(['the song at a1 cannot be played']);

    output.fail();

    expect(output.playing).toBeUndefined();
    expect(logged).toHaveLength(2);
  });

  it('starts the zone that is wanted once it is given the songs', () => {
    const output = new AnOutput();
    const player = new MusicPlayer(output, () => 0.99, () => undefined);
    player.playZone(2, 0);

    expect(output.playing).toBeUndefined();

    player.useSongs((zone) => SONGS[zone] ?? []);

    expect(output.playing).toBe('a2');
  });
});
