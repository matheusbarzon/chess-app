import { engine, type Color } from './engine';
import { newId, type Game, type Reason } from './store';

const START_FEN = 'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1';

function pgnDate(t: number): string {
  const d = new Date(t);
  return `${d.getFullYear()}.${String(d.getMonth() + 1).padStart(2, '0')}.${String(d.getDate()).padStart(2, '0')}`;
}

export function resultCode(g: Game): string {
  const w = g.result?.winner;
  return w === 'white' ? '1-0' : w === 'black' ? '0-1' : w === 'draw' ? '1/2-1/2' : '*';
}

const REASON_EN: Record<Reason, string> = {
  checkmate: 'checkmate',
  stalemate: 'stalemate',
  repetition: 'threefold repetition',
  fifty: 'fifty-move rule',
  material: 'insufficient material',
  resign: 'resignation',
  agreement: 'agreement',
};

// PGN padrão (SAN em inglês, como pede o formato).
export function toPGN(g: Game, san: string[]): string {
  const bot = `Bot nível ${g.level}`;
  const tags: [string, string][] = [
    ['Event', g.imported?.event ?? (g.rated ? 'Partida com rating' : 'Partida livre')],
    ['Site', 'chess-app'],
    ['Date', g.imported?.date ?? pgnDate(g.createdAt)],
    ['White', g.imported?.white ?? (g.human === 'white' ? 'Eu' : bot)],
    ['Black', g.imported?.black ?? (g.human === 'black' ? 'Eu' : bot)],
    ['Result', resultCode(g)],
  ];
  if (g.fen && g.fen !== START_FEN) tags.push(['SetUp', '1'], ['FEN', g.fen]);
  if (g.result) tags.push(['Termination', REASON_EN[g.result.reason]]);
  const blackFirst = g.fen?.split(' ')[1] === 'b';
  const startNo = Number(g.fen?.split(' ')[5] ?? 1) || 1;
  const parts: string[] = [];
  san.forEach((m, i) => {
    const ply = i + (blackFirst ? 1 : 0);
    const no = startNo + Math.floor(ply / 2);
    if (ply % 2 === 0) parts.push(`${no}.`);
    else if (i === 0) parts.push(`${no}...`);
    parts.push(m);
  });
  parts.push(resultCode(g));
  // Quebra o texto dos lances em linhas de até 80 caracteres.
  const lines: string[] = [];
  let line = '';
  for (const p of parts) {
    if (line && line.length + p.length + 1 > 80) {
      lines.push(line);
      line = p;
    } else line = line ? `${line} ${p}` : p;
  }
  lines.push(line);
  return tags.map(([k, v]) => `[${k} "${v.replace(/"/g, "'")}"]`).join('\n') + '\n\n' + lines.join('\n') + '\n';
}

interface RawGame {
  tags: Record<string, string>;
  san: string[];
  result: string;
}

function parse(text: string): RawGame[] {
  const out: RawGame[] = [];
  let cur: RawGame | undefined;
  let body = '';
  const flush = () => {
    if (!cur) return;
    let s = body.replace(/\{[^}]*\}/g, ' ').replace(/;[^\n]*/g, ' ');
    // Remove variações (podem ser aninhadas).
    let prev;
    do {
      prev = s;
      s = s.replace(/\([^()]*\)/g, ' ');
    } while (s !== prev);
    s = s.replace(/\$\d+/g, ' ').replace(/\d+\.(\.\.)?/g, ' ');
    for (const tok of s.split(/\s+/).filter(Boolean)) {
      if (/^(1-0|0-1|1\/2-1\/2|\*)$/.test(tok)) cur.result = tok;
      else cur.san.push(tok);
    }
    out.push(cur);
    cur = undefined;
    body = '';
  };
  for (const raw of text.replace(/\r/g, '').split('\n')) {
    const line = raw.trim();
    const tag = /^\[(\w+)\s+"(.*)"\]$/.exec(line);
    if (tag) {
      if (cur && body.trim()) flush();
      cur ??= { tags: {}, san: [], result: '*' };
      cur.tags[tag[1]] = tag[2];
    } else if (line) {
      cur ??= { tags: {}, san: [], result: '*' };
      body += ' ' + line;
    }
  }
  if (cur) flush();
  return out.filter((g) => g.san.length || Object.keys(g.tags).length);
}

// Importa as partidas de um PGN. Elas não contam no rating.
export async function fromPGN(text: string, level: number): Promise<{ games: Game[]; errors: string[] }> {
  const games: Game[] = [];
  const errors: string[] = [];
  for (const [i, raw] of parse(text).entries()) {
    const fen = raw.tags.FEN;
    try {
      const st = await engine.fromSan(fen, raw.san);
      const res = raw.tags.Result ?? raw.result;
      let result: Game['result'];
      if (st.over) result = { winner: st.winner!, reason: st.reason! };
      else if (res === '1-0' || res === '0-1') result = { winner: res === '1-0' ? 'white' : 'black', reason: 'resign' };
      else if (res === '1/2-1/2') result = { winner: 'draw', reason: 'agreement' };
      const me = /^(eu|me|you|você)$/i;
      const human: Color = me.test(raw.tags.Black ?? '') ? 'black' : 'white';
      const now = Date.now();
      games.push({
        id: newId(),
        fen: fen && fen !== START_FEN ? fen : undefined,
        human,
        level,
        rated: false,
        moves: st.moves,
        createdAt: now,
        updatedAt: now,
        result,
        imported: { white: raw.tags.White ?? '?', black: raw.tags.Black ?? '?', event: raw.tags.Event, date: raw.tags.Date },
      });
    } catch (e) {
      errors.push(`Partida ${i + 1}: ${(e as Error).message}`);
    }
  }
  return { games, errors };
}
