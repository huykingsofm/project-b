import { fromBinary, toBinary } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';
import { Entering, type EnteringWorld } from '../src/app/entering.js';
import {
  ClientMessageSchema,
  RefusalReason,
  type ClientMessage,
} from '../src/proto/game/v1/game_pb.js';
import type { ZoneLayerModel } from '../src/world/model.js';

// anEntering is an Entering whose commands are kept, in a world that the test changes, asking the
// player for the names in order.
function anEntering(names: string[]) {
  const sent: ClientMessage[] = [];
  const world: EnteringWorld = { ownCharacterId: 0n, zoneLayerOfSelf: () => undefined };
  let entered = 0;
  const entering = new Entering(
    {
      send: (message) => {
        // the message as it goes over the wire
        sent.push(fromBinary(ClientMessageSchema, toBinary(ClientMessageSchema, message)));
        return sent.length;
      },
    },
    world,
    () => Promise.resolve({ name: names.shift() ?? 'none', groupId: 7n, lookId: 2, startZone: 3 }),
    { entered: () => (entered += 1) },
  );
  return { entering, sent, world, entered: () => entered };
}

// cases is what each command that was sent is.
function cases(sent: ClientMessage[]): string[] {
  return sent.map((message) => message.body.case ?? '');
}

// flush lets the answer of the player come.
const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

const standing = (() => ({}) as ZoneLayerModel);

describe('Entering', () => {
  it('joins at once with an account that has a character, and is done when it stands', () => {
    const { entering, sent, world, entered } = anEntering([]);
    entering.start(true);
    expect(cases(sent)).toEqual(['joinWorld']);
    entering.check();
    expect(entered()).toBe(0);
    world.zoneLayerOfSelf = standing;
    entering.check();
    entering.check();
    expect(entered()).toBe(1);
  });

  it('creates the character that the player chose, and joins only once the world tells it', async () => {
    const { entering, sent, world } = anEntering(['An']);
    entering.start(false);
    await flush();
    expect(cases(sent)).toEqual(['createCharacter']);
    const create = sent[0]?.body;
    expect(create?.case === 'createCharacter' && create.value).toMatchObject({ name: 'An', groupId: 7n, lookId: 2, startZone: 3 });
    entering.check();
    expect(cases(sent)).toEqual(['createCharacter']);
    world.ownCharacterId = 1n;
    entering.check();
    entering.check();
    expect(cases(sent)).toEqual(['createCharacter', 'joinWorld']);
  });

  it('asks the player again when the world lost the character', async () => {
    const { entering, sent } = anEntering(['An']);
    entering.start(true);
    expect(entering.refused(1, RefusalReason.NO_CHARACTER)).toBe(true);
    await flush();
    expect(cases(sent)).toEqual(['joinWorld', 'createCharacter']);
  });

  it('joins when the server says that the account has a character', async () => {
    const { entering, sent } = anEntering(['An']);
    entering.start(false);
    await flush();
    expect(entering.refused(1, RefusalReason.HAS_CHARACTER)).toBe(true);
    expect(cases(sent)).toEqual(['createCharacter', 'joinWorld']);
  });

  it('tells a name that is not allowed to the player and asks again', async () => {
    const { entering, sent } = anEntering(['\u0007', 'An']);
    entering.start(false);
    await flush();
    expect(entering.refused(1, RefusalReason.BAD_NAME)).toBe(false);
    await flush();
    expect(cases(sent)).toEqual(['createCharacter', 'createCharacter']);
  });

  it('leaves a refusal of another command to the player', () => {
    const { entering } = anEntering([]);
    entering.start(true);
    expect(entering.refused(9, RefusalReason.NO_CHARACTER)).toBe(false);
    expect(entering.refused(1, RefusalReason.BUSY)).toBe(false);
  });
});
