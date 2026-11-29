// What the player does with the mouse and the keys, as it happens on the screen. This module knows
// nothing of the game: it says where and what was pressed, and the game decides what that means.

export interface PointerHandlers {
  // rightClick and leftClick say where on the canvas the button was pressed, in pixels
  rightClick(screenX: number, screenY: number): void;
  leftClick(screenX: number, screenY: number): void;
  // key says a key was pressed, as KeyboardEvent.key says it, in lower case; Escape comes as 'escape'
  key(key: string): void;
}

// watchPointer reports the clicks on the canvas, with no menu for the right button, and the keys
// pressed anywhere but in a field of text. It returns what stops it.
export function watchPointer(
  canvas: HTMLCanvasElement,
  target: Window,
  handlers: PointerHandlers,
): () => void {
  const onContextMenu = (event: Event): void => event.preventDefault();
  const onPointerDown = (event: PointerEvent): void => {
    if (event.button === 2) handlers.rightClick(event.offsetX, event.offsetY);
    else if (event.button === 0) handlers.leftClick(event.offsetX, event.offsetY);
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.target instanceof HTMLInputElement || event.repeat) return;
    handlers.key(event.key.toLowerCase());
  };
  canvas.addEventListener('contextmenu', onContextMenu);
  canvas.addEventListener('pointerdown', onPointerDown);
  target.addEventListener('keydown', onKeyDown);
  return () => {
    canvas.removeEventListener('contextmenu', onContextMenu);
    canvas.removeEventListener('pointerdown', onPointerDown);
    target.removeEventListener('keydown', onKeyDown);
  };
}
