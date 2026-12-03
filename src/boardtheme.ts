// Tabuleiro "Madeira": casas com veio (feTurbulence) e coordenadas nas bordas internas.
// Coordenadas do SVG: 0..800, 100 por casa.

export const LIGHT = '#c9a86a';
export const DARK = '#7a5639';
export const HL_LAST = 'rgba(240,196,60,.45)';
export const HL_SELECTED = 'rgba(80,175,110,.55)';
export const MARK = 'rgba(20,20,20,.24)';

const FILES = 'abcdefgh';
const cache = new Map<string, string>();

function markup(flipped: boolean): string {
  let sq = '';
  let grain = '';
  let labels = '';
  for (let r = 0; r < 8; r++) {
    for (let c = 0; c < 8; c++) {
      const dark = (r + c) % 2 === 1;
      sq += `<rect x="${c * 100}" y="${r * 100}" width="100" height="100" fill="${dark ? DARK : LIGHT}"/>`;
      grain += `<rect x="${c * 100}" y="${r * 100}" width="100" height="100" fill="#000" filter="url(#g${dark ? 'v' : 'h'})"/>`;
    }
  }
  for (let i = 0; i < 8; i++) {
    const file = flipped ? FILES[7 - i] : FILES[i];
    const rank = flipped ? i + 1 : 8 - i;
    // A cor do texto contrasta com a casa em que ele cai.
    const fileOnDark = (7 + i) % 2 === 1;
    const rankOnDark = i % 2 === 1;
    labels += `<text x="${i * 100 + 92}" y="793" text-anchor="end" fill="${fileOnDark ? LIGHT : DARK}">${file}</text>`;
    labels += `<text x="7" y="${i * 100 + 26}" fill="${rankOnDark ? LIGHT : DARK}">${rank}</text>`;
  }
  return `<svg class="board-bg" viewBox="0 0 800 800" aria-hidden="true">
    <defs>
      <filter id="gh" x="0" y="0" width="1" height="1"><feTurbulence type="fractalNoise" baseFrequency="0.004 0.09" numOctaves="3" seed="3"/><feColorMatrix values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 -1.4 1.05"/></filter>
      <filter id="gv" x="0" y="0" width="1" height="1"><feTurbulence type="fractalNoise" baseFrequency="0.09 0.004" numOctaves="3" seed="9"/><feColorMatrix values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 -1.4 1.05"/></filter>
    </defs>
    ${sq}<g opacity=".16">${grain}</g>
    <g font-family="system-ui, sans-serif" font-size="23" font-weight="600">${labels}</g>
  </svg>`;
}

export function boardBackground(flipped: boolean): Element {
  const key = String(flipped);
  if (!cache.has(key)) cache.set(key, markup(flipped));
  const t = document.createElement('template');
  t.innerHTML = cache.get(key)!;
  return t.content.firstElementChild!;
}
