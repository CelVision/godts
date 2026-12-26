import type { Graphics } from 'pixi.js';
import type { ActorView } from '../types';
import { CLUB_COLORS } from './math';
import { drawArcProgress } from './primitives';

const FIVE_CRYSTAL_COLORS = [0xef4444, 0xf97316, 0xfacc15, 0x3b82f6, 0x22c55e] as const;

export interface ActorAuraParams {
  actor: ActorView;
  sx: number;
  sy: number;
  radiusPx: number;
  isSelf: boolean;
  isMate: boolean;
  phaseLeft: number;
  windupPct: number;
  moveYaw: number;
  moveIdleSec: number;
  alpha: number;
  nowMs: number;
  ppm: number;
}

/**
 * Stateless Split-Layer drawer for actor rings, Boss/tier markers, sprint/dash/charge arcs,
 * phase windup halos, orbit visuals, drain auras, barrier heat arcs, and shield flashes.
 * Every stroke/fill multiplies by `alpha` so Split-Layer opacity matches legacy Container alpha.
 */
export function drawActorAuraLayer(g: Graphics, p: ActorAuraParams): void {
  const { actor: a, sx, sy, radiusPx, isSelf, isMate, phaseLeft, windupPct, moveYaw, moveIdleSec, alpha, nowMs, ppm } = p;
  const clubColor = CLUB_COLORS[a.clubId] ?? 0x98fb98;

  // A dark keyline makes the local character legible on bright portals and snow.
  if (isSelf) {
    g.circle(sx, sy, radiusPx + 1.5).stroke({ color: 0x081113, width: 3, alpha: 0.95 * alpha });
  }
  g.circle(sx, sy, radiusPx).fill({ color: 0x111827, alpha: 0.85 * alpha }).stroke({
    color: a.superArmor ? 0xfef08a : a.deflecting ? 0x38bdf8 : clubColor,
    width: a.superArmor || a.deflecting ? 3.5 : 2.5,
    alpha,
  });

  if (isMate) {
    g.circle(sx, sy, radiusPx + 4).stroke({ color: 0x22d3ee, width: 2.2, alpha: 0.9 * alpha });
  } else if (a.tier === 'boss') {
    g.circle(sx, sy, radiusPx + 4).stroke({ color: 0xf43f5e, width: 2.2, alpha: 0.85 * alpha });
    g.circle(sx, sy, radiusPx + 7).stroke({ color: 0xfacc15, width: 1.3, alpha: 0.7 * alpha });
  } else if (a.tier === 'artisan') {
    g.circle(sx, sy, radiusPx + 4).stroke({ color: 0xf59e0b, width: 1.8, alpha: 0.8 * alpha });
  } else if (a.tier === 'hologram' || a.tier === 'elite') {
    g.circle(sx, sy, radiusPx + 4).stroke({ color: 0x38bdf8, width: 1.5, alpha: 0.72 * alpha });
  }

  if (a.sprinting) {
    g.circle(sx, sy, radiusPx + 6).stroke({ color: 0xf8fafc, width: 1.6, alpha: 0.48 * alpha });
  }
  if (a.dashing) {
    const dy = moveIdleSec < 0.15 ? moveYaw : a.aimYaw;
    // Start the dash arc as its own path. Without this, Pixi connects it to
    // the last aura circle and strokes a stray line across the battlefield.
    g.beginPath();
    g.arc(sx, sy, radiusPx + 8, dy - 1.05, dy + 1.05)
      .stroke({ color: 0xf8fafc, width: 2.8, alpha: 0.86 * alpha })
      .beginPath();
  }
  if (a.charging) {
    const fy = moveIdleSec < 0.12 ? moveYaw : a.aimYaw;
    const rFront = radiusPx + 12;
    const rSide = radiusPx + 4;
    g.moveTo(sx + Math.cos(fy) * rFront, sy + Math.sin(fy) * rFront)
      .lineTo(sx + Math.cos(fy + 1.1) * rSide, sy + Math.sin(fy + 1.1) * rSide)
      .moveTo(sx + Math.cos(fy) * rFront, sy + Math.sin(fy) * rFront)
      .lineTo(sx + Math.cos(fy - 1.1) * rSide, sy + Math.sin(fy - 1.1) * rSide)
      .stroke({ color: 0xfde047, width: 2.5, alpha: 0.85 * alpha });
  }
  if (windupPct > 0) {
    const t = nowMs * 0.005;
    const haloR = radiusPx + 8 + Math.sin(t * 2.2) * 2.0;
    g.circle(sx, sy, haloR).fill({ color: 0x38bdf8, alpha: 0.14 * alpha }).stroke({ color: 0x38bdf8, width: 2.6, alpha: 0.88 * alpha });
    drawArcProgress(g, sx, sy, haloR + 3, windupPct, { color: 0x93c5fd, width: 2.2, alpha });
    for (let ri = 0; ri < 6; ri++) {
      const ang = t + (ri * Math.PI) / 3;
      g.circle(sx + Math.cos(ang) * (haloR + 3), sy + Math.sin(ang) * (haloR + 3), 2.3).fill({ color: 0xbae6fd, alpha: 0.92 * alpha });
    }
  }
  if (phaseLeft > 0) {
    const spectralAlpha = (phaseLeft <= 0.5 ? 0.85 : 0.48) * alpha;
    g.circle(sx, sy, radiusPx + 6).fill({ color: 0x38bdf8, alpha: 0.1 * alpha }).stroke({ color: 0x7dd3fc, width: 2.0, alpha: spectralAlpha });
  }
  if (a.bushRevealed) {
    g.circle(sx, sy, radiusPx + 5).stroke({ color: 0xf59e0b, width: 2.0, alpha: 0.82 * alpha });
  }
  if (a.reloadLeft > 0) {
    drawArcProgress(g, sx, sy, radiusPx + 5, 1 - a.reloadLeft / 1.8, { color: 0xfacc15, width: 2.2, alpha });
  }
  if (isSelf && a.channelKind) {
    drawArcProgress(g, sx, sy, radiusPx + 8, a.channelPct ?? 0, { color: 0x34d399, width: 3, alpha });
  }

  const tipR = radiusPx + (isSelf ? 11 : 8.5);
  const baseR = radiusPx + 2.2;
  const spreadAng = 0.22;
  g.moveTo(sx + Math.cos(a.aimYaw) * tipR, sy + Math.sin(a.aimYaw) * tipR)
    .lineTo(sx + Math.cos(a.aimYaw - spreadAng) * baseR, sy + Math.sin(a.aimYaw - spreadAng) * baseR)
    .lineTo(sx + Math.cos(a.aimYaw + spreadAng) * baseR, sy + Math.sin(a.aimYaw + spreadAng) * baseR)
    .closePath()
    .fill({ color: isSelf ? 0xffdf93 : 0xe2e8f0, alpha: (isSelf ? 1 : 0.72) * alpha });
  if (isSelf) g.stroke({ color: 0x251d15, alpha, width: 1.25 });

  if (a.stunned) {
    g.circle(sx, sy, radiusPx + 6).stroke({ color: 0xfacc15, width: 2, alpha });
  }
  if ((a.brickChaseLeft ?? 0) > 0) {
    g.circle(sx, sy, radiusPx + 7).stroke({ color: 0xfacc15, width: 2.8, alpha: 0.92 * alpha });
  }
  if (a.orbitVisual === 'sun_moon_dual') {
    const t = nowMs * 0.003;
    const rOrbit = radiusPx + 10;
    g.circle(sx + Math.cos(t) * rOrbit, sy + Math.sin(t) * rOrbit, 4.5).fill({ color: 0xfacc15, alpha }).stroke({ color: 0xffffff, width: 1, alpha });
    g.circle(sx + Math.cos(t + Math.PI) * rOrbit, sy + Math.sin(t + Math.PI) * rOrbit, 4.5).fill({ color: 0xf8fafc, alpha }).stroke({ color: 0x38bdf8, width: 1, alpha });
  } else if (a.orbitVisual === 'five_crystals') {
    const t = nowMs * 0.0025;
    const rOrbit = radiusPx + 11;
    for (let ci = 0; ci < 5; ci++) {
      const ang = t + ci * ((Math.PI * 2) / 5);
      g.circle(sx + Math.cos(ang) * rOrbit, sy + Math.sin(ang) * rOrbit, 3.8).fill({ color: FIVE_CRYSTAL_COLORS[ci], alpha }).stroke({ color: 0xffffff, width: 1, alpha });
    }
  }
  if ((a.drainAuraMask ?? 0) !== 0) {
    const dm = a.drainAuraMask ?? 0;
    const auraCol = (dm & 2) !== 0 ? 0xd946ef : (dm & 4) !== 0 ? 0xf59e0b : 0x14b8a6;
    g.circle(sx, sy, 7.0 * ppm).fill({ color: auraCol, alpha: 0.035 * alpha }).stroke({ color: auraCol, width: 1.4, alpha: 0.34 * alpha });
  }
  if ((a.barrierMask ?? 0) !== 0) {
    const bm = a.barrierMask ?? 0;
    const bBroken = (bm & 8) !== 0;
    const bPhys = (bm & 1) !== 0;
    const bElem = (bm & 2) !== 0;
    const bR = radiusPx + 4.8;
    if (bPhys || bElem) {
      if (bBroken) {
        g.circle(sx, sy, bR).stroke({ color: 0xf87171, width: 1.5, alpha: 0.45 * alpha });
      } else {
        const bCol = bPhys && bElem ? 0xc4b5fd : bPhys ? 0xe2e8f0 : 0x818cf8;
        g.circle(sx, sy, bR).stroke({ color: bCol, width: 1.8, alpha: 0.72 * alpha });
        const heat = Math.max(0, Math.min(1, a.barrierHeatPct ?? 0));
        if (heat > 0.01) {
          const hCol = heat >= 0.75 ? 0xef4444 : heat >= 0.4 ? 0xf59e0b : 0x38bdf8;
          drawArcProgress(g, sx, sy, bR + 2.2, heat, { color: hCol, width: 2.2, alpha });
        }
      }
    }
  }
  if ((a.shieldFlashLeft ?? 0) > 0) {
    const shieldAlpha = Math.min(1, (a.shieldFlashLeft ?? 0) * 2.0) * alpha;
    g.circle(sx, sy, radiusPx + 8).fill({ color: 0x38bdf8, alpha: shieldAlpha * 0.28 }).stroke({ color: 0x7dd3fc, width: 3, alpha: shieldAlpha * 0.92 });
  }
}
