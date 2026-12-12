import { describe, expect, it } from 'vitest';
import { Intent, ROUTE_SHOWN_FROM_CELLS } from '../src/app/intent.js';
import { Mover } from '../src/app/mover.js';
import { KeyBindings } from '../src/game/keyBindings.js';
import { Route } from '../src/app/route.js';
import { CameraFocus } from '../src/render/cameraFocus.js';
import type { ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { MAP_RECT, minimapPoint, worldPointOf } from '../src/ui/minimapProjection.js';
import { WorldModel, ZoneLayerModel, type Entity } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';
import { EMPTY_CULTIVATION } from './cultivationFixture.js';

const WAY = [{ x: 10, y: 0 }, { x: 20, y: 0 }, { x: 30, y: 0 }, { x: 30, y: 10 }];

describe('Route', () => {
  it('has nothing left until a way is begun, and everything of it at the start', () => {
    const route = new Route();
    expect(route.remaining({ x: 0, y: 0 })).toEqual([]);
    route.begin(WAY);
    expect(route.remaining({ x: 0, y: 0 })).toEqual(WAY);
  });

  it('loses the points that the character has passed, and never gets them back', () => {
    const route = new Route();
    route.begin(WAY);
    expect(route.remaining({ x: 18, y: 0 })).toEqual(WAY.slice(1));
    expect(route.remaining({ x: 20, y: 0 })).toEqual(WAY.slice(2));
    // a position that is nearer to an earlier point than to the next does not bring it back
    expect(route.remaining({ x: 12, y: 0 })).toEqual(WAY.slice(2));
    expect(route.remaining({ x: 30, y: 10 })).toEqual([]);
  });

  it('has nothing left once it is cleared', () => {
    const route = new Route();
    route.begin(WAY);
    route.clear();
    expect(route.remaining({ x: 0, y: 0 })).toEqual([]);
  });
});

describe('the place of a point of the minimap', () => {
  const world = { width: 6400, height: 3200 };

  it('is the inverse of the point of the minimap, and none outside the map', () => {
    const place = { x: 1600, y: 800 };
    const back = worldPointOf(world, minimapPoint(world, place));
    expect(back?.x).toBeCloseTo(place.x);
    expect(back?.y).toBeCloseTo(place.y);
    expect(worldPointOf(world, { x: MAP_RECT.x - 1, y: MAP_RECT.y + 5 })).toBeUndefined();
    expect(worldPointOf(world, { x: MAP_RECT.x + 5, y: MAP_RECT.y + MAP_RECT.height + 1 })).toBeUndefined();
  });
});

describe('the camera that jumps', () => {
  it('goes to the place at once and stays there, not locked on the character', () => {
    const space = { screen: { width: 1000, height: 800 }, coveredBottom: 0, map: { width: 5000, height: 5000 }, zoom: 1 };
    const camera = new CameraFocus();
    camera.update(0, { x: 1000, y: 1000 }, space);
    camera.jumpTo({ x: 3000, y: 2500 });
    expect(camera.isLocked).toBe(false);
    expect(camera.update(16, { x: 1000, y: 1000 }, space)).toEqual({ x: 3000, y: 2500 });
    expect(camera.update(500, { x: 1100, y: 1000 }, space)).toEqual({ x: 3000, y: 2500 });
  });
});

function started() {
  const world = new WorldModel();
  const layer = new ZoneLayerModel();
  layer.viewerCharacterId = 101n;
  layer.viewerEntityId = 1n;
  const self: Entity = {
    id: 1n, x: 100, y: 100, radius: 12, facing: 4, dead: false,
    character: {
      id: 101n, name: 'An', health: 100, energy: 0, stamina: 0, running: false, progress: aProgress(),
      stats: aStats({ maxHealth: 100, walkSpeedPerSecond: 60 }), species: 0, formId: 0, groupId: 0n,
      sharesSight: false, weaponItemId: 0, lookId: 1, majorRealm: 0, skills: [],
    },
  };
  layer.entities.set(1n, self);
  world.zoneLayers.set(1n, layer);
  const sender = { send: (_message: ClientMessage) => 1 };
  const mover = new Mover(sender, { path: (from, to) => [{ x: (from.x + to.x) / 2, y: from.y + 5 }, to] }, 50);
  const settings = {
    cellUnit: 16, speedDeltas: new Map<number, number>(), pickupRadius: 128, maxMovePoints: 512, maxTextBytes: 200,
    configNumbers: new Map<string, number>(),
    cultivation: EMPTY_CULTIVATION,
  };
  const intent = new Intent(
    world, sender, {
      characterAt: () => undefined, itemAt: () => undefined, groundAt: (x, y) => ({ x, y }),
      pointedGround: () => undefined, drawnSelf: () => undefined,
    }, mover, settings, new KeyBindings(),
  );
  return { intent, mover, self };
}

describe('the route that the minimap shows', () => {
  const FAR = ROUTE_SHOWN_FROM_CELLS * 16 + 50;

  it('is shown for a click on the screen farther than 20 cells, and not for one that is nearer', () => {
    const { intent, mover, self } = started();
    intent.rightClick(self.x + FAR, self.y, 0);
    expect(mover.routeAhead(self)).toHaveLength(2);
    intent.rightClick(self.x + 100, self.y, 10);
    expect(mover.routeAhead(self)).toEqual([]);
  });

  it('is shown for a click on the minimap from any distance, and goes when the character arrives', () => {
    const { intent, mover, self } = started();
    intent.goToOnMap({ x: self.x + 30, y: self.y }, 0);
    expect(mover.routeAhead(self)).toHaveLength(2);
    self.x += 30;
    mover.keepOn(self, 100);
    expect(mover.routeAhead(self)).toEqual([]);
  });

  it('goes with another order and with the end of the course', () => {
    const { intent, mover, self } = started();
    intent.goToOnMap({ x: self.x + FAR, y: self.y }, 0);
    mover.stopped(7, 10);
    expect(mover.routeAhead(self)).toEqual([]);
    intent.goToOnMap({ x: self.x + FAR, y: self.y }, 20);
    intent.cancelCourse();
    expect(mover.routeAhead(self)).toEqual([]);
  });
});
