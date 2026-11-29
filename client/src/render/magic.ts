import { Rectangle, Texture } from 'pixi.js';

// The effect of a normal attack: a swirl of light that grows and fades in 12 frames. It is drawn
// once, on a canvas, and cut into textures.

export const MAGIC_FRAMES = 12;
const FRAME = 128;
const COLOR = '#85e4a0';

export function makeMagicFrames(): Texture[] {
  const canvas = document.createElement('canvas');
  canvas.width = FRAME * MAGIC_FRAMES;
  canvas.height = FRAME;
  const ctx = canvas.getContext('2d');
  if (ctx === null) throw new Error('there is no 2D canvas to draw the effects on');
  for (let index = 0; index < MAGIC_FRAMES; index++) {
    const t = index / (MAGIC_FRAMES - 1);
    const radius = 18 + t * 39;
    ctx.save();
    ctx.translate(index * FRAME + FRAME / 2, FRAME / 2);
    ctx.globalAlpha = (1 - t) ** 0.65;
    const glow = ctx.createRadialGradient(7, 0, 1, 7, 0, radius);
    glow.addColorStop(0, '#fff5c386');
    glow.addColorStop(0.28, `${COLOR}66`);
    glow.addColorStop(1, `${COLOR}00`);
    ctx.fillStyle = glow;
    ctx.fillRect(-radius, -radius, radius * 2 + 8, radius * 2);
    for (let ring = 0; ring < 3; ring++) {
      const r = radius - ring * 5;
      const start = t * 1.3 + ring * 0.31;
      ctx.beginPath();
      ctx.ellipse(t * 13, -5, r * 0.89, r * 0.62, -0.65, start - 1.9, start + 1.37);
      ctx.strokeStyle = COLOR;
      ctx.lineWidth = ring === 0 ? 5 : 2;
      ctx.shadowColor = COLOR;
      ctx.shadowBlur = ring === 0 ? 11 : 0;
      ctx.stroke();
      if (ring === 0) {
        ctx.strokeStyle = '#fff8cb';
        ctx.lineWidth = 1.25;
        ctx.stroke();
      }
    }
    ctx.restore();
  }
  const sheet = Texture.from(canvas);
  return Array.from(
    { length: MAGIC_FRAMES },
    (_, i) => new Texture({ source: sheet.source, frame: new Rectangle(i * FRAME, 0, FRAME, FRAME) }),
  );
}
