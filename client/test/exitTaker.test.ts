import { describe, expect, it } from 'vitest';
import { ExitTaker, exitAt } from '../src/app/exitTaker.js';
import type { CommandSender } from '../src/game/commands.js';
import type { ClientMessage } from '../src/proto/game/v1/game_pb.js';
import type { Exit } from '../src/world/model.js';

const exit: Exit = { entityId: 7n, minX: 100, minY: 200, maxX: 195, maxY: 295, toZoneId: 2n };

function aSender(): { sender: CommandSender; sent: ClientMessage[] } {
  const sent: ClientMessage[] = [];
  return { sender: { send: (message) => sent.push(message) }, sent };
}

describe('exitAt', () => {
  it('finds the exit whose area has the point, edges included', () => {
    expect(exitAt({ x: 100, y: 295 }, [exit])).toBe(exit);
    expect(exitAt({ x: 99, y: 250 }, [exit])).toBeUndefined();
    expect(exitAt({ x: 150, y: 296 }, [exit])).toBeUndefined();
  });
});

describe('ExitTaker', () => {
  it('asks once a second while the character is inside, and not outside', () => {
    const { sender, sent } = aSender();
    const taker = new ExitTaker(sender);
    taker.update({ x: 0, y: 0 }, [exit], 0);
    expect(sent).toHaveLength(0);
    taker.update({ x: 150, y: 250 }, [exit], 100);
    taker.update({ x: 150, y: 250 }, [exit], 600);
    expect(sent).toHaveLength(1);
    taker.update({ x: 150, y: 250 }, [exit], 1100);
    expect(sent).toHaveLength(2);
  });
});
