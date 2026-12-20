import type { Graphics, Texture } from 'pixi.js';
import type { SpriteRegistry } from '../assets';
import type { WorldSnapshot } from '../types';
import { MAP_SIZE, wrapCoord } from './math';
import { drawArcProgress, drawDashedArc, drawDashedCircle, drawExactCrescentArc } from './primitives';

const LOB_RING_RIM = 0.8594;

export type PlaceTelegraphSpriteFn = (
  tex: Texture | null,
  x: number,
  y: number,
  diameterPx: number,
  rotation: number,
  tint: number,
  alpha: number,
  additive?: boolean,
) => boolean;

function drawGuideChevron(
  telegraphGfx: Graphics,
  cx: number,
  cy: number,
  yaw: number,
  sizePx: number,
  color: number,
  alpha: number,
  width = 1.6,
): void {
  const fx = Math.cos(yaw);
  const fy = Math.sin(yaw);
  const rx = -fy;
  const ry = fx;
  const tipX = cx + fx * sizePx * 0.55;
  const tipY = cy + fy * sizePx * 0.55;
  const tailX = cx - fx * sizePx * 0.45;
  const tailY = cy - fy * sizePx * 0.45;
  telegraphGfx
    .moveTo(tailX + rx * sizePx * 0.72, tailY + ry * sizePx * 0.72)
    .lineTo(tipX, tipY)
    .lineTo(tailX - rx * sizePx * 0.72, tailY - ry * sizePx * 0.72)
    .stroke({ color, width, alpha });
}

/**
 * Stateless WP charge hitbox telegraph renderer (1:1 exact server geometry per subclass).
 */
