// An overlay stands, at first, in the middle of the screen across, and in the middle of the space
// between the top of the screen and the top of the HUD down; the player moves it by dragging its bar,
// and it is held inside the screen. Where it stands is kept as how far it was moved from that middle,
// so it follows a screen that changes size.

// OverlayOffset is how far an overlay was moved from its middle, in pixels: right and down.
export interface OverlayOffset {
  readonly x: number;
  readonly y: number;
}

// NO_OFFSET is an overlay that stands in its middle.
export const NO_OFFSET: OverlayOffset = { x: 0, y: 0 };

// Size is the width and the height of something on the screen, in pixels.
export interface Size {
  readonly width: number;
  readonly height: number;
}

// OverlaySpot is where an overlay stands on the screen (its top left corner, in pixels), and the
// offset that it was held to.
export interface OverlaySpot {
  readonly left: number;
  readonly top: number;
  readonly offset: OverlayOffset;
}

// overlaySpot is where an overlay of the size stands on a screen of the size whose HUD begins at
// hudTop, moved by the offset and held inside the screen.
export function overlaySpot(screen: Size, hudTop: number, overlay: Size, offset: OverlayOffset): OverlaySpot {
  const middleLeft = (screen.width - overlay.width) / 2;
  const middleTop = Math.max(0, (hudTop - overlay.height) / 2);
  const left = within(middleLeft + offset.x, 0, screen.width - overlay.width);
  const top = within(middleTop + offset.y, 0, screen.height - overlay.height);
  return { left, top, offset: { x: left - middleLeft, y: top - middleTop } };
}

// KeptOffset is where the offset of an overlay is kept between visits.
export interface KeptOffset {
  readonly offset: OverlayOffset;
  keep(offset: OverlayOffset): void;
}

// OverlayPlacement puts an overlay where it stands each time it is shown or the screen changes size,
// and moves it while the player drags one of its bars; a button on a bar is pressed, not dragged. The
// offset is kept when the drag ends. hudTopOf says where the HUD begins on the screen.
export class OverlayPlacement {
  private offset: OverlayOffset;

  constructor(
    private readonly overlay: HTMLElement,
    bars: readonly HTMLElement[],
    private readonly hudTopOf: () => number,
    private readonly kept: KeptOffset,
  ) {
    this.offset = kept.offset;
    new ResizeObserver(() => this.place()).observe(overlay);
    window.addEventListener('resize', () => this.place());
    for (const bar of bars) this.dragBy(bar);
  }

  // place puts the overlay where it stands, when it is shown.
  place(): void {
    if (this.overlay.getClientRects().length === 0) return;
    const spot = overlaySpot(
      { width: window.innerWidth, height: window.innerHeight }, this.hudTopOf(),
      { width: this.overlay.offsetWidth, height: this.overlay.offsetHeight }, this.offset,
    );
    this.offset = spot.offset;
    // left and top are of the box that the overlay is placed in: the screen, or a panel that holds it
    const origin = this.overlay.offsetParent?.getBoundingClientRect() ?? { left: 0, top: 0 };
    this.overlay.style.left = `${spot.left - origin.left}px`;
    this.overlay.style.top = `${spot.top - origin.top}px`;
  }

  private dragBy(bar: HTMLElement): void {
    bar.addEventListener('pointerdown', (event) => {
      if (event.button !== 0 || (event.target as Element).closest('button') !== null) return;
      event.preventDefault();
      bar.setPointerCapture(event.pointerId);
      const from = { x: event.clientX, y: event.clientY, offset: this.offset };
      const move = (moved: PointerEvent) => {
        this.offset = { x: from.offset.x + moved.clientX - from.x, y: from.offset.y + moved.clientY - from.y };
        this.place();
      };
      const end = () => {
        bar.removeEventListener('pointermove', move);
        bar.removeEventListener('pointerup', end);
        bar.removeEventListener('pointercancel', end);
        this.kept.keep(this.offset);
      };
      bar.addEventListener('pointermove', move);
      bar.addEventListener('pointerup', end);
      bar.addEventListener('pointercancel', end);
    });
  }
}

// within is the value held from low to high; a high under low (an overlay larger than the screen)
// is low.
function within(value: number, low: number, high: number): number {
  return Math.max(low, Math.min(Math.max(low, high), value));
}
