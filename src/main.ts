import './style.css';
import { analyze, LABELS } from './analysis';
import { captured, ChessBoard } from './board';
import { lineChart } from './chart';
import { engine, sanPT, type Color, type State } from './engine';
import { fromPGN, toPGN } from './pgn';
import { pieceIcon } from './pieces';
import { LEVELS, levelFor, levelRating, updateRating } from './rating';
import { newId, store, type Game, type Reason } from './store';

const app = document.getElementById('app')!;
let screen = 0;

const COLOR_PT: Record<Color, string> = { white: 'Brancas', black: 'Pretas' };
const other = (c: Color): Color => (c === 'white' ? 'black' : 'white');

const REASON_PT: Record<Reason, string> = {
  checkmate: 'xeque-mate',
  stalemate: 'afogamento',
  repetition: 'três repetições',
  fifty: 'regra dos 50 lances',
  material: 'material insuficiente',
  resign: 'abandono',
  agreement: 'acordo',
};

const BOT_DELAY_MS = 600;
const CHART_CAP = 10; // peões
const DRAW_NODES = 60_000;

function h(html: string): HTMLElement {
  const t = document.createElement('template');
  t.innerHTML = html.trim();
  return t.content.firstElementChild as HTMLElement;
}

function fmtEval(cp: number, mate: number): string {
  if (mate) return `${mate > 0 ? '+' : '−'}M${Math.abs(mate)}`;
  if (Math.abs(cp) >= 10_000) return cp > 0 ? 'vitória' : 'derrota';
  const v = cp / 100;
  return (v > 0 ? '+' : v < 0 ? '−' : '') + Math.abs(v).toFixed(1);
}

function players(g: Game): Record<Color, string> {
  if (g.imported) return { white: g.imported.white, black: g.imported.black };
  const bot = `Bot ${g.level}`;
  return g.human === 'white' ? { white: 'Você', black: bot } : { white: bot, black: 'Você' };
}

function resultText(g: Game): string {
  const r = g.result;
  if (!r) return g.moves.length ? 'Em andamento' : 'Nova';
  const why = REASON_PT[r.reason];
  if (r.winner === 'draw') return `Empate (${why})`;
  if (g.imported) return `${COLOR_PT[r.winner]} vencem (${why})`;
  return `${r.winner === g.human ? 'Vitória' : 'Derrota'} (${why})`;
}

function download(name: string, text: string, type = 'application/json') {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([text], { type }));
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}

async function finish(g: Game, winner: Color | 'draw', reason: Reason) {
  if (g.result) return;
  g.result = { winner, reason };
  if (g.rated) {
    const p = await store.profile();
    const score = winner === 'draw' ? 0.5 : winner === g.human ? 1 : 0;
    const after = updateRating(p.rating, g.level, score);
    g.rating = { before: p.rating, after };
    await store.saveProfile({ rating: after, games: p.games + 1 });
  }
  await store.saveGame(g);
}

function moveListHTML(san: string[], current: number, whiteFirst = true): string {
  let out = '';
  const offset = whiteFirst ? 0 : 1;
  for (let i = -offset; i < san.length; i += 2) {
    const cell = (k: number) =>
      k < 0 || k >= san.length ? '<span></span>' : `<button data-ply="${k + 1}" class="${k + 1 === current ? 'cur' : ''}">${sanPT(san[k])}</button>`;
    out += `<li><span class="no">${Math.floor((i + offset) / 2) + 1}.</span>${cell(i)}${cell(i + 1)}</li>`;
  }
  return out;
}

function capturedHTML(st: State, c: Color): string {
  const cap = captured(st)[c];
  return `<span class="captured">${cap.pieces.map((p) => pieceIcon(p)).join('')}${cap.diff > 0 ? `<small>+${cap.diff}</small>` : ''}</span>`;
}

async function allPGN(): Promise<string> {
  const games = (await store.games()).filter((g) => g.moves.length);
  const parts: string[] = [];
  for (const g of games.reverse()) parts.push(toPGN(g, (await engine.state(g)).san));
  return parts.join('\n');
}

