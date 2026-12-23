import { Graphics, Sprite, Texture } from 'pixi.js';
import type { ActorView, ObstacleView, WorldSnapshot } from '../types';
import { clientSegmentBlockedByWall, MAP_SIZE, wrapCoord, wrapDelta } from './math';

export class FogPass {
  private fogCanvas: HTMLCanvasElement | null = null;
  private baseMaskCanvas: HTMLCanvasElement | null = null;
  private fogTex: Texture | null = null;
  public fogSprite: Sprite | null = null;
  public readonly fogGfx = new Graphics();
  public readonly wallCapGfx = new Graphics();

  private dpr = 1;
  private maskLastBaseR = -1;
  private maskLastBonusR = -1;
  private maskLastHalfRad = -1;
  private maskLastExtent = -1;
  private maskLastHasSector = false;
  private maskLastSize = -1;

  private fogLastYaw = -999;
  private fogLastScopeR = -1;
  private fogLastScopeRelX = -9999;
  private fogLastScopeRelY = -9999;
  private fogLastSelfX = -9999;
  private fogLastSelfY = -9999;
  private fogLastMapId = -1;
  private fogLastObstacleCount = -1;
  private fogWalls: ObstacleView[] = [];
  private fogWallsMapId = -1;
  private fogWallsRef: ObstacleView[] | null = null;
  private fogWallsLen = -1;

  init(dpr = 1): void {
    const safeDpr = Math.min(2, Math.max(1, dpr));
    this.dpr = safeDpr;
    const fogSize = Math.min(512, Math.max(384, Math.round(384 * safeDpr)));
    const baseSize = Math.ceil(fogSize * 1.42);

    this.fogCanvas = document.createElement('canvas');
    this.fogCanvas.width = fogSize;
    this.fogCanvas.height = fogSize;

    this.baseMaskCanvas = document.createElement('canvas');
    this.baseMaskCanvas.width = baseSize;
    this.baseMaskCanvas.height = baseSize;

    this.fogTex = Texture.from(this.fogCanvas);
    this.fogTex.source.autoGenerateMipmaps = false;
    this.fogTex.source.scaleMode = 'linear';
    this.fogSprite = new Sprite(this.fogTex);
  }

  setDpr(dpr: number): void {
    this.dpr = Math.min(2, Math.max(1, dpr));
  }

  destroy(): void {
    this.fogTex?.destroy(true);
    this.fogTex = null;
    this.fogCanvas = null;
    this.baseMaskCanvas = null;
    this.fogSprite = null;
  }

  private bakeBaseMask(
    fogSize: number,
    half: number,
    scale: number,
    baseR: number,
    bonusR: number,
    halfRad: number,
    hasSector: boolean,
    fadeInOffset: number,
    fadeOutOffset: number,
  ): void {
    if (!this.baseMaskCanvas) return;
    const baseSize = this.baseMaskCanvas.width;
    const bHalf = baseSize * 0.5;
    const ctx = this.baseMaskCanvas.getContext('2d');
    if (!ctx) return;

    ctx.clearRect(0, 0, baseSize, baseSize);
    if (!hasSector) {
      const rInner = Math.max(0, (baseR + fadeInOffset) * scale);
      const rOuter = Math.min(half - 1, (baseR + fadeOutOffset) * scale);
      const grad = ctx.createRadialGradient(bHalf, bHalf, rInner, bHalf, bHalf, Math.max(rInner + 1, rOuter));
      grad.addColorStop(0.0, 'rgba(255, 255, 255, 0.000)');
      grad.addColorStop(0.20, 'rgba(255, 255, 255, 0.104)');
      grad.addColorStop(0.40, 'rgba(255, 255, 255, 0.352)');
      grad.addColorStop(0.60, 'rgba(255, 255, 255, 0.648)');
      grad.addColorStop(0.80, 'rgba(255, 255, 255, 0.896)');
      grad.addColorStop(1.0, 'rgba(255, 255, 255, 1.000)');
      ctx.fillStyle = grad;
      ctx.fillRect(0, 0, baseSize, baseSize);
      return;
    }

    ctx.fillStyle = 'rgba(255, 255, 255, 1.0)';
    ctx.fillRect(0, 0, baseSize, baseSize);
    ctx.save();
    ctx.globalCompositeOperation = 'destination-out';
    const bandSteps = 20;
    const angSteps = 96;
    const coneBlend = Math.max(0.08, halfRad * 0.16);
    let prevTarget = 1.0;
    for (let k = 1; k <= bandSteps; k++) {
      const u = k / bandSteps;
      const smoothU = u * u * (3 - 2 * u);
      const nextTarget = 1.0 - smoothU;
      const eraseAlpha = prevTarget > 1e-4 ? Math.min(1, Math.max(0, 1 - nextTarget / prevTarget)) : 1;
      prevTarget = nextTarget;
      const tOut = (k - 1) / (bandSteps - 1);
      const rOffset = fadeOutOffset - tOut * (fadeOutOffset - fadeInOffset);
      ctx.globalAlpha = eraseAlpha;
      ctx.fillStyle = '#000000';
      ctx.beginPath();
      for (let i = 0; i <= angSteps; i++) {
        const a = (i / angSteps) * Math.PI * 2;
        const d = Math.abs(wrapDelta(a, Math.PI * 2));
        let sectorFrac = 0;
        if (d <= halfRad - coneBlend) {
          sectorFrac = 1;
        } else if (d < halfRad + coneBlend) {
          const s = 1 - (d - (halfRad - coneBlend)) / (2 * coneBlend);
          sectorFrac = s * s * (3 - 2 * s);
        }
        const radPx = Math.max(1, (baseR + (bonusR - baseR) * sectorFrac + rOffset) * scale);
        const px = bHalf + Math.cos(a) * radPx;
        const py = bHalf + Math.sin(a) * radPx;
        if (i === 0) ctx.moveTo(px, py);
        else ctx.lineTo(px, py);
      }
      ctx.closePath();
      ctx.fill();
    }
    ctx.restore();
    void fogSize;
  }

