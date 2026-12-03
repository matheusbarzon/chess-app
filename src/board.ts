import { boardBackground, HL_LAST, HL_SELECTED, MARK } from './boardtheme';
import type { Color, State } from './engine';
import { PIECE_DEFS, pieceIcon, pieceSVG } from './pieces';

const FILES = 'abcdefgh';
const NS = 'http://www.w3.org/2000/svg';

export const sqName = (file: number, rank: number) => FILES[file] + (rank + 1);
const parseSq = (s: string): [number, number] => [FILES.indexOf(s[0]), Number(s[1]) - 1];

export interface BoardSetup {
  state: State;
  orientation: Color;
  movable?: Color; // cor que o usuário pode mexer agora; vazio = só olhar
  last?: string; // UCI do último lance
  arrow?: string; // UCI do lance sugerido
}

interface Press {
  sq: string;
  x: number;
  y: number;
  drag: boolean;
  canDrag: boolean;
}

export class ChessBoard {
  readonly el = document.createElement('div');
  private bgFlipped?: boolean;
  private layer = document.createElementNS(NS, 'svg');
  private dragEl = document.createElement('div');
  private promoEl = document.createElement('div');
  private setup?: BoardSetup;
  private selected?: string;
  private press?: Press;

  constructor(private onMove: (uci: string) => void) {
    this.el.className = 'board';
    this.layer.setAttribute('viewBox', '0 0 800 800');
    this.layer.classList.add('board-layer');
    this.dragEl.className = 'drag-piece';
    this.dragEl.hidden = true;
    this.promoEl.className = 'promo';
    this.promoEl.hidden = true;
    this.el.append(this.layer, this.dragEl, this.promoEl);
    this.el.addEventListener('pointerdown', (e) => this.down(e));
    this.el.addEventListener('pointermove', (e) => this.move(e));
    this.el.addEventListener('pointerup', (e) => this.up(e));
    this.el.addEventListener('pointercancel', () => this.cancelDrag());
    this.el.addEventListener('contextmenu', (e) => e.preventDefault());
  }

  set(setup: BoardSetup) {
    this.setup = setup;
    if (this.selected && !this.mine(this.selected)) this.selected = undefined;
    this.promoEl.hidden = true;
    this.render();
  }

  private get flipped() {
    return this.setup?.orientation === 'black';
  }

  private pieceAt(sq: string): string {
    const [f, r] = parseSq(sq);
    return this.setup!.state.board[r][f];
  }

  private mine(sq: string): boolean {
    const s = this.setup;
    if (!s?.movable || s.state.over || s.state.toMove !== s.movable) return false;
    const p = this.pieceAt(sq);
    return !!p && (p === p.toUpperCase()) === (s.movable === 'white');
  }

  private targets(from: string): string[] {
    return [...new Set(this.setup!.state.legal.filter((m) => m.startsWith(from)).map((m) => m.slice(2, 4)))];
  }

  private xy(sq: string): [number, number] {
    const [f, r] = parseSq(sq);
    return this.flipped ? [(7 - f) * 100, r * 100] : [f * 100, (7 - r) * 100];
  }

  private squareAt(e: PointerEvent): string | undefined {
    const rect = this.el.getBoundingClientRect();
    const col = Math.floor(((e.clientX - rect.left) / rect.width) * 8);
    const row = Math.floor(((e.clientY - rect.top) / rect.height) * 8);
    if (col < 0 || col > 7 || row < 0 || row > 7) return undefined;
    return this.flipped ? sqName(7 - col, row) : sqName(col, 7 - row);
  }

  private render() {
    const s = this.setup;
    if (!s) return;
    this.el.classList.toggle('interactive', !!s.movable);
    if (this.bgFlipped !== this.flipped) {
      this.el.querySelector('.board-bg')?.remove();
      this.el.prepend(boardBackground(this.flipped));
      this.bgFlipped = this.flipped;
    }
    const tint = (sq: string, color: string) => {
      const [x, y] = this.xy(sq);
      return `<rect x="${x}" y="${y}" width="100" height="100" fill="${color}"/>`;
    };
    let hl = '';
    if (s.last) hl += tint(s.last.slice(0, 2), HL_LAST) + tint(s.last.slice(2, 4), HL_LAST);
    if (this.selected) hl += tint(this.selected, HL_SELECTED);
    if (s.state.inCheck) {
      const k = s.state.toMove === 'white' ? 'K' : 'k';
      for (let r = 0; r < 8; r++)
        for (let f = 0; f < 8; f++)
          if (s.state.board[r][f] === k) {
            const [x, y] = this.xy(sqName(f, r));
            hl += `<rect x="${x}" y="${y}" width="100" height="100" fill="url(#check)"/>`;
          }
    }
    let marks = '';
    if (this.selected) {
      for (const t of this.targets(this.selected)) {
        const [x, y] = this.xy(t);
        marks += this.pieceAt(t)
          ? `<circle cx="${x + 50}" cy="${y + 50}" r="44" fill="none" stroke="${MARK}" stroke-width="8"/>`
          : `<circle cx="${x + 50}" cy="${y + 50}" r="15" fill="${MARK}"/>`;
      }
    }
    let pcs = '';
    const hidden = this.press?.drag ? this.press.sq : undefined;
    for (let r = 0; r < 8; r++) {
      for (let f = 0; f < 8; f++) {
        const p = s.state.board[r][f];
        const sq = sqName(f, r);
        if (!p || sq === hidden) continue;
        const [x, y] = this.xy(sq);
        pcs += `<svg x="${x + 5}" y="${y + 4}" width="90" height="90" viewBox="0 0 100 100" overflow="visible">${pieceSVG(p)}</svg>`;
      }
    }
    this.layer.innerHTML = `<defs>${PIECE_DEFS}
      <radialGradient id="check"><stop offset="0" stop-color="#ff3b2f" stop-opacity=".9"/><stop offset=".5" stop-color="#e0302a" stop-opacity=".55"/><stop offset="1" stop-color="#a01010" stop-opacity="0"/></radialGradient>
      <marker id="arrow-head" viewBox="0 0 10 10" refX="5" refY="5" markerWidth="3" markerHeight="3" orient="auto-start-reverse"><path d="M0 0L10 5L0 10Z" fill="rgba(50,160,90,.85)"/></marker>
    </defs>${hl}${marks}${pcs}${this.arrow()}`;
  }