async function home() {
  const [profile, games] = await Promise.all([store.profile(), store.games()]);
  const level = levelFor(profile.rating);
  const open = games.filter((g) => !g.result);
  const done = games.filter((g) => g.result);

  const row = (g: Game) => {
    const p = players(g);
    return `
    <a class="game-row" href="#/${g.result ? 'review' : 'game'}/${g.id}">
      <span class="side">${pieceIcon(g.human === 'white' ? 'K' : 'k')}</span>
      <span class="grow">${resultText(g)}<small>${g.imported ? `${p.white} × ${p.black}` : `${COLOR_PT[g.human]} · nível ${g.level}${g.rated ? '' : ' · livre'}`} · ${Math.ceil(g.moves.length / 2)} lances</small></span>
      ${g.analysis ? `<span class="acc">${g.analysis.accuracy}%</span>` : g.result ? '<span class="muted">analisar ›</span>' : '<span>›</span>'}
    </a>`;
  };

  app.replaceChildren(
    h(`<main class="home">
      <header class="top">
        <h1>Xadrez</h1>
        <a class="rating" href="#/stats"><b>${profile.rating}</b><small>nível ${level} · evolução ›</small></a>
      </header>

      <section class="card">
        <h2>Nova partida</h2>
        <form id="new" class="new-game">
          <label>Cor
            <select name="color">
              <option value="random">Sorteio</option><option value="white">Brancas</option><option value="black">Pretas</option>
            </select>
          </label>
          <label>Adversário
            <select name="level">
              <option value="rated">Nível ${level} (vale rating)</option>
              ${Array.from({ length: LEVELS }, (_, i) => `<option value="${i + 1}">Nível ${i + 1} · livre</option>`).join('')}
            </select>
          </label>
          <button class="primary">Jogar</button>
          <p class="muted small">Partidas livres não mexem no rating e deixam desfazer lances.</p>
        </form>
      </section>

      ${open.length ? `<section><h2>Em andamento</h2>${open.map(row).join('')}</section>` : ''}
      ${done.length ? `<section><h2>Terminadas</h2>${done.map(row).join('')}</section>` : ''}

      <section class="card backup">
        <h2>Backup</h2>
        <p class="muted">As partidas ficam só neste aparelho. Exporte de vez em quando.</p>
        <div class="row wrap">
          <button id="export">Exportar backup</button>
          <label class="button">Importar backup<input id="import" type="file" accept="application/json,.json" hidden></label>
          <button id="export-pgn">Exportar PGN</button>
          <label class="button">Importar PGN<input id="import-pgn" type="file" accept=".pgn,text/plain" hidden></label>
        </div>
      </section>

      <p class="credits">Engine própria em Go, compilada para WebAssembly (MIT) · <a href="licenses.txt" target="_blank">licenças</a></p>
    </main>`),
  );

  app.querySelector<HTMLFormElement>('#new')!.onsubmit = async (e) => {
    e.preventDefault();
    const f = new FormData(e.target as HTMLFormElement);
    let human = f.get('color') as Color | 'random';
    if (human === 'random') human = Math.random() < 0.5 ? 'white' : 'black';
    const choice = f.get('level') as string;
    const g: Game = {
      id: newId(),
      human,
      level: choice === 'rated' ? level : Number(choice),
      rated: choice === 'rated',
      moves: [],
      createdAt: Date.now(),
      updatedAt: Date.now(),
    };
    await store.saveGame(g);
    location.hash = `#/game/${g.id}`;
  };
  const today = () => new Date().toISOString().slice(0, 10);
  app.querySelector<HTMLButtonElement>('#export')!.onclick = async () => {
    download(`xadrez-backup-${today()}.json`, await store.exportAll());
  };
  app.querySelector<HTMLButtonElement>('#export-pgn')!.onclick = async () => {
    download(`xadrez-partidas-${today()}.pgn`, await allPGN(), 'application/x-chess-pgn');
  };
  app.querySelector<HTMLInputElement>('#import')!.onchange = async (e) => {
    const file = (e.target as HTMLInputElement).files?.[0];
    if (!file) return;
    try {
      const n = await store.importAll(await file.text());
      alert(`${n} partidas importadas.`);
      route();
    } catch (err) {
      alert((err as Error).message);
    }
  };
  app.querySelector<HTMLInputElement>('#import-pgn')!.onchange = async (e) => {
    const file = (e.target as HTMLInputElement).files?.[0];
    if (!file) return;
    const { games: imported, errors } = await fromPGN(await file.text(), level);
    for (const g of imported) await store.putGame(g);
    alert(`${imported.length} partidas importadas.${errors.length ? `\n\nCom erro:\n${errors.slice(0, 5).join('\n')}` : ''}`);
    route();
  };
}

