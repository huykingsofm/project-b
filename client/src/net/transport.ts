// A Transport is a message socket as the connection needs it: it is what a test gives a fake of,
// and what the browser gives a WebSocket for. It starts to open when it is made.
export interface Transport {
  send(data: Uint8Array): void;
  close(code: number, reason: string): void;
  onopen: (() => void) | null;
  onmessage: ((data: Uint8Array) => void) | null;
  onclose: ((code: number, reason: string) => void) | null;
}

// The close codes of the protocol (plan/en/protocol.md). A code below 4000 is the one of WebSocket.
export const CloseCode = {
  Normal: 1000,
  InvalidFrame: 4000,
  Version: 4001,
  Credentials: 4002,
  QueueFull: 4003,
  TooManyCommands: 4004,
  Stopping: 4005,
  Replaced: 4006,
  SyncTimeout: 4007,
  Silent: 4008,
} as const;