  private arrow(): string {
    const a = this.setup?.arrow;
    if (!a) return '';
    const [x1, y1] = this.xy(a.slice(0, 2));
    const [x2, y2] = this.xy(a.slice(2, 4));
    const dx = x2 - x1;
    const dy = y2 - y1;
    const len = Math.hypot(dx, dy) || 1;
    const k = (len - 30) / len; // para a ponta não cobrir a peça inteira
    return `<line x1="${x1 + 50}" y1="${y1 + 50}" x2="${x1 + 50 + dx * k}" y2="${y1 + 50 + dy * k}"
      stroke="rgba(50,160,90,.85)" stroke-width="18" stroke-linecap="round" marker-end="url(#arrow-head)"/>`;
  }

  private down(e: PointerEvent) {
    if (!this.setup?.movable || !this.promoEl.hidden || e.button > 0) return;
    const sq = this.squareAt(e);
    if (!sq) return;
    this.press = { sq, x: e.clientX, y: e.clientY, drag: false, canDrag: this.mine(sq) };
    this.el.setPointerCapture(e.pointerId);
  }

  private move(e: PointerEvent) {
    const p = this.press;
    if (!p?.canDrag) return;
    if (!p.drag && Math.hypot(e.clientX - p.x, e.clientY - p.y) < 6) return;
    if (!p.drag) {
      p.drag = true;
      this.selected = p.sq;
      this.dragEl.innerHTML = pieceIcon(this.pieceAt(p.sq), '');
      this.dragEl.hidden = false;
      this.render();
    }
    const rect = this.el.getBoundingClientRect();
    this.dragEl.style.left = `${e.clientX - rect.left}px`;
    this.dragEl.style.top = `${e.clientY - rect.top}px`;
  }

  private up(e: PointerEvent) {
    const p = this.press;
    if (!p) return;
    this.press = undefined;
    const sq = this.squareAt(e);
    if (p.drag) {
      this.dragEl.hidden = true;
      if (sq && this.targets(p.sq).includes(sq)) return this.tryMove(p.sq, sq);
      return this.render();
    }
    if (sq !== p.sq) return;
    if (this.selected && this.targets(this.selected).includes(sq)) return this.tryMove(this.selected, sq);
    this.selected = this.mine(sq) && this.selected !== sq ? sq : undefined;
    this.render();
  }

  private cancelDrag() {
    this.press = undefined;
    this.dragEl.hidden = true;
    this.render();
  }

  private tryMove(from: string, to: string) {
    const legal = this.setup!.state.legal;
    if (legal.includes(from + to + 'q')) return this.askPromotion(from, to);
    this.selected = undefined;
    this.render();
    this.onMove(from + to);
  }

  private askPromotion(from: string, to: string) {
    const white = this.setup!.state.toMove === 'white';
    const [x, y] = this.xy(to);
    const down = y === 0;
    this.promoEl.innerHTML = ['q', 'r', 'b', 'n']
      .map((p, i) => {
        const top = down ? i * 12.5 : 87.5 - i * 12.5;
        return `<button data-p="${p}" style="left:${x / 8}%;top:${top}%" aria-label="${{ q: 'Dama', r: 'Torre', b: 'Bispo', n: 'Cavalo' }[p]}">
          ${pieceIcon(white ? p.toUpperCase() : p, '')}</button>`;
      })
      .join('');
    this.promoEl.classList.toggle('white', white);
    this.promoEl.hidden = false;
    this.promoEl.onclick = (e) => {
      const b = (e.target as HTMLElement).closest<HTMLElement>('[data-p]');
      this.promoEl.hidden = true;
      this.selected = undefined;
      this.render();
      if (b) this.onMove(from + to + b.dataset.p);
    };
  }
}

// Peças capturadas e diferença de material, a partir do tabuleiro.
const START: Record<string, number> = { p: 8, n: 2, b: 2, r: 2, q: 1 };
const VALUE: Record<string, number> = { p: 1, n: 3, b: 3, r: 5, q: 9 };

export function captured(state: State): Record<Color, { pieces: string[]; diff: number }> {
  const count: Record<string, number> = {};
  for (const row of state.board) for (const p of row) if (p) count[p] = (count[p] ?? 0) + 1;
  let wMat = 0;
  let bMat = 0;
  const out = { white: { pieces: [] as string[], diff: 0 }, black: { pieces: [] as string[], diff: 0 } };
  for (const t of ['q', 'r', 'b', 'n', 'p']) {
    const w = count[t.toUpperCase()] ?? 0;
    const b = count[t] ?? 0;
    wMat += w * VALUE[t];
    bMat += b * VALUE[t];
    // As brancas capturaram peças pretas que faltam.
    for (let i = 0; i < Math.max(0, START[t] - b); i++) out.white.pieces.push(t);
    for (let i = 0; i < Math.max(0, START[t] - w); i++) out.black.pieces.push(t.toUpperCase());
  }
  out.white.diff = wMat - bMat;
  out.black.diff = bMat - wMat;
  return out;
}
