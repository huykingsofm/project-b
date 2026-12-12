import type { Words } from '../i18n/words.js';
import type { EnemyMemory } from '../world/enemyMemory.js';
import type { Point } from '../world/geometry.js';
import { relationOf, type Relation } from '../world/relation.js';
import { zoneNumberOf, type WorldModel } from '../world/model.js';
import { litCircles, SOFT_FROM, type LitCircle } from '../world/sight.js';
import type { Catalog } from '../render/catalog.js';
import { arrowAngle, FRAME_SIZE, MAP_RECT, minimapPoint, worldPointOf } from './minimapProjection.js';

const MARKER_SIZE = 32;
const LOST_ALPHA = 0.4;
const ROUTE_COLOR = '#f2cd7a';
const ROUTE_OUTLINE = '#2a1b10';
const MARKERS: Record<Relation, string> = {
  self: 'ui/marker/self',
  ally: 'ui/marker/ally',
  enemy: 'ui/marker/enemy',
  monster: 'ui/marker/monster',
  townsfolk: 'ui/marker/townsfolk',
};

// Minimap draws the map of the zone of the player's character in a frame, with the camera, the
// exits and the characters that the client holds on it: the player's own as an arrow, allies,
// enemies and monsters as dots, and the place where an enemy was last seen, fainter, for one that
// is out of sight. The picture of the map is the one that the map of the zone names.
export class Minimap {
  private readonly canvas = document.createElement('canvas');
  private readonly context: CanvasRenderingContext2D;
  private readonly markers = new Map<string, HTMLImageElement>();
  private readonly terrains = new Map<string, HTMLImageElement>();
  private readonly fog = document.createElement('canvas');
  // the size of the zone that was drawn last, in units, to say what place a click is
  private size = { width: 0, height: 0 };
  private pressed: ((button: 'left' | 'right', ground: Point) => void) | undefined;

  constructor(
    private readonly root: HTMLElement,
    private readonly catalog: Catalog,
    words: Words,
    // fogDarkness is how dim what the character does not see is, from 0 (none) to 1
    private readonly fogDarkness: number = 0,
  ) {
    this.fog.width = this.fog.height = FRAME_SIZE;
    this.canvas.width = this.canvas.height = FRAME_SIZE;
    this.context = this.canvas.getContext('2d')!;
    const frame = document.createElement('img');
    frame.src = catalog.url('ui/minimap/frame');
    frame.alt = '';
    root.classList.add('minimap');
    root.hidden = true;
    root.setAttribute('role', 'img');
    words.bind(() => {
      root.setAttribute('aria-label', words.t('ui.minimap'));
    });
    root.append(this.canvas, frame);
    root.addEventListener('pointerdown', (event) => this.press(event));
    for (const name of Object.values(MARKERS)) {
      const image = new Image();
      image.src = catalog.url(name);
      this.markers.set(name, image);
    }
  }

  // onPress sets what is done with a press on the map: the button and the place of the world.
  onPress(handler: (button: 'left' | 'right', ground: Point) => void): void {
    this.pressed = handler;
  }

  private press(event: PointerEvent): void {
    if (event.button !== 0 && event.button !== 2) return;
    const box = this.root.getBoundingClientRect();
    if (box.width <= 0 || box.height <= 0) return;
    const frame = {
      x: ((event.clientX - box.left) / box.width) * FRAME_SIZE,
      y: ((event.clientY - box.top) / box.height) * FRAME_SIZE,
    };
    const ground = worldPointOf(this.size, frame);
    if (ground !== undefined) this.pressed?.(event.button === 0 ? 'left' : 'right', ground);
  }

  // draw shows the map, or hides it when the zone has no picture of its map. `at` is where the
  // player's character is shown, and `viewport` the corners of the ground that the screen shows.
  draw(
    world: WorldModel, memory: EnemyMemory, at: Point | undefined,
    viewport: { from: Point; to: Point },
    // route is what is left of the way that the character goes along, from where it is
    route: readonly Point[] = [],
  ): void {
    const layer = world.zoneLayerOfSelf();
    const zone = world.zoneOfSelf();
    const url = layer === undefined ? undefined : this.catalog.minimapOf(zoneNumberOf(layer.zoneId));
    const size = zone === undefined
      ? { width: 0, height: 0 }
      : { width: zone.widthCells * zone.cellUnit, height: zone.heightCells * zone.cellUnit };
    const self = layer?.entities.get(layer.viewerEntityId);
    if (layer === undefined || url === undefined || size.width <= 0 || self === undefined) {
      this.root.hidden = true;
      return;
    }
    this.root.hidden = false;
    this.size = size;
    const context = this.context;
    context.clearRect(0, 0, FRAME_SIZE, FRAME_SIZE);
    const terrain = this.terrain(url);
    if (terrain.complete && terrain.naturalWidth > 0) {
      context.drawImage(terrain, MAP_RECT.x, MAP_RECT.y, MAP_RECT.width, MAP_RECT.height);
    }
    context.save();
    context.beginPath();
    context.rect(MAP_RECT.x, MAP_RECT.y, MAP_RECT.width, MAP_RECT.height);
    context.clip();
    const to = (place: Point) => minimapPoint(size, place);
    const circles = litCircles(layer, at);
    this.dim(size, circles);
    const from = to(viewport.from);
    const end = to(viewport.to);
    context.lineWidth = 3;
    context.strokeStyle = '#e9e8ddbb';
    context.strokeRect(from.x, from.y, end.x - from.x, end.y - from.y);
    for (const exit of zone?.exits ?? []) {
      this.diamond(to({ x: (exit.minX + exit.maxX) / 2, y: (exit.minY + exit.maxY) / 2 }));
    }
    this.drawRoute(to(at ?? self), route.map(to));
    context.globalAlpha = LOST_ALPHA;
    for (const place of memory.places()) this.mark('enemy', to(place), 0);
    context.globalAlpha = 1;
    for (const entity of layer.entities.values()) {
      const relation = relationOf(self, entity);
      if (relation === undefined || relation === 'self') continue;
      this.mark(relation, to(entity), 0);
    }
    this.mark('self', to(at ?? self), arrowAngle(self.facing));
    context.restore();
  }