async function gameScreen(id: string) {
  const my = screen;
  const g = await store.game(id);
  if (!g) return void (location.hash = '#/');
  let state = await engine.state(g);
  let busy = false;
  let view: number | undefined; // lance sendo visto; vazio = posição atual
  let viewState: State | undefined;
  let orientation: Color = g.human;
  const names = players(g);
  const whiteFirst = (g.fen?.split(' ')[1] ?? 'w') === 'w';

  const root = h(`<main class="game">
    <header class="top">
      <a href="#/" class="back">‹</a>
      <h1>Nível ${g.level}<small>${g.rated ? 'vale rating' : 'livre'}</small></h1>
      <button class="link" id="flip" aria-label="Virar tabuleiro">⇅</button>
    </header>
    <div class="player" data-side="top"></div>
    <div id="board"></div>
    <div class="player" data-side="bottom"></div>
    <div class="hint"></div>
    <div class="actions">
      <button data-nav="prev" aria-label="Lance anterior">‹</button>
      <button data-nav="next" aria-label="Próximo lance">›</button>
      <span class="grow"></span>
      ${g.rated ? '' : '<button id="undo">Desfazer</button>'}
      <button id="draw">Empate</button>
      <button id="resign">Abandonar</button>
    </div>
    <div class="result" hidden></div>
    <ol class="moves"></ol>
  </main>`);
  app.replaceChildren(root);

  const hint = root.querySelector<HTMLElement>('.hint')!;
  const flash = (msg: string) => {
    hint.innerHTML = `<span class="error">${msg}</span>`;
    setTimeout(() => my === screen && render(), 2000);
  };

  const board = new ChessBoard(async (uci) => {
    if (busy || view !== undefined) return;
    try {
      busy = true;
      state = await engine.play(g, uci);
    } catch (e) {
      busy = false;
      flash((e as Error).message);
      return render();
    }
    busy = false;
    g.moves = state.moves;
    await store.saveGame(g);
    render();
    await afterMove();
  });
  root.querySelector('#board')!.replaceWith(board.el);

  const render = () => {
    if (my !== screen) return;
    const shown = view !== undefined && viewState ? viewState : state;
    const live = view === undefined;
    board.set({
      state: shown,
      orientation,
      movable: live && !g.result ? g.human : undefined,
      last: shown.moves[shown.moves.length - 1],
    });
    const bar = (c: Color) => {
      const turn = live && !state.over && !g.result && state.toMove === c ? ' turn' : '';
      return `<div class="player-inner${turn}">${pieceIcon(c === 'white' ? 'K' : 'k')}<b>${names[c]}</b>${capturedHTML(shown, c)}</div>`;
    };
    root.querySelector('[data-side="top"]')!.innerHTML = bar(other(orientation));
    root.querySelector('[data-side="bottom"]')!.innerHTML = bar(orientation);

    if (!live) hint.innerHTML = `Vendo o lance ${Math.ceil(view! / 2)}. <button class="link" id="live">Voltar à posição atual</button>`;
    else if (g.result) hint.textContent = '';
    else if (state.toMove !== g.human) hint.textContent = 'Adversário pensando…';
    else hint.innerHTML = state.inCheck ? '<b>Xeque!</b> Sua vez.' : 'Sua vez.';
    hint.querySelector('#live')?.addEventListener('click', () => show(undefined));

    const list = root.querySelector<HTMLElement>('.moves')!;
    list.innerHTML = moveListHTML(state.san, view ?? state.ply, whiteFirst);
    if (live) list.scrollTop = list.scrollHeight;

    const playing = !g.result;
    root.querySelector<HTMLButtonElement>('#resign')!.hidden = !playing;
    root.querySelector<HTMLButtonElement>('#draw')!.hidden = !playing;
    const undo = root.querySelector<HTMLButtonElement>('#undo');
    if (undo) {
      undo.hidden = !playing;
      undo.disabled = busy || !g.moves.some((_, i) => (i % 2 === 0) === (whiteFirst === (g.human === 'white')));
    }
    const res = root.querySelector<HTMLElement>('.result')!;
    if (g.result) {
      const delta = g.rating ? g.rating.after - g.rating.before : 0;
      res.hidden = false;
      res.innerHTML = `<b>${resultText(g)}</b>
        ${g.rating ? `<span>Rating ${g.rating.before} → <b>${g.rating.after}</b> (${delta >= 0 ? '+' : ''}${delta})</span>` : '<span class="muted">Partida livre, sem rating.</span>'}
        <a class="button primary" href="#/review/${g.id}">Analisar partida</a>`;
    }
  };

  const show = async (ply: number | undefined) => {
    if (ply !== undefined && (ply < 0 || ply >= state.ply)) ply = undefined;
    view = ply;
    viewState = ply === undefined ? undefined : await engine.state({ fen: g.fen, moves: g.moves.slice(0, ply) });
    render();
  };

  const afterMove = async () => {
    if (state.over) {
      await finish(g, state.winner!, state.reason!);
      return render();
    }
    if (state.toMove !== g.human && !g.result) {
      busy = true;
      render();
      try {
        const start = Date.now();
        const r = await engine.bestMove(g, g.level);
        await new Promise((ok) => setTimeout(ok, BOT_DELAY_MS + Math.random() * 400 - (Date.now() - start)));
        if (my !== screen || g.result) return;
        state = r.state;
        g.moves = state.moves;
        await store.saveGame(g);
      } finally {
        busy = false;
      }
      render();
      if (state.over) await afterMove();
    }
  };

  root.querySelector('.moves')!.addEventListener('click', (e) => {
    const b = (e.target as HTMLElement).closest<HTMLElement>('[data-ply]');
    if (b) show(Number(b.dataset.ply));
  });
  root.querySelector('.actions')!.addEventListener('click', (e) => {
    const nav = (e.target as HTMLElement).closest<HTMLElement>('[data-nav]')?.dataset.nav;
    const cur = view ?? state.ply;
    if (nav === 'prev') show(Math.max(0, cur - 1));
    if (nav === 'next') show(cur + 1);
  });
  root.querySelector<HTMLButtonElement>('#flip')!.onclick = () => {
    orientation = other(orientation);
    render();
  };
  root.querySelector<HTMLButtonElement>('#undo')?.addEventListener('click', async () => {
    if (busy) return;
    // Volta até antes do último lance seu.
    const myParity = whiteFirst === (g.human === 'white') ? 0 : 1;
    let n = g.moves.length - 1;
    while (n >= 0 && n % 2 !== myParity) n--;
    if (n < 0) return;
    g.moves = g.moves.slice(0, n);
    state = await engine.state(g);
    view = undefined;
    await store.saveGame(g);
    render();
  });
  root.querySelector<HTMLButtonElement>('#resign')!.onclick = async () => {
    if (!confirm('Abandonar esta partida?')) return;
    await finish(g, other(g.human), 'resign');
    render();
  };
  root.querySelector<HTMLButtonElement>('#draw')!.onclick = async () => {
    if (busy || g.result) return;
    busy = true;
    let e;
    try {
      e = await engine.evaluate(g, DRAW_NODES);
    } finally {
      busy = false;
    }
    if (my !== screen || g.result) return;
    // O bot aceita se estiver pior, ou se a posição estiver parada e igual depois do lance 30.
    const botScore = state.toMove === g.human ? -e.score : e.score;
    const accept = botScore <= -150 || (Math.abs(botScore) <= 30 && state.ply >= 60);
    if (!accept) return flash('O adversário recusou o empate.');
    await finish(g, 'draw', 'agreement');
    render();
  };

  render();
  if (!g.result) await afterMove();
}

