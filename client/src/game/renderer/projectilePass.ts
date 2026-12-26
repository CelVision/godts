import { Container, Graphics, Sprite, Texture } from 'pixi.js';
import type { SpriteRegistry } from '../assets';
import { getOrLoadItemTexture, getOrLoadProjectileSprite } from '../itemArtRegistry';
import type { ProjectileView, WorldSnapshot } from '../types';
import { drawWcThrowGuide, drawWpChargeGuide } from './aimGuideDraw';
import { BASE_PPM, ELEM_HEX, MAP_SIZE, parseHexColor, wrapCoord, wrapDelta } from './math';
import type { PoolStats } from './objectPool';
import { drawArcProgress, drawDashedCircle } from './primitives';
import { drawOrientedBeamFX, drawStyledProjectileFX } from './vfxDraw';

interface ProjInterpEntry {
  snapTick: number;
  x: number;
  y: number;
  vx: number;
  vy: number;
  snapMs: number;
}

const MINE_RING_RIM = 0.8533;
const LOB_RING_RIM = 0.8594;

/**
 * Projectile, mine/trap, aiming telegraph, beam, and Boss hazard render pass.
 * Reuses pooled telegraph sprites and a scratch Set to keep per-frame allocations at zero.
 */
export class ProjectilePass {
  private readonly projInterp = new Map<number, ProjInterpEntry>();
  private readonly telegraphSprites: Sprite[] = [];
  private telegraphSpriteUsed = 0;
  private readonly entitySprites: Sprite[] = [];
  private entitySpriteUsed = 0;

  constructor(
    private readonly mineGfx: Graphics,
    private readonly telegraphLayer: Container,
    private readonly telegraphGfx: Graphics,
    private readonly vfxGfx: Graphics,
  ) {}

  clearInterp(): void {
    this.projInterp.clear();
  }

  destroy(): void {
    this.projInterp.clear();
    this.telegraphSprites.length = 0;
    this.telegraphSpriteUsed = 0;
    this.entitySprites.length = 0;
    this.entitySpriteUsed = 0;
  }

  private placeEntitySprite(
    tex: Texture | null,
    x: number,
    y: number,
    sizePx: number,
    rotation: number,
    tint: number,
    alpha: number,
  ): boolean {
    if (!tex || sizePx <= 2 || alpha <= 0.01) return false;
    let sp = this.entitySprites[this.entitySpriteUsed];
    if (!sp) {
      sp = new Sprite(tex);
      sp.anchor.set(0.5);
      this.telegraphLayer.addChild(sp);
      this.entitySprites.push(sp);
    } else if (sp.texture !== tex) {
      sp.texture = tex;
    }
    sp.visible = true;
    sp.position.set(x, y);
    sp.width = sizePx;
    sp.height = sizePx;
    sp.rotation = rotation;
    sp.tint = tint;
    sp.alpha = alpha;
    sp.blendMode = 'normal';
    this.entitySpriteUsed++;
    return true;
  }

  getPoolStats(): PoolStats {
    return {
      active: this.telegraphSpriteUsed,
      pooled: Math.max(0, this.telegraphSprites.length - this.telegraphSpriteUsed),
      created: this.telegraphSprites.length,
    };
  }

  private readonly placeTelegraphSprite = (
    tex: Texture | null,
    x: number,
    y: number,
    diameterPx: number,
    rotation: number,
    tint: number,
    alpha: number,
    additive = true,
  ): boolean => {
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
  };

  render(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    selfX: number,
    selfY: number,
    effectiveAimYaw: number,
    effectiveAimDistM: number,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    nowMs: number,
    nowSec: number,
    showDebugRings: boolean,
    activeProjIdsScratch: Set<number>,
  ): void {
    this.mineGfx.clear();
    this.telegraphGfx.clear();
    this.telegraphSpriteUsed = 0;
    this.entitySpriteUsed = 0;

    this.drawMinesAndTraps(snap, reg, toScreenX, toScreenY, ppm, nowSec, showDebugRings);

    this.vfxGfx.clear();
    const sxSelf = toScreenX(selfX);
    const sySelf = toScreenY(selfY);
    const selfFootR = Math.max(12, (snap.self.radiusM || 0.42) * ppm);

    if (snap.self.attackCharging) {
      drawWpChargeGuide(this.telegraphGfx, snap, sxSelf, sySelf, selfFootR, effectiveAimYaw, ppm, nowSec);
    }
    if (snap.self.aimingThrow) {
      drawWcThrowGuide(
        this.telegraphGfx,
        this.vfxGfx,
        this.placeTelegraphSprite,
        snap,
        reg,
        selfX,
        selfY,
        sxSelf,
        sySelf,
        selfFootR,
        effectiveAimYaw,
        effectiveAimDistM,
        toScreenX,
        toScreenY,
        ppm,
        nowSec,
      );
    }

    this.drawProjectiles(snap, reg, toScreenX, toScreenY, ppm, nowMs, nowSec, activeProjIdsScratch);
    for (let i = this.telegraphSpriteUsed; i < this.telegraphSprites.length; i++) {
      this.telegraphSprites[i].visible = false;
    }
    for (let i = this.entitySpriteUsed; i < this.entitySprites.length; i++) {
      this.entitySprites[i].visible = false;
    }

    this.drawSlashHazardsAndBeams(snap, toScreenX, toScreenY, ppm, nowMs);
  }

