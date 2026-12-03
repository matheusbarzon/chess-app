export const LEVELS = 10;
const BASE = 800;
const STEP = 150;
const K = 32;

export const levelRating = (level: number) => BASE + STEP * (level - 1);

export function levelFor(rating: number): number {
  return Math.min(LEVELS, Math.max(1, Math.round((rating - BASE) / STEP) + 1));
}

// score: 1 vitória, 0.5 empate, 0 derrota
export function updateRating(rating: number, level: number, score: number): number {
  const expected = 1 / (1 + 10 ** ((levelRating(level) - rating) / 400));
  return Math.round(rating + K * (score - expected));
}
