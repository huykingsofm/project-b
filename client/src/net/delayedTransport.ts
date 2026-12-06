import type { Transport } from './transport.js';

// delayedTransport is the Transport with every message, sent or received, and the close, held for
// halfRoundTripMs before it goes on, so that a message takes a round trip of twice that longer. The
// order of the messages stays, since a timer that is set before another one with the same delay
// goes off before it. It is a tool of development, to try the game with a slow connection.
export function delayedTransport(inner: Transport, halfRoundTripMs: number): Transport {
  const delayed: Transport = {
    send: (data) => void setTimeout(() => inner.send(data), halfRoundTripMs),
    close: (code, reason) => void setTimeout(() => inner.close(code, reason), halfRoundTripMs),
    onopen: null,
    onmessage: null,
    onclose: null,
  };
  inner.onopen = () => delayed.onopen?.();
  inner.onmessage = (data) => void setTimeout(() => delayed.onmessage?.(data), halfRoundTripMs);
  inner.onclose = (code, reason) =>
    void setTimeout(() => delayed.onclose?.(code, reason), halfRoundTripMs);
  return delayed;
}
