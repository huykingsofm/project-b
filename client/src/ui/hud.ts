import { appearanceOf } from '../render/appearance.js';
import type { Catalog } from '../render/catalog.js';
import type { CharacterDetail } from '../world/model.js';
import { HUD_LABELS } from './hudLabels.js';
import './hud.css';
import {
  EXPERIENCE_ARC_FULL, HUD_REALMS, HUD_STAT_ICON, HUD_STAT_ORDER, SPIRITUAL_QI_ARC_FULL,
  hudKey, realmIndexOf, share, statValues, type HudStatId,
} from './hudModel.js';

// The labels of the keys of the two rows of skill slots. They only say where the slots are: no skill
// is bound to them yet.
const SKILL_KEYS: readonly (readonly string[])[] = [
  ['1', '2', '3', '4', '5', '6'],
  ['Q', 'W', 'E', 'R', 'T', 'Y'],
];

// Hud is the panel of the combat of the player's character: its stats, its portrait with the level,
// the realm and the arcs of experience and spiritual qi, the slots of the skills, and the bars of
// health and energy. It writes no word of its own: the words are in HUD_LABELS.
//
// TODO: the slots of the skills are empty until the skills are designed (the normal attack is not
// one of them); the inventory and the equipment are not shown until they are built.
export class Hud {
  private readonly stats = new Map<HudStatId, HTMLElement>();
  private readonly statPanel = el('section', 'hud-combat');
  private readonly toggle = el('button', 'hud-stat-toggle');
  private readonly portrait = document.createElement('img');
  private readonly medallion = el('div', 'hud-medallion');
  private readonly experienceArc = el('div', 'hud-arc hud-arc-xp');
  private readonly spiritArc = el('div', 'hud-arc hud-arc-spirit');
  private readonly level = el('div', 'hud-medal-level');
  private readonly realmIcon = document.createElement('img');
  private readonly minorRealm = el('span', 'hud-minor-realm');
  private readonly realmMedal = el('div', 'hud-realm-medal');
  private readonly health = el('div', 'hud-resource hud-hp hud-track');
  private readonly healthText = el('span', 'hud-resource-text');
  private readonly energy = el('div', 'hud-resource hud-mp hud-track');
  private readonly energyText = el('span', 'hud-resource-text');
  private shown = '';

  constructor(private readonly root: HTMLElement, private readonly catalog: Catalog) {
    root.id = 'game-hud';
    root.classList.add('hud');
    root.hidden = true;
    const stage = el('div', 'hud-stage');
    const dock = el('div', 'hud-dock');
    dock.append(this.makeStatPanel(), this.makePortrait(), this.makeSkills());
    stage.append(dock);
    root.append(stage);
  }

  private makeStatPanel(): HTMLElement {
    const grid = el('dl', 'hud-core');
    for (const id of HUD_STAT_ORDER) {
      const row = el('div', '');
      const term = document.createElement('dt');
      const icon = document.createElement('img');
      icon.className = 'hud-stat-symbol';
      icon.width = icon.height = 18;
      icon.alt = '';
      icon.src = this.catalog.url(`ui/icon/stat/${HUD_STAT_ICON[id]}`);
      const label = el('span', 'hud-a11y');
      label.textContent = HUD_LABELS.stats[id];
      term.append(icon, label);
      const value = document.createElement('dd');
      this.stats.set(id, value);
      row.title = HUD_LABELS.stats[id];
      row.append(term, value);
      grid.append(row);
    }
    const main = el('div', 'hud-combat-main');
    main.append(grid);
    this.statPanel.id = 'hud-stat-panel';
    this.statPanel.append(main);
    return this.statPanel;
  }

  private makePortrait(): HTMLElement {
    const column = el('div', 'hud-portrait-column');
    const frame = el('div', 'hud-medallion-frame');
    this.portrait.alt = '';
    this.portrait.draggable = false;
    frame.append(this.portrait);
    for (const arc of [this.experienceArc, this.spiritArc]) arc.setAttribute('role', 'meter');
    this.experienceArc.setAttribute('aria-label', HUD_LABELS.experience);
    this.spiritArc.setAttribute('aria-label', HUD_LABELS.spiritualQi);
    this.toggle.type = 'button';
    this.toggle.setAttribute('aria-controls', 'hud-stat-panel');
    this.toggle.append(document.createElement('i'));
    this.toggle.addEventListener('click', () => this.setStatsShown(this.statPanel.hidden === true));
    this.setStatsShown(true);
    this.realmIcon.alt = '';
    this.realmIcon.width = this.realmIcon.height = 24;
    this.realmMedal.append(this.realmIcon, this.minorRealm);
    this.medallion.append(
      frame, this.experienceArc, this.spiritArc, this.level, this.toggle, this.realmMedal,
    );
    column.append(this.medallion);
    return column;
  }

