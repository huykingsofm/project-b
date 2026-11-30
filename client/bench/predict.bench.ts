import { bench, describe } from 'vitest';
import { Clock } from '../src/predict/clock.js';
import { MoveRule } from '../src/predict/moveRule.js';
import { Predictor } from '../src/predict/predictor.js';
import type { Rule } from '../src/predict/rule.js';
import { StandRule } from '../src/predict/standRule.js';
import { WorldModel, ZoneLayerModel } from '../src/world/model.js';
import { smoothingFor } from '../src/predict/smoother.js';
import { BLOCK, villageZone } from '../test/helpers.js';

// How long the client takes to make the character that is drawn, in each frame: with nothing
// predicted, and with a move of 5,000 units on its way that was sent a moment ago. The move is the
// longest that a click makes, so this is the most that a frame pays for it.

const TICK = 50;
const world = new WorldModel();
world.zones.set(7n, villageZone());
const layer = new ZoneLayerModel();
layer.zoneId = 7n;
layer.viewerCharacterId = 101n;
layer.viewerEntityId = 1n;
layer.entities.set(1n, { id: 1n, x: 3200, y: 3000, radius: 24, facing: 0, dead: false });
layer.tick = 100;
layer.tickAt = 1000;
world.zoneLayers.set(1n, layer);
const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule], [StandRule.kind, StandRule]]);

function predictor(): Predictor {
  const p = new Predictor(world, new Clock(TICK, () => 100), rules, () => 10, TICK, {
    smoothing: smoothingFor(CELL),
  });
  p.update(1000);
  return p;
}

describe('the character that is drawn', () => {
  const idle = predictor();
  const walking = predictor();
  const points = Array.from({ length: 80 }, (_, i) => ({ x: 3200 + (i + 1) * 62, y: 3000 }));
  walking.sent('moveTo', { points }, 1, 1000);
  let now = 1100;

  bench('with nothing predicted', () => {
    idle.update(1100);
    idle.presented();
  });

  bench('with a move of 5,000 units on its way', () => {
    now = 1100 + ((now - 1100 + 16) % 4000);
    walking.update(now);
    walking.presented();
  });
});
