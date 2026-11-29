import type { Transport } from './transport.js';

// openWebSocket makes a Transport of a browser WebSocket to the url.
export function openWebSocket(url: string): Transport {
  const socket = new WebSocket(url);
  socket.binaryType = 'arraybuffer';
  const transport: Transport = {
    // the bytes are ours alone, never a shared buffer
    send: (data) => socket.send(data as Uint8Array<ArrayBuffer>),
    close: (code, reason) => socket.close(code, reason),
    onopen: null,
    onmessage: null,
    onclose: null,
  };
  socket.onopen = () => transport.onopen?.();
  socket.onmessage = (event) => {
    if (event.data instanceof ArrayBuffer) transport.onmessage?.(new Uint8Array(event.data));
  };
  socket.onclose = (event) => transport.onclose?.(event.code, event.reason);
  return transport;
}