  private drawMinesAndTraps(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    nowSec: number,
    showDebugRings: boolean,
  ): void {
    const mines = snap.mines ?? [];
    for (let i = 0; i < mines.length; i++) {
      const m = mines[i];
      const mx = toScreenX(m.x);
      const my = toScreenY(m.y);
      const elemCol = (m.elem && ELEM_HEX[m.elem]) || 0xdc2626;
      const mineTex = getOrLoadItemTexture(reg, { iconId: m.iconId, kind: 'WD' }, false);
      if (m.armed) {
        if (showDebugRings) {
          const rPx = m.radiusM * ppm;
          if (!this.placeTelegraphSprite(reg.aimMineRing, mx, my, (rPx / MINE_RING_RIM) * 2, nowSec * 0.25, elemCol, 0.44, true)) {
            drawDashedCircle(this.telegraphGfx, mx, my, rPx, 16, 0.55, { color: elemCol, width: 1.2, alpha: 0.36 });
          }
        }
        this.mineGfx.circle(mx, my, 12.5).fill({ color: elemCol, alpha: 0.22 }).stroke({ color: elemCol, width: 1.4, alpha: 0.65 });
        if (!this.placeEntitySprite(mineTex, mx, my, 22, 0, 0xffffff, 0.96)) {
          this.mineGfx.circle(mx, my, 7.5).fill({ color: elemCol, alpha: 0.9 }).stroke({ color: 0xfef08a, width: 1.6 });
        }
      } else {
        this.mineGfx.circle(mx, my, 11.5).fill({ color: 0x0f172a, alpha: 0.35 }).stroke({ color: elemCol, width: 1.4, alpha: 0.72 });
        if (!this.placeEntitySprite(mineTex, mx, my, 20, 0, 0xe2e8f0, 0.85)) {
          this.mineGfx.circle(mx, my, 8.5).stroke({ color: elemCol, width: 1.6, alpha: 0.85 });
        }
        drawArcProgress(this.mineGfx, mx, my, 13.5, m.armPct, { color: 0xfde047, width: 2.2 });
      }
    }

    const traps = snap.traps ?? [];
    for (let i = 0; i < traps.length; i++) {
      const tr = traps[i];
      const tx = toScreenX(tr.x);
      const ty = toScreenY(tr.y);
      const blastPx = Math.max(8, tr.radiusM * ppm);
      const pulse = 0.56 + 0.14 * Math.sin(nowSec * 3.6 + tr.id);
      if (!this.placeTelegraphSprite(reg.aimMineRing, tx, ty, (blastPx / MINE_RING_RIM) * 2, -nowSec * 0.35, 0xf87171, pulse, true)) {
        drawDashedCircle(this.telegraphGfx, tx, ty, blastPx, 8, 0.5, { color: 0xf87171, width: 1.4, alpha: pulse });
      }
      const cr = 4.2;
      this.mineGfx
        .moveTo(tx, ty - cr).lineTo(tx + cr, ty).lineTo(tx, ty + cr).lineTo(tx - cr, ty).closePath()
        .fill({ color: 0xef4444, alpha: 0.86 })
        .stroke({ color: 0xfecaca, width: 1.0, alpha: 0.9 });
    }
  }

