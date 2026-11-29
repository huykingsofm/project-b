import { describe, expect, it } from 'vitest';
import { facingOf, headingOf } from '../src/render/directions.js';
import { GROUND_RATIO, Projection } from '../src/render/projection.js';

describe('Projection', () => {
  it('draws a distance along y shorter than the same along x, by the ratio', () => {
    const projection = new Projection(0.0625);

    expect(projection.toScreen(1024, 0)).toEqual({ x: 64, y: 0 });
    expect(projection.toScreen(0, 1024)).toEqual({ x: 0, y: 64 * GROUND_RATIO });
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

describe('the directions of a character', () => {
  it('numbers the sixteen directions from the east, clockwise on the screen', () => {
    expect(headingOf(1, 0, 4)).toBe(0);
    expect(headingOf(0, 1, 0)).toBe(4);
    expect(headingOf(-1, 0, 0)).toBe(8);
    expect(headingOf(0, -1, 0)).toBe(12);
    expect(headingOf(1, 1, 0)).toBe(2);
  });

  it('keeps the direction it had when there is no movement', () => {
    expect(headingOf(0, 0, 7)).toBe(7);
  });

  it('draws the west as the east mirrored, and the south as drawn', () => {
    expect(facingOf(0)).toEqual({ view: 'east', mirror: false });
    expect(facingOf(8)).toEqual({ view: 'east', mirror: true });
    expect(facingOf(4)).toEqual({ view: 'south', mirror: false });
    expect(facingOf(12)).toEqual({ view: 'north', mirror: false });
    expect(facingOf(2)).toEqual({ view: 'southeast', mirror: false });
    expect(facingOf(6)).toEqual({ view: 'southeast', mirror: true });
  });
});
