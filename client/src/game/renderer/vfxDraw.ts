import { Graphics, Sprite } from 'pixi.js';
import type { WeaponSpriteMeta } from '../assets';
import type { ProjectileView, SlashView } from '../types';
import { easeOutCubic, easeOutQuint, parseHexColor } from './math';
import { drawImpactStarBurst, drawRotatedPoly, drawSweptArcTrail } from './primitives';

export interface MeleeSwingAnim {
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
  spriteMeta?: WeaponSpriteMeta;
}

export interface SmoothedPos {
  x: number;
  y: number;
}

export interface BurstVfxAnim {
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

export interface MobilityParticle {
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

export function drawStyledProjectileFX(gfx: Graphics, p: ProjectileView, px: number, py: number, ppm: number, nowSec: number): void {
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

export function drawOrientedBeamFX(gfx: Graphics, s: SlashView, sx: number, sy: number, ppm: number): void {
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

export function renderMeleeSwingAnim(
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

  const meta = anim.spriteMeta;
  const setSprite = (
    wx: number,
    wy: number,
    rot: number,
    targetPx: number,
    anchorX: number,
    flipDir = dir,
    anchorY = 0.5,
    overrideAnchor = false,
  ) => {
    if (!anim.sprite) return;
    anim.sprite.visible = fade > 0.02;
    anim.sprite.alpha = Math.min(1, fade * 1.15);
    const sY = flipDir < 0 ? -1 : 1;
    const ax = !overrideAnchor && meta ? meta.anchorX : anchorX;
    const ay = !overrideAnchor && meta ? meta.anchorY : anchorY;
    const nativeAng = meta ? meta.nativeAngle : 0;
    const span = meta && meta.lengthSpan > 0 ? meta.lengthSpan : 1;
    anim.sprite.anchor.set(ax, ay);
    const texW = Math.max(1, anim.sprite.texture.width);
    const sc = targetPx / (texW * span);
    anim.sprite.scale.set(sc, sc * sY);
    anim.sprite.position.set(wx, wy);
    anim.sprite.rotation = rot - sY * nativeAng;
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
    const gunAnchorX = meta && meta.nativeAngle !== 0 ? 1 - meta.anchorX : 0.80;
    const gunAnchorY = meta && meta.nativeAngle !== 0 ? 1 - meta.anchorY : 0.50;
    setSprite(
      ox + Math.cos(curAng) * gripDist,
      oy + Math.sin(curAng) * gripDist,
      curAng + Math.PI,
      reachPx * (isLightPistol ? 0.62 : 0.82),
      gunAnchorX,
      dir,
      gunAnchorY,
      true,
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
    const thrustDist = 4 + lunge * (reachPx * 0.30);
    setSprite(ox + fx * thrustDist, oy + fy * thrustDist, yaw, reachPx * 0.70, 0.18, 1);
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

export function renderBurstVfxAnim(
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