  private drawProjectiles(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    nowPerfMs: number,
    nowSec: number,
    activeProjIdsScratch: Set<number>,
  ): void {
    activeProjIdsScratch.clear();
    const projectiles = snap.projectiles ?? [];
    for (let i = 0; i < projectiles.length; i++) {
      const p = projectiles[i];
      activeProjIdsScratch.add(p.id);
      let entry = this.projInterp.get(p.id);
      if (!entry) {
        entry = { snapTick: snap.tick, x: p.x, y: p.y, vx: p.vx, vy: p.vy, snapMs: nowPerfMs };
        this.projInterp.set(p.id, entry);
      } else if (entry.snapTick !== snap.tick) {
        entry.snapTick = snap.tick;
        entry.x = p.x;
        entry.y = p.y;
        entry.vx = p.vx;
        entry.vy = p.vy;
        entry.snapMs = nowPerfMs;
      }
      const leadSec = Math.min(0.055, Math.max(0, (nowPerfMs - entry.snapMs) / 1000));
      const px = toScreenX(wrapCoord(entry.x + entry.vx * leadSec, MAP_SIZE));
      const py = toScreenY(wrapCoord(entry.y + entry.vy * leadSec, MAP_SIZE));
      if (p.lobbed && p.targetX !== undefined && p.targetY !== undefined) {
        const tx = toScreenX(p.targetX);
        const ty = toScreenY(p.targetY);
        const prog = Math.max(0, Math.min(1, p.arcProgress ?? 0.5));
        const groundSpanM = Math.max(1.8, Math.hypot(wrapDelta(p.targetX - (p.startX ?? p.x), MAP_SIZE), wrapDelta(p.targetY - (p.startY ?? p.y), MAP_SIZE)));
        const peakHPx = Math.max(1.5, Math.min(3.8, groundSpanM * 0.3)) * ppm;
        const heightFrac = 4 * prog * (1 - prog);
        const elevPx = heightFrac * peakHPx;
        const shadowRx = Math.max(4, (7.5 - 3.0 * heightFrac) * (ppm / BASE_PPM));
        this.telegraphGfx.ellipse(px, py, shadowRx, shadowRx * 0.52).fill({ color: 0x020617, alpha: 0.48 });
        if (p.landRadiusM) {
          const rPx = p.landRadiusM * ppm;
          const ringAlpha = 0.26 + prog * 0.46;
          if (!this.placeTelegraphSprite(reg.aimLobRing, tx, ty, (rPx / LOB_RING_RIM) * 2, nowSec * 0.9 + p.id, 0xfb923c, ringAlpha, true)) {
            drawDashedCircle(this.telegraphGfx, tx, ty, rPx, 12, 0.55, { color: 0xfb923c, width: 1.4, alpha: ringAlpha });
          }
          this.telegraphGfx.circle(tx, ty, Math.max(3, rPx * (1 - prog * 0.85))).stroke({ color: 0xfef08a, width: 1.0, alpha: 0.16 + prog * 0.34 });
        }
        const drawY = py - elevPx;
        const projDrawn = this.tryDrawProjectileSprite(reg, p, px, drawY, ppm, nowSec);
        if (!projDrawn) {
          drawStyledProjectileFX(this.vfxGfx, p, px, drawY, ppm, nowSec);
        }
      } else {
        const projDrawn = this.tryDrawProjectileSprite(reg, p, px, py, ppm, nowSec);
        if (!projDrawn) {
          drawStyledProjectileFX(this.vfxGfx, p, px, py, ppm, nowSec);
        }
        if ((p.kind === 'thrown' || p.kind === 'cannon' || p.kind === 'wf_orb') && p.targetX !== undefined && p.targetY !== undefined && p.landRadiusM) {
          const ringCol = p.kind === 'cannon' ? 0xf87171 : 0xfbbf24;
          const rPx = p.landRadiusM * ppm;
          const tx = toScreenX(p.targetX);
          const ty = toScreenY(p.targetY);
          if (!this.placeTelegraphSprite(reg.aimLobRing, tx, ty, (rPx / LOB_RING_RIM) * 2, nowSec * 0.8 + p.id, ringCol, 0.46, true)) {
            drawDashedCircle(this.telegraphGfx, tx, ty, rPx, 12, 0.5, { color: ringCol, width: 1.3, alpha: 0.42 });
          }
        }
      }
    }
    for (const id of this.projInterp.keys()) {
      if (!activeProjIdsScratch.has(id)) {
        this.projInterp.delete(id);
      }
    }
  }

  private tryDrawProjectileSprite(
    reg: SpriteRegistry,
    p: ProjectileView,
    px: number,
    py: number,
    ppm: number,
    nowSec: number,
  ): boolean {
    const ang = Math.atan2(p.vy, p.vx);
    const baseCol = parseHexColor(p.color, 0xffffff);
    if (p.kind === 'thrown') {
      const wepTex = getOrLoadItemTexture(reg, { iconId: p.iconId, kind: 'WC' }, false);
      if (!wepTex) return false;
      const sz = Math.max(18, (p.radiusM ?? 0.35) * ppm * 1.45);
      return this.placeEntitySprite(wepTex, px, py, sz, nowSec * 10 + p.id, 0xffffff, 0.98);
    }
    const found = getOrLoadProjectileSprite(reg, p.spriteKey);
    if (!found) return false;
    const { texture, meta } = found;
    const scale = meta.scale && meta.scale > 0 ? meta.scale : 1.0;
    const sz = Math.max(14, (p.radiusM ?? 0.25) * ppm * 1.9 * scale);
    const rot = meta.spinRadPerSec ? nowSec * meta.spinRadPerSec + p.id : ang - (meta.nativeAngle || 0);
    const tint = meta.tintable ? baseCol : 0xffffff;
    return this.placeEntitySprite(texture, px, py, sz, rot, tint, 0.96);
  }

