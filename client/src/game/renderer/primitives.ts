import { Graphics } from 'pixi.js';

export function drawRotatedPoly(gfx: Graphics, cx: number, cy: number, pts: Array<[number, number]>, ang: number): void {
  const ca = Math.cos(ang);
  const sa = Math.sin(ang);
  for (let i = 0; i < pts.length; i++) {
    const [x, y] = pts[i];
    const rx = cx + x * ca - y * sa;
    const ry = cy + x * sa + y * ca;
    if (i === 0) gfx.moveTo(rx, ry);
    else gfx.lineTo(rx, ry);
  }
  gfx.closePath();
}

export function drawExactCrescentArc(
  gfx: Graphics,
  cx: number,
  cy: number,
  rPx: number,
  yaw: number,
  arcDeg: number,
  color: number,
  alpha: number,
  full: boolean,
): void {
  if (rPx <= 4 || arcDeg <= 1 || alpha <= 0.005) return;
  const half = (arcDeg * 0.5 * Math.PI) / 180;
  const start = yaw - half;
  const end = yaw + half;
  const steps = Math.max(16, Math.round(arcDeg / 4));
  const maxThick = Math.max(3.6, Math.min(9.0, rPx * 0.095));

  // Tapered hollow crescent polygon hugging strictly inside exact hit edge [start, end] at radius rPx
  for (let i = 0; i <= steps; i++) {
    const u = i / steps;
    const ang = start + u * (end - start);
    const x = cx + Math.cos(ang) * rPx;
    const y = cy + Math.sin(ang) * rPx;
    if (i === 0) gfx.moveTo(x, y);
    else gfx.lineTo(x, y);
  }
  for (let i = steps; i >= 0; i--) {
    const u = i / steps;
    const ang = start + u * (end - start);
    const taper = Math.pow(Math.sin(u * Math.PI), 0.78);
    const rIn = Math.max(2, rPx - maxThick * taper);
    gfx.lineTo(cx + Math.cos(ang) * rIn, cy + Math.sin(ang) * rIn);
  }
  gfx.closePath().fill({ color, alpha: alpha * (full ? 0.48 : 0.34) });

  // Soft outer luminous halo + razor-sharp exact hit-boundary rim
  gfx.moveTo(cx + Math.cos(start) * rPx, cy + Math.sin(start) * rPx);
  gfx.arc(cx, cy, rPx, start, end).stroke({ color, width: full ? 4.0 : 2.6, alpha: alpha * 0.26 });
  gfx.moveTo(cx + Math.cos(start) * rPx, cy + Math.sin(start) * rPx);
  gfx.arc(cx, cy, rPx, start, end).stroke({ color: full ? 0xfefce8 : color, width: full ? 1.8 : 1.3, alpha: alpha * 0.95 });

  // Delicate radial cutoff whiskers marking exact +/-half angular boundaries (never fills interior)
  const tickLen = Math.max(7, Math.min(18, rPx * 0.22));
  const rTickIn = Math.max(2, rPx - tickLen);
  for (const ang of [start, end]) {
    gfx
      .moveTo(cx + Math.cos(ang) * rTickIn, cy + Math.sin(ang) * rTickIn)
      .lineTo(cx + Math.cos(ang) * rPx, cy + Math.sin(ang) * rPx);
  }
  gfx.stroke({ color, width: full ? 1.4 : 1.1, alpha: alpha * 0.58 });
}

export function drawDashedArc(
  gfx: Graphics,
  cx: number,
  cy: number,
  rPx: number,
  yaw: number,
  arcDeg: number,
  segments: number,
  duty: number,
  stroke: { color: number; width: number; alpha?: number },
): void {
  if (rPx <= 3 || arcDeg <= 1 || segments <= 0) return;
  const half = (arcDeg * 0.5 * Math.PI) / 180;
  const total = half * 2;
  const step = total / segments;
  const span = step * Math.max(0.1, Math.min(0.9, duty));
  for (let i = 0; i < segments; i++) {
    const a0 = yaw - half + i * step;
    gfx.moveTo(cx + Math.cos(a0) * rPx, cy + Math.sin(a0) * rPx);
    gfx.arc(cx, cy, rPx, a0, a0 + span);
  }
  gfx.stroke(stroke);
}

export function drawDashedCircle(
  gfx: Graphics,
  cx: number,
  cy: number,
  r: number,
  segments: number,
  duty: number,
  stroke: { color: number; width: number; alpha?: number },
): void {
  if (r <= 2 || segments <= 0) return;
  const step = (Math.PI * 2) / segments;
  const span = step * Math.max(0.1, Math.min(0.9, duty));
  for (let i = 0; i < segments; i++) {
    const a0 = i * step;
    gfx.moveTo(cx + Math.cos(a0) * r, cy + Math.sin(a0) * r);
    gfx.arc(cx, cy, r, a0, a0 + span);
  }
  gfx.stroke(stroke);
}

export function drawArcProgress(
  gfx: Graphics,
  cx: number,
  cy: number,
  r: number,
  rawPct: number,
  stroke: { color: number; width: number; alpha?: number },
): void {
  const pct = Math.max(0, Math.min(1, Number.isFinite(rawPct) ? rawPct : 0));
  if (pct <= 0.01) return;
  gfx.beginPath();
  if (pct >= 0.999) {
    gfx.circle(cx, cy, r).stroke(stroke);
    gfx.beginPath();
    return;
  }
  const start = -Math.PI / 2;
  const end = start + Math.PI * 2 * pct;
  gfx.moveTo(cx + Math.cos(start) * r, cy + Math.sin(start) * r);
  gfx.arc(cx, cy, r, start, end).stroke(stroke);
  gfx.beginPath();
}

export function drawSweptArcTrail(
  gfx: Graphics,
  cx: number,
  cy: number,
  rOuter: number,
  rInner: number,
  startAng: number,
  endAng: number,
  col: number,
  coreCol: number,
  alpha: number,
): void {
  if (Math.abs(endAng - startAng) < 0.03) return;
  const acw = endAng < startAng;
  gfx
    .moveTo(cx + Math.cos(startAng) * rInner, cy + Math.sin(startAng) * rInner)
    .lineTo(cx + Math.cos(startAng) * rOuter, cy + Math.sin(startAng) * rOuter)
    .arc(cx, cy, rOuter, startAng, endAng, acw)
    .lineTo(cx + Math.cos(endAng) * rInner, cy + Math.sin(endAng) * rInner)
    .arc(cx, cy, rInner, endAng, startAng, !acw)
    .closePath()
    .fill({ color: col, alpha: alpha * 0.28 });
  gfx.arc(cx, cy, rOuter, startAng, endAng, acw).stroke({ color: col, width: 3.2, alpha: alpha * 0.88 });
  gfx.beginPath();
  gfx.arc(cx, cy, rOuter - 2, startAng + (endAng - startAng) * 0.35, endAng, acw).stroke({ color: coreCol, width: 1.8, alpha });
  gfx.beginPath();
}

export function drawImpactStarBurst(gfx: Graphics, cx: number, cy: number, radiusPx: number, yaw: number, col: number, alpha: number): void {
  for (let i = 0; i < 6; i++) {
    const ang = yaw + (i * Math.PI) / 3;
    const len = i % 2 === 0 ? radiusPx : radiusPx * 0.62;
    gfx.moveTo(cx, cy).lineTo(cx + Math.cos(ang) * len, cy + Math.sin(ang) * len);
  }
  gfx.stroke({ color: col, width: 2.2, alpha });
}
