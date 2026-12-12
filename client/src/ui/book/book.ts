import {
  breakthrough, equipItem, learnSkill, moveItem, resetPotential, spendPotential, splitItem, unequipItem, unlearnSkill,
  useItem, deleteItem, type CommandSender,
} from '../../game/commands.js';
import { firstEmptyInventorySlotIndex, isLearned, itemActionsOf, type ItemAction } from '../../game/items.js';
import { EFFECT_LOOKS, type ShownEffectKind } from '../../game/characterEffect.js';
import { waitLabel } from '../../game/breakthrough.js';
import { cooldownLeft } from '../../game/cooldown.js';
import type { Cultivation } from '../../game/cultivation.js';
import type { Catalog, LookArt } from '../../render/catalog.js';
import type { Words } from '../../i18n/words.js';
import type { CharacterDetail, ItemKind } from '../../world/model.js';
import type { InventorySlot, OwnItems } from '../../world/ownItems.js';
import { element } from '../element.js';
import { frameAt } from '../../render/actorClip.js';
import { FRONT_HEADING, previewFrameOf, turnedHeading } from '../equipmentPreview.js';
import type { ItemDrag } from '../itemDrag.js';
import type { Overlay } from '../overlays.js';
import type { Tooltip } from '../tooltip.js';
import { COVER_CENTER, makeBookCover, type BookCover } from './bookCover.js';
import { Dissolve } from './bookDissolve.js';
import {
  BREAKTHROUGH_SPREAD, CANVAS_HEIGHT, CANVAS_WIDTH, H, SPINE, SPREADS, TOP, W, inventoryLastRow, paintPage, paintPatternedSheet, type Spot,
} from './bookPages.js';
import {
  breakthroughOf, effectText, groupsOf, slotsOf, statRowsOf, type BookBreakthrough, type BookTexts, type BookView,
  type StatNames,
} from './bookView.js';
import { wholePoints } from '../points.js';
import { HUD_STAT_ICON } from '../hudModel.js';
import { drawPage, drawTurning, type PageTurn } from './pageTurn.js';
import './book.css';

// The slot of the equipment that holds the weapon.
const WEAPON_SLOT_INDEX = 0;

// The first action of an item that a double click does; deleting and splitting ask first, so they
// are never the action of a double click.
const DOUBLE_CLICK_ACTIONS: ReadonlySet<ItemAction> = new Set(['equip', 'learn', 'unlearn', 'use']);

// The ids of the pictures of the book in the art of the world.
const PAPER = 'ui/book/paper';
const COVER = 'ui/book/cover';

// ACTOR_HEIGHT is how high the character stands on the first page, in the units of the canvas, and
// ACTOR_FOOT where its feet stand on the page.
const ACTOR_HEIGHT = 150;
const ACTOR_FOOT = { x: 230, y: 341 };
// SITTING_FOOT is where the character sits on the page of the breakthrough
const SITTING_FOOT = { x: 230, y: 440 };

// IDLE_MS is how often the first page is drawn again while it is still, for the character that
// stands.
const IDLE_MS = 32;

// FLURRY_MS is how long the book takes to get to a spread that is more than one page away, turning
// FLURRY_LEAVES pages one after another (the same few however far it is).
const FLURRY_MS = 1500;
const FLURRY_LEAVES = 2;
// TURN_MS is how long a page turned alone takes: 70% of a flurry. A pull that is let go takes
// COMMIT_MS to finish it and CANCEL_MS to take it back.
const TURN_MS = FLURRY_MS * 0.7;
const COMMIT_MS = 200;
// COVER_MS is how long the cover takes to swing from shut to open, or back.
const COVER_MS = 930;
// DISSOLVE_MS is how long the shut book takes to wear away: a second of stains, then it fades.
const DISSOLVE_MS = 1450;
const CANCEL_MS = 280;

interface Selection {
  area: 'equipment' | 'inventory';
  index: number;
}

// Book is the overlay of the character of the player: a book of three spreads on a canvas, with the
// equipment and the inventory, the potential, and the stats. The pages show what the server tells
// (it is drawn again when that changes), and what the player does in them is told to the server as
// commands; a turn of a page is drawn as the paper bends. Over each place that can be pressed there
// is a button, which reads and acts for the player who does not use the pointer.
export class Book implements Overlay {
  readonly root = element('section', 'book-overlay');
  // bars are what the player drags the book by
  readonly bars: HTMLElement[] = [];
  private readonly canvas = element('canvas', 'book-pages');
  private readonly lid = element('canvas', 'book-lid');
  private readonly targets = element('div', 'book-items');
  private readonly fold = element('button', 'book-fold');
  private readonly tabs: HTMLButtonElement[] = [];
  private readonly menu = element('div', 'book-menu');
  private readonly dialog = element('div', 'book-dialog');
  private readonly reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
  private readonly pictures = new Map<string, HTMLImageElement>();
  private readonly textures = new Map<number, HTMLCanvasElement[]>();
  // patterns are the sheets that a page shows in the air, one for each side, made when first needed
  private patterns: HTMLCanvasElement[] | undefined;
  private readonly spots = new Map<number, Spot[]>();
  private readonly drawn: CanvasRenderingContext2D;
  private own: OwnItems | undefined;
  private kinds: ReadonlyMap<number, ItemKind> = new Map();
  private progress: CharacterDetail['progress'] | undefined;
  private look: LookArt | undefined;
  private armed = false;
  private view: BookView | undefined;
  private key = '';
  private versionOfWords = 0;
  private versionOfPictures = 0;
  // loadedItemsVersion is the version of what the character holds whose pictures were asked for
  private loadedItemsVersion = -1;
  private now = 0;
  private lastIdle = 0;
  private current = 0;
  private selection: Selection | undefined;
  private heading = FRONT_HEADING;
  private turn: PageTurn | undefined;
  // wanted says the player has the book open; shown is how it stands: the cover swings in `opening`
  // and `closing`, and the pages can be used only when it is `open`
  private wanted = false;
  private shown: 'closed' | 'opening' | 'open' | 'closing' = 'closed';
  private cover: BookCover | undefined;
  private coverProgress = 0;
  private coverAnimation = 0;
  private lastShown: Parameters<Book['show']> | undefined;
  private inventoryRow = 0;
  // chosenPills are the stacks put in the places of the breakthrough, one entry for each pill
  private chosenPills: bigint[] = [];
  // effects are the effects of the character that play on it while it sits on the page of the breakthrough
  private effects: Array<{ kind: ShownEffectKind; startedAt: number }> = [];
  private pulling: { x: number; id: number; moved: boolean } | undefined;
  private animation = 0;
  // wrap is what the closed book is slid in: its middle is on the spine when it is open, and the
  // middle of the cover when it is shut
  private wrap: HTMLElement | undefined;
  private readonly glow = element('canvas', 'book-glow');
  private bookElement: HTMLElement | undefined;
  private dissolve: Dissolve | undefined;
  private dissolving = false;
  private dissolveAnimation = 0;

