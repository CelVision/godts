import { rayHitsOutline, visionObstacle } from '../obstacleGeometry';
import type { ActorView, ObstacleView } from '../types';

export const MAP_SIZE = 90.0;
export const BASE_PPM = 28;
export const MIN_PPM = 16;
export const MAX_PPM = 48;

export const ELEM_HEX: Record<string, number> = {
  u: 0xfb923c,
  f: 0xef4444,
  i: 0x38bdf8,
  k: 0x7dd3fc,
  e: 0xa855f7,
  p: 0x4ade80,
  w: 0xfacc15,
  d: 0xf97316,
};

export const CLUB_COLORS: Record<number, number> = {
  1: 0xf59e0b,
  2: 0x38bdf8,
  3: 0xf97316,
  4: 0xef4444,
  5: 0xa3e635,
  9: 0xc084fc,
};

export function parseHexColor(hex: string | undefined, fallback: number): number {
  if (!hex || typeof hex !== 'string') return fallback;
  const clean = hex.startsWith('#') ? hex.slice(1) : hex;
  const parsed = Number.parseInt(clean, 16);
  return Number.isFinite(parsed) ? parsed : fallback;
}

export function wrapCoord(v: number, size: number): number {
  const r = v % size;
  return r < 0 ? r + size : r;
}

export function wrapDelta(delta: number, size: number): number {
  const half = size * 0.5;
  while (delta > half) delta -= size;
  while (delta <= -half) delta += size;
  return delta;
}

export function easeOutCubic(t: number): number {
  const inv = 1 - Math.max(0, Math.min(1, t));
  return 1 - inv * inv * inv;
}

export function easeOutQuint(t: number): number {
  const inv = 1 - Math.max(0, Math.min(1, t));
  return 1 - inv * inv * inv * inv * inv;
}

export function clientSegmentBlockedByWall(obstacles: ObstacleView[], x1: number, y1: number, x2: number, y2: number): boolean {
  const dx = wrapDelta(x2 - x1, MAP_SIZE);
  const dy = wrapDelta(y2 - y1, MAP_SIZE);
  if (dx * dx + dy * dy < 1e-6) return false;
  for (const obstacle of obstacles) {
    const ob = visionObstacle(obstacle);
    if (!ob || ob.w <= 0 || ob.h <= 0) continue;
    const cx = wrapDelta(ob.x + ob.w * 0.5 - x1, MAP_SIZE);
    const cy = wrapDelta(ob.y + ob.h * 0.5 - y1, MAP_SIZE);
    const rx0 = cx - ob.w * 0.5;
    const rx1 = cx + ob.w * 0.5;
    const ry0 = cy - ob.h * 0.5;
    const ry1 = cy + ob.h * 0.5;
    let tMin = 0.01;
    let tMax = 0.99;
    if (Math.abs(dx) < 1e-9) {
      if (0 < rx0 || 0 > rx1) continue;
    } else {
      const invX = 1 / dx;
      let tx0 = rx0 * invX;
      let tx1 = rx1 * invX;
      if (tx0 > tx1) [tx0, tx1] = [tx1, tx0];
      if (tx0 > tMin) tMin = tx0;
      if (tx1 < tMax) tMax = tx1;
      if (tMin > tMax) continue;
    }
    if (Math.abs(dy) < 1e-9) {
      if (0 < ry0 || 0 > ry1) continue;
    } else {
      const invY = 1 / dy;
      let ty0 = ry0 * invY;
      let ty1 = ry1 * invY;
      if (ty0 > ty1) [ty0, ty1] = [ty1, ty0];
      if (ty0 > tMin) tMin = ty0;
      if (ty1 < tMax) tMax = ty1;
      if (tMin > tMax) continue;
    }
    if (ob.points && ob.points.length >= 3 &&
        !rayHitsOutline(ob.x + ob.w * 0.5 - cx, ob.y + ob.h * 0.5 - cy, dx, dy, ob.points, tMin, tMax)) continue;
    if (tMin <= tMax) return true;
  }
  return false;
}

export function formatShortStatus(a: ActorView): string {
  const map: Record<string, string> = {
    h: '头', b: '胸', a: '腕', f: '足',
    p: '毒', u: '烧', i: '冻', e: '麻', w: '乱',
  };
  let out = '';
  for (const ch of a.injuries || '') out += map[ch] || '';
  for (const ch of a.ailments || '') out += map[ch] || '';
  if (a.bushRevealed) {
    out = out ? `${out}·现形` : '现形';
  }
  return out;
}
