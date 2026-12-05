// SVG_NAMESPACE is the namespace that an element of an SVG is made in.
const SVG_NAMESPACE = 'http://www.w3.org/2000/svg';

// LOG_OUT_PATHS are the lines of the icon of the log out, on a square of 24: a door open on the
// left, and an arrow that leaves it to the right.
const LOG_OUT_PATHS = [
  'M10 4H5a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h5',
  'M15 8l4 4-4 4',
  'M19 12H9',
];

// logOutIcon makes the icon of the log out, drawn in the colour of the text around it.
export function logOutIcon(): SVGSVGElement {
  const svg = document.createElementNS(SVG_NAMESPACE, 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('fill', 'none');
  svg.setAttribute('stroke', 'currentColor');
  svg.setAttribute('stroke-width', '2');
  svg.setAttribute('stroke-linecap', 'round');
  svg.setAttribute('stroke-linejoin', 'round');
  for (const line of LOG_OUT_PATHS) {
    const path = document.createElementNS(SVG_NAMESPACE, 'path');
    path.setAttribute('d', line);
    svg.append(path);
  }
  return svg;
}