  constructor(
    private readonly catalog: Catalog,
    private readonly words: Words,
    private readonly tooltip: Tooltip,
    private readonly sender: CommandSender,
    private readonly drag: ItemDrag,
    private readonly cultivation: Cultivation,
  ) {
    const context = this.canvas.getContext('2d');
    if (context === null) throw new Error('the browser gives no canvas to draw the book on');
    this.drawn = context;
    this.canvas.width = CANVAS_WIDTH * 2;
    this.canvas.height = CANVAS_HEIGHT * 2;
    this.lid.width = CANVAS_WIDTH * 2;
    this.lid.height = CANVAS_HEIGHT * 2;
    this.canvas.setAttribute('aria-hidden', 'true');
    this.lid.setAttribute('aria-hidden', 'true');
    this.root.dataset.cover = 'closed';
    this.root.hidden = true;
    this.menu.hidden = true;
    this.dialog.hidden = true;
    this.menu.setAttribute('role', 'menu');
    this.dialog.setAttribute('role', 'dialog');
    this.root.append(this.makeBook(), this.menu, this.dialog);
    this.root.style.setProperty('--book-cover', `url(${this.catalog.url(COVER)})`);
    this.loadFixedPictures();
    document.addEventListener('pointerdown', (event) => {
      if (!this.menu.contains(event.target as Node)) this.menu.hidden = true;
    });
    document.addEventListener('keydown', (event) => this.key_(event));
    // the words are written again in the new language at the next frame; a menu or a question that is
    // open closes
    words.bind(() => {
      this.versionOfWords++;
      this.menu.hidden = true;
      this.dialog.hidden = true;
      this.tabs.forEach((tab, index) => {
        tab.textContent = this.words.t(TAB_KEYS[index] as TabKey);
      });
    });
  }

  // isOpen says whether the player has the book open: it is still on the screen while the cover
  // swings shut.
  get isOpen(): boolean {
    return this.wanted;
  }

  // isDissolving says that the shut book is wearing away.
  get isDissolving(): boolean {
    return this.dissolving;
  }

  // placeWrap slides the book so that the middle of what is on the screen is on the screen's middle:
  // the cover when it is shut, and the spine when it is open, and so the whole book.
  private placeWrap(progress: number): void {
    if (this.wrap === undefined) return;
    this.wrap.style.transform = `translateX(${(-(1 - progress) * COVER_CENTER * 100) / CANVAS_WIDTH}%)`;
  }

  // wearAway makes the shut book wear away from its stains, and then it is gone.
  private wearAway(): void {
    if (this.bookElement === undefined) {
      this.root.hidden = true;
      return;
    }
    this.dissolve ??= new Dissolve(this.bookElement, this.glow);
    const dissolve = this.dissolve;
    this.dissolving = true;
    this.root.dataset.dissolving = '';
    dissolve.show(0);
    const start = performance.now();
    const step = (time: number) => {
      const done = Math.min((time - start) / DISSOLVE_MS, 1);
      dissolve.show(done);
      if (done < 1) {
        this.dissolveAnimation = requestAnimationFrame(step);
        return;
      }
      this.endDissolve();
    };
    this.dissolveAnimation = requestAnimationFrame(step);
  }

  // endDissolve takes the book off the screen, whole again for the next time.
  private endDissolve(): void {
    cancelAnimationFrame(this.dissolveAnimation);
    this.dissolve?.clear();
    this.dissolving = false;
    delete this.root.dataset.dissolving;
    this.root.hidden = true;
  }

  // open swings the cover open on the spread that the book was left at.
  open(): void {
    if (this.wanted) return;
    this.wanted = true;
    if (this.dissolving) this.endDissolve();
    this.root.hidden = false;
    this.placeWrap(this.coverProgress);
    this.key = '';
    if (this.lastShown !== undefined) this.show(...this.lastShown);
    this.swingCover(1);
  }

  // close swings the cover shut over the spread, with the menu and the question of an item put away.
  close(): void {
    if (!this.wanted) return;
    this.wanted = false;
    // the stains are worked out while the cover swings shut
    if (this.bookElement !== undefined) this.dissolve ??= new Dissolve(this.bookElement, this.glow);
    this.menu.hidden = true;
    this.dialog.hidden = true;
    if (this.turn !== undefined) {
      cancelAnimationFrame(this.animation);
      this.turn = undefined;
      this.pulling = undefined;
      delete this.root.dataset.turning;
      this.repaint();
    }
    this.swingCover(0);
  }

  // playEffect starts an effect of the character (a level up, a breakthrough) on the character that
  // sits on the page of the breakthrough, drawn once from its feet as it is in the world.
  playEffect(kind: ShownEffectKind, now: number): void {
    if (this.reducedMotion.matches) return;
    this.effects.push({ kind, startedAt: now });
  }

