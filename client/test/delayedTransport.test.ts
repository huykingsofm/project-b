import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { delayedTransport } from '../src/net/delayedTransport.js';
import type { Transport } from '../src/net/transport.js';

function aTransport(): Transport & { sent: number[] } {
  const sent: number[] = [];
  return { sent, send: (data) => void sent.push(data[0] as number), close: () => {}, onopen: null, onmessage: null, onclose: null };
}

describe('delayedTransport', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('holds what is sent for the delay, and keeps the order', () => {
    const inner = aTransport();
    const delayed = delayedTransport(inner, 50);
    delayed.send(new Uint8Array([1]));
    delayed.send(new Uint8Array([2]));
    vi.advanceTimersByTime(49);
    expect(inner.sent).toEqual([]);
    vi.advanceTimersByTime(1);
    expect(inner.sent).toEqual([1, 2]);
  });

  it('holds what is received for the delay, and keeps the order', () => {
    const inner = aTransport();
    const delayed = delayedTransport(inner, 50);
    const got: number[] = [];
    delayed.onmessage = (data) => void got.push(data[0] as number);
    inner.onmessage?.(new Uint8Array([7]));
    inner.onmessage?.(new Uint8Array([8]));
    vi.advanceTimersByTime(49);
    expect(got).toEqual([]);
    vi.advanceTimersByTime(1);
    expect(got).toEqual([7, 8]);
  });

  it('tells the close after the messages that came before it', () => {
    const inner = aTransport();
    const delayed = delayedTransport(inner, 50);
    const seen: string[] = [];
    delayed.onmessage = () => void seen.push('message');
    delayed.onclose = () => void seen.push('close');
    inner.onmessage?.(new Uint8Array([1]));
    inner.onclose?.(1000, '');
    vi.advanceTimersByTime(50);
    expect(seen).toEqual(['message', 'close']);
  });
});
