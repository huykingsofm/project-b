// What the player does with the mouse and the keys, as it happens on the screen. This module knows
// nothing of the game: it says where and what was pressed, and the game decides what that means.

export interface PointerHandlers {
  // rightClick and leftClick say where on the canvas the button was pressed, in pixels
  rightClick(screenX: number, screenY: number): void;
  leftClick(screenX: number, screenY: number): void;
  // hover says where the mouse is on the canvas, or that it has left it
  hover(screenX: number | undefined, screenY: number | undefined): void;
  // key says a key was pressed, as KeyboardEvent.key says it, in lower case; Escape comes as
  // 'escape'. The repeats of a key that is held are not said.
  key(key: string): void;
  // keyUp says a key that was pressed was let go, the same way
  keyUp(key: string): void;
  // shift says that Shift is held (true) or let go (false), also when the window loses the focus
  shift(held: boolean): void;
}

// watchPointer reports the clicks on the canvas, with no menu for the right button, and the keys
// pressed anywhere but in a field of text. It returns what stops it.
export function watchPointer(
  canvas: HTMLCanvasElement,
  target: Window,
  handlers: PointerHandlers,
): () => void {
  const onPointerMove = (event: PointerEvent): void => handlers.hover(event.offsetX, event.offsetY);
  const onPointerLeave = (): void => handlers.hover(undefined, undefined);
  const onPointerDown = (event: PointerEvent): void => {
    if (event.button === 2) handlers.rightClick(event.offsetX, event.offsetY);
    else if (event.button === 0) handlers.leftClick(event.offsetX, event.offsetY);
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.target instanceof HTMLInputElement || event.repeat) return;
    if (event.key === 'Shift') handlers.shift(true);
    // space is for the game, not for the button or the page that has the focus
    if (event.key === ' ') event.preventDefault();
    handlers.key(event.key.toLowerCase());
  };
  const onKeyUp = (event: KeyboardEvent): void => {
    if (event.key === 'Shift') handlers.shift(false);
    if (event.target instanceof HTMLInputElement) return;
    handlers.keyUp(event.key.toLowerCase());
  };
  const onBlur = (): void => handlers.shift(false);
  canvas.addEventListener('pointerdown', onPointerDown);
  canvas.addEventListener('pointermove', onPointerMove);
  canvas.addEventListener('pointerleave', onPointerLeave);
  target.addEventListener('keydown', onKeyDown);
  target.addEventListener('keyup', onKeyUp);
  target.addEventListener('blur', onBlur);
  return () => {
    canvas.removeEventListener('pointerdown', onPointerDown);
    canvas.removeEventListener('pointermove', onPointerMove);
    canvas.removeEventListener('pointerleave', onPointerLeave);
    target.removeEventListener('keydown', onKeyDown);
    target.removeEventListener('keyup', onKeyUp);
    target.removeEventListener('blur', onBlur);
  };
}
