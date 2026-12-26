import { Container, Graphics } from 'pixi.js';
import { resolveSwingWeaponIconKey, type SpriteRegistry } from '../assets';
import { getOrLoadItemTexture, resolveCustomWeaponSpriteMeta } from '../itemArtRegistry';
import type { ActorView, SlashView, SmokeView } from '../types';
import { MAP_SIZE, parseHexColor, wrapCoord } from './math';
import { SpritePool, type PoolStats } from './objectPool';
import { resolvePrefabTexture, type PrefabRegistry } from './prefabRegistry';
import {
  renderBurstVfxAnim,
  renderMeleeSwingAnim,
  type BurstVfxAnim,
  type MeleeSwingAnim,
  type MobilityParticle,
} from './vfxDraw';

export interface ActorMotionSample {
  x: number;
  y: number;
  moveYaw: number;
  isMoving: boolean;
}

const MAX_MOBILITY_PARTICLES = 140;
const DEDUPE_PRUNE_THRESHOLD = 64;
const DEDUPE_TTL_MS = 5000;

/**
 * Combat FX render pass:
 *   - Zero-destroy SpritePool for melee weapon swings (`swingLayer`)
 *   - Zero-destroy SpritePool for explosions/splashes/ripples (`fxLayer`), driven by PrefabRegistry
 *   - In-place swap-remove particle array for mobility wind/dust trails (`mobilityGfx`)
 *   - Tactical smoke grenade clouds (`smokeGfx`)
 */
export class CombatFxPass {
  private readonly swingPool: SpritePool;
  private readonly burstPool: SpritePool;
  private readonly slashAnims = new Map<number, MeleeSwingAnim>();
  private readonly seenSlashIds = new Map<number, number>();
  private readonly burstAnims = new Map<number, BurstVfxAnim>();
  private readonly seenBurstIds = new Map<number, number>();
  private readonly mobilityParticles: MobilityParticle[] = [];

  constructor(
    swingLayer: Container,
    fxLayer: Container,
    private readonly mobilityGfx: Graphics,
    private readonly vfxGfx: Graphics,
    private readonly smokeGfx: Graphics,
    private readonly prefabs: PrefabRegistry,
  ) {
    this.swingPool = new SpritePool(swingLayer, 64);
    this.burstPool = new SpritePool(fxLayer, 96);
  }

  getMobilityCount(): number {
    return this.mobilityParticles.length;
  }

  getPoolStats(): Record<string, PoolStats> {
    return {
      swingSprites: this.swingPool.getStats(),
      burstSprites: this.burstPool.getStats(),
      slashes: {
        active: this.slashAnims.size,
        pooled: 0,
        created: this.seenSlashIds.size,
      },
      bursts: {
        active: this.burstAnims.size,
        pooled: 0,
        created: this.seenBurstIds.size,
      },
    };
  }

  clearActiveAnims(): void {
    for (const anim of this.slashAnims.values()) {
      if (anim.sprite) {
        this.swingPool.release(anim.sprite);
      }
    }
    this.slashAnims.clear();
    for (const anim of this.burstAnims.values()) {
      this.burstPool.release(anim.primary);
      if (anim.ring) {
        this.burstPool.release(anim.ring);
      }
    }
    this.burstAnims.clear();
    this.mobilityParticles.length = 0;
  }

  clearDedupeAndReset(): void {
    this.clearActiveAnims();
    this.seenSlashIds.clear();
    this.seenBurstIds.clear();
  }

  destroy(): void {
    this.clearDedupeAndReset();
    this.swingPool.clear();
    this.burstPool.clear();
  }

