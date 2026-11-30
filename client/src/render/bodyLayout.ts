// How a body of the sheets sits in the cell of the art.

// BODY_CELL is the side of a cell of a sheet of bodies or of gear, in pixels, and BODY_COLUMNS how
// many cells a sheet of bodies has in a row.
export const BODY_CELL = 96;
export const BODY_COLUMNS = 5;
// BODY_BOTTOM is the line that the feet of a body stand on, in the cell of the art.
export const BODY_BOTTOM = 86;

export interface Region {
  // x, y, width and height are the part of the cell of the sheet that is shown, in its pixels
  x: number;
  y: number;
  width: number;
  height: number;
  // left and top are where it goes in the cell of the art
  left: number;
  top: number;
}

// bodyRegion is the part of a body that lies in a rectangle of the cell of the art, when the body
// is drawn at the size `size` with its feet on the bottom line: the part of the sheet to cut out,
// and where it goes. The body is the sheet scaled to `size`, so a rectangle of the cell of the art
// is a rectangle of the sheet that is scaled back.
export function bodyRegion(size: number, x: number, y: number, width: number, height: number): Region {
  const bodyLeft = (BODY_CELL - size) / 2;
  const bodyTop = BODY_BOTTOM - size;
  const left = Math.max(x, bodyLeft);
  const top = Math.max(y, bodyTop);
  const right = Math.min(x + width, bodyLeft + size);
  const bottom = Math.min(y + height, bodyTop + size);
  const grain = BODY_CELL / size;
  return {
    x: Math.round((left - bodyLeft) * grain),
    y: Math.round((top - bodyTop) * grain),
    width: Math.max(1, Math.round((right - left) * grain)),
    height: Math.max(1, Math.round((bottom - top) * grain)),
    left,
    top,
  };
}

