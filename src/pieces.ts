// Peças "Torneado": perfil de torno espelhado em x = 50, com volume de marfim e ébano.
// Cada peça é desenhada num viewBox 0..100.

const f = (n: number) => Math.round(n * 10) / 10;

type Pt = { x: number; y: number; c: boolean };

function outline(pts: Pt[]): string {
  let d = `M${f(pts[0].x)} ${f(pts[0].y)}`;
  for (let i = 0; i < pts.length - 1; i++) {
    const a = pts[i];
    const b = pts[i + 1];
    if (a.c || b.c) {
      d += `L${f(b.x)} ${f(b.y)}`;
      continue;
    }
    const p0 = pts[i - 1] || a;
    const p3 = pts[i + 2] || b;
    const c1x = a.x + (b.x - p0.x) / 6;
    const c1y = a.y + (b.y - p0.y) / 6;
    const c2x = b.x - (p3.x - a.x) / 6;
    const c2y = b.y - (p3.y - a.y) / 6;
    d += `C${f(c1x)} ${f(c1y)} ${f(c2x)} ${f(c2y)} ${f(b.x)} ${f(b.y)}`;
  }
  return d + 'Z';
}

type Prof = [number, number, (1 | 0)?];

// Perfil (y, meia-largura, canto?) de baixo para cima; top são pontos extras no alto.
function lathe(prof: Prof[], top: [number, number][] = []): string {
  const L = prof.map(([y, w, c]) => ({ x: 50 - w, y, c: !!c }));
  const R = prof
    .slice()
    .reverse()
    .map(([y, w, c]) => ({ x: 50 + w, y, c: !!c }));
  if (prof[prof.length - 1][1] === 0) R.shift();
  return outline([...L, ...top.map(([x, y]) => ({ x, y, c: true })), ...R]);
}

function ball(cy: number, r: number, from: number): Prof[] {
  const out: Prof[] = [];
  for (let a = from; a >= 0; a -= 15) {
    const t = (a * Math.PI) / 180;
    out.push([cy - r * Math.cos(t), r * Math.sin(t)]);
  }
  out[out.length - 1][1] = 0;
  return out;
}

type Shape = { circle?: [number, number, number]; rect?: [number, number, number, number] };
interface Def {
  body: string;
  before?: Shape[];
  extra?: Shape[];
  detail?: string;
  eye?: [number, number, number];
}

const base: Prof[] = [[92, 33, 1], [86, 33, 1], [83, 28], [80, 24]];

const P: Record<string, Def> = {
  P: { body: lathe([...base, [75, 17], [68, 13], [62, 11], [57, 10, 1], [55, 15, 1], [51, 15, 1], [49, 9], ...ball(35, 13, 135)]) },
  B: {
    body: lathe([...base, [74, 16], [64, 12], [54, 10], [47, 9, 1], [45, 16, 1], [41, 16, 1], [39, 10], [35, 13], [29, 13.5], [23, 11], [18, 7], [15, 0]]),
    extra: [{ circle: [50, 11, 4.5] }],
    detail: 'M56 22L46 32',
  },
  R: {
    body: lathe(
      [...base, [75, 19, 1], [44, 17, 1], [40, 22, 1], [30, 22, 1]],
      [[28, 15], [36, 15], [36, 22], [45, 22], [45, 15], [55, 15], [55, 22], [64, 22], [64, 15], [72, 15]],
    ),
    detail: 'M33 44H67',
  },
  Q: {
    body: lathe(
      [...base, [74, 15], [62, 11], [52, 10], [47, 10, 1], [45, 16, 1], [41, 16, 1], [39, 11], [31, 16], [26, 21, 1]],
      [[22, 10], [30, 20], [36, 7], [43, 18], [50, 5], [57, 18], [64, 7], [70, 20], [78, 10]],
    ),
    extra: ([[22, 10], [36, 7], [50, 5], [64, 7], [78, 10]] as const).map(([x, y]) => ({ circle: [x, y, 3.6] as [number, number, number] })),
  },
  K: {
    before: [{ rect: [46.5, 1, 7, 18] }, { rect: [41, 5, 18, 6] }],
    body: lathe([...base, [74, 15], [62, 11], [52, 10], [47, 10, 1], [45, 16, 1], [41, 16, 1], [39, 11], [33, 15], [28, 18], [23, 17.5], [19, 14], [17, 8], [16, 0]]),
  },
  N: {
    body: 'M17 92H83V86L78 81C81 64 79 45 71 31C67 24 63 20 61 19L61 9L54 15C45 14 35 19 29 30L20 44C17 50 20 56 26 55L34 53C39 52 44 49 47 45C46 57 36 64 31 72L26 81L21 86H17Z',
    detail: 'M65 27C71 41 73 57 71 73',
    eye: [42, 30, 3],
  },
};

// [preenchimento, contorno, detalhe]
const INK = {
  w: ['url(#piece-w)', '#6e5638', '#6e5638'],
  b: ['url(#piece-b)', '#0e0906', '#d9b98a'],
};

// Gradientes usados pelas peças; vão uma vez em cada <svg> que desenha peças.
export const PIECE_DEFS = `<linearGradient id="piece-w" x1="0" x2="1" y1="0" y2="0"><stop offset="0" stop-color="#d8c39b"/><stop offset=".38" stop-color="#fff7e6"/><stop offset="1" stop-color="#bfa173"/></linearGradient>
<linearGradient id="piece-b" x1="0" x2="1" y1="0" y2="0"><stop offset="0" stop-color="#2a1c13"/><stop offset=".38" stop-color="#6e4d36"/><stop offset="1" stop-color="#1c120c"/></linearGradient>`;

function shapeEl(s: Shape, fill: string, stroke: string, sw: number): string {
  if (s.circle) return `<circle cx="${s.circle[0]}" cy="${s.circle[1]}" r="${s.circle[2]}" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/>`;
  if (s.rect) return `<rect x="${s.rect[0]}" y="${s.rect[1]}" width="${s.rect[2]}" height="${s.rect[3]}" rx="1" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/>`;
  return '';
}

const cache = new Map<string, string>();

// Conteúdo SVG (viewBox 0..100) da peça com código FEN ("K", "p"...).
export function pieceSVG(code: string): string {
  const hit = cache.get(code);
  if (hit) return hit;
  const white = code === code.toUpperCase();
  const [fill, stroke, detail] = INK[white ? 'w' : 'b'];
  const p = P[code.toUpperCase()];
  const sw = 2.6;
  let s = '';
  (p.before || []).forEach((x) => (s += shapeEl(x, fill, stroke, sw)));
  s += `<path d="${p.body}" fill="${fill}" stroke="${stroke}" stroke-width="${sw}" stroke-linejoin="round"/>`;
  (p.extra || []).forEach((x) => (s += shapeEl(x, fill, stroke, sw)));
  if (p.detail) s += `<path d="${p.detail}" fill="none" stroke="${detail}" stroke-width="${sw}" stroke-linecap="round" opacity="${white ? 1 : 0.75}"/>`;
  if (p.eye) s += `<circle cx="${p.eye[0]}" cy="${p.eye[1]}" r="${p.eye[2]}" fill="${detail}"/>`;
  cache.set(code, s);
  return s;
}

// Ícone avulso (lista de capturadas, seletor de promoção).
export function pieceIcon(code: string, cls = 'piece-icon'): string {
  return `<svg class="${cls}" viewBox="0 0 100 100" aria-hidden="true"><defs>${PIECE_DEFS}</defs>${pieceSVG(code)}</svg>`;
}
