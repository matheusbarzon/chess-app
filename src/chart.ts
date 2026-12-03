export interface Point {
  x: number;
  y: number;
  label: string;
}

const NS = 'http://www.w3.org/2000/svg';

export function lineChart(points: Point[], opts: { zero?: boolean; height?: number; format?: (y: number) => string } = {}) {
  const W = 600;
  const H = opts.height ?? 180;
  const pad = { l: 40, r: 12, t: 12, b: 20 };
  const fmt = opts.format ?? ((y: number) => String(Math.round(y)));

  const wrap = document.createElement('div');
  wrap.className = 'chart';
  const svg = document.createElementNS(NS, 'svg');
  svg.setAttribute('viewBox', `0 0 ${W} ${H}`);
  wrap.append(svg);
  if (points.length < 2) {
    wrap.innerHTML = '<p class="muted">Dados insuficientes ainda.</p>';
    return wrap;
  }

  const ys = points.map((p) => p.y);
  let lo = Math.min(...ys);
  let hi = Math.max(...ys);
  if (opts.zero) {
    const m = Math.max(Math.abs(lo), Math.abs(hi), 1);
    lo = -m;
    hi = m;
  }
  if (hi === lo) {
    hi += 1;
    lo -= 1;
  }
  const x0 = points[0].x;
  const x1 = points[points.length - 1].x;
  const sx = (x: number) => pad.l + ((x - x0) / (x1 - x0 || 1)) * (W - pad.l - pad.r);
  const sy = (y: number) => pad.t + (1 - (y - lo) / (hi - lo)) * (H - pad.t - pad.b);

  const el = (tag: string, attrs: Record<string, string | number>, parent: Element = svg) => {
    const e = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, String(v));
    parent.append(e);
    return e;
  };

  const ticks = opts.zero ? [lo, 0, hi] : [lo, (lo + hi) / 2, hi];
  for (const t of ticks) {
    el('line', { x1: pad.l, x2: W - pad.r, y1: sy(t), y2: sy(t), class: t === 0 && opts.zero ? 'axis' : 'grid' });
    el('text', { x: pad.l - 6, y: sy(t) + 4, class: 'tick', 'text-anchor': 'end' }).textContent = fmt(t);
  }

  const d = points.map((p, i) => `${i ? 'L' : 'M'}${sx(p.x).toFixed(1)},${sy(p.y).toFixed(1)}`).join('');
  el('path', { d, class: 'line' });

  const cross = el('line', { y1: pad.t, y2: H - pad.b, class: 'cross', visibility: 'hidden' });
  const dot = el('circle', { r: 5, class: 'dot', visibility: 'hidden' });
  const tip = document.createElement('div');
  tip.className = 'tip';
  tip.hidden = true;
  wrap.append(tip);

  const show = (clientX: number) => {
    const r = svg.getBoundingClientRect();
    const vx = ((clientX - r.left) / r.width) * W;
    let best = points[0];
    for (const p of points) if (Math.abs(sx(p.x) - vx) < Math.abs(sx(best.x) - vx)) best = p;
    const px = sx(best.x);
    cross.setAttribute('x1', String(px));
    cross.setAttribute('x2', String(px));
    dot.setAttribute('cx', String(px));
    dot.setAttribute('cy', String(sy(best.y)));
    cross.setAttribute('visibility', 'visible');
    dot.setAttribute('visibility', 'visible');
    tip.hidden = false;
    tip.innerHTML = `${best.label}<b>${fmt(best.y)}</b>`;
    const left = (px / W) * r.width;
    tip.style.left = `${Math.min(Math.max(left, 50), r.width - 50)}px`;
    wrap.dispatchEvent(new CustomEvent('pick', { detail: best }));
  };
  const hide = () => {
    cross.setAttribute('visibility', 'hidden');
    dot.setAttribute('visibility', 'hidden');
    tip.hidden = true;
  };
  svg.addEventListener('pointermove', (e) => show(e.clientX));
  svg.addEventListener('pointerdown', (e) => show(e.clientX));
  svg.addEventListener('pointerleave', hide);
  return wrap;
}
