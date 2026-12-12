import {
  Application,
  Container,
  Graphics,
  Sprite,
  Text,
  TextStyle,
  Texture,
  TilingSprite,
} from 'pixi.js';
import {
  getBiomeForMap,
  getOrLoadPortrait,
  isDirectionalWeaponIcon,
  loadArenaTextures,
  resolveItemIconKey,
  resolveSwingWeaponTexture,
  type BiomeId,
  type SpriteRegistry,
} from './assets';
import type { ActorView, CombatFloatView, GroundItemView, ObstacleView, ProjectileView, SlashView, SpeechEvent, WorldSnapshot } from './types';

export const MAP_SIZE = 90.0;
const BASE_PPM = 28;
const MIN_PPM = 16;
const MAX_PPM = 48;

const ELEM_HEX: Record<string, number> = {
  u: 0xfb923c,
  f: 0xef4444,
  i: 0x38bdf8,
  k: 0x7dd3fc,
  e: 0xa855f7,
  p: 0x4ade80,
  w: 0xfacc15,
  d: 0xf97316,
};

function parseHexColor(hex: string | undefined, fallback: number): number {
  if (!hex || typeof hex !== 'string') return fallback;
  const clean = hex.startsWith('#') ? hex.slice(1) : hex;
  const parsed = Number.parseInt(clean, 16);
  return Number.isFinite(parsed) ? parsed : fallback;
}

function clientSegmentBlockedByWall(obstacles: ObstacleView[], x1: number, y1: number, x2: number, y2: number): boolean {
  const dx = wrapDelta(x2 - x1, MAP_SIZE);
  const dy = wrapDelta(y2 - y1, MAP_SIZE);
  if (dx * dx + dy * dy < 1e-6) return false;
  for (const ob of obstacles) {
    if (ob.kind !== 'wall' && ob.kind !== 'pillar') continue;
    if (ob.w <= 0 || ob.h <= 0) continue;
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
    if (tMin <= tMax) return true;
  }
  return false;
}

