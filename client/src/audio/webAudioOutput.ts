import type { SoundOutput } from './soundMixer.js';

// WebAudioOutput plays the sounds through Web Audio: each sound is fetched and decoded once (the
// page fetches it, so a sound of the CDN needs the CORS of the bucket), and each time it plays it
// goes through its own gain and side, then all of them through one volume and a compressor, which
// keeps many sounds at once from growing loud. A sound that is not loaded yet, or could not be,
// is not heard.
export class WebAudioOutput implements SoundOutput {
  private readonly context = new AudioContext();
  private readonly volume: GainNode;
  private readonly buffers = new Map<string, AudioBuffer>();

  constructor() {
    const compressor = this.context.createDynamicsCompressor();
    compressor.threshold.value = -20;
    compressor.knee.value = 12;
    compressor.ratio.value = 4;
    compressor.attack.value = 0.003;
    compressor.release.value = 0.15;
    this.volume = this.context.createGain();
    this.volume.connect(compressor).connect(this.context.destination);
  }

  // load fetches and decodes the sounds, by their IDs, and logs each that cannot be.
  async load(urls: ReadonlyMap<string, string>, log: (message: string, error: unknown) => void): Promise<void> {
    await Promise.all([...urls].map(async ([soundId, url]) => {
      try {
        const response = await fetch(url);
        if (!response.ok) throw new Error(`status ${response.status}`);
        this.buffers.set(soundId, await this.context.decodeAudioData(await response.arrayBuffer()));
      } catch (error) {
        log(`the sound ${soundId} at ${url} cannot be played`, error);
      }
    }));
  }

  play(soundId: string, gain: number, pan: number, rate: number): void {
    const buffer = this.buffers.get(soundId);
    if (buffer === undefined) return;
    // the browser lets the page play once the player has done something on it, as entering
    if (this.context.state === 'suspended') void this.context.resume();
    const source = this.context.createBufferSource();
    source.buffer = buffer;
    source.playbackRate.value = rate;
    const loudness = this.context.createGain();
    loudness.gain.value = gain;
    const side = this.context.createStereoPanner();
    side.pan.value = pan;
    source.connect(loudness).connect(side).connect(this.volume);
    source.start();
  }

  setVolume(volume: number): void {
    this.volume.gain.value = volume;
  }
}