  private drawSlashHazardsAndBeams(
    snap: WorldSnapshot,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    nowMs: number,
  ): void {
    const slashes = snap.slashes ?? [];
    for (let i = 0; i < slashes.length; i++) {
      const s = slashes[i];
      const sx = toScreenX(s.x);
      const sy = toScreenY(s.y);
      if (s.kind === 'WF_wave' || s.kind === 'beam') {
        drawOrientedBeamFX(this.vfxGfx, s, sx, sy, ppm);
      } else if (s.kind === 'telegraph_circle' || s.kind === 'hazard_fire' || s.kind === 'hazard_frost_fire' || s.kind === 'hazard_pillar') {
        const rPx = Math.max(8, (s.radiusM || 2.5) * ppm);
        const col = parseHexColor(s.color, s.kind === 'hazard_pillar' ? 0xfacc15 : s.kind === 'hazard_frost_fire' ? 0x38bdf8 : 0xef4444);
        const pulse = 0.5 + 0.5 * Math.sin(nowMs * 0.014 + s.id);
        if (s.kind === 'hazard_frost_fire') {
          this.vfxGfx.circle(sx, sy, rPx).fill({ color: 0xf97316, alpha: 0.14 + pulse * 0.08 }).stroke({ color: 0x38bdf8, width: 2.6, alpha: 0.72 + pulse * 0.2 }).circle(sx, sy, rPx * 0.65).stroke({ color: 0xf97316, width: 1.6, alpha: 0.6 });
        } else if (s.kind === 'hazard_fire') {
          this.vfxGfx.circle(sx, sy, rPx).fill({ color: 0xf97316, alpha: 0.16 + pulse * 0.08 }).stroke({ color: 0xef4444, width: 2.0, alpha: 0.68 });
        } else if (s.kind === 'hazard_pillar') {
          this.vfxGfx.circle(sx, sy, rPx).fill({ color: 0xfacc15, alpha: 0.22 + pulse * 0.12 }).stroke({ color: 0xfef08a, width: 3.0, alpha: 0.88 });
        } else {
          this.vfxGfx.circle(sx, sy, rPx).fill({ color: col, alpha: 0.12 + pulse * 0.1 }).stroke({ color: col, width: 2.2, alpha: 0.8 });
        }
        this.vfxGfx.beginPath();
      } else if (s.kind === 'telegraph_sector') {
        const rPx = Math.max(12, (s.radiusM || 8) * ppm);
        const half = ((s.arcDeg || 40) * 0.5 * Math.PI) / 180;
        const col = parseHexColor(s.color, 0xf97316);
        this.vfxGfx.moveTo(sx, sy).arc(sx, sy, rPx, s.yaw - half, s.yaw + half).closePath().fill({ color: col, alpha: 0.14 }).stroke({ color: col, width: 2.0, alpha: 0.72 });
        this.vfxGfx.beginPath();
      } else if (s.kind === 'telegraph_laser' || s.kind === 'telegraph_laser_crit') {
        const rPx = Math.max(18, (s.radiusM || 16) * ppm);
        const ex = sx + Math.cos(s.yaw) * rPx;
        const ey = sy + Math.sin(s.yaw) * rPx;
        const col = s.kind === 'telegraph_laser_crit' ? 0xc084fc : parseHexColor(s.color, 0xef4444);
        const wPx = Math.max(2.0, (s.widthM || 0.25) * ppm * 0.35);
        this.vfxGfx
          .moveTo(sx, sy).lineTo(ex, ey).stroke({ color: col, width: wPx + 2.2, alpha: 0.32 })
          .moveTo(sx, sy).lineTo(ex, ey).stroke({ color: s.kind === 'telegraph_laser_crit' ? 0xf3e8ff : 0xfee2e2, width: 1.4, alpha: 0.92 });
        this.vfxGfx.beginPath();
      } else if (s.kind === 'warn_kanji') {
        const rPx = Math.max(11, (s.radiusM || 0.6) * ppm * 0.6);
        this.vfxGfx.circle(sx, sy, rPx).fill({ color: 0x991b1b, alpha: 0.85 }).stroke({ color: 0xfca5a5, width: 2.2, alpha: 0.95 });
        this.vfxGfx.beginPath();
      } else if (s.kind === 'deflect') {
        const half = (s.arcDeg * 0.5 * Math.PI) / 180;
        const alpha = Math.min(1, s.ttl * 2.5);
        this.vfxGfx.arc(sx, sy, s.radiusM * ppm, s.yaw - half, s.yaw + half).stroke({ color: 0x38bdf8, width: 4, alpha }).stroke({ color: 0xe0f2fe, width: 1.5, alpha: alpha * 0.9 });
        this.vfxGfx.beginPath();
      }
    }
  }
}
