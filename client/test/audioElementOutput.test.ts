import { describe, expect, it } from 'vitest';
import { audioElementOutput } from '../src/audio/musicPlayer.js';

// anAudio stands for an <audio> that the browser does not let play until `allowed` is true: what it
// was asked to play, and the songs that it really started.
function anAudio(): {
  audio: HTMLAudioElement;
  state: { allowed: boolean; started: string[] };
} {
  const state = { allowed: false, started: [] as string[] };
  const audio = Object.assign(new EventTarget(), {
    src: '',
    getAttribute: () => (audio.src === '' ? null : audio.src),
    removeAttribute: () => {
      audio.src = '';
    },
    play: () => {
      if (!state.allowed) {
        return Promise.reject(new DOMException('no press yet', 'NotAllowedError'));
      }
      state.started.push(audio.src);
      return Promise.resolve();
    },
    pause: () => undefined,
    load: () => undefined,
    volume: 1,
    error: null,
  });
  return { audio: audio as unknown as HTMLAudioElement, state };
}

const settled = () => new Promise((resolve) => setTimeout(resolve, 0));

describe('the <audio> of the music', () => {
  it('plays a song that the browser refused at the first press, and tells no failure', async () => {
    const { audio, state } = anAudio();
    const presses = new EventTarget();
    const output = audioElementOutput(audio, presses);
    const failures: string[] = [];
    output.onFailed((url) => failures.push(url));

    output.play('song-a');
    await settled();
    state.allowed = true;
    presses.dispatchEvent(new Event('pointerdown'));
    await settled();
    presses.dispatchEvent(new Event('keydown'));
    await settled();

    expect(state.started).toEqual(['song-a']);
    expect(failures).toEqual([]);
  });

  it('plays nothing at a press after the song was stopped', async () => {
    const { audio, state } = anAudio();
    const presses = new EventTarget();
    const output = audioElementOutput(audio, presses);

    output.play('song-a');
    await settled();
    output.stop();
    state.allowed = true;
    presses.dispatchEvent(new Event('keydown'));
    await settled();

    expect(state.started).toEqual([]);
  });

  it('plays the song that plays now at a press, not the one that was refused before it', async () => {
    const { audio, state } = anAudio();
    const presses = new EventTarget();
    const output = audioElementOutput(audio, presses);

    output.play('song-a');
    await settled();
    output.play('song-b');
    await settled();
    state.allowed = true;
    presses.dispatchEvent(new Event('pointerdown'));
    await settled();

    expect(state.started).toEqual(['song-b']);
  });
});
