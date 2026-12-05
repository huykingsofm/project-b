import { describe, expect, it } from 'vitest';
import {
  HEARING_UNITS, MAX_VOICES, OTHERS_GAIN, SAME_SOUND_GAP_MS, SoundMixer, VOICE_WINDOW_MS, type SoundOutput,
} from '../src/audio/soundMixer.js';

// heard is a stand-in output that keeps what it played and its volume.
function heard() {
  const played: { soundId: string; gain: number; pan: number; rate: number }[] = [];
  const volumes: number[] = [];
  const output: SoundOutput = {
    play: (soundId, gain, pan, rate) => played.push({ soundId, gain, pan, rate }),
    setVolume: (volume) => volumes.push(volume),
  };
  const mixer = new SoundMixer(output, () => 0.5);
  mixer.hearFrom({ x: 1000, y: 1000 });
  return { mixer, played, volumes };
}

describe('SoundMixer', () => {
  it('plays a sound of the player whole, and one of another softer the farther it is, to its side', () => {
    const { mixer, played } = heard();

    mixer.play({ soundId: 'sfx/hit', at: { x: 1000, y: 1000 }, own: true }, 0);
    mixer.play({ soundId: 'sfx/swing', at: { x: 1000, y: 1000 }, own: false }, 0);
    mixer.play({ soundId: 'sfx/step', at: { x: 1000 + HEARING_UNITS / 2, y: 1000 }, own: false }, 0);

    expect(played.map((sound) => sound.gain)).toEqual([1, OTHERS_GAIN, OTHERS_GAIN / 4]);
    expect(played[2]?.pan).toBeGreaterThan(0);
    expect(played[0]?.pan).toBe(0);
    expect(played[0]?.rate).toBe(1);
  });

  it('does not play a sound of another out of hearing, or with no character to hear it', () => {
    const { mixer, played } = heard();

    expect(mixer.play({ soundId: 'sfx/step', at: { x: 1000 + HEARING_UNITS, y: 1000 }, own: false }, 0)).toBe(false);
    mixer.hearFrom(undefined);
    expect(mixer.play({ soundId: 'sfx/step', at: { x: 1000, y: 1000 }, own: false }, 0)).toBe(false);
    expect(mixer.play({ soundId: 'sfx/ui-open', own: true }, 0)).toBe(true);
    expect(played).toEqual([{ soundId: 'sfx/ui-open', gain: 1, pan: 0, rate: 1 }]);
  });

  it('plays the same sound of others once when many start at once', () => {
    const { mixer } = heard();
    const hitOfOther = { soundId: 'sfx/hit', at: { x: 1000, y: 1000 }, own: false };

    expect(mixer.play(hitOfOther, 0)).toBe(true);
    expect(mixer.play(hitOfOther, SAME_SOUND_GAP_MS - 1)).toBe(false);
    expect(mixer.play(hitOfOther, SAME_SOUND_GAP_MS)).toBe(true);
  });

  it('keeps how many sounds play at once few, and room for the player own', () => {
    const { mixer } = heard();
    const sounds = Array.from({ length: 12 }, (_, index) => `sfx/sound-${index}`);
    const ofOthers = sounds.filter((soundId) => mixer.play({ soundId, at: { x: 1000, y: 1000 }, own: false }, 0)).length;

    expect(ofOthers).toBeLessThan(MAX_VOICES);
    expect(mixer.play({ soundId: 'sfx/pickup', own: true }, 0)).toBe(true);
    expect(mixer.play({ soundId: 'sfx/sound-0', at: { x: 1000, y: 1000 }, own: false }, VOICE_WINDOW_MS)).toBe(true);
  });

  it('sets the volume of all the sounds, and none when muted', () => {
    const { mixer, volumes } = heard();

    mixer.setVolume(0.4, false);
    mixer.setVolume(0.4, true);

    expect(volumes).toEqual([0.4, 0]);
  });
});
