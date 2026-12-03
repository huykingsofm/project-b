import type { CharacterDetail } from '../world/model.js';

// Where the blood of the picture of the bar is filled, in pixels of the track (640 by 40).
const TRACK = { width: 640, height: 40 };
const FILL = { x: 17, y: 10, width: 606, height: 20 };

// Vitals shows the health of the player's character as a bar that is filled by its share of the
// most, and its attack and defense as a number beside an icon each. It writes no words.
export class Vitals {
  private readonly fill = image('/assets/hud/health-fill.png');
  private readonly health = document.createElement('span');
  private readonly attack = document.createElement('span');
  private readonly defense = document.createElement('span');
  private shown = '';

  constructor(private readonly root: HTMLElement) {
    root.classList.add('vitals');
    root.hidden = true;
    const bar = document.createElement('div');
    bar.className = 'vitals-bar';
    bar.append(image('/assets/hud/health-track.png'), this.fill);
    this.fill.className = 'vitals-fill';
    this.fill.style.left = `${(FILL.x / TRACK.width) * 100}%`;
    this.fill.style.top = `${(FILL.y / TRACK.height) * 100}%`;
    this.fill.style.width = `${(FILL.width / TRACK.width) * 100}%`;
    this.fill.style.height = `${(FILL.height / TRACK.height) * 100}%`;
    this.health.className = 'vitals-health';
    bar.append(this.health);
    const stats = document.createElement('div');
    stats.className = 'vitals-stats';
    for (const [icon, value, label] of [
      ['attack', this.attack, 'Attack'],
      ['defense', this.defense, 'Defense'],
    ] as const) {
      const stat = document.createElement('span');
      stat.title = label;
      stat.setAttribute('aria-label', label);
      stat.append(image(`/assets/hud/${icon}.png`), value);
      stats.append(stat);
    }
    root.append(bar, stats);
  }

  // show updates what is shown, and hides it when the player has no character.
  show(detail: CharacterDetail | undefined): void {
    this.root.hidden = detail === undefined;
    if (detail === undefined) return;
    const { health, maxHealth, attack, defense } = detail;
    const key = [health, maxHealth, attack, defense].join('/');
    if (key === this.shown) return;
    this.shown = key;
    const share = maxHealth > 0 ? Math.min(1, Math.max(0, health / maxHealth)) : 0;
    this.fill.style.clipPath = `inset(0 ${(1 - share) * 100}% 0 0)`;
    this.health.textContent = `${health} / ${maxHealth}`;
    this.root.setAttribute('aria-label', `Health ${health} of ${maxHealth}`);
    this.attack.textContent = String(attack);
    this.defense.textContent = String(defense);
  }
}

function image(src: string): HTMLImageElement {
  const element = document.createElement('img');
  element.src = src;
  element.alt = '';
  element.draggable = false;
  return element;
}