  // show reads what the character holds and is, and draws the pages again when it changed since the
  // last time, or the character that stands on the first page when it did not.
  show(
    own: OwnItems, kinds: ReadonlyMap<number, ItemKind>, detail: CharacterDetail, cellUnit: number,
    speedDelta: number, speedPercent: number, now: number,
  ): void {
    this.lastShown = [own, kinds, detail, cellUnit, speedDelta, speedPercent, now];
    this.own = own;
    this.kinds = kinds;
    this.progress = detail.progress;
    this.now = now;
    const look = this.catalog.lookArt(detail.lookId, detail.progress.majorRealm);
    if (look !== this.look) this.loadLookPictures(look);
    this.look = look;
    if (own.version !== this.loadedItemsVersion) {
      this.loadedItemsVersion = own.version;
      this.loadItemPictures(own);
    }
    const weapon = own.equipment[WEAPON_SLOT_INDEX];
    this.armed = this.look !== undefined && weapon !== undefined && weapon.count > 0 &&
      this.catalog.itemArt(weapon.itemId).name === this.look.weaponItem;
    if (this.root.hidden) return;
    const key = JSON.stringify([
      own.version, detail.stats, detail.progress, detail.name, cellUnit, speedDelta, speedPercent,
      this.versionOfWords, this.versionOfPictures, this.inventoryRow, this.chosenPills.map(String),
      Math.ceil(cooldownLeft(own.breakthroughCooldown, now) / 1000),
    ]);
    if (key !== this.key) {
      this.key = key;
      this.view = this.makeView(own, detail, cellUnit, speedDelta, speedPercent);
      this.textures.clear();
      this.patterns = undefined;
      this.spots.clear();
      this.repaint();
    } else if (
      this.shown === 'open' && (this.current === 0 || this.current === BREAKTHROUGH_SPREAD) && this.turn === undefined &&
      !this.reducedMotion.matches && now - this.lastIdle >= IDLE_MS
    ) {
      this.lastIdle = now;
      this.paint();
    }
  }

  private makeBook(): HTMLElement {
    const wrap = element('div', 'book-wrap');
    const handle = element('div', 'book-handle');
    this.bars.push(handle);
    const book = element('div', 'book');
    this.bookElement = book;
    this.wrap = wrap;
    this.placeWrap(this.coverProgress);
    this.glow.setAttribute('aria-hidden', 'true');
    this.glow.hidden = true;
    book.append(element('div', 'book-cover'), this.canvas, this.lid, this.targets, this.fold);
    this.root.addEventListener('wheel', (event) => this.wheel(event), { passive: false });
    this.fold.type = 'button';
    this.fold.append(element('span', ''));
    this.fold.addEventListener('pointerdown', (event) => this.startPull(event));
    this.fold.addEventListener('pointermove', (event) => this.pull(event));
    this.fold.addEventListener('pointerup', () => this.endPull(false));
    this.fold.addEventListener('pointercancel', () => this.endPull(true));
    this.fold.addEventListener('click', (event) => {
      if (event.detail === 0 || this.reducedMotion.matches) this.goTo(this.current === SPREADS - 1 ? this.current - 1 : this.current + 1);
    });
    const tabs = element('div', 'book-tabs');
    tabs.setAttribute('role', 'tablist');
    TAB_KEYS.forEach((_, index) => {
      const tab = element('button', 'book-tab');
      tab.type = 'button';
      tab.setAttribute('role', 'tab');
      tab.addEventListener('click', () => this.goTo(index));
      this.tabs.push(tab);
      tabs.append(tab);
    });
    const close = element('button', 'book-close');
    close.type = 'button';
    close.textContent = '×';
    this.words.bind(() => {
      close.setAttribute('aria-label', this.words.t('ui.close'));
    });
    this.tooltip.attach(close, () => ({ of: 'word', title: 'ui.close' }));
    close.addEventListener('click', () => this.close());
    wrap.append(handle, book, this.glow, tabs, close);
    return wrap;
  }

  // key_ turns the spread with the arrow keys while the book is open.
  private key_(event: KeyboardEvent): void {
    if (this.shown !== 'open' || (event.target as Element | null)?.closest('input') != null) return;
    if (event.key === 'ArrowLeft') {
      event.preventDefault();
      this.goTo(this.current - 1);
    } else if (event.key === 'ArrowRight') {
      event.preventDefault();
      this.goTo(this.current + 1);
    }
  }

  // loadFixedPictures starts to load the pictures that the book always shows (the cover, the paper,
  // the icons of the stats and the effects of a breakthrough), so that they are there when it opens
  // for the first time.
  private loadFixedPictures(): void {
    const ids = [
      COVER, PAPER, ...Object.values(HUD_STAT_ICON).map((icon) => `ui/icon/stat/${icon}`),
      ...Object.values(EFFECT_LOOKS).map((effect) => effect.art),
    ];
    for (const id of ids) this.pictureOf(this.catalog.url(id));
  }

  // loadLookPictures starts to load the atlases that the character is drawn from on the first page
  // and on the page of the breakthrough, bare and with its weapon.
  private loadLookPictures(look: LookArt | undefined): void {
    for (const action of [look?.actions.stand, look?.actions.meditate]) {
      if (action === undefined) continue;
      this.pictureOf(this.catalog.url(action.picture));
      this.pictureOf(this.catalog.url(action.equippedPicture));
    }
  }

  // loadItemPictures starts to load the picture of every item that the character holds, worn or in
  // the bag, while the book is shut.
  private loadItemPictures(own: OwnItems): void {
    for (const slot of [...own.equipment, ...own.inventory]) {
      if (slot !== undefined && slot.count > 0) this.pictureOf(this.catalog.url(this.catalog.itemArt(slot.itemId).icon));
    }
  }

