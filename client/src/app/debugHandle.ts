// DEBUG_PARAMETER is the word of the address that turns the debug handle on: `?debug`.
const DEBUG_PARAMETER = 'debug';

// debugOn says whether the address asks for the debug handle.
export function debugOn(search: string): boolean {
  return new URLSearchParams(search).has(DEBUG_PARAMETER);
}

// exposeForDebug puts the parts of the running game on `window.game`, for a person or a tool to
// read its state in the console of the browser. It is done only when the address has `?debug`: the
// page of a player has no such handle.
export function exposeForDebug(parts: Record<string, unknown>): void {
  (window as unknown as { game: Record<string, unknown> }).game = parts;
}
