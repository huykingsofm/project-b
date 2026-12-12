import type { WorldMapDocument } from '../render/catalog.js';
import type { Words } from '../i18n/words.js';
import { element } from './element.js';
import type { Tooltip } from './tooltip.js';
import { worldMapGraphOf, type WorldMapGraph } from './worldMapGraph.js';
import './worldMap.css';

const SVG = 'http://www.w3.org/2000/svg';
// WORLD_MAP_BACKGROUND is the ID of the picture of the land that the world map is drawn on, which
// fills the plane of the world map
export const WORLD_MAP_BACKGROUND = 'ui/world-map/background';
// the radius of a point, of the point of the character's zone and of its ring, and how far below a
// point its name stands, in units of the plane of the world map
const POINT_RADIUS = 8;
const HERE_RADIUS = 12;
const HERE_RING_RADIUS = 18;
const NAME_BELOW = 30;
// how far above a point its name stands when there is no room below, how high a name is, and how
// wide a letter of it is about, in the same units, by the size of the font of worldMap.css
const NAME_ABOVE = -18;
const NAME_HEIGHT = 20;
const LETTER_WIDTH = 10.5;
// how long apart the pulses of two points or two lines begin, so they do not glow all at once
const PULSE_STAGGER_SECONDS = 0.45;

// WorldMapPanel is the world map, in the middle of the screen: on the picture of the land, every
// zone of the world as a point with its name, and every tunnel as a line between the points of its
// zones. The points and the
// lines glow and fade; the point of the zone of the character is larger and glows the most, with a
// ring that pulses. It is drawn again when the character goes to another zone and when the language
// changes.
export class WorldMapPanel {
  readonly root = element('section', 'world-map-panel');
  // bar is the bar of the title, by which the player drags the panel
  readonly bar = element('header', 'world-map-title');
  private readonly graph = document.createElementNS(SVG, 'svg');
  private readonly background: SVGElement | undefined;
  // drawnZone is the zone of the character that the graph was drawn for, and words whether the
  // names are of the language now
  private drawnZone: number | undefined | null = null;
  private wordsVersion = 0;
  private drawnWordsVersion = -1;

  constructor(
    private readonly worldMap: WorldMapDocument,
    // backgroundUrl is the URL of the picture of the land, or nothing for a world with none
    backgroundUrl: string | undefined,
    private readonly words: Words,
    tooltip: Tooltip,
  ) {
    this.root.hidden = true;
    this.root.setAttribute('role', 'dialog');
    const name = element('h2', '');
    const close = element('button', 'world-map-close');
    close.type = 'button';
    close.textContent = '×';
    close.addEventListener('click', () => this.close());
    tooltip.attach(close, () => ({ of: 'word', title: 'ui.close' }));
    this.bar.append(name, close);
    this.graph.classList.add('world-map-graph');
    this.graph.setAttribute('viewBox', `0 0 ${worldMap.width} ${worldMap.height}`);
    this.graph.setAttribute('preserveAspectRatio', 'xMidYMid meet');
    if (backgroundUrl !== undefined) {
      this.background = svgElement('image', 'world-map-background');
      this.background.setAttribute('href', backgroundUrl);
      this.background.setAttribute('width', String(worldMap.width));
      this.background.setAttribute('height', String(worldMap.height));
      this.background.setAttribute('preserveAspectRatio', 'none');
    }
    this.root.append(this.bar, this.graph);
    words.bind(() => {
      name.textContent = words.t('ui.world_map');
      this.root.setAttribute('aria-label', name.textContent);
      close.setAttribute('aria-label', words.t('ui.close'));
      this.wordsVersion++;
    });
  }

  // isOpen says whether the panel is shown.
  get isOpen(): boolean {
    return !this.root.hidden;
  }

  // open shows the panel.
  open(): void {
    this.root.hidden = false;
  }

  // close hides the panel.
  close(): void {
    this.root.hidden = true;
  }