export function drawWpChargeGuide(
  telegraphGfx: Graphics,
  snap: WorldSnapshot,
  sxSelf: number,
  sySelf: number,
  selfFootR: number,
  yaw: number,
  ppm: number,
  nowSec: number,
): void {
  const pct = Math.max(0, Math.min(1, snap.self.attackChargePct ?? 0));
  const full = pct >= 0.999;
  const wc = snap.self.weaponClass || '';
  const fx = Math.cos(yaw);
  const fy = Math.sin(yaw);
  const previewCol = full ? 0xfef08a : 0xfbbf24;
  const pulse = full ? 0.86 + 0.1 * Math.sin(nowSec * 12) : 0.62 + 0.18 * pct;

  drawArcProgress(telegraphGfx, sxSelf, sySelf, selfFootR + 9, pct, {
    color: previewCol,
    width: full ? 2.4 : 1.8,
    alpha: full ? 0.92 : 0.76,
  });

  if (wc === 'wp_heavy_club') {
    const len = (0.3 + 0.7 * pct) * 2.4 * ppm;
    const halfW = Math.max(0.45, 1.4 * (0.3 + 0.7 * pct)) * 0.5 * ppm;
    const rx = -fy * halfW;
    const ry = fx * halfW;
    if (!full) {
      const maxLen = 2.4 * ppm;
      const mrx = -fy * 0.7 * ppm;
      const mry = fx * 0.7 * ppm;
      const tick = 8;
      telegraphGfx
        .moveTo(sxSelf + fx * (maxLen - tick) + mrx, sySelf + fy * (maxLen - tick) + mry)
        .lineTo(sxSelf + fx * maxLen + mrx, sySelf + fy * maxLen + mry)
        .lineTo(sxSelf + fx * maxLen + mrx * 0.72, sySelf + fy * maxLen + mry * 0.72)
        .moveTo(sxSelf + fx * (maxLen - tick) - mrx, sySelf + fy * (maxLen - tick) - mry)
        .lineTo(sxSelf + fx * maxLen - mrx, sySelf + fy * maxLen - mry)
        .lineTo(sxSelf + fx * maxLen - mrx * 0.72, sySelf + fy * maxLen - mry * 0.72)
        .stroke({ color: 0xe2e8f0, width: 1.0, alpha: 0.22 });
    }
    telegraphGfx
      .moveTo(sxSelf + rx, sySelf + ry).lineTo(sxSelf + fx * len + rx, sySelf + fy * len + ry)
      .moveTo(sxSelf - rx, sySelf - ry).lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
      .stroke({ color: previewCol, width: full ? 1.3 : 1.0, alpha: full ? 0.5 : 0.3 });
    const capBack = Math.min(12, len * 0.28);
    telegraphGfx
      .moveTo(sxSelf + fx * len + rx, sySelf + fy * len + ry).lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
      .stroke({ color: previewCol, width: full ? 4.6 : 3.0, alpha: pulse * 0.28 });
    telegraphGfx
      .moveTo(sxSelf + fx * (len - capBack) + rx, sySelf + fy * (len - capBack) + ry)
      .lineTo(sxSelf + fx * len + rx, sySelf + fy * len + ry)
      .lineTo(sxSelf + fx * len - rx, sySelf + fy * len - ry)
      .lineTo(sxSelf + fx * (len - capBack) - rx, sySelf + fy * (len - capBack) - ry)
      .stroke({ color: full ? 0xfefce8 : previewCol, width: full ? 2.1 : 1.5, alpha: pulse });
    const dr = full ? 3.8 : 2.8;
    const tipX = sxSelf + fx * len;
    const tipY = sySelf + fy * len;
    telegraphGfx
      .moveTo(tipX + fx * dr, tipY + fy * dr).lineTo(tipX - fy * dr, tipY + fx * dr)
      .lineTo(tipX - fx * dr, tipY - fy * dr).lineTo(tipX + fy * dr, tipY - fx * dr).closePath()
      .fill({ color: full ? 0xfefce8 : previewCol, alpha: pulse });
    return;
  }

  if (wc === 'wp_gauntlet') {
    const willDash = pct >= 0.2;
    const dashPx = willDash ? 1.5 * pct * ppm : 0;
    const ex = sxSelf + fx * dashPx;
    const ey = sySelf + fy * dashPx;
    if (willDash && dashPx > 4) {
      const laneHalf = 0.65 * ppm;
      const rx = -fy * laneHalf;
      const ry = fx * laneHalf;
      telegraphGfx
        .moveTo(sxSelf + rx, sySelf + ry).lineTo(ex + rx, ey + ry)
        .moveTo(sxSelf - rx, sySelf - ry).lineTo(ex - rx, ey - ry)
        .stroke({ color: previewCol, width: 1.0, alpha: full ? 0.34 : 0.22 });
      const chevCount = dashPx > 32 ? 3 : dashPx > 16 ? 2 : 1;
      for (let ci = 0; ci < chevCount; ci++) {
        const u = ((ci + 0.5) / chevCount + ((nowSec * 1.8) % 1) * (1 / chevCount)) % 1;
        const d = Math.max(selfFootR * 0.6, u * dashPx);
        if (d < dashPx - 3) {
          drawGuideChevron(telegraphGfx, sxSelf + fx * d, sySelf + fy * d, yaw, 5.5, previewCol, 0.54 * (1 - u * 0.3), 1.4);
        }
      }
      const dr = 3.5;
      telegraphGfx
        .moveTo(ex, ey - dr).lineTo(ex + dr, ey).lineTo(ex, ey + dr).lineTo(ex - dr, ey).closePath()
        .stroke({ color: previewCol, width: 1.2, alpha: 0.72 });
    }
    drawExactCrescentArc(telegraphGfx, ex, ey, 1.35 * ppm, yaw, 105, previewCol, pulse, full);
    return;
  }

  if (wc === 'wp_whip') {
    const half = (130 * 0.5 * Math.PI) / 180;
    const fullR = 3.0 * ppm;
    const nearR = 0.9 * ppm;
    if (!full) {
      drawExactCrescentArc(telegraphGfx, sxSelf, sySelf, nearR, yaw, 130, 0xfb923c, 0.78, false);
      drawDashedArc(telegraphGfx, sxSelf, sySelf, fullR, yaw, 130, 8, 0.48, { color: 0xe2e8f0, width: 1.1, alpha: 0.24 });
    } else {
      drawExactCrescentArc(telegraphGfx, sxSelf, sySelf, fullR, yaw, 130, 0xfef08a, pulse, true);
      drawDashedArc(telegraphGfx, sxSelf, sySelf, nearR, yaw, 130, 5, 0.45, { color: 0x94a3b8, width: 1.1, alpha: 0.36 });
      for (const side of [-1, 1]) {
        const ang = yaw + side * half;
        telegraphGfx
          .moveTo(sxSelf + Math.cos(ang) * nearR, sySelf + Math.sin(ang) * nearR)
          .lineTo(sxSelf + Math.cos(ang) * fullR, sySelf + Math.sin(ang) * fullR);
      }
      telegraphGfx.stroke({ color: 0xfef08a, width: 1.1, alpha: 0.34 });
    }
    return;
  }

  if (wc === 'wp_brick') {
    const rng = 1.45 * ppm;
    drawExactCrescentArc(telegraphGfx, sxSelf, sySelf, rng, yaw, 100, previewCol, pulse, full);
    if (full) {
      telegraphGfx.circle(sxSelf + fx * (rng + 5), sySelf + fy * (rng + 5), 2.6).fill({ color: 0xfefce8, alpha: pulse });
    }
    return;
  }

  if (wc === 'wp_club') {
    const rng = (0.3 + 0.7 * pct) * 2.2 * ppm;
    if (!full) {
      drawDashedArc(telegraphGfx, sxSelf, sySelf, 2.2 * ppm, yaw, 115, 7, 0.44, { color: 0xe2e8f0, width: 1.0, alpha: 0.18 });
    }
    drawExactCrescentArc(telegraphGfx, sxSelf, sySelf, rng, yaw, 115, previewCol, pulse, full);
    return;
  }

  drawExactCrescentArc(telegraphGfx, sxSelf, sySelf, 2.0 * ppm, yaw, 105, previewCol, pulse, full);
}