  renderMobility(
    actors: readonly ActorView[],
    getMotion: (actor: ActorView) => ActorMotionSample,
    dtSec: number,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
  ): void {
    const dt = Math.max(0.001, Math.min(0.1, dtSec));
    for (let ai = 0; ai < actors.length; ai++) {
      const a = actors[ai];
      if (!a.alive) continue;
      const motion = getMotion(a);
      if (a.dashing || a.sprinting) {
        if ((a.dashing || motion.isMoving) && (a.dashing || Math.random() < 0.55)) {
          const backYaw = motion.moveYaw + Math.PI;
          const spreadSide = (Math.random() - 0.5) * 0.72;
          const rx = -Math.sin(motion.moveYaw) * spreadSide;
          const ry = Math.cos(motion.moveYaw) * spreadSide;
          const speed = a.dashing ? 2.4 : 1.4;
          const maxLife = a.dashing ? 0.24 : 0.2;
          this.mobilityParticles.push({
            kind: 'wind',
            x: wrapCoord(motion.x + Math.cos(backYaw) * 0.25 + rx, MAP_SIZE),
            y: wrapCoord(motion.y + Math.sin(backYaw) * 0.25 + ry, MAP_SIZE),
            vx: Math.cos(backYaw) * speed,
            vy: Math.sin(backYaw) * speed,
            yaw: motion.moveYaw,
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
          const backYaw = motion.moveYaw + Math.PI + (Math.random() - 0.5) * 0.8;
          const maxLife = 0.34;
          this.mobilityParticles.push({
            kind: 'dust',
            x: wrapCoord(motion.x + Math.cos(backYaw) * 0.28 + (Math.random() - 0.5) * 0.32, MAP_SIZE),
            y: wrapCoord(motion.y + Math.sin(backYaw) * 0.28 + (Math.random() - 0.5) * 0.32, MAP_SIZE),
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

    if (this.mobilityParticles.length > MAX_MOBILITY_PARTICLES) {
      this.mobilityParticles.splice(0, this.mobilityParticles.length - MAX_MOBILITY_PARTICLES);
    }

    this.mobilityGfx.clear();
    let writeLen = this.mobilityParticles.length;
    let i = 0;
    while (i < writeLen) {
      const pt = this.mobilityParticles[i];
      pt.life -= dt;
      if (pt.life <= 0) {
        writeLen--;
        if (i < writeLen) {
          this.mobilityParticles[i] = this.mobilityParticles[writeLen];
        }
        continue;
      }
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
      i++;
    }
    this.mobilityParticles.length = writeLen;
  }

  renderSlashesAndBursts(
    slashes: readonly SlashView[],
    reg: SpriteRegistry,
    actorScreenPos: ReadonlyMap<number, { sx: number; sy: number }>,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    clampedDt: number,
    nowMs: number,
    activeSlashIdsScratch: Set<number>,
  ): void {
    activeSlashIdsScratch.clear();

    for (let si = 0; si < slashes.length; si++) {
      const s = slashes[si];
      activeSlashIdsScratch.add(s.id);

      if (
        s.kind === 'explosion' ||
        s.kind === 'mini_explosion' ||
        s.kind === 'WC_land' ||
        s.kind === 'wf_charge' ||
        s.kind === 'song_ring'
      ) {
        this.spawnBurstIfNew(s, reg, nowMs);
      } else if (s.kind === 'WK' || s.kind === 'WP' || s.kind === 'WN' || s.kind === 'gunbutt') {
        this.spawnOrUpdateSlash(s, reg, nowMs);
      }
    }

    if (this.seenSlashIds.size > DEDUPE_PRUNE_THRESHOLD) {
      for (const [id, seenAt] of this.seenSlashIds.entries()) {
        if (nowMs - seenAt > DEDUPE_TTL_MS && !activeSlashIdsScratch.has(id) && !this.slashAnims.has(id)) {
          this.seenSlashIds.delete(id);
        }
      }
    }
    if (this.seenBurstIds.size > DEDUPE_PRUNE_THRESHOLD) {
      for (const [id, seenAt] of this.seenBurstIds.entries()) {
        if (nowMs - seenAt > DEDUPE_TTL_MS && !activeSlashIdsScratch.has(id) && !this.burstAnims.has(id)) {
          this.seenBurstIds.delete(id);
        }
      }
    }

    const animDtMs = Math.min(45, clampedDt * 1000);

    for (const [id, anim] of this.slashAnims.entries()) {
      const p = Math.max(0, Math.min(1, anim.elapsedMs / anim.durationMs));
      const ownerPos = actorScreenPos.get(anim.ownerId);
      const ox = ownerPos ? ownerPos.sx : toScreenX(anim.x);
      const oy = ownerPos ? ownerPos.sy : toScreenY(anim.y);
      renderMeleeSwingAnim(this.vfxGfx, anim, p, ox, oy, ppm);
      anim.elapsedMs += animDtMs;
      if (anim.elapsedMs >= anim.durationMs) {
        if (anim.sprite) {
          this.swingPool.release(anim.sprite);
        }
        this.slashAnims.delete(id);
      }
    }

    for (const [id, anim] of this.burstAnims.entries()) {
      const p = Math.max(0, Math.min(1, anim.elapsedMs / anim.durationMs));
      renderBurstVfxAnim(anim, p, toScreenX(anim.x), toScreenY(anim.y), ppm);
      anim.elapsedMs += animDtMs;
      if (anim.elapsedMs >= anim.durationMs) {
        this.burstPool.release(anim.primary);
        if (anim.ring) {
          this.burstPool.release(anim.ring);
        }
        this.burstAnims.delete(id);
      }
    }
  }

  private spawnBurstIfNew(s: SlashView, reg: SpriteRegistry, nowMs: number): void {
    if (this.burstAnims.has(s.id) || this.seenBurstIds.has(s.id)) return;
    this.seenBurstIds.set(s.id, nowMs);

    const isLargeExp = s.kind === 'explosion';
    const isSplash = s.kind === 'mini_explosion' || s.kind === 'WC_land';
    const isRipple = s.kind === 'song_ring' || s.kind === 'wf_charge';

    const prefabId = isLargeExp
      ? 'burst.explosion'
      : isSplash
        ? 'burst.splash'
        : s.kind === 'wf_charge'
          ? 'burst.ripple.wf_charge'
          : 'burst.ripple.song';
    const def = this.prefabs.get(prefabId);
    const defaultCol =
      s.kind === 'song_ring' ? 0xf472b6 : s.kind === 'wf_charge' ? 0xfacc15 : s.kind === 'WC_land' ? 0xfb923c : 0xf97316;
    const col = parseHexColor(s.color, def?.parts[0]?.tint ?? defaultCol);

    const primaryTex =
      (def?.parts[0] ? resolvePrefabTexture(reg, def.parts[0].textureKey) : null) ??
      (isLargeExp
        ? (reg.vfxExplosionFire ?? reg.vfxSplashBurst)
        : isSplash
          ? (reg.vfxSplashBurst ?? reg.vfxExplosionFire)
          : (reg.vfxShockRipple ?? reg.vfxExplosionRing));
    const ringTex =
      (def?.parts[1] ? resolvePrefabTexture(reg, def.parts[1].textureKey) : null) ??
      (isLargeExp ? reg.vfxExplosionRing : isSplash ? (reg.vfxExplosionRing ?? reg.vfxShockRipple) : null);

    if (!primaryTex) return;

    const primary = this.burstPool.acquire(primaryTex);
    primary.anchor.set(0.5);
    primary.blendMode = isLargeExp || isSplash || s.kind === 'wf_charge' ? 'add' : 'normal';
    primary.tint = !isLargeExp || col !== 0xf97316 ? col : 0xffffff;

    let ring: ReturnType<SpritePool['acquire']> | undefined;
    if (ringTex) {
      ring = this.burstPool.acquire(ringTex);
      ring.anchor.set(0.5);
      ring.blendMode = 'add';
      ring.tint = col;
    }

    const baseDur = def?.durationMs ?? (isLargeExp ? 360 : isRipple ? 650 : 280);
    const durMs = Math.max(baseDur, Math.round((s.ttl || 0.28) * 1000));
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

  private spawnOrUpdateSlash(s: SlashView, reg: SpriteRegistry, nowMs: number): void {
    let anim = this.slashAnims.get(s.id);
    if (!anim && !this.seenSlashIds.has(s.id)) {
      this.seenSlashIds.set(s.id, nowMs);
      const iconKey = resolveSwingWeaponIconKey(s.subKind, s.kind);
      const artRef = { iconId: s.weaponIconId, weaponClass: s.subKind, kind: s.kind };
      const tex = getOrLoadItemTexture(reg, artRef, false);
      let spr: ReturnType<SpritePool['acquire']> | undefined;
      if (tex && s.kind !== 'WN' && s.subKind !== 'wn_unarmed') {
        spr = this.swingPool.acquire(tex);
        spr.visible = false;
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
        spriteMeta: resolveCustomWeaponSpriteMeta(artRef, iconKey),
      };
      this.slashAnims.set(s.id, anim);
    } else if (anim) {
      anim.x = s.x;
      anim.y = s.y;
    }
  }

  renderSmokes(
    smokes: readonly SmokeView[],
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
  ): void {
    this.smokeGfx.clear();
    for (let i = 0; i < smokes.length; i++) {
      const sm = smokes[i];
      const sx = toScreenX(sm.x);
      const sy = toScreenY(sm.y);
      this.smokeGfx
        .circle(sx, sy, sm.radiusM * ppm)
        .fill({ color: 0x64748b, alpha: 0.65 })
        .stroke({ color: 0xcbd5e1, width: 1.5, alpha: 0.5 });
    }
  }
}