async function reviewScreen(id: string) {
  const my = screen;
  const g = await store.game(id);
  if (!g) return void (location.hash = '#/');
  const full = await engine.state(g);
  const san = full.san;
  const you = g.imported ? COLOR_PT[g.human] : 'Você';

  const root = h(`<main class="review">
    <header class="top">
      <a href="#/" class="back">‹</a>
      <h1>Análise</h1>
      <button class="link" id="pgn">PGN</button>
    </header>
    <p class="summary">${resultText(g)}${g.imported ? '' : ` contra o nível ${g.level}`}</p>
    <div class="body"></div>
  </main>`);
  app.replaceChildren(root);
  root.querySelector<HTMLButtonElement>('#pgn')!.onclick = () => download(`xadrez-${g.id}.pgn`, toPGN(g, san), 'application/x-chess-pgn');
  const body = root.querySelector<HTMLElement>('.body')!;

  if (!g.analysis) {
    body.innerHTML = `<div class="card progress"><p>Analisando cada lance…</p><progress max="1" value="0"></progress></div>`;
    const bar = body.querySelector('progress')!;
    g.analysis = await analyze(g, san, (done, total) => {
      bar.max = total;
      bar.value = done;
    });
    await store.saveGame(g);
    if (my !== screen) return;
  }
  const a = g.analysis;
  const sign = g.human === 'white' ? 1 : -1;
  const whiteFirst = (g.fen?.split(' ')[1] ?? 'w') === 'w';

  body.innerHTML = `
    <div class="stats-row">
      <div class="stat"><b>${a.accuracy}%</b><small>precisão</small></div>
      <div class="stat blunder"><b>${a.counts.blunder}</b><small>blunders</small></div>
      <div class="stat mistake"><b>${a.counts.mistake}</b><small>erros</small></div>
      <div class="stat inaccuracy"><b>${a.counts.inaccuracy}</b><small>imprecisões</small></div>
    </div>
    <h2>Vantagem ao longo da partida <small class="muted">(acima de 0 = ${g.imported ? COLOR_PT[g.human].toLowerCase() : 'você'} melhor, em peões)</small></h2>
    <div id="chart"></div>
    <div class="review-pane">
      <div id="board"></div>
      <div class="nav">
        <button data-nav="first">«</button><button data-nav="prev">‹</button>
        <span class="ply"></span>
        <button data-nav="next">›</button><button data-nav="last">»</button>
      </div>
      <div class="explain card"></div>
    </div>
    <h2>Lances ${g.imported ? `das ${COLOR_PT[g.human].toLowerCase()}` : 'seus'}</h2>
    <div class="reviews"></div>`;

  const chart = lineChart(
    a.scores.map((s, i) => {
      const mate = sign * a.mates[i];
      const y = mate ? Math.sign(mate) * CHART_CAP : Math.max(-CHART_CAP, Math.min(CHART_CAP, (sign * s) / 100));
      const no = Math.floor((i - 1 + (whiteFirst ? 0 : 1)) / 2) + 1;
      const dots = (i - 1 + (whiteFirst ? 0 : 1)) % 2 ? '…' : '.';
      return { x: i, y, label: i ? `${no}${dots} ${sanPT(san[i - 1])}` : 'Início' };
    }),
    { zero: true, format: (y) => (Math.abs(y) >= CHART_CAP ? (y > 0 ? '+M' : '−M') : fmtEval(y * 100, 0)) },
  );
  body.querySelector('#chart')!.replaceWith(chart);

  const board = new ChessBoard(() => {});
  board.el.classList.add('static');
  body.querySelector('#board')!.replaceWith(board.el);

  let ply = 0;
  let focus: (typeof a.reviews)[number] | undefined;

  const show = async (p: number, review?: (typeof a.reviews)[number]) => {
    ply = Math.max(0, Math.min(g.moves.length, p));
    focus = review;
    const st: State = await engine.state({ fen: g.fen, moves: g.moves.slice(0, ply) });
    if (my !== screen) return;
    const differs = review && review.best && review.best !== review.move;
    board.set({
      state: st,
      orientation: g.human,
      last: review ? review.move : g.moves[ply - 1],
      arrow: review ? (differs ? review.best : undefined) : a.best[ply],
    });
    body.querySelector('.ply')!.textContent = review ? `antes do lance ${Math.floor(review.ply / 2) + 1}` : `${ply}/${g.moves.length}`;
    const ex = body.querySelector<HTMLElement>('.explain')!;
    if (review) {
      ex.innerHTML = `<span class="badge ${review.class}">${LABELS[review.class]}</span>
        ${you} ${g.imported ? 'jogaram' : 'jogou'} <b>${sanPT(review.san)}</b>${differs ? `; a engine preferia <b class="best-text">${sanPT(review.bestSan ?? review.best!)}</b>` : ''}.
        Chance de vitória ${Math.round(review.winBefore)}% → ${Math.round(review.winAfter)}%${review.missedMate ? ' — <b>havia mate forçado</b>' : ''}.
        <small class="muted">Amarelo = lance jogado, seta = lance da engine.</small>`;
    } else {
      ex.innerHTML = `Avaliação: <b>${fmtEval(sign * a.scores[ply], sign * a.mates[ply])}</b>
        <small class="muted">${a.best[ply] ? 'A seta mostra o melhor lance aqui. ' : ''}Toque num lance abaixo para ver o comentário.</small>`;
    }
    body.querySelectorAll('.review-row').forEach((r) => r.classList.toggle('sel', !!review && Number((r as HTMLElement).dataset.ply) === review.ply));
  };

  const list = body.querySelector('.reviews')!;
  for (const r of a.reviews) {
    const row = h(`<button class="review-row" data-ply="${r.ply}">
      <span class="num">${Math.floor(r.ply / 2) + 1}.</span>
      <b>${sanPT(r.san)}</b>
      <span class="badge ${r.class}">${LABELS[r.class]}</span>
      <span class="grow"></span>
      <small>${r.class === 'best' || r.best === r.move ? '' : `melhor: ${sanPT(r.bestSan ?? '?')}`}</small>
    </button>`);
    row.onclick = () => show(r.ply, r);
    list.append(row);
  }
  chart.addEventListener('pick', (e) => show((e as CustomEvent).detail.x));
  body.querySelector('.nav')!.addEventListener('click', (e) => {
    const nav = (e.target as HTMLElement).dataset.nav;
    const base = focus ? focus.ply : ply;
    if (nav === 'first') show(0);
    if (nav === 'prev') show(base - 1);
    if (nav === 'next') show(focus ? base + 1 : ply + 1);
    if (nav === 'last') show(g.moves.length);
  });

  const worst = [...a.reviews].sort((x, y) => y.loss - x.loss)[0];
  if (worst && worst.class !== 'best' && worst.class !== 'good') show(worst.ply, worst);
  else show(g.moves.length);
}

