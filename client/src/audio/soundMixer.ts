import type { Point } from '../world/geometry.js';

// HEARING_UNITS is how far from the player's character, in units of the ground, a sound of another
// is heard: it is softer the farther it is, and silent from there on.
export const HEARING_UNITS = 800;
// OTHERS_GAIN is how loud a sound of another is beside the player's character, against one of the
// player's own at 1.
export const OTHERS_GAIN = 0.55;
// SAME_SOUND_GAP_MS is how long, in milliseconds, a sound of others waits after the same sound
// started: many hits of one kind at once sound as one.
export const SAME_SOUND_GAP_MS = 80;
// VOICE_WINDOW_MS is how long, in milliseconds, a sound counts as one of the voices that play.
export const VOICE_WINDOW_MS = 300;
// MAX_VOICES is how many sounds may start within VOICE_WINDOW_MS; the sounds of others leave
// OWN_VOICES of them to the player's own, and a sound has at most MAX_VOICES_OF_A_SOUND of them.
export const MAX_VOICES = 8;
export const OWN_VOICES = 2;
export const MAX_VOICES_OF_A_SOUND = 3;

// PAN_WIDTH is how far to a side a sound at the edge of the hearing is put, from 0 (the middle) to
// 1 (all on one side): a little, so that the sides help and do not tire.
const PAN_WIDTH = 0.35;
// QUIETEST_GAIN is the gain under which a sound is not played at all.
const QUIETEST_GAIN = 0.03;
// RATE_SPREAD is how much faster or slower, as a part of its speed, a sound is played each time at
// random, so that a sound heard over and over does not sound the same each time.
const RATE_SPREAD = 0.06;

// SoundOutput is what plays the sounds: Web Audio (webAudioOutput.ts), or a stand-in in a test.
export interface SoundOutput {
  // play starts the sound with the ID at the gain, from 0 to 1, from the side (-1 is all left, 1 all
  // right), at the rate (1 is as it was made)
  play(soundId: string, gain: number, pan: number, rate: number): void;
  // setVolume sets how loud all the sounds are, from 0 to 1
  setVolume(volume: number): void;
}

// SoundCue is a sound that something in the game asks for: the sound, where it happened on the
// ground (none for one of the screen, a panel, heard in the middle), and whether the player made
// it.
export interface SoundCue {
  soundId: string;
  at?: Point;
  own: boolean;
}

// SoundMixer decides how a sound that is asked for is heard, so that many at once stay calm: one of
// the player's own is played whole; one of another is softer, by its distance from the player's
// character and to its side, and is left out when it is out of hearing, when the same sound has
// just started, or when too many sounds are playing.
export class SoundMixer {
  private listener: Point | undefined;
  // started is when each sound that counts as a voice started, the oldest first
  private started: { soundId: string; at: number }[] = [];
  private readonly lastStartOfSound = new Map<string, number>();

  constructor(
    private readonly output: SoundOutput,
    private readonly random: () => number,
  ) {}

  // hearFrom says where the player's character is, which the sounds of others are heard from; none
  // while it is not in the world.
  hearFrom(listener: Point | undefined): void {
    this.listener = listener === undefined ? undefined : { x: listener.x, y: listener.y };
  }

  // setVolume sets how loud the sounds are, from 0 to 1, or silences them.
  setVolume(volume: number, muted: boolean): void {
    this.output.setVolume(muted ? 0 : volume);
  }

  // play plays the sound of the cue at the time, as it is heard, and says whether it was played.
  play(cue: SoundCue, now: number): boolean {
    this.started = this.started.filter((voice) => now - voice.at < VOICE_WINDOW_MS);
    const at = cue.at;
    const listener = this.listener;
    const distance = at === undefined || listener === undefined
      ? Infinity : Math.hypot(at.x - listener.x, at.y - listener.y);
    const gain = cue.own ? 1 : OTHERS_GAIN * (1 - Math.min(distance / HEARING_UNITS, 1)) ** 2;
    const voicesOfSound = this.started.filter((voice) => voice.soundId === cue.soundId).length;
    const lastStart = this.lastStartOfSound.get(cue.soundId);
    const leftOut = cue.own
      ? this.started.length >= MAX_VOICES
      : gain < QUIETEST_GAIN || this.started.length >= MAX_VOICES - OWN_VOICES ||
        voicesOfSound >= MAX_VOICES_OF_A_SOUND ||
        (lastStart !== undefined && now - lastStart < SAME_SOUND_GAP_MS);
    if (leftOut) return false;
    const side = at === undefined || listener === undefined ? 0 : (at.x - listener.x) / HEARING_UNITS;
    const pan = Math.max(-1, Math.min(1, side)) * PAN_WIDTH;
    const rate = 1 + (this.random() * 2 - 1) * RATE_SPREAD;
    this.started.push({ soundId: cue.soundId, at: now });
    this.lastStartOfSound.set(cue.soundId, now);
    this.output.play(cue.soundId, gain, pan, rate);
    return true;
  }
}
