import { describe, expect, it } from 'vitest';
import { OwnFlights } from '../src/predict/ownFlights.js';
import { DRAGON_FLIGHT_SKILL_ID, ZoneLayerModel, type Flight } from '../src/world/model.js';

const TICK_MS = 50;
const ACK_WAIT_MS = 500;
// a flight east from (100, 100), from 40 to 440 units, 20 units a tick
const FLIGHT: Flight = {
  origin: { x: 100, y: 100 }, toward: { x: 600, y: 100 }, startUnits: 40, rangeUnits: 440, speedPerSecond: 400,
};

function resolve(layer: ZoneLayerModel, seq: number, tick: number, entityIds: bigint[]): void {
  layer.resolved.push({ seq, tick, entityIds, refusedByActivityKind: 0 });
  layer.resolvedCount++;
}

function thrown() {
  const layer = new ZoneLayerModel();
  const flights = new OwnFlights(TICK_MS, () => ACK_WAIT_MS);
  flights.throw(7, DRAGON_FLIGHT_SKILL_ID, FLIGHT, 10, 0);
  return { layer, flights };
}

describe('OwnFlights', () => {
  it('flies a thing that the player threw at once, by the rule of the server', () => {
    const { layer, flights } = thrown();
    flights.update(layer, 0, 10);

    expect(flights.drawnAt(10).map((drawn) => drawn.at)).toEqual([{ x: 140, y: 100 }]);
    expect(flights.drawnAt(12.5).map((drawn) => drawn.at)).toEqual([{ x: 190, y: 100 }]);
  });

  it('is taken over by the thing of the server, on its flight from the tick it was thrown in', () => {
    const { layer, flights } = thrown();
    const real = { ...FLIGHT, origin: { x: 102, y: 100 } };
    resolve(layer, 7, 11, [55n]);
    layer.entities.set(55n, {
      id: 55n, x: 142, y: 100, radius: 42, facing: 0, dead: false,
      skillEntity: {
        skillId: DRAGON_FLIGHT_SKILL_ID, casterEntityId: 1n, startedAt: 0,
        shape: { skill: 'dragonFlight', flight: real, radiusUnits: 42 },
      },
    });
    flights.update(layer, 100, 12);

    expect([...flights.takenOver()]).toEqual([55n]);
    const [drawn] = flights.drawnAt(12);
    expect(drawn?.flying.key).toBe('own-7');
    expect(drawn?.at).toEqual({ x: 162, y: 100 });

    layer.entities.delete(55n);
    flights.update(layer, 200, 14);
    expect(flights.drawnAt(14)).toEqual([]);
    expect(flights.takenOver().size).toBe(0);
  });

  it('vanishes when the server says the cast made nothing', () => {
    const { layer, flights } = thrown();
    resolve(layer, 7, 11, []);
    flights.update(layer, 100, 12);

    expect(flights.drawnAt(12)).toEqual([]);
  });

  it('vanishes when the server does not answer in time, or when it is spent before it does', () => {
    const late = thrown();
    late.flights.update(late.layer, ACK_WAIT_MS + 1, 12);
    expect(late.flights.drawnAt(12)).toEqual([]);

    const spent = thrown();
    spent.flights.update(spent.layer, 100, 10 + 20);
    expect(spent.flights.drawnAt(30)).toEqual([]);
  });
});
