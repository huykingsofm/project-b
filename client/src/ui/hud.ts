import type { Cooldown } from '../game/cooldown.js';
import type { Catalog } from '../render/catalog.js';
import { resetPotential, setSeclusion, spendPotential, type CommandSender } from '../game/commands.js';
import { experienceToGoUpAt, qiToGoUpAt, type Cultivation } from '../game/cultivation.js';
import type { SlotKeys } from '../game/keyBindings.js';
import type { CharacterDetail, ItemKind, SkillDetail } from '../world/model.js';
import type { OwnItems } from '../world/ownItems.js';
import { element } from './element.js';
import { wholePoints } from './points.js';
import type { Words } from '../i18n/words.js';
import type { Tooltip } from './tooltip.js';
import { ItemDrag } from './itemDrag.js';
import { ItemPanels } from './itemPanels.js';
import type { Overlay } from './overlays.js';
import { SlotRows } from './slotRows.js';
import './hud.css';
import {
  HUD_REALMS, HUD_STAT_ICON, HUD_STAT_NAME, HUD_STAT_ORDER,
  hudKey, realmIndexOf, share, statValues, type HudStatId,
} from './hudModel.js';

// Hud is the panel of the combat of the player's character: its stats, its portrait with the level,
// the realm and the arcs of experience and spiritual qi, the slots of the items that are used and of
// the skills, the bars of health and energy, and the panels of its equipment and inventory, which a
// button or a key opens. Its words are the player's language (Words), drawn again when it changes.
export class Hud {
  private readonly stats = new Map<HudStatId, HTMLElement>();
  private readonly statPanel = element('section', 'hud-combat');
  private readonly toggle = element('button', 'hud-stat-toggle');
  private readonly portrait = document.createElement('img');
  private readonly medallion = element('div', 'hud-medallion');
  private readonly experienceArc = element('div', 'hud-arc hud-arc-xp');
  private readonly spiritArc = element('div', 'hud-arc hud-arc-spirit');
  private readonly level = element('div', 'hud-medal-level');
  private readonly realmIcon = document.createElement('img');
  private readonly minorRealm = element('span', 'hud-minor-realm');
  private readonly realmMedal = element('div', 'hud-realm-medal');
  private readonly health = element('div', 'hud-resource hud-hp hud-track');
  private readonly healthText = element('span', 'hud-resource-text');
  private readonly energy = element('div', 'hud-resource hud-mp hud-track');
  private readonly energyText = element('span', 'hud-resource-text');
  private readonly stamina = element('div', 'hud-resource hud-sp hud-track');
  private readonly staminaText = element('span', 'hud-resource-text');
  private readonly potentialPoints = element('span', 'hud-potential-points');
  private readonly potentialButtons: HTMLButtonElement[] = [];
  private readonly seclusionButton = element('button', 'hud-seclusion');
  private secluded = false;
  private readonly panels: ItemPanels;
  private readonly slots: SlotRows;
  private shown = '';
  private statsShown = true;
  // detail is the character that the HUD shows, which the tooltips of the meters read
  private detail: CharacterDetail | undefined;

  // useSlot uses the item of the slot of the items that are used with the index, as its key does;
  // skillCooldownOf is the cooldown of a skill of the kind, none when it was never cast.
  constructor(
    private readonly root: HTMLElement,
    private readonly catalog: Catalog,
    private readonly words: Words,
    private readonly tooltip: Tooltip,
    private readonly sender: CommandSender,
    private readonly cultivation: Cultivation,
    useSlot: (slotIndex: number) => void,
    skillCooldownOf: (skillId: number) => Cooldown | undefined,
    skillInactive: (skillId: number, now: number) => boolean,
  ) {
    root.id = 'game-hud';
    root.classList.add('hud');
    root.hidden = true;
    const drag = new ItemDrag();
    this.panels = new ItemPanels(catalog, words, tooltip, sender, drag);
    this.slots = new SlotRows(catalog, tooltip, sender, drag, useSlot, skillCooldownOf, skillInactive);
    const stage = element('div', 'hud-stage');
    const dock = element('div', 'hud-dock');
    dock.append(this.makeStatPanel(), this.makePortrait(), this.makeSkills());
    stage.append(this.panels.root, dock);
    root.append(stage);
  }

  // itemPanels are the panels of the equipment and of the inventory, an overlay.
  get itemPanels(): Overlay {
    return this.panels;
  }

  // itemPanelsRoot is the element of the panels of the items, and itemPanelBars the bars of their
  // titles, which drag them.
  get itemPanelsRoot(): HTMLElement {
    return this.panels.root;
  }

  get itemPanelBars(): readonly HTMLElement[] {
    return this.panels.bars;
  }

  // top is where the HUD begins on the screen, from the top, in pixels: the bottom of the screen
  // while it is not shown.
  get top(): number {
    const box = this.root.getBoundingClientRect();
    return box.height === 0 ? window.innerHeight : box.top;
  }

  // pointedSkill is the skill in the slot that the mouse is on, whose range the screen shows.
  get pointedSkill(): SkillDetail | undefined {
    return this.slots.pointedSkill;
  }