  // pictureOf is the picture of the URL when it is loaded; it starts to load it when it is not, and
  // the pages are drawn again when it is.
  private pictureOf = (url: string): HTMLImageElement | undefined => {
    const known = this.pictures.get(url);
    if (known !== undefined) return known.complete && known.naturalWidth > 0 ? known : undefined;
    const image = new Image();
    image.addEventListener('load', () => {
      this.versionOfPictures++;
    });
    image.src = url;
    this.pictures.set(url, image);
    return undefined;
  };

  private fonts(): { textFont: string; titleFont: string } {
    const style = getComputedStyle(this.root);
    const family = (name: string, fallback: string) => {
      const value = style.getPropertyValue(name).trim();
      return value === '' ? fallback : `${value}, ${fallback}`;
    };
    return { textFont: family('--font-text', 'system-ui, sans-serif'), titleFont: family('--font-title', 'Georgia, serif') };
  }

  private makeTexts(spent: number, total: number, used: number, slots: number): BookTexts {
    const t = (key: Parameters<Words['t']>[0], params?: Parameters<Words['t']>[1]) => this.words.t(key, params);
    return {
      ...this.fonts(),
      inventoryKicker: t('ui.book.kicker.inventory'),
      cultivationKicker: t('ui.book.kicker.cultivation'),
      cultivatorKicker: t('ui.book.kicker.cultivator'),
      profileTitle: t('ui.book.profile.title'),
      profileSubtitle: '',
      inventoryTitle: t('ui.inventory'),
      inventorySubtitle: t('ui.book.slots_used', { used, total: slots }),
      potentialTitle: t('ui.potential'),
      potentialSubtitle: t('ui.book.points_left', { points: total }),
      effectTitle: t('ui.book.effect.title'),
      effectSubtitle: t('ui.book.effect.subtitle'),
      statsTitle: t('ui.book.stats.title'),
      statsSubtitle: t('ui.book.stats.subtitle'),
      agilityTitle: t('ui.book.agility.title'),
      agilitySubtitle: t('ui.book.agility.subtitle'),
      spendOne: t('ui.potential.spend_one'),
      spendAll: t('ui.potential.spend_all'),
      reset: t('ui.potential.reset'),
      spentOf: t('ui.book.spent', { spent }),
      turnLeft: t('ui.turn.left'),
      turnRight: t('ui.turn.right'),
      scrollUp: t('ui.book.scroll_up'),
      scrollDown: t('ui.book.scroll_down'),
      breakthroughTitle: t('ui.book.tab.breakthrough'),
      breakthroughSubtitle: '',
      nextStepTitle: t('ui.book.breakthrough.next_title'),
      nextStepSubtitle: '',
      breakthroughButton: t('ui.book.breakthrough.button'),
      pillPlace: t('ui.book.breakthrough.pill_place'),
      heldPills: t('ui.book.breakthrough.held_pills'),
      noPills: t('ui.book.breakthrough.no_pills'),
      chance: t('ui.book.breakthrough.chance'),
      nextStepNone: t('ui.book.breakthrough.last_step'),
      footers: [
        t('ui.book.footer.profile'), t('ui.inventory'), t('ui.potential'),
        t('ui.book.effect.title'), t('ui.book.stats.title'), t('ui.book.agility.title'),
        t('ui.book.tab.breakthrough'), t('ui.book.breakthrough.next_title'),
      ],
      seals: {
        profile: t('ui.book.seal.profile'), inventory: t('ui.book.seal.inventory'),
        potential: t('ui.book.seal.potential'), stats: t('ui.book.seal.stats'), agility: t('ui.book.seal.agility'),
        breakthrough: t('ui.book.seal.breakthrough'),
      },
    };
  }

  private makeView(
    own: OwnItems, detail: CharacterDetail, cellUnit: number, speedDelta: number, speedPercent: number,
  ): BookView {
    const names = {
      statName: (name: string) => this.words.thingName('stat', name),
      groupName: (name: string) => this.words.thingName('potential_group', name),
    };
    const itemUrl = (itemId: number) => this.catalog.url(this.catalog.itemArt(itemId).icon);
    const inventory = slotsOf(own, itemUrl);
    const rows = statRowsOf(names, (picture) => this.catalog.url(picture), detail, cellUnit, speedDelta, speedPercent);
    const progress = detail.progress;
    return {
      texts: {
        ...this.makeTexts(
          progress.potentialSpentPoints, progress.potentialPoints, inventory.filter(Boolean).length, inventory.length,
        ),
        profileSubtitle: detail.name,
      },
      equipment: Array.from({ length: 8 }, (_, index) => {
        const slot = own.equipment[index];
        return {
          label: this.words.nameOf('equipment_slot', index),
          item: slot !== undefined && slot.count > 0 ? { image: itemUrl(slot.itemId), count: slot.count } : undefined,
        };
      }),
      inventory,
      inventoryRow: Math.min(this.inventoryRow, inventoryLastRow(inventory.length)),
      unspent: progress.potentialPoints,
      spent: progress.potentialSpentPoints,
      groups: groupsOf(
        this.cultivation, names, this.words.language.code, (group) => this.words.t(`ui.book.seal.${group}` as 'ui.book.seal.strength'),
      ),
      statsLeft: rows.left,
      statsRight: rows.right,
      who: detail.name,
      breakthrough: this.breakthroughView(own, detail, names),
    };
  }

