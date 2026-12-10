import { describe, expect, it } from 'vitest';
import { FRONT_HEADING, previewFrameOf, turnedHeading } from '../src/ui/equipmentPreview.js';
import { aLook } from './looks.js';

describe('equipment preview', () => {
  it('turns round the sixteen headings both ways', () => {
    expect(turnedHeading(FRONT_HEADING, 1)).toBe(5);
    expect(turnedHeading(0, -1)).toBe(15);
    expect(turnedHeading(15, 1)).toBe(0);
  });

  it('shows the stand frame of the time, from the atlas of the body alone when unarmed', () => {
    const look = aLook('look');
    const frame = previewFrameOf(look, FRONT_HEADING, false, 0);
    expect(frame).toEqual({ column: 0, row: FRONT_HEADING, armed: false });
  });

  it('shows the heading asked, from the atlas that holds the sword when armed', () => {
    const look = aLook('look');
    expect(previewFrameOf(look, 9, true, 0)).toEqual({ column: 0, row: 9, armed: true });
  });
});
