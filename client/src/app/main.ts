import { Application } from 'pixi.js';
import { attack, move } from '../game/commands.js';
import { watchKeyboard } from '../input/keyboard.js';
import { MoveController } from '../input/moves.js';
import { closeText } from '../net/transport.js';
import { openWebSocket } from '../net/webSocketTransport.js';
import { loadArt } from '../render/assets.js';
import { makeMagicFrames } from '../render/magic.js';
import { Scene } from '../render/scene.js';
import { Ui } from '../ui/ui.js';
import { refusalText } from './refusals.js';
import { say, startSession, type Session } from './session.js';

// The composition root: the only place that knows every piece, and gives each what it needs.

const ZOOM = 1.6;
const GIVEN_UP = 'The state of the world could not be followed. Reload the page to enter again.';

async function main(): Promise<void> {
  const ui = new Ui(document.body);
  const app = new Application();
  await app.init({ resizeTo: window, background: 0x1d2b20, antialias: true });
  document.body.prepend(app.canvas);
  const art = await loadArt('/assets/');
  const magic = makeMagicFrames();

  const name = await ui.askName();
  ui.setStatus('Entering…');
  const socket = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`;
  let session: Session;
  try {
    session = await startSession(openWebSocket(socket), name, () => performance.now(), {
      refused: (code) => ui.setStatus(refusalText(code)),
      closed: (code) => ui.setStatus(`${closeText(code)} Reload the page to enter again.`),
      failed: () => ui.setStatus(GIVEN_UP),
    });
  } catch {
    ui.setStatus('The server did not take the name. Reload the page to try again.');
    return;
  }
  ui.setStatus('');

  const tickMs = session.connection.welcome.tickPeriodMs;
  const scene = new Scene(app, art, magic, { tickMs, zoom: ZOOM });
  const moves = new MoveController((dir, ticks) => session.connection.sendCommand(move(dir, ticks)), tickMs);
  watchKeyboard(window, moves);
  ui.onChat((text) => say(session, text));
  app.canvas.addEventListener('pointerdown', (event) => {
    const target = scene.characterAt(session.world, event.offsetX, event.offsetY);
    if (target?.character !== undefined) session.connection.sendCommand(attack(target.character.id));
  });
  app.ticker.add(() => {
    scene.draw(session.world, performance.now());
    ui.showChat(session.world.chat);
  });
}

void main();
