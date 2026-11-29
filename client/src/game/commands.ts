import { create } from '@bufbuild/protobuf';
import {
  AttackSchema,
  ChatSchema,
  ClientMessageSchema,
  EnterWorldSchema,
  MoveSchema,
  type ChatScope,
  type ClientMessage,
  type Dir,
} from '../proto/game/v1/game_pb.js';

// The commands that a player gives, as the messages of game.v1. The character that acts is never
// in them: the server knows it from the connection.

export function enterWorld(name: string): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'enterWorld', value: create(EnterWorldSchema, { name }) },
  });
}

export function move(dir: Dir, ticks: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'move', value: create(MoveSchema, { dir, ticks }) },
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
