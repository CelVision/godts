import type { ObstacleView } from '../types';
import { MAP_SIZE, wrapDelta } from './math';

type Mask = NonNullable<ObstacleView['bushMask']>;
const decoded = new WeakMap<Mask, string>();
const spanCache = new WeakMap<Mask, number[]>();

function bytes(m: Mask): string {
  let data = decoded.get(m);
  if (data === undefined) {
    data = atob(m.bits);
    decoded.set(m, data);
  }
  return data;
}

function filled(data: string, index: number): boolean {
  return (data.charCodeAt(index >> 3) & (1 << (index & 7))) !== 0;
}

// Mirror server bushContains. World bounds already include the sprite rotation.
export function bushContains(b: ObstacleView, x: number, y: number): boolean {
  const dx = wrapDelta(x - (b.x + b.w * 0.5), MAP_SIZE) + b.w * 0.5;
  const dy = wrapDelta(y - (b.y + b.h * 0.5), MAP_SIZE) + b.h * 0.5;
  if (dx < 0 || dx > b.w || dy < 0 || dy > b.h) return false;
  const m = b.bushMask;
  if (!m) return true;
  const col = Math.min(Math.floor(dx * m.cols / b.w), m.cols - 1);
  const row = Math.min(Math.floor(dy * m.rows / b.h), m.rows - 1);
  return filled(bytes(m), row * m.cols + col);
}

// Cache runs for the inspection overlay and radar. Coordinates are in mask cells.
export function bushSpans(m: Mask): readonly number[] {
  const cached = spanCache.get(m);
  if (cached) return cached;
  const data = bytes(m);
  const spans: number[] = [];
  for (let y = 0; y < m.rows; y++) {
    let start = -1;
    for (let x = 0; x <= m.cols; x++) {
      if (x < m.cols && filled(data, y * m.cols + x)) {
        if (start < 0) start = x;
      } else if (start >= 0) {
        spans.push(start, y, x - start);
        start = -1;
      }
    }
  }
  spanCache.set(m, spans);
  return spans;
}
