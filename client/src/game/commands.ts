import { create } from '@bufbuild/protobuf';
import type { Point } from '../world/geometry.js';
import {
  CastSkillSchema,
  ChatSchema,
  ClientMessageSchema,
  EnterWorldSchema,
  MoveToSchema,
  SetAutoSchema,
  type AutoKind,
  type ChatScope,
  type ClientMessage,
} from '../proto/game/v1/game_pb.js';

// CommandSender sends a command and returns the number that it was given.
export interface CommandSender {
  send(message: ClientMessage): number;
}

// The kinds of command that the client predicts what they do, by the name that the rules of the
// prediction are filed under: a move, and an order that stops one (an attack replaces a move).
export const MOVE_TO_KIND = 'moveTo';
export const STAND_KIND = 'stand';

// The commands that a player gives, as the messages of game.v1. The character that acts is never
// in them: the server knows it from the connection.

export function enterWorld(name: string, groupId: bigint = 0n): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'enterWorld', value: create(EnterWorldSchema, { name, groupId }) },
  });
}

// groupIdOf is the ID of the group that a player typed: a whole number, and 0 (no group) for nothing
// or for anything that is not one.
export function groupIdOf(text: string): bigint {
  const digits = text.trim();
  if (!/^\d{1,20}$/.test(digits)) return 0n;
  const id = BigInt(digits);
  return id <= 0xffffffffffffffffn ? id : 0n;
}

// moveTo asks to go through the points, the last of which is where the move ends: the client works
// out the way, and the server steps straight toward each point.
export function moveTo(points: readonly Point[]): ClientMessage {
  return create(ClientMessageSchema, {
    body: {
      case: 'moveTo',
      value: create(MoveToSchema, { points: points.map(({ x, y }) => ({ x, y })) }),
    },
  });
}

// CastTarget is what a skill is cast on: a character, or a point for a skill that is aimed at a
// place.
export type CastTarget = { readonly characterId: bigint } | { readonly point: Point };

// castSkill asks to cast a skill that the character owns on the target; the normal attack is a
// skill too.
export function castSkill(skillId: number, target: CastTarget): ClientMessage {
  const aimed =
    'characterId' in target
      ? { case: 'targetCharacterId' as const, value: target.characterId }
      : { case: 'targetPoint' as const, value: { x: target.point.x, y: target.point.y } };
  return create(ClientMessageSchema, {
    body: { case: 'castSkill', value: create(CastSkillSchema, { skillId, target: aimed }) },
  });
}

export function chat(scope: ChatScope, text: string): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'chat', value: create(ChatSchema, { scope, text }) },
  });
}

// setAuto turns the auto mode of the character on for the kind, or off.
export function setAuto(kind: AutoKind): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'setAuto', value: create(SetAutoSchema, { kind }) },
  });
}