/**
 * Stateless WC reverse-slingshot throw guidance (lobbed arc pearls + flat throw chevrons).
 */
export function drawWcThrowGuide(
  telegraphGfx: Graphics,
  vfxGfx: Graphics,
  placeTelegraphSprite: PlaceTelegraphSpriteFn,
  snap: WorldSnapshot,
  reg: SpriteRegistry,
  selfX: number,
  selfY: number,
  sxSelf: number,
  sySelf: number,
  selfFootR: number,
  yaw: number,
  pullDist: number,
  toScreenX: (wx: number) => number,
  toScreenY: (wy: number) => number,
  ppm: number,
  nowSec: number,
): void {
  const fx = Math.cos(yaw);
  const fy = Math.sin(yaw);
  const isLob = snap.self.weaponClass === 'wc_lob';
  const targetDist = isLob ? Math.max(1.8, Math.min(12.0, pullDist * 2.0)) : 11.5;

  const pullPx = Math.min(pullDist * ppm, 5.5 * ppm);
  const backX = sxSelf - fx * pullPx;
  const backY = sySelf - fy * pullPx;
  for (let bi = 1; bi <= 4; bi++) {
    const u = bi / 5;
    telegraphGfx
      .circle(sxSelf - fx * (pullPx * u), sySelf - fy * (pullPx * u), 1.4 + u * 0.9)
      .fill({ color: 0xfde68a, alpha: 0.18 + u * 0.26 });
  }
  const gr = 4.6;
  telegraphGfx
    .moveTo(backX, backY - gr).lineTo(backX + gr, backY).lineTo(backX, backY + gr).lineTo(backX - gr, backY).closePath()
    .stroke({ color: 0xfde68a, width: 1.3, alpha: 0.68 });

  if (isLob) {
    const ex = toScreenX(wrapCoord(selfX + fx * targetDist, MAP_SIZE));
    const ey = toScreenY(wrapCoord(selfY + fy * targetDist, MAP_SIZE));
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
      const w = Math.sin(u * Math.PI);
      const pr = 1.6 + w * 1.4;
      const pAlpha = 0.2 + w * 0.38;
      vfxGfx.circle(ax, ay, pr + 1.4).fill({ color: 0xf59e0b, alpha: pAlpha * 0.32 });
      vfxGfx.circle(ax, ay, pr).fill({ color: 0xfef3c7, alpha: pAlpha });
    }
    const splashR = 1.8 * ppm;
    const ringAlpha = 0.72 + 0.12 * Math.sin(nowSec * 5.0);
    if (!placeTelegraphSprite(reg.aimLobRing, ex, ey, (splashR / LOB_RING_RIM) * 2, nowSec * 0.55, 0xfde68a, ringAlpha, true)) {
      drawDashedCircle(telegraphGfx, ex, ey, splashR, 16, 0.58, { color: 0xfbbf24, width: 1.5, alpha: ringAlpha });
    }
    telegraphGfx.circle(ex, ey, 2.3).fill({ color: 0xfef9c3, alpha: 0.88 });
    return;
  }

  const guideLenPx = Math.min(4.8, targetDist) * ppm;
  const startPx = selfFootR + 7;
  for (let si = 0; si < 6; si++) {
    const u0 = si / 6;
    const u1 = (si + 1) / 6;
    const d0 = startPx + (guideLenPx - startPx) * u0;
    const d1 = startPx + (guideLenPx - startPx) * u1;
    telegraphGfx
      .moveTo(sxSelf + fx * d0, sySelf + fy * d0).lineTo(sxSelf + fx * d1, sySelf + fy * d1)
      .stroke({ color: 0xfde68a, width: 1.4 - u0 * 0.5, alpha: 0.44 * (1 - u0) * (1 - u0) });
  }
  const rx = -fy * 0.28 * ppm;
  const ry = fx * 0.28 * ppm;
  const w0 = startPx + 4;
  const w1 = Math.min(guideLenPx * 0.48, startPx + 1.7 * ppm);
  if (w1 > w0 + 4) {
    telegraphGfx
      .moveTo(sxSelf + fx * w0 + rx, sySelf + fy * w0 + ry).lineTo(sxSelf + fx * w1 + rx, sySelf + fy * w1 + ry)
      .moveTo(sxSelf + fx * w0 - rx, sySelf + fy * w0 - ry).lineTo(sxSelf + fx * w1 - rx, sySelf + fy * w1 - ry)
      .stroke({ color: 0xfbbf24, width: 1.0, alpha: 0.22 });
  }
  const flow = (nowSec * 1.45) % 1;
  for (let ci = 0; ci < 3; ci++) {
    const u = (ci + flow) / 3;
    const distPx = startPx + u * (guideLenPx - startPx);
    drawGuideChevron(telegraphGfx, sxSelf + fx * distPx, sySelf + fy * distPx, yaw, 6.5 - u * 1.4, 0xfef08a, 0.68 * Math.sin(u * Math.PI), 1.6);
  }
}
