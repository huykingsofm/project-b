// The menu of the right button and the keys that open the tools of the browser, kept from a player
// who presses them by mistake. It is a courtesy, and no protection: the browser opens its tools by its
// own menu, and the server trusts nothing that the client says.

// opensTools says whether the key press is one that opens the tools of the browser: F12, Ctrl+Shift+I,
// J or C (Cmd+Option+I, J or C on a Mac), and Ctrl+U or Cmd+Option+U for the source of the page.
export function opensTools(event: Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'shiftKey' | 'altKey' | 'metaKey'>): boolean {
  const key = event.key.toLowerCase();
  if (key === 'f12') return true;
  const inspect = (event.ctrlKey && event.shiftKey) || (event.metaKey && event.altKey);
  if (inspect && (key === 'i' || key === 'j' || key === 'c')) return true;
  return key === 'u' && (event.ctrlKey || (event.metaKey && event.altKey));
}

// blockContextMenu stops the menu of the right button everywhere on the page, the text fields too
// (Ctrl+V still pastes). `target` is the window. It returns what stops it.
export function blockContextMenu(target: EventTarget): () => void {
  const onContextMenu = (event: Event): void => event.preventDefault();
  target.addEventListener('contextmenu', onContextMenu);
  return () => target.removeEventListener('contextmenu', onContextMenu);
}

// blockToolKeys stops the keys that open the tools of the browser. `target` is the window. It returns
// what stops it.
export function blockToolKeys(target: EventTarget): () => void {
  const onKeyDown = (event: Event): void => {
    if (opensTools(event as KeyboardEvent)) event.preventDefault();
  };
  target.addEventListener('keydown', onKeyDown);
  return () => target.removeEventListener('keydown', onKeyDown);
}