async function statsScreen() {
  const [profile, games] = await Promise.all([store.profile(), store.games()]);
  const done = games.filter((g) => g.result && !g.imported).sort((a, b) => a.updatedAt - b.updatedAt);
  const rated = done.filter((g) => g.rating);
  const fmtDate = (t: number) => new Date(t).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' });

  const root = h(`<main class="stats">
    <header class="top"><a href="#/" class="back">‹</a><h1>Evolução</h1></header>
    <div class="stats-row">
      <div class="stat"><b>${profile.rating}</b><small>rating</small></div>
      <div class="stat"><b>${levelFor(profile.rating)}</b><small>nível atual</small></div>
      <div class="stat"><b>${profile.games}</b><small>com rating</small></div>
    </div>
    <h2>Rating</h2>
    <div id="rating"></div>
    <h2>Precisão por partida <small class="muted">(só partidas analisadas)</small></h2>
    <div id="acc"></div>
    <h2>Partidas</h2>
    <div class="table-wrap"><table>
      <thead><tr><th>Data</th><th>Cor</th><th>Nível</th><th>Resultado</th><th>Precisão</th><th>Blunders</th><th>Rating</th></tr></thead>
      <tbody>${[...done].reverse().map((g) => `<tr data-id="${g.id}">
        <td>${fmtDate(g.updatedAt)}</td><td>${COLOR_PT[g.human]}</td><td>${g.level}${g.rated ? '' : ' (livre)'}</td><td>${resultText(g)}</td>
        <td>${g.analysis ? g.analysis.accuracy + '%' : '–'}</td><td>${g.analysis ? g.analysis.counts.blunder : '–'}</td><td>${g.rating ? g.rating.after : '–'}</td></tr>`).join('')}</tbody>
    </table></div>
    <p class="muted small">Cada nível vale um rating fixo (nível 1 = ${levelRating(1)}, +150 por nível). Seu rating sobe ou desce depois de cada partida que vale rating e escolhe o nível da próxima.</p>
  </main>`);
  app.replaceChildren(root);
  root.querySelector('tbody')!.addEventListener('click', (e) => {
    const id = (e.target as HTMLElement).closest<HTMLElement>('[data-id]')?.dataset.id;
    if (id) location.hash = `#/review/${id}`;
  });

  const ratingPts = [{ x: 0, y: rated[0]?.rating!.before ?? profile.rating, label: 'Início' }].concat(
    rated.map((g, i) => ({ x: i + 1, y: g.rating!.after, label: `${fmtDate(g.updatedAt)} · ${resultText(g)}` })),
  );
  root.querySelector('#rating')!.replaceWith(lineChart(ratingPts));
  const analyzed = done.filter((g) => g.analysis);
  root.querySelector('#acc')!.replaceWith(
    lineChart(
      analyzed.map((g, i) => ({ x: i, y: g.analysis!.accuracy, label: `${fmtDate(g.updatedAt)} · ${g.analysis!.counts.blunder} blunders` })),
      { format: (y) => `${Math.round(y)}%` },
    ),
  );
}

function route() {
  screen++;
  const [, view, id] = location.hash.split('/');
  window.scrollTo(0, 0);
  if (view === 'game' && id) gameScreen(id);
  else if (view === 'review' && id) reviewScreen(id);
  else if (view === 'stats') statsScreen();
  else home();
}

window.addEventListener('hashchange', route);
route();

if ('serviceWorker' in navigator && import.meta.env.PROD) navigator.serviceWorker.register('sw.js');
