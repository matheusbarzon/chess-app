import { engine, type Eval } from './engine';
import type { Analysis, Classification, Game, MoveReview } from './store';

export const ANALYSIS_NODES = 200_000;

export const LABELS: Record<Classification, string> = {
  best: 'Melhor',
  good: 'Bom',
  inaccuracy: 'Imprecisão',
  mistake: 'Erro',
  blunder: 'Blunder',
};

// Chance de vitória (0..100) a partir dos centipawns de quem joga.
export const winPct = (cp: number) => 50 + 50 * (2 / (1 + Math.exp(-0.00368208 * cp)) - 1);

const moveAccuracy = (loss: number) => Math.max(0, Math.min(100, 103.1668 * Math.exp(-0.04354 * loss) - 3.1669));

function classify(loss: number, played: string, best?: string): Classification {
  if (loss >= 30) return 'blunder';
  if (loss >= 20) return 'mistake';
  if (loss >= 10) return 'inaccuracy';
  return played === best ? 'best' : 'good';
}

// Quem joga já recebeu mate nesta posição?
const isMated = (e: Eval) => e.mate === 0 && e.score <= -10_000;

export async function analyze(game: Game, san: string[], onProgress: (done: number, total: number) => void): Promise<Analysis> {
  const total = game.moves.length + 1;
  const evals: Eval[] = [];
  for (let i = 0; i < total; i++) {
    evals.push(await engine.evaluate({ fen: game.fen, moves: game.moves.slice(0, i) }, ANALYSIS_NODES));
    onProgress(i + 1, total);
  }

  const whiteFirst = (game.fen?.split(' ')[1] ?? 'w') === 'w';
  const whiteToMove = (ply: number) => (ply % 2 === 0) === whiteFirst;
  const humanParity = whiteToMove(0) === (game.human === 'white') ? 0 : 1;

  const reviews: MoveReview[] = [];
  const counts: Record<Classification, number> = { best: 0, good: 0, inaccuracy: 0, mistake: 0, blunder: 0 };
  let accSum = 0;

  for (let ply = humanParity; ply < game.moves.length; ply += 2) {
    const before = evals[ply];
    const after = evals[ply + 1]; // do ponto de vista do adversário
    const winBefore = winPct(before.score);
    const winAfter = winPct(-after.score);
    const loss = Math.max(0, winBefore - winAfter);
    const stillMating = after.mate < 0 || isMated(after);
    const missedMate = before.mate > 0 && !stillMating;
    let cls = classify(loss, game.moves[ply], before.best);
    if (missedMate) cls = 'blunder';
    const accuracy = missedMate ? 0 : moveAccuracy(loss);
    counts[cls]++;
    accSum += accuracy;
    reviews.push({
      ply,
      move: game.moves[ply],
      san: san[ply],
      best: before.best,
      bestSan: before.bestSan,
      loss,
      winBefore,
      winAfter,
      accuracy,
      class: cls,
      missedMate,
    });
  }

  return {
    nodes: ANALYSIS_NODES,
    scores: evals.map((e, i) => (whiteToMove(i) ? e.score : -e.score)),
    mates: evals.map((e, i) => (whiteToMove(i) ? e.mate : -e.mate)),
    best: evals.map((e) => e.best),
    reviews,
    accuracy: reviews.length ? Math.round(accSum / reviews.length) : 100,
    counts,
  };
}
