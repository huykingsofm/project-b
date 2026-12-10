import { describe, expect, it } from 'vitest';
import { EXIT_FRAME_MS, exitFrameAt } from '../src/render/exitFrame.js';

describe('the ring of an exit', () => {
  it('shows the next frame every EXIT_FRAME_MS and goes round', () => {
    expect(exitFrameAt(16, 0)).toBe(0);
    expect(exitFrameAt(16, EXIT_FRAME_MS - 1)).toBe(0);
    expect(exitFrameAt(16, EXIT_FRAME_MS)).toBe(1);
    expect(exitFrameAt(16, EXIT_FRAME_MS * 16)).toBe(0);
    expect(exitFrameAt(16, EXIT_FRAME_MS * 17 + 3)).toBe(1);
  });
});
