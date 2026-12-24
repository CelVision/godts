import type { ObstacleView } from './types';

type Outline = NonNullable<ObstacleView['points']>;
type Point = { x: number; y: number };

// Mirrors judge_outline.go. Vertices run clockwise in screen coordinates.
export function obstacleContains(x: number, y: number, ob: ObstacleView): boolean {
  if (x < ob.x || x > ob.x + ob.w || y < ob.y || y > ob.y + ob.h) return false;
  const pts = ob.points;
  if (!pts || pts.length < 3) return true;
  let a = pts[pts.length - 1];
  for (const b of pts) {
    if ((b.x - a.x) * (y - a.y) - (b.y - a.y) * (x - a.x) < -1e-9) return false;
    a = b;
  }
  return true;
}

// The optional correction is only needed on the blocked step, not for probes.
export function diskHitsObstacle(x: number, y: number, r: number, ob: ObstacleView, correction?: Point): boolean {
  if (x <= ob.x - r || x >= ob.x + ob.w + r || y <= ob.y - r || y >= ob.y + ob.h + r) return false;
  const pts = ob.points;
  if (!pts || pts.length < 3) {
    const dx = x - Math.max(ob.x, Math.min(x, ob.x + ob.w));
    const dy = y - Math.max(ob.y, Math.min(y, ob.y + ob.h));
    return dx * dx + dy * dy < r * r;
  }
  let inside = true;
  let best = Infinity;
  let nx = 0, ny = 0, ex = 0, ey = 0;
  let a = pts[pts.length - 1];
  for (const b of pts) {
    const vx = b.x - a.x, vy = b.y - a.y;
    const px = x - a.x, py = y - a.y;
    const len2 = vx * vx + vy * vy;
    const cross = vx * py - vy * px;
    if (cross < 0) {
      if (cross * cross >= r * r * len2) return false;
      inside = false;
    }
    const t = Math.max(0, Math.min(1, (px * vx + py * vy) / len2));
    const dx = px - t * vx, dy = py - t * vy;
    const d2 = dx * dx + dy * dy;
    if (d2 < best) {
      best = d2;
      nx = dx;
      ny = dy;
      ex = vy;
      ey = -vx;
    }
    a = b;
  }
  if (!inside && best >= r * r) return false;
  if (correction) {
    const d = Math.sqrt(best);
    if (inside || d < 1e-10) {
      const scale = (r + d + 1e-4) / Math.hypot(ex, ey);
      correction.x = ex * scale;
      correction.y = ey * scale;
    } else {
      const scale = (r - d + 1e-4) / d;
      correction.x = nx * scale;
      correction.y = ny * scale;
    }
  }
  return true;
}

export function rayHitsOutline(x: number, y: number, dx: number, dy: number, pts: Outline, lo: number, hi: number): boolean {
  let a = pts[pts.length - 1];
  for (const b of pts) {
    const vx = b.x - a.x, vy = b.y - a.y;
    const side = vx * (y - a.y) - vy * (x - a.x);
    const rate = vx * dy - vy * dx;
    if (Math.abs(rate) < 1e-9) {
      if (side < -1e-9) return false;
    } else if (rate > 0) {
      lo = Math.max(lo, -side / rate);
    } else {
      hi = Math.min(hi, -side / rate);
    }
    if (lo > hi + 1e-9) return false;
    a = b;
  }
  return true;
}

// Shared by the scope ray and the shadow mask. The bounds of a merged wall
// must be computed from its own outline, not the first baked collision piece.
export function visionObstacle(ob: ObstacleView): ObstacleView | null {
  const points = ob.visionPoints;
  if (!points) {
    return ob.kind === 'wall' || ob.kind === 'pillar' || ob.kind === 'high_cover' || ob.kind === 'door_closed' ? ob : null;
  }
  if (points.length < 3) return null;
  let x = Infinity, y = Infinity, right = -Infinity, bottom = -Infinity;
  for (const p of points) {
    x = Math.min(x, p.x);
    y = Math.min(y, p.y);
    right = Math.max(right, p.x);
    bottom = Math.max(bottom, p.y);
  }
  return { id: ob.id, kind: 'wall', style: ob.style, shadowGroup: ob.shadowGroup, x, y, w: right - x, h: bottom - y, points };
}