  // breakthroughView is what the breakthrough pages show; a stack that was put in the places and is
  // gone from the inventory leaves them.
  private breakthroughView(own: OwnItems, detail: CharacterDetail, names: StatNames): BookBreakthrough {
    const progress = detail.progress;
    const stacks = own.inventory.flatMap((slot) => {
      const kind = this.kinds.get(slot.itemId);
      if (slot.count === 0 || kind?.group !== 'breakthroughPill') return [];
      return [{
        inventoryItemId: slot.inventoryItemId, count: slot.count, pillLevel: kind.pillLevel,
        name: this.words.nameOf('item', slot.itemId), item: { image: this.catalog.url(this.catalog.itemArt(slot.itemId).icon), count: slot.count },
      }];
    });
    this.chosenPills = this.chosenPills.filter((id) => stacks.some((stack) => stack.inventoryItemId === id));
    const wait = cooldownLeft(own.breakthroughCooldown, this.now);
    const t = (key: Parameters<Words['t']>[0], params?: Parameters<Words['t']>[1]) => this.words.t(key, params);
    return breakthroughOf({
      cultivation: this.cultivation, majorRealm: progress.majorRealm, minorRealm: progress.minorRealm, qi: progress.spiritualQi,
      enlightenment: detail.stats.enlightenment, dead: detail.health <= 0, cooldownLeftMilliseconds: wait,
      chosen: this.chosenPills, stacks,
      stepName: (major, minor) => {
        const realm = this.cultivation.realms[major];
        const step = realm?.steps[minor];
        const realmName = this.words.thingName('realm', realm?.name ?? String(major));
        return step === undefined || step.name === '' ? realmName : `${realmName} · ${t(`ui.book.step.${step.name}` as 'ui.book.step.early')}`;
      },
      statLine: (stat, amount) => effectText(
        names, this.words.language.code, stat, stat.endsWith('_basis_points') ? amount : wholePoints(amount),
      ),
      refusal: (reason, waitText) => t(`ui.breakthrough.refusal.${reason}` as 'ui.breakthrough.refusal.dead', { wait: waitText }),
      lastResult: own.lastBreakthrough === undefined || wait === 0 ? '' :
        t(own.lastBreakthrough.success ? 'ui.breakthrough.result.success' : 'ui.breakthrough.result.failure'),
      waitLabel,
    });
  }

  // texturesOf are the two pages of the spread, drawn once until what they show changes.
  private texturesOf(spread: number): HTMLCanvasElement[] {
    const known = this.textures.get(spread);
    if (known !== undefined) return known;
    const view = this.view;
    const spots: Spot[] = [];
    const pages = ([0, 1] as const).map((side) => {
      const page = document.createElement('canvas');
      if (view !== undefined) {
        paintPage(page, spread, side, view, this.pictureOf, this.catalog.url(PAPER), (index) => this.slotLabel(index), spots);
      }
      return page;
    });
    this.textures.set(spread, pages);
    this.spots.set(spread, spots);
    return pages;
  }

  private slotLabel(index: number): string {
    return `${this.words.t('ui.inventory')} ${index + 1}`;
  }

  // repaint draws the spread and puts the buttons over its places again.
  private repaint(): void {
    this.markTab(this.current);
    this.fold.classList.toggle('book-fold-back', this.current === SPREADS - 1);
    this.texturesOf(this.current);
    this.renderTargets();
    this.paint();
  }

  private patternSheets(): HTMLCanvasElement[] {
    this.patterns ??= [true, false].map((left) => {
      const sheet = document.createElement('canvas');
      paintPatternedSheet(sheet, left, this.pictureOf, this.catalog.url(PAPER));
      return sheet;
    });
    return this.patterns;
  }