  // showKeys writes on each slot of 1 to 6 and of Q to Y the key that the player set for it.
  showKeys(keys: SlotKeys): void {
    this.slots.showKeys(keys);
  }

  private makeStatPanel(): HTMLElement {
    const grid = element('dl', 'hud-core');
    for (const id of HUD_STAT_ORDER) {
      const row = element('div', '');
      const term = document.createElement('dt');
      const icon = document.createElement('img');
      icon.className = 'hud-stat-symbol';
      icon.width = icon.height = 18;
      icon.alt = '';
      icon.src = this.catalog.url(`ui/icon/stat/${HUD_STAT_ICON[id]}`);
      const label = element('span', 'hud-a11y');
      this.words.bind(() => {
        label.textContent = this.words.thingName('stat', HUD_STAT_NAME[id]);
      });
      this.tooltip.attach(row, () => ({ of: 'thing', kind: 'stat', name: HUD_STAT_NAME[id] }));
      term.append(icon, label);
      const value = document.createElement('dd');
      this.stats.set(id, value);
      row.append(term, value);
      grid.append(row);
    }
    const main = element('div', 'hud-combat-main');
    main.append(grid, this.makePotentialPanel());
    this.statPanel.id = 'hud-stat-panel';
    this.statPanel.append(main);
    return this.statPanel;
  }

  // makePotentialPanel is the points of potential with a button to put them in each group, one to
  // take them back, and the button of the seclusion.
  private makePotentialPanel(): HTMLElement {
    const panel = element('div', 'hud-potential');
    const head = element('div', 'hud-potential-head');
    const reset = element('button', 'hud-potential-button');
    reset.type = 'button';
    reset.addEventListener('click', () => this.sender.send(resetPotential()));
    this.potentialButtons.push(reset);
    head.append(this.potentialPoints, reset);
    panel.append(head);
    for (const group of this.cultivation.groups) {
      const row = element('div', 'hud-potential-group');
      const name = element('span', 'hud-potential-name');
      const one = element('button', 'hud-potential-button');
      const all = element('button', 'hud-potential-button');
      one.type = all.type = 'button';
      one.addEventListener('click', () => this.sender.send(spendPotential(group.name, 1)));
      all.addEventListener('click', () => {
        const points = this.detail?.progress.potentialPoints ?? 0;
        if (points > 0) this.sender.send(spendPotential(group.name, points));
      });
      this.potentialButtons.push(one, all);
      this.words.bind(() => {
        name.textContent = this.words.thingName('potential_group', group.name);
        one.textContent = this.words.t('ui.potential.spend_one');
        all.textContent = this.words.t('ui.potential.spend_all');
      });
      row.append(name, one, all);
      panel.append(row);
    }
    this.words.bind(() => {
      reset.textContent = this.words.t('ui.potential.reset');
      this.seclusionButton.textContent = this.words.t(this.secluded ? 'ui.seclusion.stop' : 'ui.seclusion.start');
    });
    this.seclusionButton.type = 'button';
    this.seclusionButton.addEventListener('click', () => this.sender.send(setSeclusion(!this.secluded)));
    panel.append(this.seclusionButton);
    return panel;
  }

  // showSeclusion says whether the character is in seclusion now, which the button of it reads.
  showSeclusion(secluded: boolean): void {
    if (secluded === this.secluded) return;
    this.secluded = secluded;
    this.seclusionButton.textContent = this.words.t(secluded ? 'ui.seclusion.stop' : 'ui.seclusion.start');
    this.seclusionButton.classList.toggle('hud-seclusion-on', secluded);
  }

  private makePortrait(): HTMLElement {
    const column = element('div', 'hud-portrait-column');
    const frame = element('div', 'hud-medallion-frame');
    this.portrait.alt = '';
    this.portrait.draggable = false;
    frame.append(this.portrait);
    for (const arc of [this.experienceArc, this.spiritArc]) arc.setAttribute('role', 'meter');
    this.words.bind(() => {
      this.experienceArc.setAttribute('aria-label', this.words.t('ui.experience'));
      this.spiritArc.setAttribute('aria-label', this.words.t('ui.spiritual_qi'));
      this.health.setAttribute('aria-label', this.words.t('ui.health'));
      this.energy.setAttribute('aria-label', this.words.t('ui.energy'));
      this.stamina.setAttribute('aria-label', this.words.t('ui.stamina'));
      this.setStatsShown(this.statsShown);
    });
    const progress = () => this.detail?.progress;
    this.tooltip.attach(this.toggle, () => ({ of: 'word', title: this.statsShown ? 'ui.stats.hide' : 'ui.stats.show' }));
    this.tooltip.attach(this.realmMedal, () => {
      const shown = progress();
      return shown === undefined ? undefined : { of: 'thing', kind: 'realm', number: realmIndexOf(shown.majorRealm) };
    });
    this.tooltip.attach(this.level, () => {
      const shown = progress();
      return shown === undefined ? undefined : { of: 'word', title: 'ui.level', params: { level: shown.level } };
    });
    this.toggle.type = 'button';
    this.toggle.setAttribute('aria-controls', 'hud-stat-panel');
    this.toggle.append(document.createElement('i'));
    this.toggle.addEventListener('click', () => this.setStatsShown(this.statPanel.hidden === true));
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
    const column = element('div', 'hud-skill-column');
    const skills = element('section', 'hud-skills');
    skills.append(this.slots.root);
    const resources = element('section', 'hud-resources');
    this.health.setAttribute('role', 'meter');
    this.energy.setAttribute('role', 'meter');
    this.stamina.setAttribute('role', 'meter');
    this.health.append(this.healthText);
    this.energy.append(this.energyText);
    this.stamina.append(this.staminaText);
    this.tooltip.attach(this.health, () => (this.detail === undefined ? undefined
      : { of: 'meter', title: 'ui.health', value: this.detail.health, max: this.detail.stats.maxHealth }));
    this.tooltip.attach(this.energy, () => (this.detail === undefined ? undefined
      : { of: 'meter', title: 'ui.energy', value: this.detail.energy, max: this.detail.stats.maxEnergy }));
    this.tooltip.attach(this.stamina, () => (this.detail === undefined ? undefined
      : { of: 'meter', title: 'ui.stamina', value: this.detail.stamina, max: this.detail.stats.maxStamina }));
    resources.append(this.health, this.energy, this.stamina);
    column.append(skills, resources);
    return column;
  }

