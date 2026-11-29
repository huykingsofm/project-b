import { create, toBinary } from '@bufbuild/protobuf';
import {
  EngineViewSchema,
  EntityKind,
  EntitySchema,
  CharacterDetailSchema,
  ServerMessageSchema,
  VecSchema,
  ZoneLayerViewSchema,
  type Entity as EntityMessage,
  type ServerMessage,
} from '../src/proto/game/v1/game_pb.js';
import {
  EventBatchSchema,
  EventSchema,
  StateRefusalSchema,
  StateResponseSchema,
  SubscribedSchema,
  type Event,
  type EventBatch,
  type StateRefusal,
  type StateResponse,
  type Subscribed,
} from '../src/proto/transport/v1/transport_pb.js';
import { StateType } from '../src/world/engineId.js';

// engineOf is the ID of an engine of the type with the number.
export function engineOf(type: number, local: bigint): bigint {
  return (BigInt(type) << 56n) | local;
}

export const ZONELAYER = engineOf(StateType.ZoneLayer, 1n);
export const ZONE = engineOf(StateType.Zone, 1n);
export const WORLD = engineOf(StateType.World, 1n);

export function subscribed(engine: bigint, generation: bigint): Subscribed {
  return create(SubscribedSchema, { engineId: engine, generation });
}

export function event(number: number, message: ServerMessage): Event {
  return create(EventSchema, { number, message: toBinary(ServerMessageSchema, message) });
}

export function batch(engine: bigint, tick: bigint, generation: bigint, events: Event[] = []): EventBatch {
  return create(EventBatchSchema, { engineId: engine, tick, generation, events });
}

export function stateResponse(engine: bigint, generation: bigint, tick: bigint, view: Uint8Array = new Uint8Array()): StateResponse {
  return create(StateResponseSchema, { engineId: engine, generation, tick, view });
}

export function stateRefusal(engine: bigint, generation: bigint, reason: number): StateRefusal {
  return create(StateRefusalSchema, { engineId: engine, generation, reason });
}

export function character(entityId: bigint, characterId: bigint, name: string, x: number, y: number): EntityMessage {
  return create(EntitySchema, {
    entityId,
    kind: EntityKind.CHARACTER,
    pos: create(VecSchema, { x, y }),
    radius: 256,
    detail: { case: 'character', value: create(CharacterDetailSchema, { characterId, name, health: 100, maxHealth: 100 }) },
  });
}

export function zoneLayerView(viewerCharacterId: bigint, viewerEntityId: bigint, entities: EntityMessage[]): Uint8Array {
  return toBinary(
    EngineViewSchema,
    create(EngineViewSchema, {
      body: {
        case: 'zonelayer',
        value: create(ZoneLayerViewSchema, { zoneId: ZONE, viewerCharacterId, viewerEntityId, entities }),
      },
    }),
  );
}
