import { describe, expect, it } from 'vitest';
import { facingOf } from '../src/render/directions.js';
import { GROUND_RATIO, Projection } from '../src/render/projection.js';

describe('Projection', () => {
  it('draws a distance along y shorter than the same along x, by the ratio', () => {
    const projection = new Projection(1);

    expect(projection.toScreen(64, 0)).toEqual({ x: 64, y: 0 });
    expect(projection.toScreen(0, 64)).toEqual({ x: 0, y: 64 * GROUND_RATIO });
  });

  it('gives back the ground that a point of the screen shows', () => {
    const projection = new Projection(0.1, 0.5);
    const screen = projection.toScreen(3000, 2000);

    const ground = projection.toGround(screen.x, screen.y);

    expect(ground.x).toBeCloseTo(3000);
    expect(ground.y).toBeCloseTo(2000);
  });

  it('draws a circle of the ground as an ellipse that is flatter by the ratio', () => {
    const radii = new Projection(0.1).radiusOnScreen(1000);

    expect(radii.y / radii.x).toBeCloseTo(GROUND_RATIO);
  });
});

describe('the views of a character', () => {
  it('draws the west as the east mirrored, and the south as drawn', () => {
    expect(facingOf(0)).toMatchObject({ view: 'east', mirror: false, x: 1, y: 0 });
    expect(facingOf(8)).toMatchObject({ view: 'east', mirror: true, x: -1 });
    expect(facingOf(4)).toMatchObject({ view: 'south', mirror: false, y: 1 });
    expect(facingOf(12)).toMatchObject({ view: 'north', mirror: false, y: -1 });
    expect(facingOf(2)).toMatchObject({ view: 'southeast', mirror: false });
    expect(facingOf(6)).toMatchObject({ view: 'southeast', mirror: true });
  });
});
