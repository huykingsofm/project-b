import { create } from '@bufbuild/protobuf';
import type { Point } from '../world/geometry.js';
import {
  CastSkillSchema,
  ChatSchema,
  ClientMessageSchema,
  DeleteItemSchema,
  CreateCharacterSchema,
  JoinWorldSchema,
  EquipItemSchema,
  LearnSkillSchema,
  MoveItemSchema,
  MoveSkillSlotSchema,
  MoveToSchema,
  PickUpSchema,
  TakeExitSchema,
  SetAutoSchema,
  SetUsableItemSlotSchema,
  SplitItemSchema,
  UnequipItemSchema,
  SetRunSchema,
  SetSeclusionSchema,
  SpendPotentialSchema,
  ResetPotentialSchema,
  BreakthroughSchema,
  type BubbleKind,
  SaySchema,
  UnlearnSkillSchema,
  UseItemSchema,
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
// RUN_KIND is the command that sets the gait: it changes the speed of the ticks from the one it takes
// effect in, which is what the moves are worked out with.
export const RUN_KIND = 'run';

// The commands that a player gives, as the messages of game.v1. The character that acts is never
// in them: the server knows it from the connection.

// createCharacter asks for the character of a player that has none, with the name, in the group
// (0n: none), with the look and the zone to start in (its number, counted from 1) that the player
// chose. It stays out of the world until joinWorld.
export function createCharacter(name: string, groupId: bigint, lookId: number, startZone: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: {
      case: 'createCharacter',
      value: create(CreateCharacterSchema, { name, groupId, lookId, startZone }),
    },
  });
}

// joinWorld brings the character of the player into the world.
export function joinWorld(): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'joinWorld', value: create(JoinWorldSchema, {}) },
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

// AutoChoices are what the player tells the auto: whom it goes after and what it picks up, as the
// bitmasks that the server reads (SetAuto).
export interface AutoChoices {
  readonly targetKinds: number;
  readonly pickupGroups: number;
  readonly skipOwnedSkillBooks: boolean;
  readonly itemsFirst: boolean;
}

// setAuto turns the auto mode of the character on or off, with the choices.
export function setAuto(on: boolean, choices: AutoChoices): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'setAuto', value: create(SetAutoSchema, { on, ...choices }) },
  });
}

// pickUp picks up an item that lies on the ground within reach of the character.
export function pickUp(itemEntityId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'pickUp', value: create(PickUpSchema, { itemEntityId }) },
  });
}

// takeExit takes the exit that the character stands in to the zone that it leads to.
export function takeExit(exitEntityId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'takeExit', value: create(TakeExitSchema, { exitEntityId }) },
  });
}

// The commands on what the character holds. A stack of the inventory is named by its
// inventoryItemId, which stays when it moves; a slot of the equipment, of the skills or of the items
// that are used by its index, from 0.

export function deleteItem(inventoryItemId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'deleteItem', value: create(DeleteItemSchema, { inventoryItemId }) },
  });
}

export function splitItem(inventoryItemId: bigint, count: number, toSlotIndex: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'splitItem', value: create(SplitItemSchema, { inventoryItemId, count, toSlotIndex }) },
  });
}

export function moveItem(inventoryItemId: bigint, toSlotIndex: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'moveItem', value: create(MoveItemSchema, { inventoryItemId, toSlotIndex }) },
  });
}

export function equipItem(inventoryItemId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'equipItem', value: create(EquipItemSchema, { inventoryItemId }) },
  });
}

export function unequipItem(slotIndex: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'unequipItem', value: create(UnequipItemSchema, { slotIndex }) },
  });
}

export function learnSkill(inventoryItemId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'learnSkill', value: create(LearnSkillSchema, { inventoryItemId }) },
  });
}

export function unlearnSkill(inventoryItemId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'unlearnSkill', value: create(UnlearnSkillSchema, { inventoryItemId }) },
  });
}

// setRun says that the player holds the key of the run (true) or let it go (false).
export function setRun(run: boolean): ClientMessage {
  return create(ClientMessageSchema, { body: { case: 'setRun', value: create(SetRunSchema, { run }) } });
}

export function moveSkillSlot(inventoryItemId: bigint, toSlotIndex: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'moveSkillSlot', value: create(MoveSkillSlotSchema, { inventoryItemId, toSlotIndex }) },
  });
}

// setUsableItemSlot names the kind of item in a slot of the items that are used, 0 for none.
export function setUsableItemSlot(slotIndex: number, itemId: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'setUsableItemSlot', value: create(SetUsableItemSlotSchema, { slotIndex, itemId }) },
  });
}

export function useItem(inventoryItemId: bigint): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'useItem', value: create(UseItemSchema, { inventoryItemId }) },
  });
}

// setSeclusion says that the player's character secludes itself to take in the spiritual qi of its
// zone (true), or ends it (false).
export function setSeclusion(on: boolean): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'setSeclusion', value: create(SetSeclusionSchema, { on }) },
  });
}

// spendPotential puts points of potential in the group of the name.
export function spendPotential(group: string, points: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'spendPotential', value: create(SpendPotentialSchema, { group, points }) },
  });
}

// resetPotential takes back every point that the character spent.
export function resetPotential(): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'resetPotential', value: create(ResetPotentialSchema, {}) },
  });
}

// say makes the character say a line over its head: the kind of line and the variant that was picked.
export function sayLine(kind: BubbleKind, variant: number): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'say', value: create(SaySchema, { kind, variant }) },
  });
}

// breakthrough tries to take the character up a step of its cultivation with the pills in the
// stacks of the inventory (a stack named twice gives two pills).
export function breakthrough(inventoryItemIds: readonly bigint[]): ClientMessage {
  return create(ClientMessageSchema, {
    body: { case: 'breakthrough', value: create(BreakthroughSchema, { inventoryItemIds: [...inventoryItemIds] }) },
  });
}
