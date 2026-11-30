import { describe, expect, it } from 'vitest';
import { tileFrame } from '../src/render/tileFrame.js';

const tileset = { tileSize: 64, columns: 64 };

describe('tileFrame', () => {
  it('is the tile where the picture is cut into tiles side by side', () => {
    expect(tileFrame(tileset, 0)).toEqual([0, 0, 64, 64]);
    expect(tileFrame(tileset, 65)).toEqual([64, 64, 64, 64]);
  });

  it('leaves out the padding round each tile, so it holds only the tile itself', () => {
    const padded = { ...tileset, padding: 1 };

    expect(tileFrame(padded, 0)).toEqual([1, 1, 64, 64]);
    // the tile in the second column of the second row: two steps of 66 pixels in all, and the padding
    expect(tileFrame(padded, 65)).toEqual([67, 67, 64, 64]);
    expect(tileFrame(padded, 63)).toEqual([63 * 66 + 1, 1, 64, 64]);
  });
});
