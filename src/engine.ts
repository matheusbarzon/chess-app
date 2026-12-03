export type Color = 'white' | 'black';
export type EndReason = 'checkmate' | 'stalemate' | 'repetition' | 'fifty' | 'material';

export interface State {
  fen: string;
  moves: string[]; // UCI
  san: string[];
  ply: number;
  toMove: Color;
  board: string[][]; // [fileira][coluna], fileira 0 = 1; letra FEN ou ''
  inCheck: boolean;
  legal: string[];
  over: boolean;
  winner?: Color | 'draw';
  reason?: EndReason;
}

// Do ponto de vista de quem joga. mate > 0: dá mate em N; < 0: toma mate.
export interface Eval {
  score: number;
  mate: number;
  best?: string;
  bestSan?: string;
  pv?: string[];
  depth: number;
}

export interface Info {
  levels: { depth: number; nodes: number; window: number }[];
}

const worker = new Worker('engine-worker.js');
let nextId = 1;
const pending = new Map<number, { resolve: (v: any) => void; reject: (e: Error) => void }>();

worker.onmessage = ({ data }) => {
  const p = pending.get(data.id);
  if (!p) return;
  pending.delete(data.id);
  if (data.error) p.reject(new Error(translate(data.error)));
  else p.resolve(data.ok);
};

function call<T>(fn: string, args: object = {}): Promise<T> {
  const id = nextId++;
  return new Promise<T>((resolve, reject) => {
    pending.set(id, { resolve, reject });
    worker.postMessage({ id, fn, args });
  });
}

const messages: [RegExp, string][] = [
  [/lance ilegal/, 'Lance ilegal'],
  [/a partida já acabou/, 'A partida já acabou'],
];

function translate(err: string): string {
  for (const [re, msg] of messages) if (re.test(err)) return msg;
  return err;
}

export type GameRef = { fen?: string; moves: string[] };
const ref = (g: GameRef) => ({ fen: g.fen, moves: g.moves });

export const engine = {
  info: () => call<Info>('info'),
  state: (g: GameRef) => call<State>('state', ref(g)),
  play: (g: GameRef, move: string) => call<State>('play', { ...ref(g), move }),
  fromSan: (fen: string | undefined, san: string[]) => call<State>('fromSan', { fen, san }),
  bestMove: (g: GameRef, level: number) =>
    call<{ move: string; san: string; state: State }>('bestMove', { ...ref(g), level, seed: Date.now() % 1e9 }),
  evaluate: (g: GameRef, nodes: number) => call<Eval>('evaluate', { ...ref(g), nodes }),
};

// SAN em português: R rei, D dama, T torre, B bispo, C cavalo.
const PT: Record<string, string> = { K: 'R', Q: 'D', R: 'T', N: 'C' };
export const sanPT = (san: string) => san.replace(/[KQRN]/g, (c) => PT[c]);
