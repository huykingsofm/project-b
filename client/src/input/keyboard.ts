import { directionOf, type MoveController } from './moves.js';

// watchKeyboard gives the controller the direction that the keys of the window ask for, except
// while a text field has the focus (the chat).
export function watchKeyboard(target: Window, moves: MoveController): () => void {
  const keys = new Set<string>();
  const typing = () => target.document.activeElement instanceof HTMLInputElement;
  const onDown = (event: KeyboardEvent) => {
    if (typing()) return;
    keys.add(event.key.length === 1 ? event.key.toLowerCase() : event.key);
    moves.hold(directionOf(keys));
  };
  const onUp = (event: KeyboardEvent) => {
    keys.delete(event.key.length === 1 ? event.key.toLowerCase() : event.key);
    moves.hold(directionOf(keys));
  };
  const onBlur = () => {
    keys.clear();
    moves.stop();
  };
  target.addEventListener('keydown', onDown);
  target.addEventListener('keyup', onUp);
  target.addEventListener('blur', onBlur);
  return () => {
    target.removeEventListener('keydown', onDown);
    target.removeEventListener('keyup', onUp);
    target.removeEventListener('blur', onBlur);
  };
}
