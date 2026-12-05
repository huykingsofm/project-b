import { flightPointAt, flightSpent } from '../game/flight.js';
import type { Point } from '../world/geometry.js';
import type { Flight, ZoneLayerModel } from '../world/model.js';

// OwnProjectile is a projectile that the player's character threw, as the client draws it: by the
// rule of its flight, from the tick that it was thrown in. Until the server says what became of
// the cast, the flight and the tick are the ones the client worked out; then they are the ones of
// the projectile of the server, which takes it over (entityId) and is not drawn apart from it.
export interface OwnProjectile {
  // key names it while it is drawn, the same before and after the server takes it over
  readonly key: string;
  flight: Flight;
  thrownAtTick: number;
  entityId?: bigint;
}

interface Thrown extends OwnProjectile {
  readonly seq: number;
  readonly sentAt: number;
  // whether the projectile of the server that took it over has been seen in the zonelayer
  seen: boolean;
}

// DrawnProjectile is where an own projectile is at a tick: the point and how far from the origin.
export interface DrawnProjectile {
  projectile: OwnProjectile;
  at: Point;
  distance: number;
}

// OwnProjectiles are the projectiles that the player threw (step 5 of plan/en/prediction.md): a
// cast that throws one shows it at once, flying by the rule of the server from the tick the cast is
// worked out to take effect in. When the server says what became of the cast, the projectile that
// it threw takes over the one of the client (matched by the number of the cast), and is drawn on
// the same flight; a cast that made nothing, or that the server never answered, makes it vanish. It
// is taken out when the projectile of the server is gone, or when it is spent before the server
// took it over.
export class OwnProjectiles {
  private thrown: Thrown[] = [];
  private seenResolved = 0;

  constructor(
    private readonly tickMs: number,
    // ackWaitMs is how long a cast may wait for the server to say what became of it
    private readonly ackWaitMs: () => number,
  ) {}

  // throw shows a projectile that a cast with the number seq throws at the time, on the flight, from
  // the tick the cast is worked out to take effect in.
  throw(seq: number, flight: Flight, thrownAtTick: number, now: number): void {
    this.thrown.push({ key: `own-${seq}`, seq, flight, thrownAtTick, sentAt: now, seen: false });
  }

  // update takes what the server told since the last time: the casts that it said made a projectile
  // or nothing, and the projectiles of the server that are gone; `tick` is the tick that the
  // projectiles are drawn at now.
  update(layer: ZoneLayerModel | undefined, now: number, tick: number): void {
    if (layer === undefined) return;
    const news = layer.resolvedCount - this.seenResolved;
    this.seenResolved = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      const projectile = this.thrown.find((thrown) => thrown.seq === resolved.seq);
      if (projectile === undefined) continue;
      const entityId = resolved.entityIds[0];
      if (entityId === undefined) {
        this.thrown = this.thrown.filter((thrown) => thrown !== projectile);
        continue;
      }
      projectile.entityId = entityId;
      projectile.thrownAtTick = resolved.tick;
    }
    this.thrown = this.thrown.filter((projectile) => {
      if (projectile.entityId === undefined) {
        return now - projectile.sentAt <= this.ackWaitMs() &&
          !flightSpent(projectile.flight, Math.floor(tick - projectile.thrownAtTick), this.tickMs);
      }
      const real = layer.entities.get(projectile.entityId);
      if (real?.projectile !== undefined) {
        projectile.seen = true;
        projectile.flight = real.projectile;
      }
      return real !== undefined || !projectile.seen;
    });
  }

  // takenOver is the projectiles of the server that are drawn as own projectiles, and not apart.
  takenOver(): ReadonlySet<bigint> {
    const ids = new Set<bigint>();
    for (const projectile of this.thrown) {
      if (projectile.entityId !== undefined) ids.add(projectile.entityId);
    }
    return ids;
  }

  // drawnAt is where each own projectile is at the tick, with a fraction.
  drawnAt(tick: number): DrawnProjectile[] {
    return this.thrown.map((projectile) => {
      const at = flightPointAt(projectile.flight, tick - projectile.thrownAtTick, this.tickMs);
      const { origin } = projectile.flight;
      return { projectile, at, distance: Math.hypot(at.x - origin.x, at.y - origin.y) };
    });
  }
}