  private setStatsShown(shown: boolean): void {
    this.statsShown = shown;
    this.statPanel.hidden = !shown;
    this.toggle.setAttribute('aria-expanded', String(shown));
    this.toggle.setAttribute('aria-label', this.words.t(shown ? 'ui.stats.hide' : 'ui.stats.show'));
  }

  // show updates what is shown, and hides the panel when the player has no character. cellUnit is
  // the size of a cell of its zone, in units, and speedDelta what the ground under it adds to its
  // speed, in units a second, and speedPercent the part of it that its activities leave (100 for
  // none); own is what it holds, kinds the kinds of item, and now the time in
  // milliseconds of the clock of the client.
  show(
    detail: CharacterDetail | undefined, cellUnit: number, speedDelta: number, speedPercent: number,
    own: OwnItems | undefined, kinds: ReadonlyMap<number, ItemKind>, now: number,
  ): void {
    this.root.hidden = detail === undefined;
    this.detail = detail;
    if (detail === undefined) return;
    if (own !== undefined) {
      this.panels.show(own, kinds);
      this.slots.show(own, kinds, now);
    }
    const { progress, stats } = detail;
    const key = hudKey(detail, cellUnit, speedDelta, speedPercent);
    if (key === this.shown) return;
    this.shown = key;

    for (const [id, value] of Object.entries(statValues(detail, cellUnit, speedDelta, speedPercent))) {
      const cell = this.stats.get(id as HudStatId);
      if (cell !== undefined) cell.textContent = String(value);
    }

    const portrait = this.catalog.lookArt(detail.lookId)?.portraits[realmIndexOf(progress.majorRealm)];
    if (portrait !== undefined) this.portrait.src = this.catalog.url(portrait);

    const realmIndex = realmIndexOf(progress.majorRealm);
    const realm = HUD_REALMS[realmIndex] ?? HUD_REALMS[0];
    this.medallion.style.setProperty('--spirit-ink', realm.ink);
    this.realmIcon.src = this.catalog.url(`ui/icon/realm/${realm.id}`);
    this.minorRealm.hidden = !realm.showsMinorRealm;
    this.minorRealm.textContent = String(progress.minorRealm);
    this.level.textContent = String(progress.level);
    this.experienceArc.style.setProperty(
      '--amount', String(share(progress.experience, experienceToGoUpAt(this.cultivation, progress.level))),
    );
    this.spiritArc.style.setProperty('--amount', String(share(
      progress.spiritualQi, qiToGoUpAt(this.cultivation, progress.majorRealm, progress.minorRealm),
    )));
    this.potentialPoints.textContent = this.words.t('ui.potential.points', { points: progress.potentialPoints });
    for (const button of this.potentialButtons) {
      button.disabled = button === this.potentialButtons[0]
        ? progress.potentialSpentPoints === 0 : progress.potentialPoints === 0;
    }

    fill(this.health, this.healthText, detail.health, stats.maxHealth);
    fill(this.energy, this.energyText, detail.energy, stats.maxEnergy);
    fill(this.stamina, this.staminaText, detail.stamina, stats.maxStamina);
  }
}

// fill sets a bar to `value` of `max`, and writes the numbers on it.
function fill(bar: HTMLElement, text: HTMLElement, value: number, max: number): void {
  text.textContent = `${wholePoints(value)} / ${wholePoints(max)}`;
  bar.style.setProperty('--fill', `${share(value, max) * 100}%`);
  bar.setAttribute('aria-valuemin', '0');
  bar.setAttribute('aria-valuemax', String(wholePoints(max)));
  bar.setAttribute('aria-valuenow', String(wholePoints(value)));
}