  // drawRoute draws the way from where the character is, dashed, with a ring at its end.
  private drawRoute(from: Point, route: readonly Point[]): void {
    const end = route[route.length - 1];
    if (end === undefined) return;
    const context = this.context;
    context.save();
    context.lineJoin = 'round';
    context.lineCap = 'round';
    context.setLineDash([10, 8]);
    context.beginPath();
    context.moveTo(from.x, from.y);
    for (const point of route) context.lineTo(point.x, point.y);
    context.strokeStyle = ROUTE_OUTLINE;
    context.lineWidth = 7;
    context.stroke();
    context.strokeStyle = ROUTE_COLOR;
    context.lineWidth = 3.5;
    context.stroke();
    context.setLineDash([]);
    context.beginPath();
    context.arc(end.x, end.y, 8, 0, 2 * Math.PI);
    context.strokeStyle = ROUTE_OUTLINE;
    context.lineWidth = 6;
    context.stroke();
    context.strokeStyle = ROUTE_COLOR;
    context.lineWidth = 3;
    context.stroke();
    context.restore();
  }

  // dim darkens the map where no circle reaches, softly at the edge of each.
  private dim(
    size: { width: number; height: number }, circles: readonly LitCircle[],
  ): void {
    if (this.fogDarkness <= 0 || circles.length === 0) return;
    const fog = this.fog.getContext('2d')!;
    fog.globalCompositeOperation = 'source-over';
    fog.clearRect(0, 0, FRAME_SIZE, FRAME_SIZE);
    fog.fillStyle = `rgba(0,0,0,${this.fogDarkness})`;
    fog.fillRect(MAP_RECT.x, MAP_RECT.y, MAP_RECT.width, MAP_RECT.height);
    fog.globalCompositeOperation = 'destination-out';
    for (const circle of circles) {
      const centre = minimapPoint(size, circle);
      const radiusX = (circle.radius / size.width) * MAP_RECT.width;
      const radiusY = (circle.radius / size.height) * MAP_RECT.height;
      fog.save();
      fog.translate(centre.x, centre.y);
      fog.scale(radiusX, radiusY);
      const gradient = fog.createRadialGradient(0, 0, 0, 0, 0, 1);
      gradient.addColorStop(0, 'rgba(0,0,0,1)');
      gradient.addColorStop(SOFT_FROM, 'rgba(0,0,0,1)');
      gradient.addColorStop(1, 'rgba(0,0,0,0)');
      fog.fillStyle = gradient;
      fog.beginPath();
      fog.arc(0, 0, 1, 0, 2 * Math.PI);
      fog.fill();
      fog.restore();
    }
    this.context.drawImage(this.fog, 0, 0);
  }

  private terrain(url: string): HTMLImageElement {
    let image = this.terrains.get(url);
    if (image === undefined) {
      image = new Image();
      image.src = url;
      this.terrains.set(url, image);
    }
    return image;
  }

  private mark(relation: Relation, at: Point, angle: number): void {
    const image = this.markers.get(MARKERS[relation]);
    if (image === undefined || !image.complete || image.naturalWidth === 0) return;
    const context = this.context;
    context.save();
    context.translate(at.x, at.y);
    context.rotate(angle);
    context.drawImage(image, -MARKER_SIZE / 2, -MARKER_SIZE / 2, MARKER_SIZE, MARKER_SIZE);
    context.restore();
  }

  private diamond(at: Point): void {
    const context = this.context;
    context.beginPath();
    context.moveTo(at.x, at.y - 9);
    context.lineTo(at.x + 9, at.y);
    context.lineTo(at.x, at.y + 9);
    context.lineTo(at.x - 9, at.y);
    context.closePath();
    context.fillStyle = '#ddc493';
    context.strokeStyle = '#291f25';
    context.lineWidth = 3;
    context.fill();
    context.stroke();
  }
}