  private makeSkills(): HTMLElement {
    const skills = el('section', 'hud-skills');
    for (const keys of SKILL_KEYS) {
      const row = el('div', 'hud-skill-row');
      for (const key of keys) {
        const slot = el('div', 'hud-skill');
        const label = document.createElement('kbd');
        label.textContent = key;
        slot.append(label);
        row.append(slot);
      }
      skills.append(row);
    }
    const resources = el('div', 'hud-resources');
    this.health.setAttribute('role', 'meter');
    this.energy.setAttribute('role', 'meter');
    this.health.setAttribute('aria-label', HUD_LABELS.health);
    this.energy.setAttribute('aria-label', HUD_LABELS.energy);
    this.health.append(this.healthText);
    this.energy.append(this.energyText);
    resources.append(this.health, this.energy);
    skills.append(resources);
    return skills;
  }

  private setStatsShown(shown: boolean): void {
    this.statPanel.hidden = !shown;
    this.toggle.setAttribute('aria-expanded', String(shown));
    this.toggle.title = shown ? HUD_LABELS.hideStats : HUD_LABELS.showStats;
    this.toggle.setAttribute('aria-label', this.toggle.title);
  }

  // show updates what is shown, and hides the panel when the player has no character. cellUnit is
  // the size of a cell of its zone, in units, and speedDelta what the ground under it adds to its
  // speed, in units a second.
  show(detail: CharacterDetail | undefined, cellUnit: number, speedDelta: number): void {
    this.root.hidden = detail === undefined;
    if (detail === undefined) return;
    const { progress, stats } = detail;
    const key = hudKey(detail, cellUnit, speedDelta);
    if (key === this.shown) return;
    this.shown = key;

    for (const [id, value] of Object.entries(statValues(detail, cellUnit, speedDelta))) {
      const cell = this.stats.get(id as HudStatId);
      if (cell !== undefined) cell.textContent = String(value);
    }

    const look = appearanceOf(detail.id);
    this.portrait.src = this.catalog.url(`ui/portrait/style-${look.style}-base-${look.base}`);

    const realmIndex = realmIndexOf(progress.majorRealm);
    const realm = HUD_REALMS[realmIndex] ?? HUD_REALMS[0];
    this.medallion.style.setProperty('--spirit-ink', realm.ink);
    this.realmIcon.src = this.catalog.url(`ui/icon/realm/${realm.id}`);
    this.realmMedal.title = HUD_LABELS.realms[realmIndex] ?? '';
    this.minorRealm.hidden = !realm.showsMinorRealm;
    this.minorRealm.textContent = String(progress.minorRealm);
    this.level.textContent = String(progress.level);
    this.level.title = `${HUD_LABELS.level} ${progress.level}`;
    this.experienceArc.style.setProperty('--amount', String(share(progress.experience, EXPERIENCE_ARC_FULL)));
    this.spiritArc.style.setProperty('--amount', String(share(progress.spiritualQi, SPIRITUAL_QI_ARC_FULL)));

    fill(this.health, this.healthText, detail.health, stats.maxHealth, HUD_LABELS.health);
    fill(this.energy, this.energyText, detail.energy, stats.maxEnergy, HUD_LABELS.energy);
  }
}

// fill sets a bar to `value` of `max`, and writes the numbers on it and in its tooltip.
function fill(
  bar: HTMLElement, text: HTMLElement, value: number, max: number, label: string,
): void {
  text.textContent = `${value} / ${max}`;
  bar.style.setProperty('--fill', `${share(value, max) * 100}%`);
  bar.setAttribute('aria-valuemin', '0');
  bar.setAttribute('aria-valuemax', String(max));
  bar.setAttribute('aria-valuenow', String(value));
  bar.title = `${label} ${value} / ${max}`;
}

function el<K extends keyof HTMLElementTagNameMap>(tag: K, className: string): HTMLElementTagNameMap[K] {
  const element = document.createElement(tag);
  if (className !== '') element.className = className;
  return element;
}
