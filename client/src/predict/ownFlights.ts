import { flightPointAt, flightSpent } from '../game/flight.js';
import { lookOfSkill } from '../skills/index.js';
import type { Point } from '../world/geometry.js';
import type { Flight, ZoneLayerModel } from '../world/model.js';

// OwnFlight is a thing that the player's character threw (the dragons), as the client draws it: by
// the rule of its flight, from the tick that it was thrown in. Until the server says what became of
// the cast, the flight and the tick are the ones the client worked out; then they are the ones of
// the thing of the server, which takes it over (entityId) and is not drawn apart from it.
export interface OwnFlight {
  // key names it while it is drawn, the same before and after the server takes it over
  readonly key: string;
  readonly skillId: number;
  flight: Flight;
  thrownAtTick: number;
  entityId?: bigint;
}

interface Thrown extends OwnFlight {
  readonly seq: number;
  readonly sentAt: number;
  // whether the thing of the server that took it over has been seen in the zonelayer
  seen: boolean;
}

// DrawnFlight is where an own thing that flies is at a tick: the point and how far from the origin.
export interface DrawnFlight {
  flying: OwnFlight;
  at: Point;
  distance: number;
}

// OwnFlights are the things that the player threw (step 5 of plan/en/prediction.md): a cast that
// throws one shows it at once, flying by the rule of the server from the tick the cast is worked out
// to take effect in. When the server says what became of the cast, the thing that it threw takes
// over the one of the client (matched by the number of the cast), and is drawn on the same flight; a
// cast that made nothing, that the server refused, or that it never answered, makes it vanish. It is
// taken out when the thing of the server is gone, or when it is spent before the server took it
// over.
export class OwnFlights {
  private thrown: Thrown[] = [];
  private seenResolved = 0;

  constructor(
    private readonly tickMs: number,
    // ackWaitMs is how long a cast may wait for the server to say what became of it
    private readonly ackWaitMs: () => number,
  ) {}

  // throw shows a thing of the skill that a cast with the number seq throws at the time, on the
  // flight, from the tick the cast is worked out to take effect in.
  throw(seq: number, skillId: number, flight: Flight, thrownAtTick: number, now: number): void {
    this.thrown.push({ key: `own-${seq}`, seq, skillId, flight, thrownAtTick, sentAt: now, seen: false });
  }

  // update takes what the server told since the last time: the casts that it said made a thing or
  // nothing, and the things of the server that are gone; `tick` is the tick that the things are
  // drawn at now.
  update(layer: ZoneLayerModel | undefined, now: number, tick: number): void {
    if (layer === undefined) return;
    const news = layer.resolvedCount - this.seenResolved;
    this.seenResolved = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      const flying = this.thrown.find((thrown) => thrown.seq === resolved.seq);
      if (flying === undefined) continue;
      const entityId = resolved.entityIds[0];
      if (entityId === undefined) {
        this.thrown = this.thrown.filter((thrown) => thrown !== flying);
        continue;
      }
      flying.entityId = entityId;
      flying.thrownAtTick = resolved.tick;
    }
    this.thrown = this.thrown.filter((flying) => {
      if (flying.entityId === undefined) {
        return now - flying.sentAt <= this.ackWaitMs() &&
          !flightSpent(flying.flight, Math.floor(tick - flying.thrownAtTick), this.tickMs);
      }
      const real = layer.entities.get(flying.entityId);
      const flight = real === undefined ? undefined : lookOfSkill(flying.skillId)?.flight?.flightOf(real);
      if (flight !== undefined) {
        flying.seen = true;
        flying.flight = flight;
      }
      return real !== undefined || !flying.seen;
    });
  }

  // takenOver is the things of the server that are drawn as own things, and not apart.
  takenOver(): ReadonlySet<bigint> {
    const ids = new Set<bigint>();
    for (const flying of this.thrown) {
      if (flying.entityId !== undefined) ids.add(flying.entityId);
    }
    return ids;
  }

  // drawnAt is where each own thing that flies is at the tick, with a fraction.
  drawnAt(tick: number): DrawnFlight[] {
    return this.thrown.map((flying) => {
      const at = flightPointAt(flying.flight, tick - flying.thrownAtTick, this.tickMs);
      const { origin } = flying.flight;
      return { flying, at, distance: Math.hypot(at.x - origin.x, at.y - origin.y) };
    });
  }
}
