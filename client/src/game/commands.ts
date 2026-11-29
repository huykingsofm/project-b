import { create } from '@bufbuild/protobuf';
import {
  AttackSchema,
  ChatSchema,
  ClientMessageSchema,
  EnterWorldSchema,
  MoveToSchema,
  type ChatScope,
  type ClientMessage,
} from '../proto/game/v1/game_pb.js';

// The commands that a player gives, as the messages of game.v1. The character that acts is never
// in them: the server knows it from the connection.

export function enterWorld(name: string): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'enterWorld', value: create(EnterWorldSchema, { name }) },
  });
}

// moveTo asks to go through the points, the last of which is where the move ends: the client works
// out the way, and the server steps straight toward each point.
export function moveTo(points: ReadonlyArray<{ x: number; y: number }>): ClientMessage {
  return create(ClientMessageSchema, {
    body: {
      case: 'moveTo',
      value: create(MoveToSchema, { points: points.map(({ x, y }) => ({ x, y })) }),
    },
  });
}

export function attack(targetCharacterId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'attack', value: create(AttackSchema, { targetCharacterId }) },
  });
}

export function chat(scope: ChatScope, text: string): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'chat', value: create(ChatSchema, { scope, text }) },
  });
}