function drawRotatedPoly(gfx: Graphics, cx: number, cy: number, pts: Array<[number, number]>, ang: number): void {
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

function drawStyledProjectileFX(gfx: Graphics, p: ProjectileView, px: number, py: number, ppm: number, nowSec: number): void {
  const ang = Math.atan2(p.vy, p.vx);
  const baseCol = parseHexColor(
    p.color,
    p.kind === 'bullet' ? 0xfacc15 : p.kind === 'talisman' || p.kind === 'wf_orb' ? 0xc084fc : 0xf97316,
  );
  const shape = p.shape || p.kind;
  const radPx = Math.max(4, (p.radiusM ?? 0.25) * ppm * 0.72);

  switch (shape) {
    case 'gas': {
      const puffR = Math.max(8, (p.radiusM ?? 0.42) * ppm);
      gfx.circle(px, py, puffR).fill({ color: baseCol, alpha: 0.36 }).stroke({ color: 0xe2e8f0, width: 1.5, alpha: 0.6 });
      gfx.circle(px + Math.cos(ang + 2.2) * puffR * 0.35, py + Math.sin(ang + 2.2) * puffR * 0.35, puffR * 0.55).fill({ color: baseCol, alpha: 0.42 });
      break;
    }
    case 'cannon': {
      const tailX = px - Math.cos(ang) * 24;
      const tailY = py - Math.sin(ang) * 24;
      gfx.moveTo(tailX, tailY).lineTo(px, py).stroke({ color: 0x94a3b8, width: 7, alpha: 0.5 });
      gfx.moveTo(tailX + Math.cos(ang) * 6, tailY + Math.sin(ang) * 6).lineTo(px, py).stroke({ color: 0xf97316, width: 4.5, alpha: 0.95 });
      gfx.circle(px, py, 7).fill({ color: 0xfef08a }).stroke({ color: 0xea580c, width: 2 });
      break;
    }
    case 'pellet':
    case 'shotgun': {
      const tx = px - Math.cos(ang) * 10;
      const ty = py - Math.sin(ang) * 10;
      gfx.moveTo(tx, ty).lineTo(px, py).stroke({ color: 0xfde047, width: 2.2, alpha: 0.9 });
      gfx.circle(px, py, 2.6).fill({ color: 0xffffff });
      break;
    }
    case 'amulet':
    case 'square_spin': {
      const spin = shape === 'square_spin' ? nowSec * 10 : ang;
      const w = shape === 'amulet' ? radPx * 1.1 : radPx;
      const h = shape === 'amulet' ? radPx * 0.65 : radPx;
      drawRotatedPoly(gfx, px, py, [[-w, -h], [w, -h], [w, h], [-w, h]], spin);
      gfx.fill({ color: baseCol, alpha: 0.85 }).stroke({ color: 0xfef08a, width: 1.8 });
      break;
    }
    case 'yinyang': {
      const r = Math.max(7, radPx);
      gfx.circle(px, py, r).fill({ color: 0xf8fafc, alpha: 0.95 }).stroke({ color: 0x0f172a, width: 2 });
      const spin = nowSec * 8;
      gfx.arc(px, py, r, spin, spin + Math.PI).fill({ color: 0x111827, alpha: 0.95 });
      break;
    }
    case 'star':
    case 'snowflake': {
      const r = Math.max(7, radPx * 1.1);
      const pts: Array<[number, number]> = [];
      const spikes = shape === 'snowflake' ? 6 : 5;
      for (let i = 0; i < spikes * 2; i++) {
        const rr = i % 2 === 0 ? r : r * 0.45;
        const a = (i / (spikes * 2)) * Math.PI * 2 + nowSec * 4;
        pts.push([Math.cos(a) * rr, Math.sin(a) * rr]);
      }
      drawRotatedPoly(gfx, px, py, pts, 0);
      gfx.fill({ color: baseCol, alpha: 0.88 }).stroke({ color: 0xffffff, width: 1.4 });
      break;
    }
    case 'ring': {
      gfx.circle(px, py, Math.max(7, radPx)).stroke({ color: baseCol, width: 3.5, alpha: 0.95 });
      gfx.circle(px, py, Math.max(4, radPx * 0.55)).stroke({ color: 0xfef08a, width: 1.5, alpha: 0.8 });
      break;
    }
    case 'knife':
    case 'needle':
    case 'diamond_bolt':
    case 'double_tip':
    case 'rice': {
      const len = shape === 'needle' || shape === 'diamond_bolt' ? radPx * 1.8 : radPx * 1.4;
      const wid = radPx * 0.48;
      drawRotatedPoly(gfx, px, py, [[len, 0], [0, wid], [-len * 0.7, 0], [0, -wid]], ang);
      gfx.fill({ color: 0xffffff, alpha: 0.95 }).stroke({ color: baseCol, width: 2 });
      break;
    }
    case 'serpent': {
      for (let seg = 0; seg < 4; seg++) {
        const wave = Math.sin(nowSec * 12 - seg * 0.9) * 5;
        const sx = px - Math.cos(ang) * seg * 10 - Math.sin(ang) * wave;
        const sy = py - Math.sin(ang) * seg * 10 + Math.cos(ang) * wave;
        gfx.circle(sx, sy, Math.max(3.5, radPx - seg * 1.2)).fill({ color: baseCol, alpha: 0.92 - seg * 0.14 });
      }
      break;
    }
    case 'thrown': {
      const spin = nowSec * 7;
      gfx.circle(px, py, Math.max(7, radPx)).fill({ color: baseCol, alpha: 0.42 }).stroke({ color: 0xfef08a, width: 2.2 });
      drawRotatedPoly(gfx, px, py, [[-radPx * 0.7, -radPx * 0.4], [radPx * 0.7, -radPx * 0.4], [radPx * 0.7, radPx * 0.4], [-radPx * 0.7, radPx * 0.4]], spin);
      gfx.fill({ color: 0xffffff, alpha: 0.85 });
      break;
    }
    default: {
      const tailLen = p.kind === 'bullet' ? 16 : 12;
      const tailX = px - Math.cos(ang) * tailLen;
      const tailY = py - Math.sin(ang) * tailLen;
      gfx.moveTo(tailX, tailY).lineTo(px, py).stroke({ color: baseCol, width: p.kind === 'bullet' ? 3 : 4, alpha: 0.92 });
      gfx.circle(px, py, Math.max(3.5, radPx)).fill({ color: baseCol, alpha: 0.88 }).stroke({ color: 0xffffff, width: 1.5 });
      break;
    }
  }
}

function drawOrientedBeamFX(gfx: Graphics, s: SlashView, sx: number, sy: number, ppm: number): void {
  const len = s.radiusM * ppm;
  const halfW = Math.max(4, (s.widthM || 0.65) * 0.5 * ppm);
  const fx = Math.cos(s.yaw);
  const fy = Math.sin(s.yaw);
  const rx = -fy * halfW;
  const ry = fx * halfW;
  const alpha = Math.min(1, s.ttl * 4.5);
  const col = parseHexColor(s.color, s.kind === 'WF_wave' ? 0xa855f7 : 0x38bdf8);
  const edgeCol = s.colors && s.colors.length > 1 ? parseHexColor(s.colors[1], col) : col;
  gfx
    .moveTo(sx + rx, sy + ry)
    .lineTo(sx + fx * len + rx, sy + fy * len + ry)
    .lineTo(sx + fx * len - rx, sy + fy * len - ry)
    .lineTo(sx - rx, sy - ry)
    .closePath()
    .fill({ color: col, alpha: alpha * 0.36 })
    .stroke({ color: edgeCol, width: 2.2, alpha });
  gfx.moveTo(sx, sy).lineTo(sx + fx * len, sy + fy * len).stroke({ color: 0xffffff, width: Math.max(2, halfW * 0.45), alpha: alpha * 0.9 });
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

function drawExactCrescentArc(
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

function drawDashedArc(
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

function drawDashedCircle(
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

function drawArcProgress(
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

const CLUB_COLORS: Record<number, number> = {
  1: 0xf59e0b,
  2: 0x38bdf8,
  3: 0xf97316,
  4: 0xef4444,
  5: 0xa3e635,
  9: 0xc084fc,
};

interface MeleeSwingAnim {
  id: number;
  ownerId: number;
  kind: string;
  subKind: string;
  comboStep: number;
  elapsedMs: number;
  durationMs: number;
  x: number;
  y: number;
  yaw: number;
  minRadiusM: number;
  radiusM: number;
  widthM: number;
  arcDeg: number;
  color: number;
  sprite?: Sprite;
}

function easeOutCubic(t: number): number {
  const inv = 1 - Math.max(0, Math.min(1, t));
  return 1 - inv * inv * inv;
}

function easeOutQuint(t: number): number {
  const inv = 1 - Math.max(0, Math.min(1, t));
  return 1 - inv * inv * inv * inv * inv;
}

function drawSweptArcTrail(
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

function drawImpactStarBurst(gfx: Graphics, cx: number, cy: number, radiusPx: number, yaw: number, col: number, alpha: number): void {
  for (let i = 0; i < 6; i++) {
    const ang = yaw + (i * Math.PI) / 3;
    const len = i % 2 === 0 ? radiusPx : radiusPx * 0.62;
    gfx.moveTo(cx, cy).lineTo(cx + Math.cos(ang) * len, cy + Math.sin(ang) * len);
  }
  gfx.stroke({ color: col, width: 2.2, alpha });
}

function renderMeleeSwingAnim(
  gfx: Graphics,
  anim: MeleeSwingAnim,
  p: number,
  ox: number,
  oy: number,
  ppm: number,
): void {
  const reachPx = Math.max(22, anim.radiusM * ppm);
  const arcRad = (Math.max(45, anim.arcDeg || 105) * Math.PI) / 180;
  const half = arcRad * 0.5;
  const dir = anim.comboStep === 2 || (anim.comboStep % 2 === 0 && anim.comboStep > 0) ? -1 : 1;
  const fade = Math.min(1, p / 0.14) * (1 - Math.max(0, (p - 0.62) / 0.38));
  const sub = anim.subKind || '';
  const yaw = anim.yaw;

  const setSprite = (wx: number, wy: number, rot: number, targetPx: number, anchorX: number, flipDir = dir) => {
    if (!anim.sprite) return;
    anim.sprite.visible = fade > 0.02;
    anim.sprite.alpha = Math.min(1, fade * 1.15);
    anim.sprite.anchor.set(anchorX, 0.5);
    const texW = Math.max(1, anim.sprite.texture.width);
    const sc = targetPx / texW;
    anim.sprite.scale.set(sc, sc * (flipDir < 0 ? -1 : 1));
    anim.sprite.position.set(wx, wy);
    anim.sprite.rotation = rot;
  };

  // 1. Gun-butt close-quarters stock smash (light pistol-whip vs heavy stock bash)
  if (anim.kind === 'gunbutt') {
    const isLightPistol = sub === 'wg_semi';
    const windP = Math.min(1, p / 0.22);
    const sweepP = p < 0.2 ? -0.18 * windP : easeOutQuint((p - 0.2) / 0.8);
    const startAng = yaw - dir * half;
    const endAng = yaw + dir * half;
    const curAng = startAng + (endAng - startAng) * sweepP;
    const trailStart = startAng + (endAng - startAng) * Math.max(0, sweepP - 0.55);
    drawSweptArcTrail(
      gfx,
      ox,
      oy,
      reachPx,
      reachPx * (isLightPistol ? 0.56 : 0.44),
      trailStart,
      curAng,
      0xf59e0b,
      0xfef3c7,
      fade,
    );
    const gripDist = isLightPistol ? 10 : 13;
    setSprite(
      ox + Math.cos(curAng) * gripDist,
      oy + Math.sin(curAng) * gripDist,
      curAng + Math.PI,
      reachPx * (isLightPistol ? 0.62 : 0.82),
      0.8,
    );
    if (p > 0.55) {
      const tipX = ox + Math.cos(curAng) * (reachPx * 0.78);
      const tipY = oy + Math.sin(curAng) * (reachPx * 0.78);
      drawImpactStarBurst(gfx, tipX, tipY, isLightPistol ? 10 : 15, curAng, 0xfef08a, fade * 0.85);
    }
    return;
  }

  // 2. Unarmed alternating jabs / twin stagger shove
  if (anim.kind === 'WN' || sub === 'wn_unarmed') {
    const thrust = p < 0.55 ? easeOutCubic(p / 0.55) : 1 - (p - 0.55) * 0.65;
    const sideOffset = anim.comboStep === 3 ? 0 : dir * 7;
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const px = -fy * sideOffset;
    const py = fx * sideOffset;
    const dist = 10 + thrust * (reachPx - 10);
    const hx = ox + px + fx * dist;
    const hy = oy + py + fy * dist;
    gfx.moveTo(ox + px + fx * 6, oy + py + fy * 6).lineTo(hx, hy).stroke({ color: 0xa3e635, width: 6, alpha: fade * 0.45 });
    gfx.circle(hx, hy, anim.comboStep === 3 ? 9 : 7).fill({ color: 0xd9f99d, alpha: fade }).stroke({ color: 0x65a30d, width: 2, alpha: fade });
    if (p > 0.35) {
      const shockR = 10 + ((p - 0.35) / 0.65) * (anim.comboStep === 3 ? 22 : 14);
      gfx.circle(hx, hy, shockR).stroke({ color: 0xbef264, width: 2, alpha: fade * 0.8 });
    }
    if (anim.sprite) anim.sprite.visible = false;
    return;
  }

  // 3. WP Heavy Club / Giant Hammer: overhead raise -> forward rectangular smash + shockwave
  if (sub === 'wp_heavy_club') {
    const halfW = Math.max(12, (anim.widthM || 1.2) * ppm * 0.5);
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const rx = -fy * halfW;
    const ry = fx * halfW;
    // Soft telegraph lane fading cleanly as slam lands
    gfx
      .moveTo(ox + rx, oy + ry)
      .lineTo(ox + fx * reachPx + rx, oy + fy * reachPx + ry)
      .lineTo(ox + fx * reachPx - rx, oy + fy * reachPx - ry)
      .lineTo(ox - rx, oy - ry)
      .closePath()
      .stroke({ color: 0xf59e0b, width: 1.6, alpha: fade * 0.55 });

    if (p < 0.34) {
      const raise = easeOutCubic(p / 0.34);
      setSprite(ox - fx * (6 * raise), oy - fy * (6 * raise) - raise * 8, yaw - dir * (0.9 + raise * 0.45), reachPx * 0.92, 0.16);
    } else {
      const slamP = Math.min(1, (p - 0.34) / 0.24);
      const easeSlam = easeOutQuint(slamP);
      const curRot = yaw - dir * 1.35 * (1 - easeSlam) + dir * 0.18 * easeSlam;
      setSprite(ox + fx * (8 * easeSlam), oy + fy * (8 * easeSlam), curRot, reachPx * 0.95, 0.16);
      if (p >= 0.48) {
        const ringP = (p - 0.48) / 0.52;
        const impX = ox + fx * (reachPx * 0.68);
        const impY = oy + fy * (reachPx * 0.68);
        const ringR = Math.max(10, (0.35 + ringP * 0.78) * halfW * 1.55);
        gfx.circle(impX, impY, ringR).fill({ color: 0xf97316, alpha: fade * 0.22 }).stroke({ color: 0xfde047, width: 2.6, alpha: fade * 0.92 });
        drawImpactStarBurst(gfx, impX, impY, halfW * (0.7 + ringP * 0.5), yaw, 0xfbbf24, fade * 0.85);
      }
    }
    return;
  }

  // 4. WP Gauntlet: straight armored piston punch + multiple forward fist shockwaves
  if (sub === 'wp_gauntlet') {
    const punch = p < 0.45 ? easeOutQuint(p / 0.45) : 1 - (p - 0.45) * 0.4;
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const punchDist = 6 + punch * (reachPx * 0.48);
    setSprite(ox + fx * punchDist, oy + fy * punchDist, yaw, reachPx * 0.68, 0.22, 1);
    const frontX = ox + fx * (punchDist + reachPx * 0.34);
    const frontY = oy + fy * (punchDist + reachPx * 0.34);
    gfx.moveTo(ox + fx * 8, oy + fy * 8).lineTo(frontX, frontY).stroke({ color: 0xf59e0b, width: 8 * fade, alpha: fade * 0.45 });
    for (let k = 0; k < 2; k++) {
      const rp = Math.max(0, p - k * 0.16);
      if (rp <= 0) continue;
      const r = 8 + easeOutCubic(rp) * (reachPx * 0.52);
      gfx.circle(ox + fx * (reachPx * 0.55), oy + fy * (reachPx * 0.55), r).stroke({ color: k === 0 ? 0xfef08a : 0xf97316, width: 2.4, alpha: fade * (0.85 - k * 0.25) });
    }
    return;
  }

  // 5. WP Whip: coiled snap wave across outer annular reach + bright crack tip
  if (sub === 'wp_whip') {
    const startAng = yaw - dir * half;
    const endAng = yaw + dir * half;
    const sweepP = easeOutQuint(p);
    const curAng = startAng + (endAng - startAng) * sweepP;
    const rIn = (anim.minRadiusM || 0) * ppm;
    const fx = Math.cos(curAng);
    const fy = Math.sin(curAng);
    const perpX = -fy;
    const perpY = fx;
    const segs = 10;
    gfx.moveTo(ox + fx * 8, oy + fy * 8);
    for (let i = 1; i <= segs; i++) {
      const u = i / segs;
      const dist = 8 + u * (reachPx - 8) * Math.min(1, p * 2.2);
      const wave = Math.sin(u * Math.PI * 2.6 - p * Math.PI * 4) * (1 - u * 0.35) * 9 * fade;
      gfx.lineTo(ox + fx * dist + perpX * wave, oy + fy * dist + perpY * wave);
    }
    gfx.stroke({ color: 0xfde047, width: 2.6, alpha: fade });
    drawSweptArcTrail(
      gfx,
      ox,
      oy,
      reachPx,
      Math.max(rIn, reachPx * 0.62),
      startAng + (endAng - startAng) * Math.max(0, sweepP - 0.5),
      curAng,
      0xfacc15,
      0xfef9c3,
      fade * 0.85,
    );
    const tipX = ox + fx * reachPx;
    const tipY = oy + fy * reachPx;
    drawImpactStarBurst(gfx, tipX, tipY, 12, curAng, 0xfef08a, fade);
    setSprite(ox + fx * 10, oy + fy * 10, curAng, Math.min(40, reachPx * 0.45), 0.2);
    return;
  }

  // 6. WK Rapier: linear needle lunge + speed streaks
  if (sub === 'wk_rapier') {
    const lunge = p < 0.45 ? easeOutQuint(p / 0.45) : 1 - (p - 0.45) * 0.5;
    const fx = Math.cos(yaw);
    const fy = Math.sin(yaw);
    const rx = -fy;
    const ry = fx;
    const thrustDist = 6 + lunge * (reachPx * 0.46);
    setSprite(ox + fx * thrustDist, oy + fy * thrustDist, yaw, reachPx * 0.72, 0.16, 1);
    for (const off of [-6, 0, 6]) {
      const sx0 = ox + rx * off + fx * 12;
      const sy0 = oy + ry * off + fy * 12;
      const sx1 = ox + rx * (off * 0.4) + fx * (reachPx * (0.65 + 0.35 * lunge));
      const sy1 = oy + ry * (off * 0.4) + fy * (reachPx * (0.65 + 0.35 * lunge));
      gfx.moveTo(sx0, sy0).lineTo(sx1, sy1).stroke({ color: off === 0 ? 0xe0f2fe : 0x38bdf8, width: off === 0 ? 3.2 : 1.5, alpha: fade });
    }
    if (p > 0.25) {
      drawImpactStarBurst(gfx, ox + fx * (reachPx * 0.94), oy + fy * (reachPx * 0.94), 11, yaw, 0xbae6fd, fade * 0.9);
    }
    return;
  }

  // 7. WK Claw: triple parallel rend streaks along curved lunge
  if (sub === 'wk_claw') {
    const sweepP = easeOutQuint(p);
    const startAng = yaw - dir * half;
    const endAng = yaw + dir * half;
    const curAng = startAng + (endAng - startAng) * sweepP;
    const trailStart = startAng + (endAng - startAng) * Math.max(0, sweepP - 0.65);
    for (const rOff of [-6, 0, 6]) {
      gfx.arc(ox, oy, Math.max(14, reachPx * 0.78 + rOff), trailStart, curAng, curAng < trailStart).stroke({
        color: rOff === 0 ? 0xecfeff : 0x22d3ee,
        width: rOff === 0 ? 2.8 : 2,
        alpha: fade,
      });
      gfx.beginPath();
    }
    setSprite(ox + Math.cos(curAng) * 10, oy + Math.sin(curAng) * 10, curAng, reachPx * 0.78, 0.18);
    return;
  }

  // 8. Standard WK (wk_blade, wk_sword, wk_default) & WP (wp_club, wp_brick, wp_default) Arc Swings
  const isBrick = sub === 'wp_brick';
  const isSword = sub === 'wk_sword';
  const isWP = anim.kind === 'WP';
  const primaryCol = isBrick ? 0xf87171 : isWP ? 0xf59e0b : 0x38bdf8;
  const coreCol = isBrick ? 0xfecaca : isWP ? 0xfef3c7 : 0xe0f2fe;

  const windFrac = isSword || (isWP && !isBrick) ? 0.16 : 0.08;
  const sweepP = p < windFrac
    ? -(p / windFrac) * 0.14
    : easeOutQuint((p - windFrac) / (1 - windFrac));

  const swingHalf = anim.comboStep === 3 && !isWP ? half * 1.18 : half;
  const startAng = yaw - dir * swingHalf;
  const endAng = yaw + dir * swingHalf;
  const curAng = startAng + (endAng - startAng) * sweepP;
  const trailStart = startAng + (endAng - startAng) * Math.max(0, sweepP - 0.62);

  if (sweepP > 0) {
    drawSweptArcTrail(
      gfx,
      ox,
      oy,
      reachPx,
      reachPx * (isBrick ? 0.45 : isSword ? 0.42 : 0.52),
      trailStart,
      curAng,
      primaryCol,
      coreCol,
      fade,
    );
  }
  // WK 3rd-hit finisher adds a subtle mirrored counter-flash crescent
  if (!isWP && anim.comboStep === 3 && p > 0.25) {
    drawSweptArcTrail(gfx, ox, oy, reachPx * 0.88, reachPx * 0.58, endAng, curAng, 0xfef08a, 0xffffff, fade * 0.7);
  }

  const gripOffset = isBrick ? 12 : 9;
  const spritePx = reachPx * (isBrick ? 0.56 : isSword ? 0.92 : 0.84);
  setSprite(ox + Math.cos(curAng) * gripOffset, oy + Math.sin(curAng) * gripOffset, curAng, spritePx, isBrick ? 0.3 : 0.16);
}

interface SmoothedPos {
  x: number;
  y: number;
}

interface BurstVfxAnim {
  id: number;
  kind: 'explosion' | 'splash' | 'ripple';
  elapsedMs: number;
  durationMs: number;
  x: number;
  y: number;
  radiusM: number;
  color: number;
  baseRot: number;
  primary: Sprite;
  ring?: Sprite;
}

interface MobilityParticle {
  kind: 'wind' | 'dust';
  x: number;
  y: number;
  vx: number;
  vy: number;
  yaw: number;
  lenM: number;
  radM: number;
  life: number;
  maxLife: number;
  alpha: number;
}

function renderBurstVfxAnim(
  anim: BurstVfxAnim,
  p: number,
  sx: number,
  sy: number,
  ppm: number,
): void {
  const ease = easeOutCubic(p);
  const fade = p < 0.12 ? p / 0.12 : 1 - Math.pow((p - 0.12) / 0.88, 1.35);
  const baseDia = Math.max(20, anim.radiusM * 2 * ppm);

  anim.primary.position.set(sx, sy);
  if (anim.ring) {
    anim.ring.position.set(sx, sy);
  }

  if (anim.kind === 'explosion') {
    const coreScale = 0.28 + easeOutQuint(p) * 0.92;
    anim.primary.width = baseDia * coreScale;
    anim.primary.height = baseDia * coreScale;
    anim.primary.rotation = anim.baseRot + p * 0.35;
    anim.primary.alpha = Math.max(0, Math.min(1, fade * 1.15));
    if (anim.ring) {
      const rScale = 0.22 + ease * 1.05;
      anim.ring.width = baseDia * rScale;
      anim.ring.height = baseDia * rScale;
      anim.ring.rotation = -anim.baseRot + p * 0.55;
      anim.ring.alpha = Math.max(0, Math.min(1, (1 - p) * 1.05));
    }
    return;
  }

  if (anim.kind === 'splash') {
    const spScale = 0.25 + easeOutQuint(p) * 0.98;
    anim.primary.width = baseDia * spScale;
    anim.primary.height = baseDia * spScale;
    anim.primary.rotation = anim.baseRot + p * 0.45;
    anim.primary.alpha = Math.max(0, Math.min(1, fade));
    if (anim.ring) {
      const rScale = 0.35 + ease * 0.85;
      anim.ring.width = baseDia * rScale;
      anim.ring.height = baseDia * rScale;
      anim.ring.rotation = anim.baseRot - p * 0.3;
      anim.ring.alpha = Math.max(0, Math.min(1, (1 - p) * 0.78));
    }
    return;
  }

  // 'ripple': expanding shockwave / resonance wave
  const ripScale = 0.32 + ease * 0.88;
  anim.primary.width = baseDia * ripScale;
  anim.primary.height = baseDia * ripScale;
  anim.primary.rotation = anim.baseRot + p * 0.25;
  anim.primary.alpha = Math.max(0, Math.min(1, (1 - p) * 0.95));
}

function formatShortStatus(a: ActorView): string {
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

export class ArenaRenderer {
  private app: Application;
  private reg: SpriteRegistry = {
    groundMoonless: null,
    coverCrate: null,
    chestSupply: null,
    propCorpse: null,
    grassBushPatch: null,
    grassBushPatchV: null,
    vfxExplosionFire: null,
    vfxExplosionRing: null,
    vfxSplashBurst: null,
    vfxShockRipple: null,
    aimLobRing: null,
    aimChargeArc: null,
    aimScopeLens: null,
    aimMineRing: null,
    reticles: {},
    itemIcons: {},
    biomeGrounds: {},
    biomeCovers: {},
    archWalls: {},
    archPillars: {},
    archFloors: {},
    archProps: {},
    portraits: new Map(),
  };

  private worldLayer = new Container();
  private groundTiling: TilingSprite | null = null;
  private gridGfx = new Graphics();
  private sceneryLayer = new Container();
  private sceneryGfx = new Graphics();
  private obstacleGfx = new Graphics();
  private propLayer = new Container();
  private smokeGfx = new Graphics();
  private mineGfx = new Graphics();
  private telegraphLayer = new Container();
  private telegraphGfx = new Graphics();
  private mobilityGfx = new Graphics();
  private corpseLayer = new Container();
  private actorLayer = new Container();
  private bushLayer = new Container();
  private swingLayer = new Container();
  private vfxGfx = new Graphics();
  private fxLayer = new Container();
  private floatLayer = new Container();
  private speechLayer = new Container();
  private fogCanvas: HTMLCanvasElement | null = null;
  private fogTex: Texture | null = null;
  private fogSprite: Sprite | null = null;
  private fogGfx = new Graphics();
  private wallCapGfx = new Graphics();
  private itemSenseLayer = new Container();
  private ringGfx = new Graphics();

  private crateSprites = new Map<string, Sprite>();
  private wallSprites = new Map<string, TilingSprite>();
  private obstacleDecorSprites = new Map<string, Sprite>();
  private sceneryTileSprites = new Map<string, TilingSprite>();
  private sceneryDecorSprites = new Map<string, Sprite>();
  private bushSprites = new Map<string, Sprite>();
  private chestNodes = new Map<number, {
    root: Container;
    ring: Graphics;
    sprite: Sprite;
    badge: Text;
  }>();
  private corpseNodes = new Map<number, {
    root: Container;
    aura: Graphics;
    sprite: Sprite | null;
    label: Text;
  }>();
  private slashAnims = new Map<number, MeleeSwingAnim>();
  private seenSlashIds = new Map<number, number>();
  private burstAnims = new Map<number, BurstVfxAnim>();
  private seenBurstIds = new Map<number, number>();
  private mobilityParticles: MobilityParticle[] = [];
  private floatNodes = new Map<number, {
    root: Container;
    dmg: Text;
    tag: Text;
  }>();
  private actorNodes = new Map<number, {
    root: Container;
    ring: Graphics;
    portraitMask: Graphics;
    portrait?: Sprite;
    hpBg: Graphics;
    label: Text;
    statusLabel: Text;
    smoothed: SmoothedPos;
    history: Array<{ tick: number; x: number; y: number }>;
    lastSampleTick: number;
  }>();
  private itemNodes = new Map<number, {
    root: Container;
    aura: Graphics;
    sprite: Sprite | null;
    label: Text;
    directional: boolean;
  }>();

  public showDebugRings = false;
  private basePpm = BASE_PPM;
  private ppm = BASE_PPM;
  private userZoomed = false;
  private camX = 30;
  private camY = 30;
  private unwrappedCamX = 30;
  private unwrappedCamY = 30;
  private lastMapId = -1;
  private interpTick = 0;
  private interpInitialized = false;
  private currentBiomeId: BiomeId = 'moonless';
  private lastScreenActors: Array<{ actor: ActorView; sx: number; sy: number; r: number }> = [];
  private fogLastBaseR = -1;
  private fogLastBonusR = -1;
  private fogLastHalfRad = -1;
  private fogLastYaw = -999;
  private fogLastExtent = -1;
  private fogLastScopeR = -1;
  private fogLastScopeRelX = -9999;
  private fogLastScopeRelY = -9999;
  private fogLastSelfX = -9999;
  private fogLastSelfY = -9999;
  private fogLastMapId = -1;
  private fogLastObstacleCount = -1;
  private cursorPxX = -999;
  private cursorPxY = -999;
  private cursorHasPos = false;
  private cursorReticleVisible = false;
  private reticleGfx = new Graphics();
  private reticleLayer = new Container();
  private cursorReticleSprite: Sprite | null = null;
  private scopeLensSprite: Sprite | null = null;
  private telegraphSprites: Sprite[] = [];
  private telegraphSpriteUsed = 0;
  private reticleSpreadPx = 0;
  private reticleSpreadInit = false;
  private reticleLastWepKey = '';
  private speechBubbles = new Map<number, {
    id: number;
    actorId: number;
    mapId: number;
    x: number;
    y: number;
    expiresAtMs: number;
    fadeStartMs: number;
    text: Text;
  }>();

  constructor() {
    this.app = new Application();
  }

  async init(container: HTMLElement): Promise<void> {
    await this.app.init({
      resizeTo: container,
      antialias: true,
      backgroundColor: 0x05060a,
    });
    container.appendChild(this.app.canvas);

    this.reg = await loadArenaTextures();

    if (this.reg.groundMoonless) {
      this.groundTiling = new TilingSprite({
        texture: this.reg.groundMoonless,
        width: 5000,
        height: 5000,
      });
      this.groundTiling.anchor.set(0.5);
      this.updateGroundScale();
      this.worldLayer.addChild(this.groundTiling);
    }

    this.fogCanvas = document.createElement('canvas');
    this.fogCanvas.width = 512;
    this.fogCanvas.height = 512;
    this.fogTex = Texture.from(this.fogCanvas);
    this.fogSprite = new Sprite(this.fogTex);

    this.worldLayer.addChild(
      this.gridGfx,
      this.sceneryLayer,
      this.sceneryGfx,
      this.obstacleGfx,
      this.propLayer,
      this.corpseLayer,
      this.mineGfx,
      this.telegraphLayer,
      this.telegraphGfx,
      this.mobilityGfx,
      this.actorLayer,
      this.bushLayer,
      this.swingLayer,
      this.vfxGfx,
      this.fxLayer,
      this.floatLayer,
      this.speechLayer,
      this.smokeGfx,
      this.fogSprite,
      this.fogGfx,
      this.wallCapGfx,
      this.itemSenseLayer,
      this.ringGfx,
      this.reticleGfx,
      this.reticleLayer,
    );

    this.app.stage.addChild(this.worldLayer);
  }

  private resetTelegraphFrame(): void {
    this.telegraphGfx.clear();
    this.telegraphSpriteUsed = 0;
  }

  private placeTelegraphSprite(
    tex: Texture | null,
    x: number,
    y: number,
    diameterPx: number,
    rotation: number,
    tint: number,
    alpha: number,
    additive = true,
  ): boolean {
    if (!tex || diameterPx <= 2 || alpha <= 0.005) return false;
    let sp = this.telegraphSprites[this.telegraphSpriteUsed];
    if (!sp) {
      sp = new Sprite(tex);
      sp.anchor.set(0.5);
      this.telegraphLayer.addChild(sp);
      this.telegraphSprites.push(sp);
    } else if (sp.texture !== tex) {
      sp.texture = tex;
    }
    sp.visible = true;
    sp.position.set(x, y);
    sp.width = diameterPx;
    sp.height = diameterPx;
    sp.rotation = rotation;
    sp.tint = tint;
    sp.alpha = alpha;
    sp.blendMode = additive ? 'add' : 'normal';
    this.telegraphSpriteUsed++;
    return true;
  }

  private finalizeTelegraphFrame(): void {
    for (let i = this.telegraphSpriteUsed; i < this.telegraphSprites.length; i++) {
      this.telegraphSprites[i].visible = false;
    }
  }

  private clearActiveVfxAnims(): void {
    for (const anim of this.slashAnims.values()) {
      if (anim.sprite) {
        this.swingLayer.removeChild(anim.sprite);
        anim.sprite.destroy();
      }
    }
    this.slashAnims.clear();
    for (const anim of this.burstAnims.values()) {
      this.fxLayer.removeChild(anim.primary);
      anim.primary.destroy();
      if (anim.ring) {
        this.fxLayer.removeChild(anim.ring);
        anim.ring.destroy();
      }
    }
    this.burstAnims.clear();
  }

  destroy(): void {
    this.clearActiveVfxAnims();
    this.seenSlashIds.clear();
    this.seenBurstIds.clear();
    this.mobilityParticles = [];
    this.bushSprites.clear();
    this.crateSprites.clear();
    this.wallSprites.clear();
    this.obstacleDecorSprites.clear();
    this.sceneryTileSprites.clear();
    this.sceneryDecorSprites.clear();
    this.telegraphSprites = [];
    this.telegraphSpriteUsed = 0;
    this.cursorReticleSprite = null;
    this.scopeLensSprite = null;
    this.clearSpeechBubbles();
    this.fogTex?.destroy(true);
    this.fogTex = null;
    this.fogCanvas = null;
    this.fogSprite = null;
    this.app.destroy(true, { children: true });
  }

  resize(): void {
    if (this.app?.renderer) {
      this.app.resize();
    }
  }

  setViewportBasePpm(canvasHeightPx: number | null): number {
    const nextBase =
      canvasHeightPx != null && canvasHeightPx > 0
        ? Math.max(18, Math.min(BASE_PPM, Math.round(canvasHeightPx / 28)))
        : BASE_PPM;
    this.basePpm = nextBase;
    if (!this.userZoomed) {
      this.ppm = nextBase;
      this.updateGroundScale();
    }
    return this.getZoomPct();
  }

  zoomBy(deltaPpm: number): number {
    this.userZoomed = true;
    this.ppm = Math.max(MIN_PPM, Math.min(MAX_PPM, this.ppm + deltaPpm));
    this.updateGroundScale();
    return this.getZoomPct();
  }

  resetZoom(): number {
    this.userZoomed = false;
    this.ppm = this.basePpm;
    this.updateGroundScale();
    return this.getZoomPct();
  }

  getZoomPct(): number {
    return Math.round((this.ppm / this.basePpm) * 100);
  }

  private updateGroundScale(): void {
    if (!this.groundTiling || !this.groundTiling.texture) return;
    const texW = Math.max(1, this.groundTiling.texture.width);
    const tileScale = (6 * this.ppm) / texW;
    this.groundTiling.tileScale.set(tileScale, tileScale);
  }

  getAimYawFromScreen(clientX: number, clientY: number): number {
    const rect = this.app.canvas.getBoundingClientRect();
    const sx = clientX - rect.left - rect.width * 0.5;
    const sy = clientY - rect.top - rect.height * 0.5;
    return Math.atan2(sy, sx);
  }

  getAimDistMetersFromScreen(clientX: number, clientY: number): number {
    const rect = this.app.canvas.getBoundingClientRect();
    const sx = clientX - rect.left - rect.width * 0.5;
    const sy = clientY - rect.top - rect.height * 0.5;
    return Math.hypot(sx, sy) / this.ppm;
  }

  setCursorFromScreen(clientX: number, clientY: number): void {
    const rect = this.app.canvas.getBoundingClientRect();
    this.cursorPxX = clientX - rect.left;
    this.cursorPxY = clientY - rect.top;
    this.cursorHasPos = true;
  }

  setCursorReticleVisible(visible: boolean): void {
    this.cursorReticleVisible = visible;
    if (!visible && this.cursorReticleSprite) {
      this.cursorReticleSprite.visible = false;
    }
  }

  hitTestEnemyAtScreen(clientX: number, clientY: number): ActorView | null {
    const rect = this.app.canvas.getBoundingClientRect();
    const px = clientX - rect.left;
    const py = clientY - rect.top;
    let best: ActorView | null = null;
    let bestD2 = Infinity;
    for (const entry of this.lastScreenActors) {
      const hitR = entry.r + 12;
      const dx = px - entry.sx;
      const dy = py - entry.sy;
      const d2 = dx * dx + dy * dy;
      if (d2 <= hitR * hitR && d2 < bestD2) {
        bestD2 = d2;
        best = entry.actor;
      }
    }
    return best;
  }

  render(snap: WorldSnapshot, predictedSelf?: { x: number; y: number }, dtSec = 1 / 60): void {
    const sw = this.app.screen.width;
    const sh = this.app.screen.height;
    const ppm = this.ppm;
    const selfX = predictedSelf?.x ?? snap.self.x;
    const selfY = predictedSelf?.y ?? snap.self.y;

    const biome = getBiomeForMap(snap.mapId);
    if (biome.id !== this.currentBiomeId || snap.mapId !== this.lastMapId) {
      this.currentBiomeId = biome.id;
      if (this.groundTiling) {
        const nextGround = this.reg.biomeGrounds[biome.id] ?? this.reg.groundMoonless;
        if (nextGround && this.groundTiling.texture !== nextGround) {
          this.groundTiling.texture = nextGround;
          this.updateGroundScale();
        }
      }
    }

    if (snap.mapId !== this.lastMapId) {
      this.lastMapId = snap.mapId;
      this.clearActiveVfxAnims();
      this.camX = selfX;
      this.camY = selfY;
      this.unwrappedCamX = selfX;
      this.unwrappedCamY = selfY;
      this.interpInitialized = false;
      for (const node of this.actorNodes.values()) {
        node.history.length = 0;
        node.lastSampleTick = -1;
      }
    } else {
      const camAlpha = 1 - Math.exp(-22 * Math.max(0.001, Math.min(0.1, dtSec)));
      const dxCam = wrapDelta(selfX - this.camX, MAP_SIZE) * camAlpha;
      const dyCam = wrapDelta(selfY - this.camY, MAP_SIZE) * camAlpha;
      this.unwrappedCamX += dxCam;
      this.unwrappedCamY += dyCam;
      this.camX = wrapCoord(this.camX + dxCam, MAP_SIZE);
      this.camY = wrapCoord(this.camY + dyCam, MAP_SIZE);
    }

    const INTERP_DELAY_TICKS = 2.4;
    const targetTick = snap.tick - INTERP_DELAY_TICKS;
    const clampedDt = Math.max(0.001, Math.min(0.1, dtSec));
    if (!this.interpInitialized || Math.abs(targetTick - this.interpTick) > 6) {
      this.interpTick = targetTick;
      this.interpInitialized = true;
    } else {
      this.interpTick += clampedDt * 30;
      this.interpTick += (targetTick - this.interpTick) * Math.min(1, clampedDt * 6.0);
    }

    const toScreenX = (wx: number) => sw * 0.5 + wrapDelta(wx - this.camX, MAP_SIZE) * ppm;
    const toScreenY = (wy: number) => sh * 0.5 + wrapDelta(wy - this.camY, MAP_SIZE) * ppm;

    if (this.groundTiling) {
      this.groundTiling.position.set(sw * 0.5, sh * 0.5);
      this.groundTiling.tilePosition.set(-this.unwrappedCamX * ppm, -this.unwrappedCamY * ppm);
    }

    this.gridGfx.clear();
    for (let m = 0; m < MAP_SIZE; m += 10) {
      const gx = toScreenX(m);
      const gy = toScreenY(m);
      this.gridGfx.moveTo(gx, 0).lineTo(gx, sh).stroke({ color: biome.gridColor, width: m === 0 ? 2 : 1, alpha: m === 0 ? 0.48 : 0.24 });
      this.gridGfx.moveTo(0, gy).lineTo(sw, gy).stroke({ color: biome.gridColor, width: m === 0 ? 2 : 1, alpha: m === 0 ? 0.48 : 0.24 });
    }

    const nowMs = performance.now();
    const nowSec = nowMs * 0.001;
    this.renderScenery(snap, toScreenX, toScreenY, ppm, nowSec);
    this.syncObstacles(snap, toScreenX, toScreenY, ppm);
    this.syncBushes(snap, selfX, selfY, toScreenX, toScreenY, ppm);
    this.syncChests(snap, toScreenX, toScreenY, ppm);
    this.syncCorpses(snap, toScreenX, toScreenY, ppm);

    this.mineGfx.clear();
    this.resetTelegraphFrame();
    const MINE_RING_RIM = 0.8533;
    const LOB_RING_RIM = 0.8594;

    for (const m of snap.mines ?? []) {
      const mx = toScreenX(m.x);
      const my = toScreenY(m.y);
      const elemCol = (m.elem && ELEM_HEX[m.elem]) || 0xdc2626;
      if (m.armed) {
        if (this.showDebugRings) {
          const rPx = m.radiusM * ppm;
          if (!this.placeTelegraphSprite(this.reg.aimMineRing, mx, my, (rPx / MINE_RING_RIM) * 2, nowSec * 0.25, elemCol, 0.44, true)) {
            drawDashedCircle(this.telegraphGfx, mx, my, rPx, 16, 0.55, { color: elemCol, width: 1.2, alpha: 0.36 });
          }
        }
        this.mineGfx.circle(mx, my, 7.5).fill({ color: elemCol, alpha: 0.9 }).stroke({ color: 0xfef08a, width: 1.6 });
        this.mineGfx.circle(mx, my, 11.5).stroke({ color: elemCol, width: 1.1, alpha: 0.45 });
      } else {
        this.mineGfx.circle(mx, my, 8.5).stroke({ color: elemCol, width: 1.6, alpha: 0.85 });
        drawArcProgress(this.mineGfx, mx, my, 12.5, m.armPct, { color: 0xfde047, width: 2.2 });
      }
    }
    // Natural & deployed round traps (hollow crimson bracket ring, zero opaque floor fill)
    for (const tr of snap.traps ?? []) {
      const tx = toScreenX(tr.x);
      const ty = toScreenY(tr.y);
      const blastPx = Math.max(8, tr.radiusM * ppm);
      const pulse = 0.56 + 0.14 * Math.sin(nowSec * 3.6 + tr.id);
      if (!this.placeTelegraphSprite(this.reg.aimMineRing, tx, ty, (blastPx / MINE_RING_RIM) * 2, -nowSec * 0.35, 0xf87171, pulse, true)) {
        drawDashedCircle(this.telegraphGfx, tx, ty, blastPx, 8, 0.5, { color: 0xf87171, width: 1.4, alpha: pulse });
      }
      // Subtle crisp center trigger diamond
      const cr = 4.2;
      this.mineGfx
        .moveTo(tx, ty - cr).lineTo(tx + cr, ty).lineTo(tx, ty + cr).lineTo(tx - cr, ty).closePath()
        .fill({ color: 0xef4444, alpha: 0.86 })
        .stroke({ color: 0xfecaca, width: 1.0, alpha: 0.9 });
    }

    const renderSelf = { ...snap.self, x: selfX, y: selfY };
    const visibleActors = [renderSelf, ...(snap.actors ?? [])];
    this.syncMobilityFX(visibleActors, dtSec, toScreenX, toScreenY, ppm);
    this.syncActors(visibleActors, snap.tick, snap.self.id, snap.self.teamId ?? '', toScreenX, toScreenY, ppm);

    this.vfxGfx.clear();
    const sxSelf = toScreenX(selfX);
    const sySelf = toScreenY(selfY);
    const selfFootR = Math.max(12, (snap.self.radiusM || 0.42) * ppm);

    // Helper: sleek directional chevron along yaw (used for WP dash & WC straight throw)
    const drawGuideChevron = (cx: number, cy: number, yaw: number, sizePx: number, color: number, alpha: number, width = 1.6) => {
      const fx = Math.cos(yaw), fy = Math.sin(yaw);
      const rx = -fy, ry = fx;
      const tipX = cx + fx * sizePx * 0.55;
      const tipY = cy + fy * sizePx * 0.55;
      const tailX = cx - fx * sizePx * 0.45;
      const tailY = cy - fy * sizePx * 0.45;
      this.telegraphGfx
        .moveTo(tailX + rx * sizePx * 0.72, tailY + ry * sizePx * 0.72)
        .lineTo(tipX, tipY)
        .lineTo(tailX - rx * sizePx * 0.72, tailY - ry * sizePx * 0.72)
        .stroke({ color, width, alpha });
    };

    // WP charge live attack telegraph (1:1 exact hitbox geometry per subclass, zero opaque interior fills)
    if (snap.self.attackCharging) {
      const pct = Math.max(0, Math.min(1, snap.self.attackChargePct ?? 0));
      const full = pct >= 0.999;
      const wc = snap.self.weaponClass || '';
      const yaw = snap.self.aimYaw;
      const fx = Math.cos(yaw), fy = Math.sin(yaw);
      const previewCol = full ? 0xfef08a : 0xfbbf24;
      const pulse = full ? 0.86 + 0.10 * Math.sin(nowSec * 12) : 0.62 + 0.18 * pct;

      // Compact radial charge progress arc hugging player's feet
      drawArcProgress(this.telegraphGfx, sxSelf, sySelf, selfFootR + 9, pct, {
        color: previewCol,
        width: full ? 2.4 : 1.8,
        alpha: full ? 0.92 : 0.76,
      });

      if (wc === 'wp_heavy_club') {
        // Exact server melee_rect hitbox: len = (0.30 + 0.70*pct) * 2.4m, width = max(0.45m, 1.4m*(0.30 + 0.70*pct))
        const len = (0.30 + 0.70 * pct) * 2.4 * ppm;
        const widthM = Math.max(0.45, 1.4 * (0.30 + 0.70 * pct));
        const halfW = widthM * 0.5 * ppm;
        const rx = -fy * halfW, ry = fx * halfW;
        const maxLen = 2.4 * ppm;
        const maxHalfW = 0.7 * ppm;
        const mrx = -fy * maxHalfW, mry = fx * maxHalfW;

        // Subtle max-charge corner reference ticks while charging (< 100%)
        if (!full) {
          const tick = 8;
          this.telegraphGfx
            .moveTo(sxSelf + fx * (maxLen - tick) + mrx, sySelf + fy * (maxLen - tick) + mry)
            .lineTo(sxSelf + fx * maxLen + mrx, sySelf + fy * maxLen + mry)
            .lineTo(sxSelf + fx * maxLen + mrx * 0.72, sySelf + fy * maxLen + mry * 0.72)
            .moveTo(sxSelf + fx * (maxLen - tick) - mrx, sySelf + fy * (maxLen - tick) - mry)
            .lineTo(sxSelf + fx * maxLen - mrx, sySelf + fy * maxLen - mry)
            .lineTo(sxSelf + fx * maxLen - mrx * 0.72, sySelf + fy * maxLen - mry * 0.72)
            .stroke({ color: 0xe2e8f0, width: 1.0, alpha: 0.22 });
        }

        // Exact hollow rectangle rails from origin to len
        this.telegraphGfx
          .moveTo(sxSelf + rx, sySelf + ry)
          .lineTo(sxSelf + fx * len + rx, sySelf + fy * len + ry)
          .moveTo(sxSelf - rx, sySelf - ry)
          .lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
          .stroke({ color: previewCol, width: full ? 1.3 : 1.0, alpha: full ? 0.50 : 0.30 });

        // Crisp luminous leading slam edge + corner brackets (pure rectangular silhouette, no circular arc)
        const capBack = Math.min(12, len * 0.28);
        this.telegraphGfx
          .moveTo(sxSelf + fx * len + rx, sySelf + fy * len + ry)
          .lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
          .stroke({ color: previewCol, width: full ? 4.6 : 3.0, alpha: pulse * 0.28 });
        this.telegraphGfx
          .moveTo(sxSelf + fx * (len - capBack) + rx, sySelf + fy * (len - capBack) + ry)
          .lineTo(sxSelf + fx * len + rx, sySelf + fy * len + ry)
          .lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
          .lineTo(sxSelf + fx * (len - capBack) - rx, sySelf + fy * (len - capBack) - ry)
          .stroke({ color: full ? 0xfefce8 : previewCol, width: full ? 2.1 : 1.5, alpha: pulse });
        // Tiny center leading diamond on the slam edge
        const dr = full ? 3.8 : 2.8;
        const tipX = sxSelf + fx * len;
        const tipY = sySelf + fy * len;
        this.telegraphGfx
          .moveTo(tipX + fx * dr, tipY + fy * dr)
          .lineTo(tipX - fy * dr, tipY + fx * dr)
          .lineTo(tipX - fx * dr, tipY - fy * dr)
          .lineTo(tipX + fy * dr, tipY - fx * dr)
          .closePath()
          .fill({ color: full ? 0xfefce8 : previewCol, alpha: pulse });
      } else if (wc === 'wp_gauntlet') {
        // Exact server melee_dash hitbox:
        // pct < 0.20 -> no dash, 105-deg 1.35m sector from self
        // pct >= 0.20 -> dash forward 1.5m*pct (0.85m half-width lane) + 105-deg 1.35m forward sector from dash endpoint
        const willDash = pct >= 0.20;
        const dashPx = willDash ? (1.5 * pct) * ppm : 0;
        const ex = sxSelf + fx * dashPx;
        const ey = sySelf + fy * dashPx;

        if (willDash && dashPx > 4) {
          // Subtle dash lane whiskers (0.85m half-width corridor) + animated dash chevrons
          const laneHalf = 0.65 * ppm;
          const rx = -fy * laneHalf, ry = fx * laneHalf;
          this.telegraphGfx
            .moveTo(sxSelf + rx, sySelf + ry)
            .lineTo(ex + rx, ey + ry)
            .moveTo(sxSelf - rx, sySelf - ry)
            .lineTo(ex - rx, ey - ry)
            .stroke({ color: previewCol, width: 1.0, alpha: full ? 0.34 : 0.22 });

          const chevCount = dashPx > 32 ? 3 : dashPx > 16 ? 2 : 1;
          for (let ci = 0; ci < chevCount; ci++) {
            const u = ((ci + 0.5) / chevCount + ((nowSec * 1.8) % 1) * (1 / chevCount)) % 1;
            const d = Math.max(selfFootR * 0.6, u * dashPx);
            if (d < dashPx - 3) {
              drawGuideChevron(sxSelf + fx * d, sySelf + fy * d, yaw, 5.5, previewCol, 0.54 * (1 - u * 0.3), 1.4);
            }
          }
          // Crisp small diamond marking exact dash landing center
          const dr = 3.5;
          this.telegraphGfx
            .moveTo(ex, ey - dr).lineTo(ex + dr, ey).lineTo(ex, ey + dr).lineTo(ex - dr, ey).closePath()
            .stroke({ color: previewCol, width: 1.2, alpha: 0.72 });
        }

        // Exact 105-degree 1.35m forward strike sector from dash landing point
        drawExactCrescentArc(this.telegraphGfx, ex, ey, 1.35 * ppm, yaw, 105, previewCol, pulse, full);
      } else if (wc === 'wp_whip') {
        // Exact server melee_whip hitbox: arcDeg=130, <100% hits inner 0..0.90m, 100% hits outer annulus 0.90m..3.0m
        const half = (130 * 0.5 * Math.PI) / 180;
        const fullR = 3.0 * ppm;
        const nearR = 0.9 * ppm;
        if (!full) {
          drawExactCrescentArc(this.telegraphGfx, sxSelf, sySelf, nearR, yaw, 130, 0xfb923c, 0.78, false);
          drawDashedArc(this.telegraphGfx, sxSelf, sySelf, fullR, yaw, 130, 8, 0.48, { color: 0xe2e8f0, width: 1.1, alpha: 0.24 });
        } else {
          drawExactCrescentArc(this.telegraphGfx, sxSelf, sySelf, fullR, yaw, 130, 0xfef08a, pulse, true);
          drawDashedArc(this.telegraphGfx, sxSelf, sySelf, nearR, yaw, 130, 5, 0.45, { color: 0x94a3b8, width: 1.1, alpha: 0.36 });
          // Delicate side rays spanning strictly between deadzone nearR and outer fullR at exact +/-65 deg
          for (const side of [-1, 1]) {
            const ang = yaw + side * half;
            this.telegraphGfx
              .moveTo(sxSelf + Math.cos(ang) * nearR, sySelf + Math.sin(ang) * nearR)
              .lineTo(sxSelf + Math.cos(ang) * fullR, sySelf + Math.sin(ang) * fullR);
          }
          this.telegraphGfx.stroke({ color: 0xfef08a, width: 1.1, alpha: 0.34 });
        }
      } else if (wc === 'wp_brick') {
        // Exact server melee_brick hitbox: fixed 1.45m reach, exact 100-deg cone
        const rng = 1.45 * ppm;
        drawExactCrescentArc(this.telegraphGfx, sxSelf, sySelf, rng, yaw, 100, previewCol, pulse, full);
        if (full) {
          // Subtle outer apex pip indicating 2.0s full-power chase window is primed
          const tipX = sxSelf + fx * (rng + 5);
          const tipY = sySelf + fy * (rng + 5);
          this.telegraphGfx.circle(tipX, tipY, 2.6).fill({ color: 0xfefce8, alpha: pulse });
        }
      } else if (wc === 'wp_club') {
        // Exact server wp_club hitbox: growing (0.30 + 0.70*pct) * 2.2m, exact 115-deg cone
        const rng = (0.30 + 0.70 * pct) * 2.2 * ppm;
        if (!full) {
          drawDashedArc(this.telegraphGfx, sxSelf, sySelf, 2.2 * ppm, yaw, 115, 7, 0.44, { color: 0xe2e8f0, width: 1.0, alpha: 0.18 });
        }
        drawExactCrescentArc(this.telegraphGfx, sxSelf, sySelf, rng, yaw, 115, previewCol, pulse, full);
      } else {
        // Fallback wp_default: 2.0m reach, 105-deg cone
        drawExactCrescentArc(this.telegraphGfx, sxSelf, sySelf, 2.0 * ppm, yaw, 105, previewCol, pulse, full);
      }
    }

    // WC reverse slingshot aim guidance (ultra-clean low-obstruction tactical design, zero solid boxes/lines)
    if (snap.self.aimingThrow) {
      const pullDist = snap.self.aimDistM ?? 4.0;
      const yaw = snap.self.aimYaw;
      const fx = Math.cos(yaw), fy = Math.sin(yaw);
      const isLob = snap.self.weaponClass === 'wc_lob';
      const targetDist = isLob ? Math.max(1.8, Math.min(12.0, pullDist * 2.0)) : 11.5;

      // 1. Delicate beaded pullback tension anchor (behind player, fading out cleanly)
      const pullPx = Math.min(pullDist * ppm, 5.5 * ppm);
      const backX = sxSelf - fx * pullPx;
      const backY = sySelf - fy * pullPx;
      const beadCount = 4;
      for (let bi = 1; bi <= beadCount; bi++) {
        const u = bi / (beadCount + 1);
        const bx = sxSelf - fx * (pullPx * u);
        const by = sySelf - fy * (pullPx * u);
        this.telegraphGfx
          .circle(bx, by, 1.4 + u * 0.9)
          .fill({ color: 0xfde68a, alpha: 0.18 + u * 0.26 });
      }
      // Crisp tiny antique-gold diamond anchor at pullback grip
      const gr = 4.6;
      this.telegraphGfx
        .moveTo(backX, backY - gr).lineTo(backX + gr, backY).lineTo(backX, backY + gr).lineTo(backX - gr, backY).closePath()
        .stroke({ color: 0xfde68a, width: 1.3, alpha: 0.68 });

      if (isLob) {
        // 2a. Lobbed throw: sparse luminous arc pearls + hollow ornamental landing reticle (zero opaque fill/rails!)
        const tx = wrapCoord(selfX + fx * targetDist, MAP_SIZE);
        const ty = wrapCoord(selfY + fy * targetDist, MAP_SIZE);
        const ex = toScreenX(tx);
        const ey = toScreenY(ty);
        const peakHPx = Math.max(1.4, Math.min(3.4, targetDist * 0.26)) * ppm;
        const dx = ex - sxSelf;
        const dy = ey - sySelf;
        const pearlCount = Math.max(5, Math.min(9, Math.round(targetDist * 0.85)));
        const phaseShift = (nowSec * 1.15) % 1;
        for (let pi = 0; pi < pearlCount; pi++) {
          const u = (pi + 0.35 + phaseShift * 0.65) / (pearlCount + 0.4);
          if (u <= 0.08 || u >= 0.95) continue;
          const ax = sxSelf + dx * u;
          const ay = sySelf + dy * u - 4 * u * (1 - u) * peakHPx;
          const arcWeight = Math.sin(u * Math.PI);
          const pr = 1.6 + arcWeight * 1.4;
          const pAlpha = 0.20 + arcWeight * 0.38;
          this.vfxGfx.circle(ax, ay, pr + 1.4).fill({ color: 0xf59e0b, alpha: pAlpha * 0.32 });
          this.vfxGfx.circle(ax, ay, pr).fill({ color: 0xfef3c7, alpha: pAlpha });
        }

        // Hollow ornate golden landing ring centered on exact 1.8m splash boundary
        const splashR = 1.8 * ppm;
        const ringAlpha = 0.72 + 0.12 * Math.sin(nowSec * 5.0);
        if (!this.placeTelegraphSprite(this.reg.aimLobRing, ex, ey, (splashR / LOB_RING_RIM) * 2, nowSec * 0.55, 0xfde68a, ringAlpha, true)) {
          drawDashedCircle(this.telegraphGfx, ex, ey, splashR, 16, 0.58, { color: 0xfbbf24, width: 1.5, alpha: ringAlpha });
        }
        // Subtle crisp center impact pip
        this.telegraphGfx
          .circle(ex, ey, 2.3)
          .fill({ color: 0xfef9c3, alpha: 0.88 });
      } else {
        // 2b. Flat/Card throw: sleek compact tapered ray + 3 flowing forward chevrons (NO giant 11.5m filled box!)
        const guideLenPx = Math.min(4.8, targetDist) * ppm;
        const startPx = selfFootR + 7;
        const raySegs = 6;
        for (let si = 0; si < raySegs; si++) {
          const u0 = si / raySegs;
          const u1 = (si + 1) / raySegs;
          const d0 = startPx + (guideLenPx - startPx) * u0;
          const d1 = startPx + (guideLenPx - startPx) * u1;
          const fade = (1 - u0) * (1 - u0);
          this.telegraphGfx
            .moveTo(sxSelf + fx * d0, sySelf + fy * d0)
            .lineTo(sxSelf + fx * d1, sySelf + fy * d1)
            .stroke({ color: 0xfde68a, width: 1.4 - u0 * 0.5, alpha: 0.44 * fade });
        }
        // Whisper-fine muzzle lane whiskers near player showing throw corridor width
        const rx = -fy * (0.28 * ppm);
        const ry = fx * (0.28 * ppm);
        const w0 = startPx + 4;
        const w1 = Math.min(guideLenPx * 0.48, startPx + 1.7 * ppm);
        if (w1 > w0 + 4) {
          this.telegraphGfx
            .moveTo(sxSelf + fx * w0 + rx, sySelf + fy * w0 + ry)
            .lineTo(sxSelf + fx * w1 + rx, sySelf + fy * w1 + ry)
            .moveTo(sxSelf + fx * w0 - rx, sySelf + fy * w0 - ry)
            .lineTo(sxSelf + fx * w1 - rx, sySelf + fy * w1 - ry)
            .stroke({ color: 0xfbbf24, width: 1.0, alpha: 0.22 });
        }
        // 3 graceful forward chevrons drifting smoothly along throw axis
        const flow = (nowSec * 1.45) % 1;
        for (let ci = 0; ci < 3; ci++) {
          const u = ((ci + flow) / 3);
          const distPx = startPx + u * (guideLenPx - startPx);
          const edgeFade = Math.sin(u * Math.PI);
          drawGuideChevron(
            sxSelf + fx * distPx,
            sySelf + fy * distPx,
            yaw,
            6.5 - u * 1.4,
            0xfef08a,
            0.68 * edgeFade,
            1.6,
          );
        }
      }
    }

    for (const p of snap.projectiles ?? []) {
      const px = toScreenX(p.x);
      const py = toScreenY(p.y);
      if (p.lobbed && p.targetX !== undefined && p.targetY !== undefined) {
        const tx = toScreenX(p.targetX);
        const ty = toScreenY(p.targetY);
        const prog = Math.max(0, Math.min(1, p.arcProgress ?? 0.5));
        const groundSpanM = Math.max(1.8, Math.hypot(wrapDelta(p.targetX - (p.startX ?? p.x), MAP_SIZE), wrapDelta(p.targetY - (p.startY ?? p.y), MAP_SIZE)));
        const peakHPx = Math.max(1.5, Math.min(3.8, groundSpanM * 0.30)) * ppm;
        const heightFrac = 4 * prog * (1 - prog);
        const elevPx = heightFrac * peakHPx;

        // 1. Clean moving elliptical ground shadow directly below the elevated projectile (zero trajectory spaghetti)
        const shadowRx = Math.max(4, (7.5 - 3.0 * heightFrac) * (ppm / BASE_PPM));
        this.telegraphGfx.ellipse(px, py, shadowRx, shadowRx * 0.52).fill({ color: 0x020617, alpha: 0.48 });

        // 2. Refined hollow landing ring (focuses cleanly as projectile descends)
        if (p.landRadiusM) {
          const rPx = p.landRadiusM * ppm;
          const ringAlpha = 0.26 + prog * 0.46;
          if (!this.placeTelegraphSprite(this.reg.aimLobRing, tx, ty, (rPx / LOB_RING_RIM) * 2, nowSec * 0.9 + p.id, 0xfb923c, ringAlpha, true)) {
            drawDashedCircle(this.telegraphGfx, tx, ty, rPx, 12, 0.55, { color: 0xfb923c, width: 1.4, alpha: ringAlpha });
          }
          // Delicate shrinking inner countdown ring showing imminent impact
          const innerR = Math.max(3, rPx * (1 - prog * 0.85));
          this.telegraphGfx.circle(tx, ty, innerR).stroke({ color: 0xfef08a, width: 1.0, alpha: 0.16 + prog * 0.34 });
        }
        drawStyledProjectileFX(this.vfxGfx, p, px, py - elevPx, ppm, nowSec);
      } else {
        drawStyledProjectileFX(this.vfxGfx, p, px, py, ppm, nowSec);
        if ((p.kind === 'thrown' || p.kind === 'cannon' || p.kind === 'wf_orb') && p.targetX !== undefined && p.targetY !== undefined && p.landRadiusM) {
          const ringCol = p.kind === 'cannon' ? 0xf87171 : 0xfbbf24;
          const rPx = p.landRadiusM * ppm;
          const tx = toScreenX(p.targetX);
          const ty = toScreenY(p.targetY);
          if (!this.placeTelegraphSprite(this.reg.aimLobRing, tx, ty, (rPx / LOB_RING_RIM) * 2, nowSec * 0.8 + p.id, ringCol, 0.46, true)) {
            drawDashedCircle(this.telegraphGfx, tx, ty, rPx, 12, 0.5, { color: ringCol, width: 1.3, alpha: 0.42 });
          }
        }
      }
    }
    this.finalizeTelegraphFrame();

    const actorScreenPos = new Map<number, { sx: number; sy: number }>();
    for (const sa of this.lastScreenActors) {
      actorScreenPos.set(sa.actor.id, { sx: sa.sx, sy: sa.sy });
    }

    const activeSnapSlashIds = new Set<number>();
    for (const s of snap.slashes ?? []) {
      activeSnapSlashIds.add(s.id);
      const sx = toScreenX(s.x);
      const sy = toScreenY(s.y);
      if (s.kind === 'explosion' || s.kind === 'mini_explosion' || s.kind === 'WC_land' || s.kind === 'wf_charge' || s.kind === 'song_ring') {
        if (!this.burstAnims.has(s.id) && !this.seenBurstIds.has(s.id)) {
          this.seenBurstIds.set(s.id, nowMs);
          const isLargeExp = s.kind === 'explosion';
          const isSplash = s.kind === 'mini_explosion' || s.kind === 'WC_land';
          const isRipple = s.kind === 'song_ring' || s.kind === 'wf_charge';
          const defaultCol = s.kind === 'song_ring' ? 0xf472b6 : s.kind === 'wf_charge' ? 0xfacc15 : s.kind === 'WC_land' ? 0xfb923c : 0xf97316;
          const col = parseHexColor(s.color, defaultCol);
          const primaryTex = isLargeExp
            ? (this.reg.vfxExplosionFire ?? this.reg.vfxSplashBurst)
            : isSplash
              ? (this.reg.vfxSplashBurst ?? this.reg.vfxExplosionFire)
              : (this.reg.vfxShockRipple ?? this.reg.vfxExplosionRing);
          const ringTex = isLargeExp ? this.reg.vfxExplosionRing : isSplash ? (this.reg.vfxExplosionRing ?? this.reg.vfxShockRipple) : null;
          if (primaryTex) {
            const primary = new Sprite(primaryTex);
            primary.anchor.set(0.5);
            primary.blendMode = isLargeExp || isSplash || s.kind === 'wf_charge' ? 'add' : 'normal';
            if (!isLargeExp || col !== 0xf97316) {
              primary.tint = col;
            }
            this.fxLayer.addChild(primary);
            let ring: Sprite | undefined;
            if (ringTex) {
              ring = new Sprite(ringTex);
              ring.anchor.set(0.5);
              ring.blendMode = 'add';
              ring.tint = col;
              this.fxLayer.addChild(ring);
            }
            const durMs = Math.max(
              isLargeExp ? 360 : isRipple ? 650 : 280,
              Math.round((s.ttl || 0.28) * 1000),
            );
            this.burstAnims.set(s.id, {
              id: s.id,
              kind: isLargeExp ? 'explosion' : isSplash ? 'splash' : 'ripple',
              elapsedMs: 0,
              durationMs: durMs,
              x: s.x,
              y: s.y,
              radiusM: Math.max(0.5, s.radiusM || 1.2),
              color: col,
              baseRot: ((s.id * 97) % 360) * (Math.PI / 180),
              primary,
              ring,
            });
          }
        }
      } else if (s.kind === 'WF_wave' || s.kind === 'beam') {
        drawOrientedBeamFX(this.vfxGfx, s, sx, sy, ppm);
      } else if (s.kind === 'deflect') {
        const half = (s.arcDeg * 0.5 * Math.PI) / 180;
        const alpha = Math.min(1, s.ttl * 2.5);
        this.vfxGfx
          .arc(sx, sy, s.radiusM * ppm, s.yaw - half, s.yaw + half)
          .stroke({ color: 0x38bdf8, width: 4, alpha })
          .stroke({ color: 0xe0f2fe, width: 1.5, alpha: alpha * 0.9 });
        this.vfxGfx.beginPath();
      } else if (s.kind === 'WK' || s.kind === 'WP' || s.kind === 'WN' || s.kind === 'gunbutt') {
        let anim = this.slashAnims.get(s.id);
        if (!anim && !this.seenSlashIds.has(s.id)) {
          this.seenSlashIds.set(s.id, nowMs);
          const tex = resolveSwingWeaponTexture(this.reg, s.subKind, s.kind);
          let spr: Sprite | undefined;
          if (tex && s.kind !== 'WN' && s.subKind !== 'wn_unarmed') {
            spr = new Sprite(tex);
            spr.visible = false;
            this.swingLayer.addChild(spr);
          }
          const nominalMs = s.subKind === 'wp_heavy_club' || s.kind === 'gunbutt' ? 260 : 220;
          anim = {
            id: s.id,
            ownerId: s.ownerId,
            kind: s.kind,
            subKind: s.subKind || '',
            comboStep: s.comboStep ?? 1,
            elapsedMs: 0,
            durationMs: Math.max(nominalMs, Math.round((s.ttl || 0.22) * 1000)),
            x: s.x,
            y: s.y,
            yaw: s.yaw,
            minRadiusM: s.minRadiusM ?? 0,
            radiusM: s.radiusM,
            widthM: s.widthM ?? 0,
            arcDeg: s.arcDeg,
            color: parseHexColor(s.color, 0x38bdf8),
            sprite: spr,
          };
          this.slashAnims.set(s.id, anim);
        } else if (anim) {
          anim.x = s.x;
          anim.y = s.y;
        }
      }
    }

    // Prune expired dedupe IDs once absent from active snapshots and animations
    if (this.seenSlashIds.size > 64) {
      for (const [id, seenAt] of this.seenSlashIds.entries()) {
        if (nowMs - seenAt > 5000 && !activeSnapSlashIds.has(id) && !this.slashAnims.has(id)) {
          this.seenSlashIds.delete(id);
        }
      }
    }
    if (this.seenBurstIds.size > 64) {
      for (const [id, seenAt] of this.seenBurstIds.entries()) {
        if (nowMs - seenAt > 5000 && !activeSnapSlashIds.has(id) && !this.burstAnims.has(id)) {
          this.seenBurstIds.delete(id);
        }
      }
    }

    // Step animation clocks with bounded dt so brief frame hitches never snap/skip swings
    const animDtMs = Math.min(45, clampedDt * 1000);

    // Drive all active melee & gun-butt swing controllers smoothly at 60fps
    for (const [id, anim] of this.slashAnims.entries()) {
      const p = Math.max(0, Math.min(1, anim.elapsedMs / anim.durationMs));
      const ownerPos = actorScreenPos.get(anim.ownerId);
      const ox = ownerPos ? ownerPos.sx : toScreenX(anim.x);
      const oy = ownerPos ? ownerPos.sy : toScreenY(anim.y);
      renderMeleeSwingAnim(this.vfxGfx, anim, p, ox, oy, ppm);
      anim.elapsedMs += animDtMs;
      if (anim.elapsedMs >= anim.durationMs) {
        if (anim.sprite) {
          this.swingLayer.removeChild(anim.sprite);
          anim.sprite.destroy();
        }
        this.slashAnims.delete(id);
      }
    }

    // Drive animated explosion fireball, shockwave, splash, and ripple sprites cleanly at 60fps
    for (const [id, anim] of this.burstAnims.entries()) {
      const p = Math.max(0, Math.min(1, anim.elapsedMs / anim.durationMs));
      renderBurstVfxAnim(anim, p, toScreenX(anim.x), toScreenY(anim.y), ppm);
      anim.elapsedMs += animDtMs;
      if (anim.elapsedMs >= anim.durationMs) {
        this.fxLayer.removeChild(anim.primary);
        anim.primary.destroy();
        if (anim.ring) {
          this.fxLayer.removeChild(anim.ring);
          anim.ring.destroy();
        }
        this.burstAnims.delete(id);
      }
    }
    this.syncCombatFloats(snap.combatFloats ?? [], toScreenX, toScreenY);
    this.syncSpeechBubbles(snap.mapId, toScreenX, toScreenY);

    this.smokeGfx.clear();
    for (const sm of snap.smokes ?? []) {
      const sx = toScreenX(sm.x);
      const sy = toScreenY(sm.y);
      this.smokeGfx.circle(sx, sy, sm.radiusM * ppm).fill({ color: 0x64748b, alpha: 0.65 }).stroke({ color: 0xcbd5e1, width: 1.5, alpha: 0.5 });
    }

    this.renderFog(snap, renderSelf, selfX, selfY, sw, sh, toScreenX(selfX), toScreenY(selfY), toScreenX, toScreenY, ppm);
    this.syncItemSense(snap.items ?? [], toScreenX, toScreenY);

    this.ringGfx.clear();
    if (this.showDebugRings) {
      const sx = toScreenX(selfX);
      const sy = toScreenY(selfY);
      // Refined segmented tactical telemetry rings (low visual weight, never obscuring terrain)
      drawDashedCircle(this.ringGfx, sx, sy, snap.self.enemyVisionM * ppm, 36, 0.42, { color: 0x7dd3fc, width: 1.0, alpha: 0.24 });
      drawDashedCircle(this.ringGfx, sx, sy, snap.self.itemSenseM * ppm, 24, 0.36, { color: 0x98fb98, width: 1.0, alpha: 0.20 });
      if (snap.self.detectRadiusM > 0) {
        drawDashedCircle(this.ringGfx, sx, sy, snap.self.detectRadiusM * ppm, 20, 0.48, {
          color: snap.self.stealth ? 0xa3e635 : 0xe5c17b,
          width: 1.1,
          alpha: snap.self.stealth ? 0.44 : 0.22,
        });
      }
      const trapR = snap.self.trapDetectRadiusM ?? 1.3;
      drawDashedCircle(this.ringGfx, sx, sy, trapR * ppm, 12, 0.45, {
        color: trapR >= 2.5 ? 0xfb923c : 0xf87171,
        width: trapR >= 2.5 ? 1.2 : 1.0,
        alpha: trapR >= 2.5 ? 0.38 : 0.24,
      });
    }
    this.drawReticle(snap, dtSec, nowSec, ppm);
  }

  private renderFog(
    snap: WorldSnapshot,
    self: ActorView,
    selfX: number,
    selfY: number,
    sw: number,
    sh: number,
    cx: number,
    cy: number,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
  ): void {
    this.fogGfx.clear();
    this.wallCapGfx.clear();
    const obstacles = snap.obstacles ?? [];
    const baseR = Math.max(24, self.enemyVisionM * ppm);
    const hasSector = self.sectorBonusM > 0.01 && self.sectorHalfDeg > 0.5;
    const bonusR = hasSector ? (self.enemyVisionM + self.sectorBonusM) * ppm : baseR;
    const halfRad = (self.sectorHalfDeg * Math.PI) / 180;
    const featherPx = Math.max(24, Math.min(78, baseR * 0.26));
    const fadeInOffset = -featherPx * 0.62;
    const fadeOutOffset = featherPx * 0.38;
    const fogMaxAlpha = 0.90;

    const scopeR = (self.scopeFogRadiusM ?? 0) > 0.1 && this.cursorHasPos ? (self.scopeFogRadiusM ?? 1.0) * ppm : 0;
    const ix = Math.round(cx);
    const iy = Math.round(cy);
    const scopeRelX = scopeR > 0 ? this.cursorPxX - ix : 0;
    const scopeRelY = scopeR > 0 ? this.cursorPxY - iy : 0;
    let extent = Math.ceil(Math.max(baseR, bonusR) + fadeOutOffset + 8);
    if (scopeR > 0) {
      extent = Math.max(extent, Math.ceil(Math.max(Math.abs(scopeRelX), Math.abs(scopeRelY)) + scopeR + 16));
    }

    const playerMoved =
      this.fogLastMapId !== snap.mapId ||
      Math.hypot(wrapDelta(selfX - this.fogLastSelfX, MAP_SIZE), wrapDelta(selfY - this.fogLastSelfY, MAP_SIZE)) > 0.03;

    if (this.fogCanvas && this.fogTex && this.fogSprite) {
      const size = this.fogCanvas.width;
      const half = size * 0.5;
      const scale = half / extent;
      const yawDiff = Math.abs(wrapDelta(self.aimYaw - this.fogLastYaw, Math.PI * 2));
      const scopeMoved =
        scopeR > 0 &&
        Math.hypot(scopeRelX - this.fogLastScopeRelX, scopeRelY - this.fogLastScopeRelY) > 2.0;
      const needsRedraw =
        playerMoved ||
        this.fogLastObstacleCount !== obstacles.length ||
        Math.abs(baseR - this.fogLastBaseR) > 1.0 ||
        Math.abs(bonusR - this.fogLastBonusR) > 1.0 ||
        Math.abs(halfRad - this.fogLastHalfRad) > 0.01 ||
        Math.abs(scopeR - this.fogLastScopeR) > 1.0 ||
        scopeMoved ||
        this.fogLastExtent !== extent ||
        (hasSector && yawDiff > 0.015);

      if (needsRedraw) {
        const ctx = this.fogCanvas.getContext('2d');
        if (ctx) {
          ctx.clearRect(0, 0, size, size);
          if (!hasSector) {
            const rInner = Math.max(0, (baseR + fadeInOffset) * scale);
            const rOuter = Math.min(half - 1, (baseR + fadeOutOffset) * scale);
            const grad = ctx.createRadialGradient(half, half, rInner, half, half, Math.max(rInner + 1, rOuter));
            grad.addColorStop(0.0, 'rgba(2, 3, 6, 0.00)');
            grad.addColorStop(0.20, 'rgba(2, 3, 6, 0.094)');
            grad.addColorStop(0.40, 'rgba(2, 3, 6, 0.317)');
            grad.addColorStop(0.60, 'rgba(2, 3, 6, 0.583)');
            grad.addColorStop(0.80, 'rgba(2, 3, 6, 0.806)');
            grad.addColorStop(1.0, `rgba(2, 3, 6, ${fogMaxAlpha})`);
            ctx.fillStyle = grad;
            ctx.fillRect(0, 0, size, size);
          } else {
            ctx.fillStyle = `rgba(2, 3, 6, ${fogMaxAlpha})`;
            ctx.fillRect(0, 0, size, size);
            ctx.save();
            ctx.globalCompositeOperation = 'destination-out';
            const bandSteps = 20;
            const angSteps = 96;
            const coneBlend = Math.max(0.08, halfRad * 0.16);
            let prevTarget = fogMaxAlpha;
            for (let k = 1; k <= bandSteps; k++) {
              const u = k / bandSteps;
              const smoothU = u * u * (3 - 2 * u);
              const nextTarget = fogMaxAlpha * (1 - smoothU);
              const eraseAlpha = prevTarget > 1e-4 ? Math.min(1, Math.max(0, 1 - nextTarget / prevTarget)) : 1;
              prevTarget = nextTarget;
              const tOut = (k - 1) / (bandSteps - 1);
              const rOffset = fadeOutOffset - tOut * (fadeOutOffset - fadeInOffset);
              ctx.globalAlpha = eraseAlpha;
              ctx.fillStyle = '#000000';
              ctx.beginPath();
              for (let i = 0; i <= angSteps; i++) {
                const a = (i / angSteps) * Math.PI * 2;
                const d = Math.abs(wrapDelta(a - self.aimYaw, Math.PI * 2));
                let sectorFrac = 0;
                if (d <= halfRad - coneBlend) {
                  sectorFrac = 1;
                } else if (d < halfRad + coneBlend) {
                  const s = 1 - (d - (halfRad - coneBlend)) / (2 * coneBlend);
                  sectorFrac = s * s * (3 - 2 * s);
                }
                const radPx = Math.max(1, (baseR + (bonusR - baseR) * sectorFrac + rOffset) * scale);
                const px = half + Math.cos(a) * radPx;
                const py = half + Math.sin(a) * radPx;
                if (i === 0) ctx.moveTo(px, py);
                else ctx.lineTo(px, py);
              }
              ctx.closePath();
              ctx.fill();
            }
            ctx.restore();
          }

          if (scopeR > 0) {
            const aimWX = wrapCoord(selfX + scopeRelX / ppm, MAP_SIZE);
            const aimWY = wrapCoord(selfY + scopeRelY / ppm, MAP_SIZE);
            if (!clientSegmentBlockedByWall(obstacles, selfX, selfY, aimWX, aimWY)) {
              const fx = (scopeRelX + extent) * scale;
              const fy = (scopeRelY + extent) * scale;
              const sr = scopeR * scale;
              if (fx + sr >= 0 && fx - sr <= size && fy + sr >= 0 && fy - sr <= size) {
                ctx.save();
                ctx.globalCompositeOperation = 'destination-out';
                const sGrad = ctx.createRadialGradient(fx, fy, sr * 0.55, fx, fy, sr);
                sGrad.addColorStop(0, 'rgba(0,0,0,1)');
                sGrad.addColorStop(1, 'rgba(0,0,0,0)');
                ctx.fillStyle = sGrad;
                ctx.beginPath();
                ctx.arc(fx, fy, sr, 0, Math.PI * 2);
                ctx.fill();
                ctx.restore();
              }
            }
          }

          // Real-time 2D ray shadow volumes cast by solid walls and pillars.
          const maxRangeM = extent / ppm + 4.0;
          const projDist = size * 1.6;
          ctx.save();
          ctx.globalCompositeOperation = 'source-over';
          ctx.fillStyle = `rgba(2, 3, 6, ${fogMaxAlpha})`;
          for (const ob of obstacles) {
            if (ob.kind !== 'wall' && ob.kind !== 'pillar') continue;
            const ocx = wrapDelta(ob.x + ob.w * 0.5 - selfX, MAP_SIZE);
            const ocy = wrapDelta(ob.y + ob.h * 0.5 - selfY, MAP_SIZE);
            if (Math.hypot(ocx, ocy) > maxRangeM + Math.max(ob.w, ob.h)) continue;
            if (ob.kind === 'pillar') {
              const ccx = half + ocx * ppm * scale;
              const ccy = half + ocy * ppm * scale;
              const cr = Math.min(ob.w, ob.h) * 0.46 * ppm * scale;
              const dx = ccx - half;
              const dy = ccy - half;
              const dist = Math.hypot(dx, dy);
              if (dist > cr + 1) {
                // Cast a clean tangent umbra strictly behind the circular pillar cap
                const ux = dx / dist;
                const uy = dy / dist;
                const tx = -uy * cr;
                const ty = ux * cr;
                const ax = ccx + tx;
                const ay = ccy + ty;
                const bx = ccx - tx;
                const by = ccy - ty;
                const la = Math.hypot(ax - half, ay - half) || 1;
                const lb = Math.hypot(bx - half, by - half) || 1;
                ctx.beginPath();
                ctx.moveTo(ax, ay);
                ctx.lineTo(half + ((ax - half) / la) * projDist, half + ((ay - half) / la) * projDist);
                ctx.lineTo(half + ((bx - half) / lb) * projDist, half + ((by - half) / lb) * projDist);
                ctx.lineTo(bx, by);
                ctx.arc(ccx, ccy, cr, Math.atan2(by - ccy, bx - ccx), Math.atan2(ay - ccy, ax - ccx), false);
                ctx.closePath();
                ctx.fill();
              }
              continue;
            }

            const px0 = half + (ocx - ob.w * 0.5) * ppm * scale;
            const px1 = half + (ocx + ob.w * 0.5) * ppm * scale;
            const py0 = half + (ocy - ob.h * 0.5) * ppm * scale;
            const py1 = half + (ocy + ob.h * 0.5) * ppm * scale;
            if (half > px0 && half < px1 && half > py0 && half < py1) continue;

            const extrudeQuad = (ax: number, ay: number, bx: number, by: number) => {
              const dax = ax - half;
              const day = ay - half;
              const dbx = bx - half;
              const dby = by - half;
              const la = Math.hypot(dax, day) || 1;
              const lb = Math.hypot(dbx, dby) || 1;
              ctx.beginPath();
              ctx.moveTo(ax, ay);
              ctx.lineTo(bx, by);
              ctx.lineTo(half + (dbx / lb) * projDist, half + (dby / lb) * projDist);
              ctx.lineTo(half + (dax / la) * projDist, half + (day / la) * projDist);
              ctx.closePath();
              ctx.fill();
            };

            if (half > px0) extrudeQuad(px0, py0, px0, py1); // Left face away from viewer
            if (half < px1) extrudeQuad(px1, py0, px1, py1); // Right face away from viewer
            if (half > py0) extrudeQuad(px0, py0, px1, py0); // Top face away from viewer
            if (half < py1) extrudeQuad(px0, py1, px1, py1); // Bottom face away from viewer
          }
          ctx.restore();

          this.fogTex.source.update();
        }
        this.fogLastBaseR = baseR;
        this.fogLastBonusR = bonusR;
        this.fogLastHalfRad = halfRad;
        this.fogLastYaw = self.aimYaw;
        this.fogLastExtent = extent;
        this.fogLastScopeR = scopeR;
        this.fogLastScopeRelX = scopeRelX;
        this.fogLastScopeRelY = scopeRelY;
        this.fogLastSelfX = selfX;
        this.fogLastSelfY = selfY;
        this.fogLastMapId = snap.mapId;
        this.fogLastObstacleCount = obstacles.length;
      }

      // Draw crisp structural roof caps for visible walls above the fog layer so building silhouettes read clearly.
      const capRangeM = extent / ppm + 2.0;
      for (const ob of obstacles) {
        if (ob.kind !== 'wall' && ob.kind !== 'pillar') continue;
        const ocx = wrapDelta(ob.x + ob.w * 0.5 - selfX, MAP_SIZE);
        const ocy = wrapDelta(ob.y + ob.h * 0.5 - selfY, MAP_SIZE);
        if (Math.hypot(ocx, ocy) > capRangeM + Math.max(ob.w, ob.h)) continue;
        const ow = ob.w * ppm;
        const oh = ob.h * ppm;
        const sx = toScreenX(ob.x + ob.w * 0.5) - ow * 0.5;
        const sy = toScreenY(ob.y + ob.h * 0.5) - oh * 0.5;
        if (ob.kind === 'pillar') {
          const rad = Math.min(ow, oh) * 0.48;
          this.wallCapGfx
            .circle(sx + ow * 0.5, sy + oh * 0.5, rad)
            .stroke({ color: 0xe2e8f0, width: 1.0, alpha: 0.16 });
        } else {
          const rimCol = ob.style === 'scifi_bulkhead' ? 0x22d3ee : ob.style === 'shrine_wall' ? 0xf87171 : 0x94a3b8;
          this.wallCapGfx
            .rect(sx, sy, ow, oh)
            .stroke({ color: rimCol, width: 1.5, alpha: 0.46 });
        }
      }

      this.fogSprite.position.set(ix - extent, iy - extent);
      this.fogSprite.width = extent * 2;
      this.fogSprite.height = extent * 2;

      const x0 = -300;
      const y0 = -300;
      const x3 = sw + 300;
      const y3 = sh + 300;
      const x1 = ix - extent;
      const x2 = ix + extent;
      const y1 = iy - extent;
      const y2 = iy + extent;

      // Always partition outer screen regions into 4 disjoint strips around fogSprite
      // so cursor scope holes never trigger PixiJS Earcut .cut() triangulation gaps.
      const topH = Math.min(y3, y1) - y0;
      if (topH > 0) this.fogGfx.rect(x0, y0, x3 - x0, topH);
      const botY = Math.max(y0, y2);
      const botH = y3 - botY;
      if (botH > 0) this.fogGfx.rect(x0, botY, x3 - x0, botH);
      const bandTop = Math.max(y0, y1);
      const bandBot = Math.min(y3, y2);
      if (bandBot > bandTop) {
        const leftW = Math.min(x3, x1) - x0;
        if (leftW > 0) this.fogGfx.rect(x0, bandTop, leftW, bandBot - bandTop);
        const rightX = Math.max(x0, x2);
        const rightW = x3 - rightX;
        if (rightW > 0) this.fogGfx.rect(rightX, bandTop, rightW, bandBot - bandTop);
      }
      this.fogGfx.fill({ color: 0x020306, alpha: fogMaxAlpha });
    }
  }

  private drawReticle(snap: WorldSnapshot, dtSec: number, nowSec: number, ppm: number): void {
    this.reticleGfx.clear();
    const self = snap.self;
    const wk = self.weaponKey || 'WN';

    if (!this.cursorHasPos || !self.alive) {
      this.reticleSpreadInit = false;
      this.reticleLastWepKey = wk;
      if (this.cursorReticleSprite) this.cursorReticleSprite.visible = false;
      if (this.scopeLensSprite) this.scopeLensSprite.visible = false;
      return;
    }

    const cx = this.cursorPxX;
    const cy = this.cursorPxY;

    // 1. WJ optical scope lens bezel above fog (crystal-clear hollow center)
    const scopeR = (self.scopeFogRadiusM ?? 0) > 0.1 ? (self.scopeFogRadiusM ?? 1.0) * ppm : 0;
    if (scopeR > 4) {
      const SCOPE_LENS_RIM = 0.8437;
      if (this.reg.aimScopeLens) {
        if (!this.scopeLensSprite) {
          this.scopeLensSprite = new Sprite(this.reg.aimScopeLens);
          this.scopeLensSprite.anchor.set(0.5);
          this.scopeLensSprite.blendMode = 'add';
          this.reticleLayer.addChild(this.scopeLensSprite);
        } else if (this.scopeLensSprite.texture !== this.reg.aimScopeLens) {
          this.scopeLensSprite.texture = this.reg.aimScopeLens;
        }
        const dia = (scopeR / SCOPE_LENS_RIM) * 2;
        this.scopeLensSprite.visible = true;
        this.scopeLensSprite.position.set(cx, cy);
        this.scopeLensSprite.width = dia;
        this.scopeLensSprite.height = dia;
        this.scopeLensSprite.rotation = 0;
        this.scopeLensSprite.alpha = 0.78;
      } else {
        drawDashedCircle(this.reticleGfx, cx, cy, scopeR, 24, 0.55, { color: 0x7dd3fc, width: 1.2, alpha: 0.65 });
      }
    } else if (this.scopeLensSprite) {
      this.scopeLensSprite.visible = false;
    }

    if (!this.cursorReticleVisible) {
      if (this.cursorReticleSprite) this.cursorReticleSprite.visible = false;
      return;
    }

    const showCursorSprite = (tex: Texture | undefined, sizePx: number, rotation = 0, tint = 0xffffff, alpha = 0.94): boolean => {
      if (!tex) {
        if (this.cursorReticleSprite) this.cursorReticleSprite.visible = false;
        return false;
      }
      if (!this.cursorReticleSprite) {
        this.cursorReticleSprite = new Sprite(tex);
        this.cursorReticleSprite.anchor.set(0.5);
        this.reticleLayer.addChild(this.cursorReticleSprite);
      } else if (this.cursorReticleSprite.texture !== tex) {
        this.cursorReticleSprite.texture = tex;
      }
      this.cursorReticleSprite.visible = true;
      this.cursorReticleSprite.position.set(cx, cy);
      this.cursorReticleSprite.width = sizePx;
      this.cursorReticleSprite.height = sizePx;
      this.cursorReticleSprite.rotation = rotation;
      this.cursorReticleSprite.tint = tint;
      this.cursorReticleSprite.alpha = alpha;
      return true;
    };

    // 2. Weapon-tailored precision tactical cursor reticles
    if (wk === 'WG' || wk === 'WJ') {
      const maxDeg = Math.max(1, self.gunMaxSpreadDeg ?? (wk === 'WJ' ? 34 : 20));
      const curDeg = Math.max(0, self.gunSpreadDeg ?? (wk === 'WJ' ? maxDeg : 15));
      const ratio = Math.max(0, Math.min(1, curDeg / maxDeg));
      const outerR = Math.max(20, Math.min(30, 15 + maxDeg * 0.48));
      const targetR = ratio <= 0.01 ? 2.5 : Math.max(3, outerR * ratio);

      if (!this.reticleSpreadInit || this.reticleLastWepKey !== wk) {
        this.reticleSpreadPx = targetR;
        this.reticleSpreadInit = true;
        this.reticleLastWepKey = wk;
      } else {
        const lerp = 1 - Math.exp(-22 * Math.max(0.001, Math.min(0.1, dtSec)));
        this.reticleSpreadPx += (targetR - this.reticleSpreadPx) * lerp;
      }

      const spreadR = Math.max(2.5, Math.min(outerR + 2, this.reticleSpreadPx));
      const locked = ratio <= 0.025;

      const hasSpr = showCursorSprite(this.reg.reticles.wg, outerR * 2.55, 0, locked ? 0xfef9c3 : 0xffffff, 0.92);
      if (!hasSpr) {
        this.reticleGfx.circle(cx, cy, outerR).stroke({ color: 0xe5c17b, width: 1.1, alpha: 0.4 });
      }

      // Dynamic spread indicator: 4 delicate converging quadrant arcs (clean & airy, never heavy solid circle)
      const spreadCol = locked ? 0x98fb98 : 0xf87171;
      if (spreadR > 5.5) {
        for (let k = 0; k < 4; k++) {
          const a0 = k * (Math.PI * 0.5) + 0.28;
          const a1 = (k + 1) * (Math.PI * 0.5) - 0.28;
          this.reticleGfx
            .moveTo(cx + Math.cos(a0) * spreadR, cy + Math.sin(a0) * spreadR)
            .arc(cx, cy, spreadR, a0, a1);
        }
        this.reticleGfx.stroke({ color: spreadCol, width: locked ? 1.8 : 1.5, alpha: locked ? 0.92 : 0.82 });
      }

      // Crisp micro center pip
      this.reticleGfx.circle(cx, cy, 2.8).fill({ color: 0x020617, alpha: 0.68 });
      this.reticleGfx.circle(cx, cy, 1.7).fill({ color: locked ? 0x98fb98 : 0xf8fafc, alpha: 0.98 });

      if (self.reloadLeft > 0) {
        const relPct = Math.max(0, Math.min(1, 1 - self.reloadLeft / 1.8));
        drawArcProgress(this.reticleGfx, cx, cy, outerR * 0.62, relPct, { color: 0xfacc15, width: 1.8, alpha: 0.85 });
      }
      return;
    }

    this.reticleSpreadInit = false;
    this.reticleLastWepKey = wk;

    if (wk === 'WC') {
      const aiming = Boolean(self.aimingThrow);
      const size = aiming ? 34 : 38;
      const rot = aiming ? Math.PI * 0.25 + Math.sin(nowSec * 6) * 0.04 : 0;
      const tint = aiming ? 0xfef08a : 0xffffff;
      if (!showCursorSprite(this.reg.reticles.wc, size, rot, tint, aiming ? 0.96 : 0.88)) {
        this.reticleGfx.circle(cx, cy, 5).stroke({ color: 0xfde68a, width: 1.3, alpha: 0.85 });
      }
    } else if (wk === 'WD') {
      const hasArmed = (self.armedMines ?? 0) > 0;
      const rot = hasArmed ? Math.sin(nowSec * 2.4) * 0.08 : 0;
      const tint = hasArmed ? 0xfef08a : 0xffffff;
      if (!showCursorSprite(this.reg.reticles.wd, 36, rot, tint, 0.90)) {
        this.reticleGfx.circle(cx, cy, 5).stroke({ color: 0xfb923c, width: 1.3, alpha: 0.85 });
      }
    } else if (wk === 'WF') {
      if (!showCursorSprite(this.reg.reticles.wf, 38, nowSec * 0.42, 0xffffff, 0.90)) {
        this.reticleGfx.circle(cx, cy, 5).stroke({ color: 0x67e8f9, width: 1.3, alpha: 0.85 });
      }
    } else {
      // WK / WP / WN: directional melee crescent reticle pointing toward aimYaw
      const charging = Boolean(self.attackCharging);
      const full = (self.attackChargePct ?? 0) >= 0.999;
      const size = charging ? (full ? 42 : 38) : 36;
      const tint = full ? 0xfef08a : charging ? 0xfbbf24 : 0xffffff;
      if (!showCursorSprite(this.reg.reticles.melee, size, self.aimYaw, tint, charging ? 0.96 : 0.88)) {
        this.reticleGfx.circle(cx, cy, 4).stroke({ color: 0x98fb98, width: 1.4, alpha: 0.85 });
      }
    }
  }

  private renderScenery(
    snap: WorldSnapshot,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
    nowSec: number,
  ): void {
    this.sceneryGfx.clear();
    const activeTiles = new Set<string>();
    const activeDecor = new Set<string>();

    const syncFloorTileSprite = (id: string, tex: Texture, sx: number, sy: number, sw: number, sh: number, tint = 0xffffff, alpha = 0.92) => {
      activeTiles.add(id);
      let sp = this.sceneryTileSprites.get(id);
      if (!sp) {
        sp = new TilingSprite({ texture: tex, width: sw, height: sh });
        this.sceneryLayer.addChild(sp);
        this.sceneryTileSprites.set(id, sp);
      } else if (sp.texture !== tex) {
        sp.texture = tex;
      }
      const ts = ppm / 44;
      sp.position.set(sx, sy);
      sp.width = sw;
      sp.height = sh;
      sp.tileScale.set(ts, ts);
      sp.tint = tint;
      sp.alpha = alpha;
    };

    for (const sc of snap.scenery ?? []) {
      const sw = sc.w * ppm;
      const sh = sc.h * ppm;
      const sx = toScreenX(sc.x + sc.w * 0.5) - sw * 0.5;
      const sy = toScreenY(sc.y + sc.h * 0.5) - sh * 0.5;
      const cx = sx + sw * 0.5;
      const cy = sy + sh * 0.5;

      switch (sc.kind) {
        case 'road': {
          const isSnow = sc.style === 'snow';
          const isDirt = sc.style === 'dirt';
          const baseCol = isSnow ? 0x334155 : isDirt ? 0x3f2e21 : 0x1e293b;
          const borderCol = isSnow ? 0x64748b : isDirt ? 0x6b4f35 : 0x475569;
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: baseCol, alpha: 0.72 })
            .stroke({ color: borderCol, width: 1.5, alpha: 0.48 });
          if (!isDirt && !isSnow) {
            if (sc.w >= sc.h) {
              for (let dx = 10; dx < sw - 10; dx += 24) {
                this.sceneryGfx.moveTo(sx + dx, cy).lineTo(sx + dx + 10, cy);
              }
            } else {
              for (let dy = 10; dy < sh - 10; dy += 24) {
                this.sceneryGfx.moveTo(cx, sy + dy).lineTo(cx, sy + dy + 10);
              }
            }
            this.sceneryGfx.stroke({ color: 0x94a3b8, width: 1.4, alpha: 0.3 });
          }
          break;
        }
        case 'plaza':
        case 'snow_plaza':
        case 'ruin_pad': {
          const fill = sc.kind === 'snow_plaza' ? 0x334155 : sc.kind === 'ruin_pad' ? 0x292524 : 0x273244;
          const rim = sc.kind === 'snow_plaza' ? 0x93c5fd : sc.kind === 'ruin_pad' ? 0x78716c : 0x64748b;
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: fill, alpha: 0.65 })
            .stroke({ color: rim, width: 2, alpha: 0.52 });
          const step = Math.max(24, ppm * 4);
          for (let gx = sx + step; gx < sx + sw - 4; gx += step) {
            this.sceneryGfx.moveTo(gx, sy).lineTo(gx, sy + sh);
          }
          for (let gy = sy + step; gy < sy + sh - 4; gy += step) {
            this.sceneryGfx.moveTo(sx, gy).lineTo(sx + sw, gy);
          }
          this.sceneryGfx.stroke({ color: rim, width: 1, alpha: 0.2 });
          break;
        }
        case 'floor':
        case 'floor_wood':
        case 'floor_tile':
        case 'floor_metal':
        case 'floor_stone':
        case 'floor_shrine': {
          let tex: Texture | undefined;
          let tint = 0xffffff;
          let lineCol = 0x5c4738;
          let fill = 0x2c241d;
          if (sc.kind === 'floor_wood' || sc.kind === 'floor_shrine' || sc.style === 'shrine') {
            tex = this.reg.archFloors.wood;
            tint = sc.kind === 'floor_shrine' ? 0xf5d0c5 : 0xffffff;
            fill = sc.kind === 'floor_shrine' ? 0x3b1d1a : 0x2c241d;
            lineCol = sc.kind === 'floor_shrine' ? 0xd97706 : 0x5c4738;
          } else if (sc.kind === 'floor_metal' || sc.style === 'scifi') {
            tex = this.reg.archFloors.metal;
            fill = 0x162230;
            lineCol = 0x22d3ee;
          } else {
            tex = this.reg.archFloors.tile;
            tint = sc.kind === 'floor_stone' ? 0xcbd5e1 : 0xffffff;
            fill = sc.kind === 'floor_stone' ? 0x252830 : 0x283142;
            lineCol = sc.kind === 'floor_stone' ? 0x64748b : 0x4b5c78;
          }
          if (tex) {
            syncFloorTileSprite(sc.id, tex, sx, sy, sw, sh, tint, 0.90);
            this.sceneryGfx
              .rect(sx, sy, sw, sh)
              .stroke({ color: lineCol, width: 1.5, alpha: 0.45 });
          } else {
            this.sceneryGfx
              .rect(sx, sy, sw, sh)
              .fill({ color: fill, alpha: 0.88 })
              .stroke({ color: lineCol, width: 1.5, alpha: 0.45 });
            const spacing = sc.kind === 'floor_wood' ? Math.max(12, ppm * 1.4) : Math.max(20, ppm * 2.5);
            for (let gy = sy + spacing; gy < sy + sh - 4; gy += spacing) {
              this.sceneryGfx.moveTo(sx + 2, gy).lineTo(sx + sw - 2, gy);
            }
            if (sc.kind !== 'floor_wood') {
              for (let gx = sx + spacing; gx < sx + sw - 4; gx += spacing) {
                this.sceneryGfx.moveTo(gx, sy + 2).lineTo(gx, sy + sh - 2);
              }
            }
            this.sceneryGfx.stroke({ color: lineCol, width: 1, alpha: sc.kind === 'floor_metal' ? 0.16 : 0.24 });
          }
          break;
        }
        case 'water_pond': {
          const isIce = sc.style === 'ice';
          const waterTex = this.reg.archFloors.water;
          if (waterTex) {
            syncFloorTileSprite(sc.id, waterTex, sx, sy, sw, sh, isIce ? 0xbae6fd : 0xffffff, isIce ? 0.88 : 0.94);
            const sp = this.sceneryTileSprites.get(sc.id);
            if (sp && !isIce) {
              sp.tilePosition.set(Math.sin(nowSec * 0.45 + sc.x) * 8, Math.cos(nowSec * 0.35 + sc.y) * 6);
            }
          } else {
            this.sceneryGfx
              .roundRect(sx, sy, sw, sh, 4)
              .fill({ color: isIce ? 0x1e3a5f : 0x0c4a6e, alpha: 0.88 });
          }
          // Rectangular stone basin rim matching the exact rectangular water footprint
          this.sceneryGfx
            .roundRect(sx, sy, sw, sh, 4)
            .stroke({ color: isIce ? 0xbae6fd : 0x38bdf8, width: 2.2, alpha: 0.65 });
          if (sw > 12 && sh > 12) {
            const inset = 4 + Math.sin(nowSec * 1.9 + sc.x) * 1.2;
            this.sceneryGfx
              .roundRect(sx + inset, sy + inset, sw - inset * 2, sh - inset * 2, 3)
              .stroke({ color: isIce ? 0xe0f2fe : 0x7dd3fc, width: 1.1, alpha: 0.28 });
          }
          break;
        }
        case 'flower_bed': {
          this.sceneryGfx
            .roundRect(sx, sy, sw, sh, 6)
            .fill({ color: 0x14532d, alpha: 0.65 })
            .stroke({ color: 0x4ade80, width: 1.2, alpha: 0.4 });
          const cols = [0xfef08a, 0xf9a8d4, 0xf8fafc, 0x93c5fd];
          const nx = Math.max(2, Math.floor(sc.w * 0.7));
          const ny = Math.max(2, Math.floor(sc.h * 0.7));
          for (let ix = 0; ix < nx; ix++) {
            for (let iy = 0; iy < ny; iy++) {
              const bx = sx + ((ix + 0.5) / nx) * sw;
              const by = sy + ((iy + 0.5) / ny) * sh;
              this.sceneryGfx.circle(bx, by, 2.2).fill({ color: cols[(ix + iy * 3) % cols.length], alpha: 0.75 });
            }
          }
          break;
        }
        case 'torii_gate':
        case 'torii': {
          const toriiTex = this.reg.archProps.torii;
          const beamH = Math.max(6, sh * 0.55);
          this.sceneryGfx
            .rect(sx + 3, sy + 4, sw, beamH)
            .fill({ color: 0x020617, alpha: 0.42 });
          if (toriiTex) {
            activeDecor.add(sc.id);
            let sp = this.sceneryDecorSprites.get(sc.id);
            if (!sp) {
              sp = new Sprite(toriiTex);
              sp.anchor.set(0.5);
              this.sceneryLayer.addChild(sp);
              this.sceneryDecorSprites.set(sc.id, sp);
            } else if (sp.texture !== toriiTex) {
              sp.texture = toriiTex;
            }
            sp.position.set(cx, cy);
            sp.width = sw + 10;
            sp.height = Math.max(sh + 8, (sw + 10) * 0.34);
            sp.rotation = 0;
            sp.alpha = 0.96;
          } else {
            this.sceneryGfx
              .rect(sx - 4, sy, sw + 8, beamH)
              .fill({ color: 0xdc2626, alpha: 0.94 })
              .stroke({ color: 0x450a0a, width: 1.5 });
            this.sceneryGfx
              .circle(sx + sw * 0.16, cy, Math.max(5, beamH * 0.6))
              .fill({ color: 0xb91c1c })
              .stroke({ color: 0x450a0a, width: 1.5 });
            this.sceneryGfx
              .circle(sx + sw * 0.84, cy, Math.max(5, beamH * 0.6))
              .fill({ color: 0xb91c1c })
              .stroke({ color: 0x450a0a, width: 1.5 });
          }
          break;
        }
        case 'helipad': {
          const r = Math.min(sw, sh) * 0.46;
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: 0x111827, alpha: 0.76 })
            .stroke({ color: 0x38bdf8, width: 1.5, alpha: 0.4 });
          this.sceneryGfx
            .circle(cx, cy, r)
            .stroke({ color: 0xfacc15, width: 2.2, alpha: 0.72 });
          const hs = r * 0.42;
          this.sceneryGfx
            .moveTo(cx - hs * 0.6, cy - hs).lineTo(cx - hs * 0.6, cy + hs)
            .moveTo(cx + hs * 0.6, cy - hs).lineTo(cx + hs * 0.6, cy + hs)
            .moveTo(cx - hs * 0.6, cy).lineTo(cx + hs * 0.6, cy)
            .stroke({ color: 0xfacc15, width: 2.5, alpha: 0.78 });
          break;
        }
        case 'runic_circle': {
          const runicTex = this.reg.archProps.runic_circle;
          if (runicTex) {
            activeDecor.add(sc.id);
            let sp = this.sceneryDecorSprites.get(sc.id);
            if (!sp) {
              sp = new Sprite(runicTex);
              sp.anchor.set(0.5);
              this.sceneryLayer.addChild(sp);
              this.sceneryDecorSprites.set(sc.id, sp);
            } else if (sp.texture !== runicTex) {
              sp.texture = runicTex;
            }
            const d = Math.min(sw, sh) * 0.94;
            sp.position.set(cx, cy);
            sp.width = d;
            sp.height = d;
            sp.rotation = nowSec * 0.14;
            sp.alpha = 0.82;
          } else {
            const r = Math.min(sw, sh) * 0.46;
            this.sceneryGfx
              .circle(cx, cy, r)
              .fill({ color: 0x090d1a, alpha: 0.72 })
              .stroke({ color: 0x2dd4bf, width: 1.8, alpha: 0.46 });
            this.sceneryGfx
              .circle(cx, cy, r * 0.72)
              .stroke({ color: 0x818cf8, width: 1.2, alpha: 0.42 });
            for (let k = 0; k < 6; k++) {
              const a = (k * Math.PI) / 3 + nowSec * 0.12;
              this.sceneryGfx
                .moveTo(cx + Math.cos(a) * r * 0.35, cy + Math.sin(a) * r * 0.35)
                .lineTo(cx + Math.cos(a) * r * 0.94, cy + Math.sin(a) * r * 0.94);
            }
            this.sceneryGfx.stroke({ color: 0x38bdf8, width: 1.1, alpha: 0.34 });
          }
          break;
        }
        default: {
          this.sceneryGfx
            .rect(sx, sy, sw, sh)
            .fill({ color: 0x1e293b, alpha: 0.42 })
            .stroke({ color: 0x475569, width: 1, alpha: 0.35 });
          break;
        }
      }
    }

    for (const [id, sp] of this.sceneryTileSprites.entries()) {
      if (!activeTiles.has(id)) {
        this.sceneryLayer.removeChild(sp);
        this.sceneryTileSprites.delete(id);
      }
    }
    for (const [id, sp] of this.sceneryDecorSprites.entries()) {
      if (!activeDecor.has(id)) {
        this.sceneryLayer.removeChild(sp);
        this.sceneryDecorSprites.delete(id);
      }
    }
  }

  private syncObstacles(snap: WorldSnapshot, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    this.obstacleGfx.clear();
    const activeCrates = new Set<string>();
    const activeWalls = new Set<string>();
    const activeObsDecor = new Set<string>();
    const coverTex = this.reg.biomeCovers[this.currentBiomeId] ?? this.reg.coverCrate;

    for (const ob of snap.obstacles ?? []) {
      const ow = ob.w * ppm;
      const oh = ob.h * ppm;
      const sx = toScreenX(ob.x + ob.w * 0.5) - ow * 0.5;
      const sy = toScreenY(ob.y + ob.h * 0.5) - oh * 0.5;
      const kind = ob.kind || 'cover';

      if (kind === 'wall') {
        let body = 0x334155;
        let top = 0x475569;
        let edge = 0x94a3b8;
        let wallTex = this.reg.archWalls.urban;
        let tint = 0xffffff;
        switch (ob.style) {
          case 'shrine_wall':
            body = 0x451a03;
            top = 0x7c2d12;
            edge = 0xf87171;
            wallTex = this.reg.archWalls.shrine ?? this.reg.archWalls.urban;
            break;
          case 'scifi_bulkhead':
            body = 0x1e293b;
            top = 0x334155;
            edge = 0x22d3ee;
            wallTex = this.reg.archWalls.scifi ?? this.reg.archWalls.urban;
            break;
          case 'snow_wall':
            body = 0x334155;
            top = 0xcbd5e1;
            edge = 0x7dd3fc;
            wallTex = this.reg.archWalls.urban;
            tint = 0xe0f2fe;
            break;
          case 'ruin_wall':
            body = 0x44403c;
            top = 0x57534e;
            edge = 0xa8a29e;
            wallTex = this.reg.archWalls.ruin ?? this.reg.archWalls.urban;
            break;
          case 'moonless_wall':
            body = 0x0f172a;
            top = 0x1e293b;
            edge = 0x2dd4bf;
            wallTex = this.reg.archWalls.ruin ?? this.reg.archWalls.scifi;
            tint = 0xcfd8dc;
            break;
          case 'wood_wall':
            body = 0x422006;
            top = 0x713f12;
            edge = 0xd97706;
            wallTex = this.reg.archWalls.shrine ?? this.reg.archWalls.urban;
            tint = 0xf5deb3;
            break;
          default: // urban_wall
            body = 0x334155;
            top = 0x64748b;
            edge = 0xcbd5e1;
            wallTex = this.reg.archWalls.urban;
            break;
        }
        this.obstacleGfx
          .rect(sx + 4, sy + 5, ow, oh)
          .fill({ color: 0x020617, alpha: 0.45 });
        if (wallTex) {
          activeWalls.add(ob.id);
          let ws = this.wallSprites.get(ob.id);
          if (!ws) {
            ws = new TilingSprite({ texture: wallTex, width: ow, height: oh });
            this.propLayer.addChild(ws);
            this.wallSprites.set(ob.id, ws);
          } else if (ws.texture !== wallTex) {
            ws.texture = wallTex;
          }
          const ts = ppm / 56;
          ws.position.set(sx, sy);
          ws.width = ow;
          ws.height = oh;
          ws.tileScale.set(ts, ts);
          ws.tint = tint;
          this.obstacleGfx
            .rect(sx, sy, ow, oh)
            .stroke({ color: 0x020617, width: 2, alpha: 0.92 });
          if (ow > 6 && oh > 6) {
            this.obstacleGfx
              .rect(sx + 1, sy + 1, ow - 2, oh - 2)
              .stroke({ color: edge, width: 1, alpha: 0.36 });
          }
        } else {
          this.obstacleGfx
            .rect(sx, sy, ow, oh)
            .fill({ color: body, alpha: 0.96 })
            .stroke({ color: 0x020617, width: 2, alpha: 0.9 });
          if (ow > 6 && oh > 6) {
            this.obstacleGfx
              .rect(sx + 2, sy + 2, ow - 4, Math.min(oh - 4, Math.max(3, oh * 0.34)))
              .fill({ color: top, alpha: 0.85 });
            this.obstacleGfx
              .rect(sx + 1, sy + 1, ow - 2, oh - 2)
              .stroke({ color: edge, width: 1, alpha: 0.42 });
          }
        }
        continue;
      }

      if (kind === 'pillar' || kind === 'fountain') {
        const cx = sx + ow * 0.5;
        const cy = sy + oh * 0.5;
        const rad = Math.min(ow, oh) * 0.48;
        this.obstacleGfx
          .circle(cx + 3, cy + 4, rad)
          .fill({ color: 0x020617, alpha: 0.42 });
        if (kind === 'fountain') {
          const fTex = this.reg.archProps.fountain;
          if (fTex) {
            activeObsDecor.add(ob.id);
            let sp = this.obstacleDecorSprites.get(ob.id);
            if (!sp) {
              sp = new Sprite(fTex);
              sp.anchor.set(0.5);
              this.propLayer.addChild(sp);
              this.obstacleDecorSprites.set(ob.id, sp);
            } else if (sp.texture !== fTex) {
              sp.texture = fTex;
            }
            sp.position.set(cx, cy);
            sp.width = rad * 2.15;
            sp.height = rad * 2.15;
          } else {
            this.obstacleGfx
              .circle(cx, cy, rad)
              .fill({ color: 0x0369a1, alpha: 0.9 })
              .stroke({ color: 0xe2e8f0, width: 2.5 });
            this.obstacleGfx
              .circle(cx, cy, rad * 0.42)
              .fill({ color: 0x94a3b8 });
          }
        } else {
          let pillarTex: Texture | undefined;
          switch (ob.style) {
            case 'shrine_pillar':
              pillarTex = this.reg.archPillars.shrine;
              break;
            case 'grave_monolith':
              pillarTex = this.reg.archPillars.grave;
              break;
            case 'moonless_wall':
              pillarTex = this.reg.archPillars.moonless;
              break;
            case 'stone':
              pillarTex = this.reg.archPillars.stone;
              break;
            default:
              pillarTex =
                this.currentBiomeId === 'shrine_eastern'
                  ? this.reg.archPillars.shrine
                  : this.currentBiomeId === 'wasteland_grave'
                    ? this.reg.archPillars.grave
                    : this.currentBiomeId === 'moonless'
                      ? this.reg.archPillars.moonless
                      : this.reg.archPillars.stone;
              break;
          }
          if (!pillarTex) {
            pillarTex = this.reg.archPillars.stone ?? this.reg.archPillars.moonless;
          }
          if (pillarTex) {
            activeObsDecor.add(ob.id);
            let sp = this.obstacleDecorSprites.get(ob.id);
            if (!sp) {
              sp = new Sprite(pillarTex);
              sp.anchor.set(0.5);
              this.propLayer.addChild(sp);
              this.obstacleDecorSprites.set(ob.id, sp);
            } else if (sp.texture !== pillarTex) {
              sp.texture = pillarTex;
            }
            sp.position.set(cx, cy);
            sp.width = rad * 2.18;
            sp.height = rad * 2.18;
          } else {
            const fill = ob.style === 'shrine_pillar' ? 0x991b1b : ob.style === 'grave_monolith' ? 0x57534e : 0x475569;
            const rim = ob.style === 'shrine_pillar' ? 0xfbbf24 : ob.style === 'moonless_wall' ? 0x2dd4bf : 0xcbd5e1;
            this.obstacleGfx
              .circle(cx, cy, rad)
              .fill({ color: fill, alpha: 0.95 })
              .stroke({ color: 0x020617, width: 2 });
            this.obstacleGfx
              .circle(cx, cy, rad * 0.62)
              .stroke({ color: rim, width: 1.5, alpha: 0.65 });
          }
        }
        continue;
      }

      if (kind === 'tree') {
        const cx = sx + ow * 0.5;
        const cy = sy + oh * 0.5;
        const trunkR = Math.max(4, Math.min(ow, oh) * 0.24);
        const canopyR = Math.max(10, Math.min(ow, oh) * 0.62);
        this.obstacleGfx
          .circle(cx + 4, cy + 5, canopyR * 0.95)
          .fill({ color: 0x020617, alpha: 0.36 });
        const treeTex =
          ob.style === 'sakura'
            ? this.reg.archProps.tree_sakura
            : ob.style === 'snow_pine'
              ? this.reg.archProps.tree_snow
              : this.reg.archProps.tree_forest;
        if (treeTex) {
          activeObsDecor.add(ob.id);
          let sp = this.obstacleDecorSprites.get(ob.id);
          if (!sp) {
            sp = new Sprite(treeTex);
            sp.anchor.set(0.5);
            this.propLayer.addChild(sp);
            this.obstacleDecorSprites.set(ob.id, sp);
          } else if (sp.texture !== treeTex) {
            sp.texture = treeTex;
          }
          sp.position.set(cx, cy);
          sp.width = canopyR * 2.25;
          sp.height = canopyR * 2.25;
        } else {
          const leafOuter =
            ob.style === 'sakura'
              ? 0xf472b6
              : ob.style === 'snow_pine'
                ? 0xbae6fd
                : 0x166534;
          const leafInner =
            ob.style === 'sakura'
              ? 0xfbcfe8
              : ob.style === 'snow_pine'
                ? 0xe0f2fe
                : 0x22c55e;
          this.obstacleGfx
            .circle(cx, cy, trunkR)
            .fill({ color: 0x451a03 })
            .stroke({ color: 0x1c1917, width: 1.5 });
          this.obstacleGfx
            .circle(cx, cy, canopyR)
            .fill({ color: leafOuter, alpha: 0.84 })
            .stroke({ color: 0x052e16, width: 1.5, alpha: 0.55 });
          this.obstacleGfx
            .circle(cx - canopyR * 0.16, cy - canopyR * 0.16, canopyR * 0.58)
            .fill({ color: leafInner, alpha: 0.45 });
        }
        continue;
      }

      // Standard tactical cover (rendered with soft rounded shadow + style/biome transparent cover texture)
      let obCoverTex = coverTex;
      switch (ob.style) {
        case 'school_desk':
          obCoverTex = this.reg.biomeCovers.school_urban ?? coverTex;
          break;
        case 'forest_stone':
          obCoverTex = this.reg.biomeCovers.daisy_forest ?? coverTex;
          break;
        case 'shrine_pillar':
          obCoverTex = this.reg.biomeCovers.shrine_eastern ?? coverTex;
          break;
        case 'scifi_unit':
          obCoverTex = this.reg.biomeCovers.scifi_facility ?? coverTex;
          break;
        case 'snow_bench':
          obCoverTex = this.reg.biomeCovers.snow_frost ?? coverTex;
          break;
        case 'grave_monolith':
          obCoverTex = this.reg.biomeCovers.wasteland_grave ?? coverTex;
          break;
        case 'moonless_wall':
        case 'crate':
          obCoverTex = this.reg.biomeCovers.moonless ?? this.reg.coverCrate ?? coverTex;
          break;
      }
      const shadowRad = Math.min(ow, oh) * 0.22;
      this.obstacleGfx
        .roundRect(sx + 4, sy + 5, Math.max(4, ow - 2), Math.max(4, oh - 2), shadowRad)
        .fill({ color: 0x020617, alpha: 0.26 });
      activeCrates.add(ob.id);
      let sp = this.crateSprites.get(ob.id);
      if (!sp) {
        sp = obCoverTex ? new Sprite(obCoverTex) : new Sprite();
        this.propLayer.addChild(sp);
        this.crateSprites.set(ob.id, sp);
      } else if (obCoverTex && sp.texture !== obCoverTex) {
        sp.texture = obCoverTex;
      }
      sp.position.set(sx, sy);
      sp.width = ow;
      sp.height = oh;
    }
    for (const [id, sp] of this.crateSprites.entries()) {
      if (!activeCrates.has(id)) {
        this.propLayer.removeChild(sp);
        this.crateSprites.delete(id);
      }
    }
    for (const [id, ws] of this.wallSprites.entries()) {
      if (!activeWalls.has(id)) {
        this.propLayer.removeChild(ws);
        this.wallSprites.delete(id);
      }
    }
    for (const [id, sp] of this.obstacleDecorSprites.entries()) {
      if (!activeObsDecor.has(id)) {
        this.propLayer.removeChild(sp);
        this.obstacleDecorSprites.delete(id);
      }
    }
  }

  private syncBushes(
    snap: WorldSnapshot,
    selfX: number,
    selfY: number,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
  ): void {
    const active = new Set<string>();
    for (const b of snap.bushes ?? []) {
      active.add(b.id);
      const isVertical = b.h > b.w;
      const tex = isVertical
        ? (this.reg.grassBushPatchV ?? this.reg.grassBushPatch)
        : (this.reg.grassBushPatch ?? this.reg.grassBushPatchV);
      let sp = this.bushSprites.get(b.id);
      if (!sp) {
        sp = tex ? new Sprite(tex) : new Sprite();
        sp.anchor.set(0.5);
        this.bushLayer.addChild(sp);
        this.bushSprites.set(b.id, sp);
      } else if (tex && sp.texture !== tex) {
        sp.texture = tex;
      }
      const cx = b.x + b.w * 0.5;
      const cy = b.y + b.h * 0.5;
      sp.position.set(toScreenX(cx), toScreenY(cy));
      // Tight 1.04x leafy blade overhang aligns rectangular foliage edges with the rectangular stealth hitbox
      sp.width = b.w * ppm * 1.04;
      sp.height = b.h * ppm * 1.04;
      const selfInside = selfX >= b.x && selfX <= b.x + b.w && selfY >= b.y && selfY <= b.y + b.h;
      sp.alpha = selfInside ? 0.44 : 0.90;
    }
    for (const [id, sp] of this.bushSprites.entries()) {
      if (!active.has(id)) {
        this.bushLayer.removeChild(sp);
        this.bushSprites.delete(id);
      }
    }
  }

  private syncChests(snap: WorldSnapshot, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const active = new Set<number>();
    const nearId = snap.nearChestId ?? 0;
    for (const ch of snap.chests ?? []) {
      active.add(ch.id);
      const isLarge = (ch.tier || 'large') === 'large';
      const cnt = ch.itemCount ?? (ch.opened ? 0 : 1);
      const isNear = ch.id === nearId;
      let node = this.chestNodes.get(ch.id);
      if (!node) {
        const root = new Container();
        const ring = new Graphics();
        const sprite = this.reg.chestSupply ? new Sprite(this.reg.chestSupply) : new Sprite();
        sprite.anchor.set(0.5);
        const badge = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 11,
            fontWeight: 'bold',
            fill: 0xfef08a,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        badge.anchor.set(0.5, 1);
        root.addChild(ring, sprite, badge);
        this.propLayer.addChild(root);
        node = { root, ring, sprite, badge };
        this.chestNodes.set(ch.id, node);
      }
      node.root.position.set(toScreenX(ch.x), toScreenY(ch.y));
      const size = (isLarge ? 1.75 : 1.2) * ppm;
      node.sprite.width = size;
      node.sprite.height = size;
      const depleted = ch.opened && cnt === 0;
      node.sprite.alpha = depleted ? 0.28 : 1.0;
      node.sprite.tint = depleted ? 0x64748b : isLarge ? 0xffe49e : 0xa5f3fc;

      node.ring.clear();
      const boxR = size * 0.62;
      if (isNear && !depleted) {
        if (this.showDebugRings) {
          node.ring.circle(0, 0, 2.6 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.35 });
        }
        node.ring.circle(0, 0, boxR + 4).stroke({ color: isLarge ? 0xfacc15 : 0x5eead4, width: 2.2, alpha: 0.9 });
      } else if (!ch.opened) {
        node.ring.circle(0, 0, boxR + 2).stroke({
          color: isLarge ? 0xf59e0b : 0x38bdf8,
          width: isLarge ? 1.8 : 1.1,
          alpha: isLarge ? 0.72 : 0.45,
        });
      } else if (cnt > 0) {
        node.ring.circle(0, 0, boxR + 2).stroke({ color: 0x98fb98, width: 1.4, alpha: 0.65 });
      }

      node.badge.position.set(0, -size * 0.56 - 2);
      if (depleted) {
        node.badge.text = '';
      } else if (isNear) {
        node.badge.text = ch.opened
          ? `[F] ${isLarge ? '宝箱' : '小箱'} (${cnt})`
          : `[F] 开启${isLarge ? '稀有宝箱' : '补给箱'}`;
        node.badge.style.fill = ch.opened ? 0x98fb98 : isLarge ? 0xfef08a : 0x67e8f9;
      } else if (ch.opened && cnt > 0) {
        node.badge.text = `${isLarge ? '宝箱' : '小箱'}(${cnt})`;
        node.badge.style.fill = 0x98fb98;
      } else if (isLarge) {
        node.badge.text = '稀有箱';
        node.badge.style.fill = 0xfbbf24;
      } else {
        node.badge.text = '';
      }
    }
    for (const [id, node] of this.chestNodes.entries()) {
      if (!active.has(id)) {
        this.propLayer.removeChild(node.root);
        this.chestNodes.delete(id);
      }
    }
  }

  private syncCorpses(snap: WorldSnapshot, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const active = new Set<number>();
    for (const cp of snap.corpses ?? []) {
      active.add(cp.id);
      let node = this.corpseNodes.get(cp.id);
      if (!node) {
        const root = new Container();
        const aura = new Graphics();
        let sprite: Sprite | null = null;
        if (this.reg.propCorpse) {
          sprite = new Sprite(this.reg.propCorpse);
          sprite.anchor.set(0.5);
          sprite.width = 28;
          sprite.height = 28;
        }
        const label = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 12,
            fill: 0xfca5a5,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        label.anchor.set(0.5, 1);
        label.position.set(0, -17);
        root.addChild(aura);
        if (sprite) root.addChild(sprite);
        root.addChild(label);
        this.corpseLayer.addChild(root);
        node = { root, aura, sprite, label };
        this.corpseNodes.set(cp.id, node);
      }
      if (!node.sprite && this.reg.propCorpse) {
        const spr = new Sprite(this.reg.propCorpse);
        spr.anchor.set(0.5);
        spr.width = 28;
        spr.height = 28;
        node.root.addChildAt(spr, 1);
        node.sprite = spr;
      }
      node.root.position.set(toScreenX(cp.x), toScreenY(cp.y));
      const isNear = cp.id === snap.nearCorpseId;
      node.aura.clear();
      if (isNear && this.showDebugRings) {
        node.aura.circle(0, 0, 2.5 * ppm).stroke({ color: 0x98fb98, width: 1.2, alpha: 0.4 });
      }
      node.aura.ellipse(0, 10, 13, 5).fill({ color: 0x020617, alpha: 0.55 });
      if (isNear) {
        node.aura.circle(0, 0, 17).stroke({ color: 0x98fb98, width: 2, alpha: 0.78 });
      } else {
        node.aura.circle(0, 0, 15).stroke({ color: 0xf43f5e, width: 1.2, alpha: 0.38 });
      }
      if (!node.sprite) {
        node.aura.rect(-9, -11, 18, 22).fill({ color: 0x334155, alpha: 0.9 }).stroke({ color: 0x94a3b8, width: 1.5 });
      }
      node.label.text = `[遗体] ${cp.name}`;
    }
    for (const [id, node] of this.corpseNodes.entries()) {
      if (!active.has(id)) {
        this.corpseLayer.removeChild(node.root);
        this.corpseNodes.delete(id);
      }
    }
  }

  private syncActors(actors: ActorView[], snapTick: number, selfId: number, selfTeamId: string, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const aliveIDs = new Set<number>();
    this.lastScreenActors = [];

    for (const a of actors) {
      aliveIDs.add(a.id);
      let node = this.actorNodes.get(a.id);
      if (!node) {
        const root = new Container();
        const ring = new Graphics();
        const portraitMask = new Graphics();
        portraitMask.circle(0, 0, 14).fill({ color: 0xffffff });
        const hpBg = new Graphics();
        const isSelf = a.id === selfId;
        const label = new Text({
          text: a.name,
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: isSelf ? 11 : 10,
            fill: 0xf1f5f9,
            stroke: { color: 0x020617, width: isSelf ? 2.5 : 2 },
          }),
        });
        label.anchor.set(0.5, 1);

        const statusLabel = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: isSelf ? 11 : 10,
            fontWeight: 'bold',
            fill: 0xf87171,
            stroke: { color: 0x020617, width: isSelf ? 2.5 : 2 },
          }),
        });
        statusLabel.anchor.set(0.5, 0);

        root.addChild(ring, portraitMask, hpBg, label, statusLabel);
        this.actorLayer.addChild(root);
        node = {
          root,
          ring,
          portraitMask,
          hpBg,
          label,
          statusLabel,
          smoothed: { x: a.x, y: a.y },
          history: [{ tick: snapTick, x: a.x, y: a.y }],
          lastSampleTick: snapTick,
        };
        this.actorNodes.set(a.id, node);
      }

      if (a.id === selfId) {
        node.smoothed.x = a.x;
        node.smoothed.y = a.y;
      } else {
        if (snapTick > node.lastSampleTick) {
          const lastSample = node.history[node.history.length - 1];
          if (lastSample) {
            const jx = wrapDelta(a.x - lastSample.x, MAP_SIZE);
            const jy = wrapDelta(a.y - lastSample.y, MAP_SIZE);
            if (Math.hypot(jx, jy) > 4.5) {
              node.history.length = 0;
            }
          }
          node.history.push({ tick: snapTick, x: a.x, y: a.y });
          node.lastSampleTick = snapTick;
          if (node.history.length > 12) {
            node.history.shift();
          }
        }

        const h = node.history;
        if (h.length === 0) {
          node.smoothed.x = a.x;
          node.smoothed.y = a.y;
        } else if (h.length === 1 || this.interpTick <= h[0].tick) {
          node.smoothed.x = h[0].x;
          node.smoothed.y = h[0].y;
        } else {
          const last = h[h.length - 1];
          if (this.interpTick >= last.tick) {
            const prev = h[h.length - 2];
            const span = Math.max(1, last.tick - prev.tick);
            const extraTicks = Math.min(1.5, this.interpTick - last.tick);
            const vxTick = wrapDelta(last.x - prev.x, MAP_SIZE) / span;
            const vyTick = wrapDelta(last.y - prev.y, MAP_SIZE) / span;
            node.smoothed.x = wrapCoord(last.x + vxTick * extraTicks, MAP_SIZE);
            node.smoothed.y = wrapCoord(last.y + vyTick * extraTicks, MAP_SIZE);
          } else {
            let s0 = h[0];
            let s1 = last;
            for (let hi = 0; hi < h.length - 1; hi++) {
              if (h[hi].tick <= this.interpTick && h[hi + 1].tick >= this.interpTick) {
                s0 = h[hi];
                s1 = h[hi + 1];
                break;
              }
            }
            const span = Math.max(1e-4, s1.tick - s0.tick);
            const t = Math.max(0, Math.min(1, (this.interpTick - s0.tick) / span));
            node.smoothed.x = wrapCoord(s0.x + wrapDelta(s1.x - s0.x, MAP_SIZE) * t, MAP_SIZE);
            node.smoothed.y = wrapCoord(s0.y + wrapDelta(s1.y - s0.y, MAP_SIZE) * t, MAP_SIZE);
          }
        }
      }

      const sx = toScreenX(node.smoothed.x);
      const sy = toScreenY(node.smoothed.y);
      const radiusPx = Math.max(11, (a.radiusM || 0.45) * ppm * 1.28);

      if (a.id !== selfId) {
        this.lastScreenActors.push({ actor: a, sx, sy, r: radiusPx });
      }

      node.portraitMask.clear();
      node.portraitMask.circle(0, 0, Math.max(8, radiusPx - 2)).fill({ color: 0xffffff });

      node.root.position.set(sx, sy);
      const isMate = a.id !== selfId && !!selfTeamId && a.teamId === selfTeamId;
      const phaseLeft = a.phaseLeft ?? 0;
      const windupPct = a.phaseWindupPct ?? 0;
      const isEnemyMaterializingGhost = a.id !== selfId && !isMate && phaseLeft > 0;
      let rootAlpha = a.invulnerable ? 0.38 : a.stealth ? 0.45 : 1.0;
      if (isEnemyMaterializingGhost) {
        const ghostFrac = Math.max(0, Math.min(1, 1 - phaseLeft / 0.5));
        rootAlpha = 0.16 + 0.46 * ghostFrac;
      } else if (phaseLeft > 0) {
        rootAlpha = phaseLeft <= 0.5 ? 0.52 : 0.35;
      }
      node.root.alpha = rootAlpha;

      const pTex = getOrLoadPortrait(this.reg, a.avatar);
      if (pTex && !node.portrait) {
        const pSp = new Sprite(pTex);
        pSp.anchor.set(0.5);
        pSp.mask = node.portraitMask;
        node.root.addChildAt(pSp, 2);
        node.portrait = pSp;
      }
      if (node.portrait) {
        const d = Math.max(16, (radiusPx - 2) * 2);
        node.portrait.width = d;
        node.portrait.height = d;
        node.portrait.tint = phaseLeft > 0 ? 0x93c5fd : 0xffffff;
      }

      const clubColor = CLUB_COLORS[a.clubId] ?? 0x98fb98;
      node.ring.clear();
      node.ring.circle(0, 0, radiusPx).fill({ color: 0x111827, alpha: 0.85 }).stroke({
        color: a.superArmor ? 0xfef08a : a.deflecting ? 0x38bdf8 : clubColor,
        width: a.superArmor || a.deflecting ? 3.5 : 2.5,
      });
      if (a.id !== selfId && selfTeamId && a.teamId === selfTeamId) {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0x22d3ee, width: 2.2, alpha: 0.9 });
      } else if (a.tier === 'boss') {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0xf43f5e, width: 2.2, alpha: 0.85 });
        node.ring.circle(0, 0, radiusPx + 7).stroke({ color: 0xfacc15, width: 1.3, alpha: 0.7 });
      } else if (a.tier === 'artisan') {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0xf59e0b, width: 1.8, alpha: 0.8 });
      } else if (a.tier === 'hologram' || a.tier === 'elite') {
        node.ring.circle(0, 0, radiusPx + 4).stroke({ color: 0x38bdf8, width: 1.5, alpha: 0.72 });
      }
      if (a.sprinting) {
        node.ring.circle(0, 0, radiusPx + 6).stroke({ color: 0xf8fafc, width: 1.6, alpha: 0.48 });
      }
      if (a.dashing) {
        node.ring.arc(0, 0, radiusPx + 8, a.aimYaw - 1.05, a.aimYaw + 1.05).stroke({ color: 0xf8fafc, width: 2.8, alpha: 0.86 });
      }
      if (a.charging) {
        const fy = a.aimYaw;
        const rFront = radiusPx + 12;
        const rSide = radiusPx + 4;
        node.ring
          .moveTo(Math.cos(fy) * rFront, Math.sin(fy) * rFront)
          .lineTo(Math.cos(fy + 1.1) * rSide, Math.sin(fy + 1.1) * rSide)
          .moveTo(Math.cos(fy) * rFront, Math.sin(fy) * rFront)
          .lineTo(Math.cos(fy - 1.1) * rSide, Math.sin(fy - 1.1) * rSide)
          .stroke({ color: 0xfde047, width: 2.5, alpha: 0.85 });
      }
      if (windupPct > 0) {
        const t = performance.now() * 0.005;
        const haloR = radiusPx + 8 + Math.sin(t * 2.2) * 2.0;
        node.ring.circle(0, 0, haloR).fill({ color: 0x38bdf8, alpha: 0.14 }).stroke({ color: 0x38bdf8, width: 2.6, alpha: 0.88 });
        drawArcProgress(node.ring, 0, 0, haloR + 3, windupPct, { color: 0x93c5fd, width: 2.2 });
        for (let ri = 0; ri < 6; ri++) {
          const ang = t + (ri * Math.PI) / 3;
          node.ring.circle(Math.cos(ang) * (haloR + 3), Math.sin(ang) * (haloR + 3), 2.3).fill({ color: 0xbae6fd, alpha: 0.92 });
        }
      }
      if (phaseLeft > 0) {
        const spectralAlpha = phaseLeft <= 0.5 ? 0.85 : 0.48;
        node.ring.circle(0, 0, radiusPx + 6).fill({ color: 0x38bdf8, alpha: 0.10 }).stroke({ color: 0x7dd3fc, width: 2.0, alpha: spectralAlpha });
      }
      if (a.bushRevealed) {
        node.ring.circle(0, 0, radiusPx + 5).stroke({ color: 0xf59e0b, width: 2.0, alpha: 0.82 });
      }
      if (a.reloadLeft > 0) {
        drawArcProgress(node.ring, 0, 0, radiusPx + 5, 1 - a.reloadLeft / 1.8, { color: 0xfacc15, width: 2.2 });
      }
      if (a.id === selfId && a.channelKind) {
        drawArcProgress(node.ring, 0, 0, radiusPx + 8, a.channelPct ?? 0, { color: 0x34d399, width: 3 });
      }

      // Sleek directional wedge pip hugging the avatar rim (replaces blunt raw stick)
      const tipR = radiusPx + 8.5;
      const baseR = radiusPx + 2.2;
      const spreadAng = 0.22;
      node.ring
        .moveTo(Math.cos(a.aimYaw) * tipR, Math.sin(a.aimYaw) * tipR)
        .lineTo(Math.cos(a.aimYaw - spreadAng) * baseR, Math.sin(a.aimYaw - spreadAng) * baseR)
        .lineTo(Math.cos(a.aimYaw + spreadAng) * baseR, Math.sin(a.aimYaw + spreadAng) * baseR)
        .closePath()
        .fill({ color: a.id === selfId ? 0xfef08a : 0xe2e8f0, alpha: a.id === selfId ? 0.92 : 0.72 });

      if (a.stunned) {
        node.ring.circle(0, 0, radiusPx + 6).stroke({ color: 0xfacc15, width: 2 });
      }
      if ((a.brickChaseLeft ?? 0) > 0) {
        node.ring.circle(0, 0, radiusPx + 7).stroke({ color: 0xfacc15, width: 2.8, alpha: 0.92 });
      }
      if (a.orbitVisual === 'sun_moon_dual') {
        const t = performance.now() * 0.003;
        const rOrbit = radiusPx + 10;
        node.ring.circle(Math.cos(t) * rOrbit, Math.sin(t) * rOrbit, 4.5).fill({ color: 0xfacc15 }).stroke({ color: 0xffffff, width: 1 });
        node.ring.circle(Math.cos(t + Math.PI) * rOrbit, Math.sin(t + Math.PI) * rOrbit, 4.5).fill({ color: 0xf8fafc }).stroke({ color: 0x38bdf8, width: 1 });
      } else if (a.orbitVisual === 'five_crystals') {
        const t = performance.now() * 0.0025;
        const rOrbit = radiusPx + 11;
        const cols = [0xef4444, 0xf97316, 0xfacc15, 0x3b82f6, 0x22c55e];
        for (let ci = 0; ci < 5; ci++) {
          const ang = t + ci * ((Math.PI * 2) / 5);
          node.ring.circle(Math.cos(ang) * rOrbit, Math.sin(ang) * rOrbit, 3.8).fill({ color: cols[ci] }).stroke({ color: 0xffffff, width: 1 });
        }
      }
      if ((a.shieldFlashLeft ?? 0) > 0) {
        const shieldAlpha = Math.min(1, (a.shieldFlashLeft ?? 0) * 2.0);
        node.ring.circle(0, 0, radiusPx + 8).fill({ color: 0x38bdf8, alpha: shieldAlpha * 0.28 }).stroke({ color: 0x7dd3fc, width: 3, alpha: shieldAlpha * 0.92 });
      }

      node.hpBg.clear();
      const barW = Math.max(38, radiusPx * 2.4);
      const barY = -radiusPx - 9;
      node.hpBg.rect(-barW * 0.5, barY, barW, 5).fill({ color: 0x090d16 });
      if (a.id === selfId) {
        const pct = Math.max(0, Math.min(1, a.hp / Math.max(1, a.maxHp)));
        node.hpBg.rect(-barW * 0.5, barY, barW * pct, 5).fill({ color: 0x4ade80 });
      } else {
        const col = a.hpState === '生命危险' ? 0xef4444 : a.hpState === '伤痕累累' ? 0xf59e0b : 0x38bdf8;
        const wRatio = a.hpState === '生命危险' ? 0.25 : a.hpState === '伤痕累累' ? 0.6 : 1.0;
        node.hpBg.rect(-barW * 0.5, barY, barW * wRatio, 5).fill({ color: col });
      }

      node.label.position.set(0, barY - 3);
      const tierPrefix = isMate ? '[队]' : a.tier === 'boss' ? '★' : a.tier === 'artisan' ? '◆' : a.tier === 'hologram' ? '◈' : '';
      const npcRoleTag = a.isBot && a.npcTypeName ? ` [${a.npcTypeName}]` : '';
      node.label.text = `${tierPrefix}${a.name}${npcRoleTag}`;

      const shortSt = formatShortStatus(a);
      node.statusLabel.position.set(0, radiusPx + 4);
      node.statusLabel.text = shortSt;
    }

    for (const [id, node] of this.actorNodes.entries()) {
      if (!aliveIDs.has(id)) {
        this.actorLayer.removeChild(node.root);
        this.actorNodes.delete(id);
      }
    }
  }

  private syncMobilityFX(
    actors: ActorView[],
    dtSec: number,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
  ): void {
    const dt = Math.max(0.001, Math.min(0.1, dtSec));
    for (const a of actors) {
      if (!a.alive) continue;
      if (a.dashing || a.sprinting) {
        if (a.dashing || Math.random() < 0.55) {
          const backYaw = a.aimYaw + Math.PI;
          const spreadSide = (Math.random() - 0.5) * 0.72;
          const rx = -Math.sin(a.aimYaw) * spreadSide;
          const ry = Math.cos(a.aimYaw) * spreadSide;
          const speed = a.dashing ? 2.4 : 1.4;
          const maxLife = a.dashing ? 0.24 : 0.20;
          this.mobilityParticles.push({
            kind: 'wind',
            x: wrapCoord(a.x + Math.cos(backYaw) * 0.25 + rx, MAP_SIZE),
            y: wrapCoord(a.y + Math.sin(backYaw) * 0.25 + ry, MAP_SIZE),
            vx: Math.cos(backYaw) * speed,
            vy: Math.sin(backYaw) * speed,
            yaw: a.aimYaw,
            lenM: a.dashing ? 0.85 : 0.55,
            radM: a.dashing ? 1.8 : 1.2,
            life: maxLife,
            maxLife,
            alpha: a.dashing ? 0.58 : 0.36,
          });
        }
      }
      if (a.rolling || a.charging) {
        if (Math.random() < 0.75) {
          const backYaw = a.aimYaw + Math.PI + (Math.random() - 0.5) * 0.8;
          const maxLife = 0.34;
          this.mobilityParticles.push({
            kind: 'dust',
            x: wrapCoord(a.x + Math.cos(backYaw) * 0.28 + (Math.random() - 0.5) * 0.32, MAP_SIZE),
            y: wrapCoord(a.y + Math.sin(backYaw) * 0.28 + (Math.random() - 0.5) * 0.32, MAP_SIZE),
            vx: Math.cos(backYaw) * (0.9 + Math.random() * 0.6),
            vy: Math.sin(backYaw) * (0.9 + Math.random() * 0.6),
            yaw: backYaw,
            lenM: 0,
            radM: a.charging ? 0.34 : 0.28,
            life: maxLife,
            maxLife,
            alpha: a.charging ? 0.38 : 0.32,
          });
        }
      }
    }
    if (this.mobilityParticles.length > 140) {
      this.mobilityParticles.splice(0, this.mobilityParticles.length - 140);
    }

    this.mobilityGfx.clear();
    const keep: MobilityParticle[] = [];
    for (const pt of this.mobilityParticles) {
      pt.life -= dt;
      if (pt.life <= 0) continue;
      pt.x = wrapCoord(pt.x + pt.vx * dt, MAP_SIZE);
      pt.y = wrapCoord(pt.y + pt.vy * dt, MAP_SIZE);
      const frac = pt.life / pt.maxLife;
      const sx = toScreenX(pt.x);
      const sy = toScreenY(pt.y);
      if (pt.kind === 'wind') {
        const lenPx = pt.lenM * ppm * (0.55 + 0.45 * frac);
        const bx = sx - Math.cos(pt.yaw) * lenPx;
        const by = sy - Math.sin(pt.yaw) * lenPx;
        this.mobilityGfx
          .moveTo(bx, by)
          .lineTo(sx, sy)
          .stroke({ color: 0xf8fafc, width: pt.radM, alpha: pt.alpha * frac });
      } else {
        const radPx = pt.radM * ppm * (1.0 + (1.0 - frac) * 0.9);
        this.mobilityGfx
          .circle(sx, sy, radPx)
          .fill({ color: 0xd6cfc2, alpha: pt.alpha * frac });
      }
      keep.push(pt);
    }
    this.mobilityParticles = keep;
  }

  private syncItemSense(items: GroundItemView[], toScreenX: (x: number) => number, toScreenY: (y: number) => number): void {
    const active = new Set<number>();
    const bobSec = performance.now() * 0.003;
    for (const it of items) {
      active.add(it.id);
      const iconKey = resolveItemIconKey(it);
      const iconTex = this.reg.itemIcons[iconKey] ?? null;
      const directional = isDirectionalWeaponIcon(iconKey);
      let node = this.itemNodes.get(it.id);
      if (!node) {
        const root = new Container();
        const aura = new Graphics();
        const isChestLoot = it.tier === 'chest';
        const col = isChestLoot ? 0xfacc15 : 0x98fb98;
        aura.ellipse(0, 9, 10, 4).fill({ color: 0x020617, alpha: 0.45 });
        let sprite: Sprite | null = null;
        if (iconTex) {
          sprite = new Sprite(iconTex);
          sprite.anchor.set(0.5);
          sprite.width = 24;
          sprite.height = 24;
          sprite.rotation = directional ? -0.58 : 0;
        }
        const label = new Text({
          text: it.name,
          resolution: Math.min(2, window.devicePixelRatio || 1),
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 9.5,
            fill: col,
            stroke: { color: 0x020617, width: 2 },
          }),
        });
        label.anchor.set(0.5, 1);
        label.position.set(0, -13);
        root.addChild(aura);
        if (sprite) root.addChild(sprite);
        root.addChild(label);
        this.itemSenseLayer.addChild(root);
        node = { root, aura, sprite, label, directional };
        this.itemNodes.set(it.id, node);
      }
      if (!node.sprite && iconTex) {
        const spr = new Sprite(iconTex);
        spr.anchor.set(0.5);
        spr.width = 24;
        spr.height = 24;
        spr.rotation = directional ? -0.58 : 0;
        node.root.addChildAt(spr, 1);
        node.sprite = spr;
      }
      if (node.sprite) {
        node.sprite.y = Math.sin(bobSec + it.id * 0.7) * 1.3;
      }
      node.root.position.set(toScreenX(it.x), toScreenY(it.y));
    }
    for (const [id, node] of this.itemNodes.entries()) {
      if (!active.has(id)) {
        this.itemSenseLayer.removeChild(node.root);
        this.itemNodes.delete(id);
      }
    }
  }

  private syncCombatFloats(floats: CombatFloatView[], toScreenX: (x: number) => number, toScreenY: (y: number) => number): void {
    const active = new Set<number>();
    const fillMap: Record<string, number> = {
      phys: 0xf8fafc,
      elem: 0xc084fc,
      crit: 0xfacc15,
      shield: 0x38bdf8,
      recoil: 0xf43f5e,
      heal: 0x4ade80,
    };
    for (const f of floats) {
      active.add(f.id);
      let node = this.floatNodes.get(f.id);
      if (!node) {
        const root = new Container();
        const dmg = new Text({
          text: f.text,
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: f.color === 'crit' ? 16 : 14,
            fontWeight: 'bold',
            fill: fillMap[f.color] ?? 0xf8fafc,
            stroke: { color: 0x020617, width: 3.5 },
          }),
        });
        dmg.anchor.set(0.5, 1);
        const tag = new Text({
          text: '',
          style: new TextStyle({
            fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
            fontSize: 11,
            fontWeight: 'bold',
            fill: f.color === 'shield' ? 0x7dd3fc : f.color === 'recoil' ? 0xfda4af : 0xfef08a,
            stroke: { color: 0x020617, width: 3 },
          }),
        });
        tag.anchor.set(0.5, 0);
        tag.position.set(0, 1);
        root.addChild(dmg, tag);
        this.floatLayer.addChild(root);
        node = { root, dmg, tag };
        this.floatNodes.set(f.id, node);
      }
      const progress = Math.max(0, Math.min(1, 1 - f.ttl));
      node.root.position.set(toScreenX(f.x), toScreenY(f.y) - progress * 34);
      node.root.alpha = Math.min(1, f.ttl * 2.2);
      node.dmg.text = f.text;
      node.tag.text = (f.tags ?? []).slice(0, 2).join(' · ');
    }
    for (const [id, node] of this.floatNodes.entries()) {
      if (!active.has(id)) {
        this.floatLayer.removeChild(node.root);
        this.floatNodes.delete(id);
      }
    }
  }

  public pushSpeechBubble(ev: SpeechEvent): void {
    const raw = (ev.text || '').replace(/\s+/g, ' ').trim();
    if (!raw || ev.global) return;

    // Replace existing line from the same speaker so rapid lines stay clean.
    for (const [id, existing] of this.speechBubbles.entries()) {
      if (existing.actorId === ev.actorId) {
        this.speechLayer.removeChild(existing.text);
        existing.text.destroy();
        this.speechBubbles.delete(id);
      }
    }
    while (this.speechBubbles.size >= 4) {
      const oldest = this.speechBubbles.keys().next();
      if (oldest.done) break;
      const oldNode = this.speechBubbles.get(oldest.value);
      if (oldNode) {
        this.speechLayer.removeChild(oldNode.text);
        oldNode.text.destroy();
      }
      this.speechBubbles.delete(oldest.value);
    }

    const snippet = raw.length > 26 ? `${raw.slice(0, 25)}…` : raw;
    const textColorMap: Record<string, number> = {
      yellow: 0xfde68a,
      evergreen: 0xa7f3d0,
      lime: 0x86efac,
      red: 0xfca5a5,
      crimson: 0xfca5a5,
      ltcrimson: 0xfda4af,
      cyan: 0xa5f3fc,
      clan: 0xa5f3fc,
      violet: 0xf0abfc,
    };
    const colorKey = ev.color ?? '';
    const fillHex = ev.kind === 'lastword' ? 0xfef08a : (textColorMap[colorKey] ?? 0xf1f5f9);

    const txt = new Text({
      text: snippet,
      style: new TextStyle({
        fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
        fontSize: 10,
        fill: fillHex,
        stroke: { color: 0x020617, width: 2.5 },
      }),
    });
    txt.anchor.set(0.5, 1);
    txt.alpha = 0.88;
    this.speechLayer.addChild(txt);

    const nowMs = performance.now();
    const durMs = Math.max(1600, Math.min(3600, Math.round((ev.durationS || 2.6) * 1000)));
    this.speechBubbles.set(ev.id, {
      id: ev.id,
      actorId: ev.actorId,
      mapId: ev.mapId,
      x: ev.x,
      y: ev.y,
      expiresAtMs: nowMs + durMs,
      fadeStartMs: nowMs + Math.max(700, durMs - 600),
      text: txt,
    });
  }

  public clearSpeechBubbles(): void {
    for (const b of this.speechBubbles.values()) {
      this.speechLayer.removeChild(b.text);
      b.text.destroy();
    }
    this.speechBubbles.clear();
  }

  private syncSpeechBubbles(mapId: number, toScreenX: (x: number) => number, toScreenY: (y: number) => number): void {
    if (this.speechBubbles.size === 0) return;
    const nowMs = performance.now();
    for (const [id, b] of this.speechBubbles.entries()) {
      if (nowMs >= b.expiresAtMs || b.mapId !== mapId) {
        this.speechLayer.removeChild(b.text);
        b.text.destroy();
        this.speechBubbles.delete(id);
        continue;
      }
      const actorNode = this.actorNodes.get(b.actorId);
      if (actorNode) {
        b.text.position.set(actorNode.root.x, actorNode.root.y - 34);
      } else {
        b.text.position.set(toScreenX(b.x), toScreenY(b.y) - 32);
      }
      if (nowMs > b.fadeStartMs) {
        const left = b.expiresAtMs - nowMs;
        const span = Math.max(1, b.expiresAtMs - b.fadeStartMs);
        b.text.alpha = 0.88 * Math.max(0, Math.min(1, left / span));
      } else {
        b.text.alpha = 0.88;
      }
    }
  }
}