  // paint draws the book: the spread, or the turn that is on.
  private paint(): void {
    const c = this.drawn;
    c.setTransform(2, 2 * 0, 0, 2, 0, 0);
    c.clearRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);
    if (this.turn !== undefined && this.turn.progress > 0 && this.turn.progress < 1) {
      drawTurning(c, this.turn, this.withActor(this.current), this.withActor(this.turn.to), this.patternSheets());
      return;
    }
    const spread = this.turn !== undefined && this.turn.progress >= 1 ? this.turn.to : this.current;
    const pages = this.texturesOf(spread);
    drawPage(c, pages, 0);
    drawPage(c, pages, 1);
    if ((spread === 0 || spread === BREAKTHROUGH_SPREAD) && this.turn === undefined) {
      c.save();
      c.translate(SPINE - W, TOP);
      this.drawActor(c, spread);
      c.restore();
    }
  }

  // withActor are the pages of the spread, with the character drawn in the first one while the page
  // turns.
  private withActor(spread: number): HTMLCanvasElement[] {
    const pages = this.texturesOf(spread);
    if (spread !== 0 && spread !== BREAKTHROUGH_SPREAD) return pages;
    const first = pages[0];
    if (first === undefined) return pages;
    const copy = document.createElement('canvas');
    copy.width = first.width;
    copy.height = first.height;
    const c = copy.getContext('2d');
    if (c === null) return pages;
    c.drawImage(first, 0, 0);
    c.scale(2, 2);
    this.drawActor(c, spread);
    return [copy, ...pages.slice(1)];
  }

  // drawActor draws the character standing on the first page, in the units of the page.
  private drawActor(c: CanvasRenderingContext2D, spread: number): void {
    const look = this.look;
    const sitting = spread === BREAKTHROUGH_SPREAD;
    const stand = sitting ? look?.actions.meditate : look?.actions.stand;
    if (look === undefined || stand === undefined) return;
    const frame = sitting
      ? { column: frameAt(stand, this.now), row: FRONT_HEADING, armed: false }
      : previewFrameOf(look, this.heading, this.armed, this.now);
    const image = this.pictureOf(this.catalog.url(frame.armed ? stand.equippedPicture : stand.picture));
    if (image === undefined) return;
    const foot = sitting ? SITTING_FOOT : ACTOR_FOOT;
    const scale = ACTOR_HEIGHT / look.restHeight;
    const bob = this.reducedMotion.matches ? 0 : 1.8 * Math.sin(this.now / 430);
    c.save();
    c.fillStyle = '#36584936';
    c.beginPath();
    c.ellipse(foot.x, foot.y, 39 - bob * 0.8, 7, 0, 0, Math.PI * 2);
    c.fill();
    const size = look.cell * scale;
    c.drawImage(
      image, frame.column * look.cell, frame.row * look.cell, look.cell, look.cell,
      foot.x - look.anchor[0] * scale, foot.y - look.anchor[1] * scale - bob, size, size,
    );
    c.restore();
    if (sitting) this.drawEffects(c, foot, scale);
  }

  // drawEffects draws the effects that play over the character that sits, from its feet and as large
  // as the character is drawn; one that has shown its last frame is dropped.
  private drawEffects(c: CanvasRenderingContext2D, foot: { x: number; y: number }, scale: number): void {
    this.effects = this.effects.filter(({ kind, startedAt }) => {
      const look = EFFECT_LOOKS[kind];
      const frames = this.catalog.picture(look.art).frames ?? [];
      const frame = frames[Math.floor(((this.now - startedAt) / 1000) * look.framesPerSecond)];
      if (frame === undefined) return false;
      const image = this.pictureOf(this.catalog.url(look.art));
      if (image === undefined) return true;
      const [x, y, width, height, dx, dy] = frame;
      c.drawImage(
        image, x, y, width, height, foot.x + dx * scale, foot.y + dy * scale, width * scale, height * scale,
      );
      return true;
    });
  }

  // renderTargets lays a button over each place of the spread that can be pressed.
  private renderTargets(): void {
    const focused = document.activeElement;
    const restore = this.targets.contains(focused) ? (focused as HTMLElement).dataset.target : undefined;
    this.targets.replaceChildren();
    for (const spot of this.spots.get(this.current) ?? []) {
      const target = spot.id ?? `${spot.area}-${spot.index}`;
      const button = element('button', 'book-spot');
      button.type = 'button';
      button.dataset.target = target;
      button.style.left = `${(((spot.side === 0 ? SPINE - W : SPINE) + spot.x) / CANVAS_WIDTH) * 100}%`;
      button.style.top = `${((TOP + spot.y) / CANVAS_HEIGHT) * 100}%`;
      button.style.width = `${(spot.w / CANVAS_WIDTH) * 100}%`;
      button.style.height = `${(spot.h / CANVAS_HEIGHT) * 100}%`;
      button.setAttribute('aria-label', spot.label);
      button.disabled = spot.disabled === true;
      if (spot.area !== undefined && spot.index !== undefined) this.watchSlot(button, spot.area, spot.index);
      else button.addEventListener('click', () => this.press(spot.id ?? ''));
      this.targets.append(button);
      if (restore === target && !button.disabled) button.focus();
    }
  }

  // press does what the button of the id does.
  private press(id: string): void {
    const [name, argument] = id.split(':');
    const group = this.cultivation.groups[Number(argument)];
    if (name === 'inventory-up') this.scrollInventory(-1);
    else if (name === 'inventory-down') this.scrollInventory(1);
    else if (name === 'rotate-left') this.rotate(1);
    else if (name === 'rotate-right') this.rotate(-1);
    else if (name === 'pill-remove') this.changePills((pills) => pills.filter((_, place) => place !== Number(argument)));
    else if (name === 'pill-add') {
      const held = this.view?.breakthrough.held[Number(argument)];
      if (held !== undefined) this.changePills((pills) => [...pills, held.inventoryItemId]);
    } else if (name === 'breakthrough') {
      this.sender.send(breakthrough(this.chosenPills));
      this.chosenPills = [];
      if (this.lastShown !== undefined) this.show(...this.lastShown);
    } else if (name === 'reset') this.sender.send(resetPotential());
    else if (name === 'spend-one' && group !== undefined) this.sender.send(spendPotential(group.name, 1));
    else if (name === 'spend-all' && group !== undefined && (this.progress?.potentialPoints ?? 0) > 0) {
      this.sender.send(spendPotential(group.name, this.progress?.potentialPoints ?? 0));
    }
  }

  // changePills puts the stacks in the places, within what the breakthrough takes, and draws the page.
  private changePills(change: (pills: bigint[]) => bigint[]): void {
    const pills = change(this.chosenPills);
    if (pills.length > this.cultivation.breakthrough.pillsAtMost) return;
    this.chosenPills = pills;
    this.key = '';
    if (this.lastShown !== undefined) this.show(...this.lastShown);
  }

  // scrollInventory shows the rows of the inventory that are the rows more down (or up, with a
  // negative number) than the ones that are shown, and draws the page again.
  private scrollInventory(rows: number): void {
    const last = inventoryLastRow(this.own?.inventory.length ?? 0);
    const shown = Math.min(this.inventoryRow, last);
    const row = Math.max(0, Math.min(last, shown + rows));
    if (row === shown || this.lastShown === undefined) return;
    this.inventoryRow = row;
    this.selection = undefined;
    this.show(...this.lastShown);
  }

  // wheel scrolls the inventory when the wheel turns over its page.
  private wheel(event: WheelEvent): void {
    const bounds = this.targets.getBoundingClientRect();
    const onInventory = this.current === 0 && event.clientX > bounds.left + bounds.width / 2 &&
      event.clientX <= bounds.right && event.clientY >= bounds.top && event.clientY <= bounds.bottom;
    if (!onInventory || this.shown !== 'open') return;
    event.preventDefault();
    this.scrollInventory(Math.sign(event.deltaY));
  }

  private rotate(step: number): void {
    this.heading = turnedHeading(this.heading, step);
    this.paint();
  }

  // slotAt is the stack in the slot of the equipment or of the inventory, when it holds one.
  private slotAt(area: Selection['area'], index: number): InventorySlot | undefined {
    const slot = area === 'inventory' ? this.own?.inventory[index] : this.own?.equipment[index];
    return slot !== undefined && slot.count > 0 ? slot : undefined;
  }

  // watchSlot makes the button of a slot select its stack, act on a double click, give its menu to the
  // right mouse, and take part in a drag.
  private watchSlot(button: HTMLButtonElement, area: Selection['area'], index: number): void {
    button.setAttribute('aria-pressed', String(this.selection?.area === area && this.selection.index === index));
    button.draggable = this.slotAt(area, index) !== undefined;
    this.tooltip.attach(button, () => {
      const slot = this.slotAt(area, index);
      if (area === 'equipment') {
        return slot !== undefined ? { of: 'thing', kind: 'item', number: slot.itemId } : { of: 'thing', kind: 'equipment_slot', number: index };
      }
      const own = this.own;
      if (own === undefined || slot === undefined) return undefined;
      return {
        of: 'thing', kind: 'item', number: slot.itemId,
        lines: isLearned(own, slot.inventoryItemId) ? ['ui.describe.learned'] : [],
      };
    });
    button.addEventListener('click', () => this.choose({ area, index }));
    button.addEventListener('dblclick', () => {
      if (area === 'equipment') {
        this.unequip(index);
        return;
      }
      const action = this.actionsOf(index).find((each) => DOUBLE_CLICK_ACTIONS.has(each));
      if (action !== undefined) this.act(index, action);
    });
    button.addEventListener('contextmenu', (event) => {
      event.preventDefault();
      this.choose({ area, index });
      if (area === 'equipment') this.unequip(index);
      else this.openMenu(index, event.clientX, event.clientY);
    });
    this.drag.watch(button, () => {
      const slot = this.slotAt(area, index);
      if (slot === undefined) return undefined;
      return area === 'inventory' ? { from: 'inventory', slot } : { from: 'equipment', slotIndex: index };
    });
    this.drag.takeDrops(button, (dragged) => {
      if (area === 'equipment') {
        if (dragged.from !== 'inventory') return false;
        const kind = this.kinds.get(dragged.slot.itemId);
        if (kind?.group !== 'equipment' || kind.equipmentSlotIndex !== index) return false;
        this.sender.send(equipItem(dragged.slot.inventoryItemId));
        return true;
      }
      if (dragged.from === 'inventory') {
        if (this.own?.inventory[index]?.inventoryItemId === dragged.slot.inventoryItemId) return false;
        this.sender.send(moveItem(dragged.slot.inventoryItemId, index));
        return true;
      }
      return dragged.from === 'equipment' ? this.unequip(dragged.slotIndex) : false;
    });
  }

  private choose(selection: Selection): void {
    this.selection = selection;
    for (const button of this.targets.querySelectorAll<HTMLElement>('[aria-pressed]')) {
      button.setAttribute('aria-pressed', String(button.dataset.target === `${selection.area}-${selection.index}`));
    }
  }

  // unequip takes off what the slot of the equipment holds, when the inventory has an empty slot for
  // it: the server would refuse it otherwise.
  private unequip(index: number): boolean {
    const own = this.own;
    if (own === undefined || (own.equipment[index]?.count ?? 0) === 0) return false;
    if (firstEmptyInventorySlotIndex(own) < 0) return false;
    this.sender.send(unequipItem(index));
    return true;
  }

  private actionsOf(index: number): ItemAction[] {
    const own = this.own;
    const slot = own?.inventory[index];
    return own === undefined || slot === undefined || slot.count === 0 ? [] : itemActionsOf(slot, own, this.kinds);
  }

  private openMenu(index: number, x: number, y: number): void {
    const actions = this.actionsOf(index);
    if (actions.length === 0) return;
    this.menu.replaceChildren(...actions.map((action) => {
      const button = element('button', 'book-menu-item');
      button.type = 'button';
      button.setAttribute('role', 'menuitem');
      button.textContent = this.words.t(`ui.item.action.${action}`);
      button.addEventListener('click', () => {
        this.menu.hidden = true;
        this.act(index, action);
      });
      return button;
    }));
    const box = this.root.getBoundingClientRect();
    this.menu.style.left = `${x - box.left}px`;
    this.menu.style.top = `${y - box.top}px`;
    this.menu.hidden = false;
  }

  // act does what the player asked of the stack of the slot; deleting and splitting ask first.
  private act(index: number, action: ItemAction): void {
    const own = this.own;
    const slot = own?.inventory[index];
    if (own === undefined || slot === undefined || slot.count === 0) return;
    const id = slot.inventoryItemId;
    const name = this.words.nameOf('item', slot.itemId);
    const orders: Record<ItemAction, () => void> = {
      equip: () => this.sender.send(equipItem(id)),
      learn: () => this.sender.send(learnSkill(id)),
      unlearn: () => this.sender.send(unlearnSkill(id)),
      use: () => this.sender.send(useItem(id)),
      delete: () => this.ask(this.words.t('ui.item.delete_question', { count: slot.count, name }), undefined, () => {
        this.sender.send(deleteItem(id));
      }),
      split: () => this.ask(this.words.t('ui.item.split_question', { name }), { max: slot.count - 1 }, (count) => {
        const to = firstEmptyInventorySlotIndex(own);
        if (to >= 0 && count !== undefined) this.sender.send(splitItem(id, count, to));
      }),
    };
    orders[action]();
  }

  // ask shows a question, with a number from 1 to `max` when it asks for one, and does what was
  // asked when the player agrees.
  private ask(question: string, number: { max: number } | undefined, agreed: (count?: number) => void): void {
    const text = element('p', '');
    text.textContent = question;
    const input = document.createElement('input');
    input.type = 'number';
    input.min = '1';
    input.max = String(number?.max ?? 1);
    input.value = String(Math.max(1, Math.floor((number?.max ?? 1) / 2)));
    input.hidden = number === undefined;
    const yes = element('button', 'book-action');
    yes.type = 'button';
    yes.textContent = this.words.t('ui.confirm');
    const no = element('button', 'book-action');
    no.type = 'button';
    no.textContent = this.words.t('ui.cancel');
    yes.addEventListener('click', () => {
      this.dialog.hidden = true;
      if (number === undefined) {
        agreed();
        return;
      }
      const count = Math.floor(Number(input.value));
      if (Number.isInteger(count) && count >= 1 && count <= number.max) agreed(count);
    });
    no.addEventListener('click', () => {
      this.dialog.hidden = true;
    });
    const buttons = element('div', 'book-dialog-buttons');
    buttons.append(yes, no);
    this.dialog.replaceChildren(text, input, buttons);
    this.dialog.hidden = false;
  }

  // swingCover swings the cover to open (1) or shut (0) from where it is: the pages as they are now
  // are the faces it turns to. The pages are used only when it is open; shut, the book goes.
  private swingCover(target: 0 | 1): void {
    cancelAnimationFrame(this.coverAnimation);
    const art = this.pictureOf(this.catalog.url(COVER));
    const settle = () => {
      this.coverProgress = target;
      this.shown = target === 1 ? 'open' : 'closed';
      this.root.dataset.cover = this.shown;
      this.targets.inert = target === 0;
      this.menu.hidden = true;
      this.placeWrap(target);
      if (target === 0) {
        if (this.reducedMotion.matches || art === undefined) this.root.hidden = true;
        else this.wearAway();
      } else this.repaint();
    };
    if (art === undefined || this.reducedMotion.matches) {
      settle();
      return;
    }
    if (this.shown === 'open' || this.shown === 'closed') {
      this.paint();
      const style = this.fonts();
      this.cover = makeBookCover(this.lid, art, {
        kicker: this.words.t('ui.book.cover.kicker'), title: this.words.t('ui.book.cover.title'),
        titleFont: style.titleFont,
      });
      this.cover.prepare(this.canvas);
    }
    this.shown = target === 1 ? 'opening' : 'closing';
    this.root.dataset.cover = this.shown;
    this.targets.inert = true;
    const from = this.coverProgress;
    const duration = COVER_MS * Math.abs(target - from);
    const start = performance.now();
    const step = (time: number) => {
      const done = duration === 0 ? 1 : Math.min((time - start) / duration, 1);
      this.coverProgress = from + (target - from) * (done * done * (3 - 2 * done));
      this.placeWrap(this.coverProgress);
      if (done < 1) {
        this.cover?.paint(this.coverProgress);
        this.coverAnimation = requestAnimationFrame(step);
        return;
      }
      settle();
    };
    this.coverAnimation = requestAnimationFrame(step);
  }

  // markTab shows the tab of the spread as the chosen one; a turn marks it at once, before the pages have turned.
  private markTab(spread: number): void {
    this.tabs.forEach((tab, index) => tab.setAttribute('aria-selected', String(index === spread)));
  }

  // goTo turns to the spread: one page when it is the next, a flurry of pages when it is farther.
  private goTo(to: number): void {
    if (this.shown !== 'open' || this.turn !== undefined || this.current === to || to < 0 || to >= SPREADS) return;
    this.markTab(to);
    if (this.reducedMotion.matches) {
      this.current = to;
      this.selection = undefined;
      this.repaint();
      return;
    }
    const far = Math.abs(to - this.current) > 1;
    this.prepareTurn(far ? to : this.current + Math.sign(to - this.current), far ? FLURRY_LEAVES : undefined);
    this.animate(1, far ? FLURRY_MS : TURN_MS, undefined, far);
  }

  private prepareTurn(to: number, leaves?: number): void {
    this.turn = { to, side: to > this.current ? 1 : -1, progress: 0, leaves };
    this.root.dataset.turning = 'true';
    this.targets.inert = true;
  }

  private animate(target: 0 | 1, duration: number, afterwards?: () => void, linear = false): void {
    cancelAnimationFrame(this.animation);
    const turn = this.turn;
    if (turn === undefined) return;
    const from = turn.progress;
    const start = performance.now();
    const step = (time: number) => {
      const done = Math.min((time - start) / duration, 1);
      turn.progress = from + (target - from) * (linear ? done : done * done * (3 - 2 * done));
      this.paint();
      if (done < 1) {
        this.animation = requestAnimationFrame(step);
        return;
      }
      if (target === 1) this.current = turn.to;
      this.turn = undefined;
      delete this.root.dataset.turning;
      this.targets.inert = false;
      this.selection = undefined;
      this.repaint();
      afterwards?.();
    };
    this.animation = requestAnimationFrame(step);
  }

  private startPull(event: PointerEvent): void {
    if (this.shown !== 'open' || this.turn !== undefined || event.button !== 0 || this.reducedMotion.matches) return;
    this.pulling = { x: event.clientX, id: event.pointerId, moved: false };
    this.fold.setPointerCapture(event.pointerId);
    this.prepareTurn(this.current === SPREADS - 1 ? this.current - 1 : this.current + 1);
  }

  private pull(event: PointerEvent): void {
    const pulling = this.pulling;
    const turn = this.turn;
    if (pulling === undefined || turn === undefined || pulling.id !== event.pointerId) return;
    const distance = (pulling.x - event.clientX) * turn.side;
    if (Math.abs(distance) > 6) pulling.moved = true;
    turn.progress = Math.max(0, Math.min(0.97, distance / (this.canvas.getBoundingClientRect().width * 0.76)));
    this.paint();
  }

  private endPull(cancelled: boolean): void {
    const pulling = this.pulling;
    const turn = this.turn;
    if (pulling === undefined || turn === undefined) return;
    this.pulling = undefined;
    const commit = !cancelled && (turn.progress > 0.25 || !pulling.moved);
    this.animate(commit ? 1 : 0, commit ? COMMIT_MS : CANCEL_MS);
  }
}

// TAB_KEYS are the words of the tabs, in the order of the spreads.
const TAB_KEYS = ['ui.book.tab.inventory', 'ui.potential', 'ui.book.tab.stats', 'ui.book.tab.breakthrough'] as const;
type TabKey = (typeof TAB_KEYS)[number];

// H is read here only so that the size of the page is known to whoever reads this file.
void H;
