import { create } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Decoder } from '../src/game/decoder.js';
import {
  ActivityEndedSchema,
  ActivityEndReason,
  ActivitySchema,
  ActivityStartedSchema,
  CharacterDetailSchema,
  CommandResolvedSchema,
  DragonFlightEntitySchema,
  EntityAppearedSchema,
  EntityKind,
  EntitySchema,
  ServerMessageSchema,
  SkillEntityDetailSchema,
  VecSchema,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import {
  DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, WALK_ACTIVITY_KIND, moveRefusedBy, moveSpeedPercentOf, skillRefusedBy,
} from '../src/skills/activities.js';
import type { SkillCaster } from '../src/skills/caster.js';
import { DRAGON_FLIGHT } from '../src/skills/dragonFlight.js';
import { NORMAL_ATTACK } from '../src/skills/normalAttack.js';
import { DRAGON_FLIGHT_SKILL_ID, WorldModel, type ShownActivity } from '../src/world/model.js';
import { CELL, character, event, ZONELAYER, zoneLayerView } from './helpers.js';

const message = (body: ServerMessage['body']) => create(ServerMessageSchema, { body });

function started() {
  const world = new WorldModel();
  let clock = 1000;
  const decoder = new Decoder(world, () => clock, { failed: () => undefined }, CELL);
  decoder.state(ZONELAYER, 1n, 5n, zoneLayerView(7n, 11n, [character(11n, 7n, 'An', 1500, 2500), character(12n, 8n, 'Binh', 3500, 2500)]));
  return { world, decoder, layer: world.zoneLayers.get(ZONELAYER), tick: (ms: number) => (clock += ms) };
}

const running = (kind: number, startedAt = 0): ShownActivity => ({ number: 1n, kind, startedAt, predictedSeq: 0 });

// numbers are the numbers of the skills that a server tells, as the world of the tests has them.
const caster: SkillCaster = {
  numbers: new Map([
    ['skills.dragon_flight.range_units', 400], ['skills.dragon_flight.max_range_units', 665],
    ['skills.dragon_flight.charge_milliseconds', 2000], ['skills.dragon_flight.hold_milliseconds', 3000],
    ['skills.dragon_flight.start_units', 42], ['skills.dragon_flight.speed_per_second', 406],
    ['skills.dragon_flight.charge_move_speed_percent', 50],
  ]),
  weaponAttackRangeUnits: 0,
};

describe('the activities that the server tells', () => {
  it('keeps an activity that starts, turns the character, and drops it when it ends', () => {
    const { decoder, layer } = started();

    decoder.events(ZONELAYER, 6n, [event(0, message({ case: 'activityStarted', value: create(ActivityStartedSchema, {
      entityId: 12n, facing: 6,
      activity: create(ActivitySchema, {
        number: 4n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, millisecondsLeft: 1500n,
      }),
    }) }))]);

    const binh = layer?.entities.get(12n);
    expect(binh?.facing).toBe(6);
    expect(binh?.activities).toEqual([{
      number: 4n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, startedAt: 1000, endsAt: 2500, predictedSeq: 0,
    }]);

    decoder.events(ZONELAYER, 7n, [event(1, message({ case: 'activityEnded', value: create(ActivityEndedSchema, {
      entityId: 12n, number: 4n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, reason: ActivityEndReason.FINISHED,
    }) }))]);

    expect(binh?.activities).toEqual([]);
  });

  it('keeps a thing of a skill whose caster is not seen, as old as the server says', () => {
    const { decoder, layer } = started();

    decoder.events(ZONELAYER, 6n, [event(0, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, {
      entity: create(EntitySchema, {
        entityId: 20n, kind: EntityKind.SKILL_ENTITY, pos: create(VecSchema, { x: 240, y: 0 }), radius: 248,
        detail: { case: 'skillEntity', value: create(SkillEntityDetailSchema, {
          skillId: DRAGON_FLIGHT_SKILL_ID, casterEntityId: 0n, millisecondsSinceStart: 600n,
          detail: { case: 'dragonFlight', value: create(DragonFlightEntitySchema, {
            origin: create(VecSchema, { x: 0, y: 0 }), toward: create(VecSchema, { x: 10, y: 0 }),
            startUnits: 42, rangeUnits: 400, distanceUnits: 42, speedPerSecond: 406, radiusUnits: 42,
          }) },
        }) },
      }),
    }) }))]);

    expect(layer?.entities.get(20n)?.skillEntity).toEqual({
      skillId: DRAGON_FLIGHT_SKILL_ID, casterEntityId: 0n, startedAt: 400,
      shape: {
        skill: 'dragonFlight',
        flight: { origin: { x: 0, y: 0 }, toward: { x: 10, y: 0 }, startUnits: 42, rangeUnits: 400, speedPerSecond: 406 },
        radiusUnits: 42,
      },
    });
  });

  it('keeps what a character that comes into sight is doing', () => {
    const { decoder, layer } = started();

    decoder.events(ZONELAYER, 6n, [event(0, message({ case: 'entityAppeared', value: create(EntityAppearedSchema, {
      entity: create(EntitySchema, {
        entityId: 13n, kind: EntityKind.CHARACTER, pos: create(VecSchema, { x: 10, y: 20 }), radius: 12,
        detail: { case: 'character', value: create(CharacterDetailSchema, {
          characterId: 9n, name: 'Cuong',
          activities: [create(ActivitySchema, {
            number: 2n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, millisecondsLeft: 900n, millisecondsRun: 2100n,
          })],
        }) },
      }),
    }) }))]);

    expect(layer?.entities.get(13n)?.activities).toEqual([{
      number: 2n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, startedAt: -1100, endsAt: 1900, predictedSeq: 0,
    }]);
  });

  it('keeps the kind that refused a command, and drops what the client predicted for it', () => {
    const { decoder, layer } = started();
    const self = layer?.entities.get(11n);
    if (self === undefined) throw new Error('the viewer is not in the zonelayer');
    self.activities = [{ number: 0n, kind: WALK_ACTIVITY_KIND, startedAt: 900, predictedSeq: 3 }];

    decoder.events(ZONELAYER, 6n, [event(0, message({ case: 'commandResolved', value: create(CommandResolvedSchema, {
      seq: 3, refusedByActivityKind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND,
    }) }))]);

    expect(self.activities).toEqual([]);
    expect(layer?.resolved.at(-1)).toEqual({ seq: 3, tick: 6, entityIds: [], refusedByActivityKind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND });
  });
});