  // show draws the graph for the zone of the character (its number, or nothing while it is in none)
  // when it is open and the zone or the language changed since it was drawn.
  show(hereZone: number | undefined): void {
    if (!this.isOpen || (hereZone === this.drawnZone && this.wordsVersion === this.drawnWordsVersion)) return;
    this.drawnZone = hereZone;
    this.drawnWordsVersion = this.wordsVersion;
    this.draw(worldMapGraphOf(this.worldMap, hereZone));
  }

  private draw(graph: WorldMapGraph): void {
    const lines = svgElement('g', 'world-map-lines');
    graph.lines.forEach((line, index) => {
      for (const kind of ['world-map-line', 'world-map-flow']) {
        const drawn = svgElement('line', kind);
        if (line.touchesHere) drawn.classList.add('here');
        drawn.setAttribute('x1', String(line.from.x));
        drawn.setAttribute('y1', String(line.from.y));
        drawn.setAttribute('x2', String(line.to.x));
        drawn.setAttribute('y2', String(line.to.y));
        drawn.style.setProperty('--pulse-delay', `${-index * PULSE_STAGGER_SECONDS}s`);
        lines.append(drawn);
      }
    });
    const points = svgElement('g', 'world-map-points');
    const taken: Box[] = graph.points.map((point) => boxAround(point.x, point.y, POINT_RADIUS * 2, POINT_RADIUS * 2));
    graph.points.forEach((point, index) => {
      const group = svgElement('g', 'world-map-point');
      if (point.here) group.classList.add('here');
      group.setAttribute('transform', `translate(${point.x} ${point.y})`);
      group.style.setProperty('--pulse-delay', `${-index * PULSE_STAGGER_SECONDS}s`);
      const radius = point.here ? HERE_RADIUS : POINT_RADIUS;
      group.append(circle('world-map-halo', radius * 1.9));
      if (point.here) group.append(circle('world-map-ring', HERE_RING_RADIUS));
      group.append(circle('world-map-core', radius));
      const name = svgElement('text', 'world-map-name');
      name.textContent = this.words.message(point.nameKey);
      // a name stands below its point, or above when that would cover a point or a name before it
      // and is moved along the plane as far as it takes to keep it inside
      const width = (name.textContent ?? '').length * LETTER_WIDTH;
      const nameX = Math.min(Math.max(point.x, width / 2), graph.width - width / 2);
      name.setAttribute('x', String(nameX - point.x));
      const below = boxAround(nameX, point.y + NAME_BELOW - NAME_HEIGHT / 3, width, NAME_HEIGHT);
      const above = boxAround(nameX, point.y + NAME_ABOVE - NAME_HEIGHT / 3, width, NAME_HEIGHT);
      const others = taken.filter((_, other) => other !== index);
      const roomBelow = !others.some((box) => overlaps(box, below));
      const roomAbove = !others.some((box) => overlaps(box, above));
      const nameAbove = !roomBelow && roomAbove;
      name.setAttribute('y', String(nameAbove ? NAME_ABOVE : NAME_BELOW));
      taken.push(nameAbove ? above : below);
      group.append(name);
      points.append(group);
    });
    this.graph.replaceChildren(...(this.background === undefined ? [] : [this.background]), lines, points);
  }
}

// Box is a rectangle of the plane of the world map, by its edges.
interface Box {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

// boxAround is the rectangle of the width and the height with its middle at (x, y).
function boxAround(x: number, y: number, width: number, height: number): Box {
  return { left: x - width / 2, top: y - height / 2, right: x + width / 2, bottom: y + height / 2 };
}

// overlaps says whether two rectangles share some of the plane.
function overlaps(a: Box, b: Box): boolean {
  return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
}

// svgElement is an element of SVG of the tag, with the class.
function svgElement(tag: string, className: string): SVGElement {
  const made = document.createElementNS(SVG, tag);
  made.classList.add(className);
  return made;
}

// circle is a circle of SVG of the class and the radius, at the middle of its group.
function circle(className: string, radius: number): SVGElement {
  const made = svgElement('circle', className);
  made.setAttribute('r', String(radius));
  return made;
}
