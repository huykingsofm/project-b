import { Filter, GlProgram } from 'pixi.js';

// The outline of what is under the mouse: a line round the shape of what it is put on, drawn where
// the neighbours of a pixel are seen and the pixel itself is not.

const VERTEX = `
in vec2 aPosition;
out vec2 vTextureCoord;
uniform vec4 uInputSize;
uniform vec4 uOutputFrame;
uniform vec4 uOutputTexture;
void main(void) {
  vec2 position = aPosition * uOutputFrame.zw + uOutputFrame.xy;
  position.x = position.x * (2.0 / uOutputTexture.x) - 1.0;
  position.y = position.y * (2.0 * uOutputTexture.z / uOutputTexture.y) - uOutputTexture.z;
  gl_Position = vec4(position, 0.0, 1.0);
  vTextureCoord = aPosition * (uOutputFrame.zw * uInputSize.zw);
}
`;

const FRAGMENT = `
in vec2 vTextureCoord;
out vec4 finalColor;
uniform sampler2D uTexture;
uniform highp vec4 uInputSize;
uniform vec4 uColor;
uniform float uThickness;
void main(void) {
  vec4 own = texture(uTexture, vTextureCoord);
  vec2 step = uInputSize.zw * uThickness;
  float around = 0.0;
  for (int i = 0; i < 16; i++) {
    float angle = 6.2831853 * float(i) / 16.0;
    around = max(around, texture(uTexture, vTextureCoord + vec2(cos(angle), sin(angle)) * step).a);
  }
  finalColor = own + uColor * (around * (1.0 - own.a));
}
`;

// OUTLINE_THICKNESS is how wide the outline is, in pixels of the screen at the zoom of one.
const OUTLINE_THICKNESS = 2;
// OUTLINE_COLOR is the colour of the outline, with its alpha (red, green, blue, alpha).
const OUTLINE_COLOR = [1, 0.92, 0.55, 1] as const;

let shared: Filter | undefined;

// outlineFilter is the filter that outlines what it is put on; one is shared by everything.
export function outlineFilter(): Filter {
  if (shared === undefined) {
    const [r, g, b, a] = OUTLINE_COLOR;
    shared = new Filter({
      glProgram: GlProgram.from({ vertex: VERTEX, fragment: FRAGMENT, name: 'outline-filter' }),
      resources: {
        outlineUniforms: {
          uColor: { value: new Float32Array([r * a, g * a, b * a, a]), type: 'vec4<f32>' },
          uThickness: { value: OUTLINE_THICKNESS, type: 'f32' },
        },
      },
      padding: OUTLINE_THICKNESS + 1,
    });
  }
  return shared;
}