describe('the rules of the activities of the player\'s character', () => {
  it('refuses a skill while a charge runs, and no walk while no activity is rooted', () => {
    expect(moveRefusedBy([running(DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND)])).toBe(0);
    expect(moveRefusedBy([running(WALK_ACTIVITY_KIND)])).toBe(0);
    expect(skillRefusedBy([running(DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND)])).toBe(DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND);
    expect(skillRefusedBy([running(WALK_ACTIVITY_KIND)])).toBe(0);
    expect(skillRefusedBy(undefined)).toBe(0);
  });

  it('charges dragon flight at a press, and lets it go at the next with the range that the charge reached', () => {
    const charge = DRAGON_FLIGHT.predictedActivity?.(undefined, { x: 0, y: 0 }, { x: 900, y: 0 }, caster, 100);
    const charging = [running(DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, 100)];

    expect(charge).toEqual({
      number: 0n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, startedAt: 100, endsAt: 3100, predictedSeq: 0,
    });
    expect(DRAGON_FLIGHT.cooldownAtPress(undefined)).toBe(false);
    expect(DRAGON_FLIGHT.predictedFlight?.(undefined, { x: 0, y: 0 }, { x: 900, y: 0 }, caster, 100)).toBeUndefined();
    // a second after the press, half of the 265 units that it grows by in two seconds
    expect(DRAGON_FLIGHT.refusedBy(charging)).toBe(0);
    expect(DRAGON_FLIGHT.cooldownAtPress(charging)).toBe(true);
    expect(DRAGON_FLIGHT.predictedActivity?.(charging, { x: 0, y: 0 }, { x: 900, y: 0 }, caster, 1100)).toBeUndefined();
    expect(DRAGON_FLIGHT.predictedFlight?.(charging, { x: 0, y: 0 }, { x: 900, y: 0 }, caster, 1100)).toEqual({
      origin: { x: 0, y: 0 }, toward: { x: 900, y: 0 }, startUnits: 42, rangeUnits: 532, speedPerSecond: 406,
    });
    expect(DRAGON_FLIGHT.rangeUnits(caster, charging, 9100)).toBe(665);
    expect(NORMAL_ATTACK.refusedBy(charging)).toBe(DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND);
  });

  it('slows the walk to the percent that a charge gives, and not otherwise', () => {
    expect(moveSpeedPercentOf([running(DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND)], caster.numbers)).toBe(50);
    expect(moveSpeedPercentOf([running(WALK_ACTIVITY_KIND)], caster.numbers)).toBe(100);
    expect(moveSpeedPercentOf(undefined, caster.numbers)).toBe(100);
    expect(DRAGON_FLIGHT.keepsWalk).toBe(true);
    expect(NORMAL_ATTACK.keepsWalk).toBe(false);
  });
});