  render(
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
    cursorHasPos: boolean,
    cursorPxX: number,
    cursorPxY: number,
    fogTint = 0x020306,
    visionMOverride?: number,
    sectorBonusMOverride?: number,
    sectorHalfDegOverride?: number,
    skipWallCaps = false,
  ): void {
    this.fogGfx.clear();
    this.wallCapGfx.clear();

    const obstacles = snap.obstacles ?? [];
    if (
      this.fogWallsMapId !== snap.mapId ||
      this.fogWallsRef !== obstacles ||
      this.fogWallsLen !== obstacles.length
    ) {
      this.fogWallsMapId = snap.mapId;
      this.fogWallsRef = obstacles;
      this.fogWallsLen = obstacles.length;
      this.fogWalls = obstacles.filter((o) => o.kind === 'wall' || o.kind === 'pillar');
    }

    const visionM = visionMOverride ?? self.enemyVisionM;
    const sectorBonusM = sectorBonusMOverride ?? self.sectorBonusM;
    const sectorHalfDeg = sectorHalfDegOverride ?? self.sectorHalfDeg;
    const baseR = Math.max(24, visionM * ppm);
    const hasSector = sectorBonusM > 0.01 && sectorHalfDeg > 0.5;
    const bonusR = hasSector ? (visionM + sectorBonusM) * ppm : baseR;
    const halfRad = (sectorHalfDeg * Math.PI) / 180;
    const featherPx = Math.max(24, Math.min(78, baseR * 0.26));
    const fadeInOffset = -featherPx * 0.62;
    const fadeOutOffset = featherPx * 0.38;
    const fogMaxAlpha = 0.90;

    const scopeR = (self.scopeFogRadiusM ?? 0) > 0.1 && cursorHasPos ? (self.scopeFogRadiusM ?? 1.0) * ppm : 0;
    const ix = Math.round(cx * this.dpr) / this.dpr;
    const iy = Math.round(cy * this.dpr) / this.dpr;
    const scopeRelX = scopeR > 0 ? cursorPxX - ix : 0;
    const scopeRelY = scopeR > 0 ? cursorPxY - iy : 0;
    let extent = Math.ceil(Math.max(baseR, bonusR) + fadeOutOffset + 8);
    if (scopeR > 0) {
      extent = Math.max(extent, Math.ceil(Math.max(Math.abs(scopeRelX), Math.abs(scopeRelY)) + scopeR + 16));
    }

    const moveDist =
      this.fogLastMapId !== snap.mapId
        ? 999
        : Math.hypot(wrapDelta(selfX - this.fogLastSelfX, MAP_SIZE), wrapDelta(selfY - this.fogLastSelfY, MAP_SIZE));

    if (this.fogCanvas && this.baseMaskCanvas && this.fogTex && this.fogSprite) {
      const size = this.fogCanvas.width;
      const half = size * 0.5;
      const scale = half / extent;
      const yawDiff = Math.abs(wrapDelta(self.aimYaw - this.fogLastYaw, Math.PI * 2));
      const scopeDist = scopeR > 0 ? Math.hypot(scopeRelX - this.fogLastScopeRelX, scopeRelY - this.fogLastScopeRelY) : 0;

      const radiusTol = hasSector ? 1.5 : 0.5;
      const maskDirty =
        this.maskLastSize !== size ||
        this.maskLastHasSector !== hasSector ||
        this.maskLastExtent !== extent ||
        Math.abs(baseR - this.maskLastBaseR) > radiusTol ||
        Math.abs(bonusR - this.maskLastBonusR) > radiusTol ||
        (hasSector && Math.abs(halfRad - this.maskLastHalfRad) > 0.005);

      if (maskDirty) {
        this.bakeBaseMask(size, half, scale, baseR, bonusR, halfRad, hasSector, fadeInOffset, fadeOutOffset);
        this.maskLastSize = size;
        this.maskLastHasSector = hasSector;
        this.maskLastExtent = extent;
        this.maskLastBaseR = baseR;
        this.maskLastBonusR = bonusR;
        this.maskLastHalfRad = halfRad;
      }

      let hasNearWalls = false;
      if (this.fogWalls.length > 0) {
        const wallCheckR = extent / ppm + 8.0;
        for (const ob of this.fogWalls) {
          const ocx = wrapDelta(ob.x + ob.w * 0.5 - selfX, MAP_SIZE);
          const ocy = wrapDelta(ob.y + ob.h * 0.5 - selfY, MAP_SIZE);
          if (Math.hypot(ocx, ocy) <= wallCheckR + Math.max(ob.w, ob.h)) {
            hasNearWalls = true;
            break;
          }
        }
      }
      const needsRedraw =
        maskDirty ||
        this.fogLastMapId !== snap.mapId ||
        this.fogLastObstacleCount !== obstacles.length ||
        (moveDist > 0.035 && (hasNearWalls || scopeR > 0)) ||
        (hasSector && yawDiff > 0.015) ||
        Math.abs(scopeR - this.fogLastScopeR) > 0.5 ||
        (scopeR > 0 && scopeDist > 2.0);

      if (needsRedraw) {
        const ctx = this.fogCanvas.getContext('2d');
        if (ctx) {
          const bHalf = this.baseMaskCanvas.width * 0.5;
          ctx.clearRect(0, 0, size, size);
          if (hasSector) {
            ctx.save();
            ctx.translate(half, half);
            ctx.rotate(self.aimYaw);
            ctx.drawImage(this.baseMaskCanvas, -bHalf, -bHalf);
            ctx.restore();
          } else {
            ctx.drawImage(this.baseMaskCanvas, half - bHalf, half - bHalf);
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
          // Paint white at normalized alpha 1.0 so overlapping faces clamp at 1.0 and
          // fogSprite.tint + alpha blend the whole mask uniformly to fogMaxAlpha (0.90).
          if (hasNearWalls) {
            const maxRangeM = extent / ppm + 4.0;
            const projDist = size * 1.6;
            ctx.save();
            ctx.globalCompositeOperation = 'source-over';
            ctx.fillStyle = 'rgba(255, 255, 255, 1.0)';
            for (const ob of this.fogWalls) {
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

              if (half > px0) extrudeQuad(px0, py0, px0, py1);
              if (half < px1) extrudeQuad(px1, py0, px1, py1);
              if (half > py0) extrudeQuad(px0, py0, px1, py0);
              if (half < py1) extrudeQuad(px0, py1, px1, py1);
            }
            ctx.restore();
          }

          this.fogTex.source.update();
        }
        this.fogLastYaw = self.aimYaw;
        this.fogLastScopeR = scopeR;
        this.fogLastScopeRelX = scopeRelX;
        this.fogLastScopeRelY = scopeRelY;
        this.fogLastSelfX = selfX;
        this.fogLastSelfY = selfY;
        this.fogLastMapId = snap.mapId;
        this.fogLastObstacleCount = obstacles.length;
      }

      // Draw structural wireframe roof caps only on legacy fallback maps without exact artwork.
      if (!skipWallCaps) {
        const capRangeM = extent / ppm + 2.0;
        for (const ob of this.fogWalls) {
          const ocx = wrapDelta(ob.x + ob.w * 0.5 - selfX, MAP_SIZE);
          const ocy = wrapDelta(ob.y + ob.h * 0.5 - selfY, MAP_SIZE);
          if (Math.hypot(ocx, ocy) > capRangeM + Math.max(ob.w, ob.h)) continue;
          const ow = ob.w * ppm;
          const oh = ob.h * ppm;
          const sx = toScreenX(ob.x + ob.w * 0.5) - ow * 0.5;
          const sy = toScreenY(ob.y + ob.h * 0.5) - oh * 0.5;
          if (ob.style === 'baked_wall') {
            continue;
          }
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
      }

      this.fogSprite.tint = fogTint;
      this.fogSprite.alpha = fogMaxAlpha;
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
      this.fogGfx.fill({ color: fogTint, alpha: fogMaxAlpha });
    }
  }
}
