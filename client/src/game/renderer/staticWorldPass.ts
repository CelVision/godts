import { Assets, Container, Graphics, Sprite, Texture, TilingSprite } from 'pixi.js';
import type { BiomeId, SpriteRegistry } from '../assets';
import type { WorldSnapshot } from '../types';
import { TEMPLATE_BUSH_TEXTURE, TEMPLATE_CURTAIN_TEXTURE } from './bushAssetMap';
import { bushContains } from './bushMask';
import { ObjectPool, SpritePool, type PoolStats } from './objectPool';
import { TEMPLATE_WALL_TEXTURE } from './wallAssetMap';
import {
  COVER_STYLE_TEXTURE_KEYS,
  FLOWER_BED_COLORS,
  PILLAR_PREFAB_STYLES,
  PLAZA_PREFAB_STYLES,
  ROAD_PREFAB_STYLES,
  TREE_PREFAB_STYLES,
  WALL_PREFAB_STYLES,
  resolveFloorPrefab,
  resolvePillarStyleKey,
} from './worldPrefabs';
import { resolvePrefabTexture } from './prefabRegistry';

function createTilingPool(layer: Container, maxPooled: number): ObjectPool<TilingSprite> {
  return new ObjectPool<TilingSprite>({
    maxPooled,
    factory: () => {
      const ts = new TilingSprite({ texture: Texture.EMPTY, width: 16, height: 16 });
      ts.visible = false;
      layer.addChild(ts);
      return ts;
    },
    reset: (ts) => {
      ts.visible = true;
      ts.alpha = 1;
      ts.tint = 0xffffff;
      ts.tilePosition.set(0, 0);
    },
    onRelease: (ts) => {
      ts.visible = false;
    },
    onDispose: (ts) => {
      if (ts.parent === layer) layer.removeChild(ts);
      ts.destroy();
    },
  });
}

/**
 * Prefab-table-driven static terrain, obstacle, and bush pass.
 * Reuses SpritePools & TilingSprite pools across map switches with zero GC churn
 * and clean 90m toroidal viewport culling.
 */
export class StaticWorldPass {
  public readonly sceneryLayer = new Container();
  public readonly sceneryGfx = new Graphics();
  public readonly obstacleGfx = new Graphics();
  public readonly propLayer = new Container();
  public readonly bushLayer = new Container();

  private readonly sceneryTilePool = createTilingPool(this.sceneryLayer, 48);
  private readonly wallTilePool = createTilingPool(this.propLayer, 64);
  private readonly sceneryDecorPool = new SpritePool(this.sceneryLayer, 32);
  private readonly propDecorPool = new SpritePool(this.propLayer, 48);
  private readonly cratePool = new SpritePool(this.propLayer, 64);
  private readonly bushPool = new SpritePool(this.bushLayer, 64);

  private readonly sceneryTiles = new Map<string, TilingSprite>();
  private readonly sceneryDecors = new Map<string, Sprite>();
  private readonly wallTiles = new Map<string, TilingSprite>();
  private readonly propDecors = new Map<string, Sprite>();
  private readonly crates = new Map<string, Sprite>();
  private readonly bushes = new Map<string, Sprite>();

  private readonly activeTiles = new Set<string>();
  private readonly activeDecor = new Set<string>();
  private readonly activeCrates = new Set<string>();
  private readonly activeWalls = new Set<string>();
  private readonly activeObsDecor = new Set<string>();
  private readonly activeBushes = new Set<string>();
  private readonly wallTexCache = new Map<string, Texture | 'loading' | null>();

  private getTemplateWallTexture(templateId?: string): Texture | null {
    if (!templateId) return null;
    const path = TEMPLATE_WALL_TEXTURE[templateId];
    if (!path) return null;
    const cached = this.wallTexCache.get(path);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.wallTexCache.set(path, 'loading');
      void Assets.load<Texture>(path)
        .then((tex) => {
          this.wallTexCache.set(path, tex ?? null);
        })
        .catch(() => {
          this.wallTexCache.set(path, null);
        });
    }
    return null;
  }

  getPoolStats(): Record<string, PoolStats> {
    return {
      sceneryTiles: this.sceneryTilePool.getStats(),
      wallTiles: this.wallTilePool.getStats(),
      sceneryDecors: this.sceneryDecorPool.getStats(),
      propDecors: this.propDecorPool.getStats(),
      crates: this.cratePool.getStats(),
      bushes: this.bushPool.getStats(),
    };
  }

  releaseMapEntries(): void {
    this.releaseAllTiling(this.sceneryTiles, this.sceneryTilePool);
    this.releaseAllTiling(this.wallTiles, this.wallTilePool);
    this.releaseAllSprites(this.sceneryDecors, this.sceneryDecorPool);
    this.releaseAllSprites(this.propDecors, this.propDecorPool);
    this.releaseAllSprites(this.crates, this.cratePool);
    this.releaseAllSprites(this.bushes, this.bushPool);
  }

  clearPools(): void {
    this.releaseMapEntries();
    this.sceneryTilePool.clear();
    this.wallTilePool.clear();
    this.sceneryDecorPool.clear();
    this.propDecorPool.clear();
    this.cratePool.clear();
    this.bushPool.clear();
  }

  private releaseAllSprites(map: Map<string, Sprite>, pool: SpritePool): void {
    for (const sp of map.values()) pool.release(sp);
    map.clear();
  }

  private releaseAllTiling(map: Map<string, TilingSprite>, pool: ObjectPool<TilingSprite>): void {
    for (const ts of map.values()) pool.release(ts);
    map.clear();
  }

  private syncTiling(
    map: Map<string, TilingSprite>,
    pool: ObjectPool<TilingSprite>,
    active: Set<string>,
    id: string,
    tex: Texture,
    sx: number,
    sy: number,
    sw: number,
    sh: number,
    tileScale: number,
    tint = 0xffffff,
    alpha = 0.92,
  ): TilingSprite {
    active.add(id);
    let ts = map.get(id);
    if (!ts) {
      ts = pool.acquire();
      map.set(id, ts);
    }
    if (ts.texture !== tex) ts.texture = tex;
    ts.visible = true;
    ts.position.set(sx, sy);
    ts.width = sw;
    ts.height = sh;
    ts.tileScale.set(tileScale, tileScale);
    ts.tint = tint;
    ts.alpha = alpha;
    return ts;
  }

  private syncSprite(
    map: Map<string, Sprite>,
    pool: SpritePool,
    active: Set<string>,
    id: string,
    tex: Texture,
    x: number,
    y: number,
    w: number,
    h: number,
    centered = true,
    alpha = 1,
    rotation = 0,
  ): Sprite {
    active.add(id);
    let sp = map.get(id);
    if (!sp) {
      sp = pool.acquire(tex);
      map.set(id, sp);
    } else if (sp.texture !== tex) {
      sp.texture = tex;
    }
    sp.visible = true;
    if (centered) sp.anchor.set(0.5);
    else sp.anchor.set(0, 0);
    sp.position.set(x, y);
    sp.width = w;
    sp.height = h;
    sp.alpha = alpha;
    sp.rotation = rotation;
    return sp;
  }

  private pruneTiling(map: Map<string, TilingSprite>, pool: ObjectPool<TilingSprite>, active: Set<string>): void {
    for (const [id, ts] of map.entries()) {
      if (!active.has(id)) {
        pool.release(ts);
        map.delete(id);
      }
    }
  }

  private pruneSprites(map: Map<string, Sprite>, pool: SpritePool, active: Set<string>): void {
    for (const [id, sp] of map.entries()) {
      if (!active.has(id)) {
        pool.release(sp);
        map.delete(id);
      }
    }
  }

  renderScenery(
    snap: WorldSnapshot,
    reg: SpriteRegistry,
    toScreenX: (x: number) => number,
    toScreenY: (y: number) => number,
    ppm: number,
    nowSec: number,
    viewW: number,
    viewH: number,
    skipFlatFills = false,
    skipAllExact = false,
  ): void {
    this.sceneryGfx.clear();
    this.activeTiles.clear();
    this.activeDecor.clear();
    if (skipAllExact) {
      this.pruneTiling(this.sceneryTiles, this.sceneryTilePool, this.activeTiles);
      this.pruneSprites(this.sceneryDecors, this.sceneryDecorPool, this.activeDecor);
      return;
    }
    const cullMargin = Math.max(96, ppm * 2.5);
    const floorTileScale = ppm / 44;

    const list = snap.scenery ?? [];
    for (let i = 0; i < list.length; i++) {
      const sc = list[i];
      const sw = sc.w * ppm;
      const sh = sc.h * ppm;
      const sx = toScreenX(sc.x + sc.w * 0.5) - sw * 0.5;
      const sy = toScreenY(sc.y + sc.h * 0.5) - sh * 0.5;
      if (sx + sw < -cullMargin || sx > viewW + cullMargin || sy + sh < -cullMargin || sy > viewH + cullMargin) {
        const spTile = this.sceneryTiles.get(sc.id);
        if (spTile) { spTile.visible = false; this.activeTiles.add(sc.id); }
        const spDec = this.sceneryDecors.get(sc.id);
        if (spDec) { spDec.visible = false; this.activeDecor.add(sc.id); }
        continue;
      }
      const cx = sx + sw * 0.5;
      const cy = sy + sh * 0.5;

      if (sc.kind === 'canopy') {
        continue; // Rendered cleanly by CanopyPass above actorLayer (Rule #17).
      }
      if (sc.kind === 'road') {
        if (skipFlatFills) continue;
        const rd = ROAD_PREFAB_STYLES[sc.style ?? ''] ?? ROAD_PREFAB_STYLES.asphalt;
        this.sceneryGfx.rect(sx, sy, sw, sh).fill({ color: rd.base, alpha: 0.72 }).stroke({ color: rd.border, width: 1.5, alpha: 0.48 });
        if (rd.dashed) {
          if (sc.w >= sc.h) {
            for (let dx = 10; dx < sw - 10; dx += 24) this.sceneryGfx.moveTo(sx + dx, cy).lineTo(sx + dx + 10, cy);
          } else {
            for (let dy = 10; dy < sh - 10; dy += 24) this.sceneryGfx.moveTo(cx, sy + dy).lineTo(cx, sy + dy + 10);
          }
          this.sceneryGfx.stroke({ color: 0x94a3b8, width: 1.4, alpha: 0.3 });
        }
      } else if (sc.kind in PLAZA_PREFAB_STYLES) {
        if (skipFlatFills) continue;
        const pz = PLAZA_PREFAB_STYLES[sc.kind];
        this.sceneryGfx.rect(sx, sy, sw, sh).fill({ color: pz.fill, alpha: 0.65 }).stroke({ color: pz.rim, width: 2, alpha: 0.52 });
        const step = Math.max(24, ppm * 4);
        for (let gx = sx + step; gx < sx + sw - 4; gx += step) this.sceneryGfx.moveTo(gx, sy).lineTo(gx, sy + sh);
        for (let gy = sy + step; gy < sy + sh - 4; gy += step) this.sceneryGfx.moveTo(sx, gy).lineTo(sx + sw, gy);
        this.sceneryGfx.stroke({ color: pz.rim, width: 1, alpha: 0.2 });
      } else if (sc.kind.startsWith('floor')) {
        if (skipFlatFills) continue;
        const fl = resolveFloorPrefab(sc.kind, sc.style);
        const tex = resolvePrefabTexture(reg, fl.textureKey);
        if (tex) {
          this.syncTiling(this.sceneryTiles, this.sceneryTilePool, this.activeTiles, sc.id, tex, sx, sy, sw, sh, floorTileScale, fl.tint, 0.9);
          this.sceneryGfx.rect(sx, sy, sw, sh).stroke({ color: fl.lineCol, width: 1.5, alpha: 0.45 });
        } else {
          this.sceneryGfx.rect(sx, sy, sw, sh).fill({ color: fl.fill, alpha: 0.88 }).stroke({ color: fl.lineCol, width: 1.5, alpha: 0.45 });
          const spacing = Math.max(fl.horizontalOnly ? 12 : 20, ppm * fl.spacingMul);
          for (let gy = sy + spacing; gy < sy + sh - 4; gy += spacing) this.sceneryGfx.moveTo(sx + 2, gy).lineTo(sx + sw - 2, gy);
          if (!fl.horizontalOnly) {
            for (let gx = sx + spacing; gx < sx + sw - 4; gx += spacing) this.sceneryGfx.moveTo(gx, sy + 2).lineTo(gx, sy + sh - 2);
          }
          this.sceneryGfx.stroke({ color: fl.lineCol, width: 1, alpha: fl.gridAlpha });
        }
      } else if (sc.kind === 'water_pond') {
        if (skipFlatFills) continue;
        const isIce = sc.style === 'ice';
        const waterTex = reg.archFloors.water;
        if (waterTex) {
          const sp = this.syncTiling(this.sceneryTiles, this.sceneryTilePool, this.activeTiles, sc.id, waterTex, sx, sy, sw, sh, floorTileScale, isIce ? 0xbae6fd : 0xffffff, isIce ? 0.88 : 0.94);
          if (!isIce) sp.tilePosition.set(Math.sin(nowSec * 0.45 + sc.x) * 8, Math.cos(nowSec * 0.35 + sc.y) * 6);
        } else {
          this.sceneryGfx.roundRect(sx, sy, sw, sh, 4).fill({ color: isIce ? 0x1e3a5f : 0x0c4a6e, alpha: 0.88 });
        }
        this.sceneryGfx.roundRect(sx, sy, sw, sh, 4).stroke({ color: isIce ? 0xbae6fd : 0x38bdf8, width: 2.2, alpha: 0.65 });
        if (sw > 12 && sh > 12) {
          const inset = 4 + Math.sin(nowSec * 1.9 + sc.x) * 1.2;
          this.sceneryGfx.roundRect(sx + inset, sy + inset, sw - inset * 2, sh - inset * 2, 3).stroke({ color: isIce ? 0xe0f2fe : 0x7dd3fc, width: 1.1, alpha: 0.28 });
        }
      } else if (sc.kind === 'flower_bed') {
        if (skipFlatFills) continue;
        this.sceneryGfx.roundRect(sx, sy, sw, sh, 6).fill({ color: 0x14532d, alpha: 0.65 }).stroke({ color: 0x4ade80, width: 1.2, alpha: 0.4 });
        const nx = Math.max(2, Math.floor(sc.w * 0.7));
        const ny = Math.max(2, Math.floor(sc.h * 0.7));
        for (let ix = 0; ix < nx; ix++) {
          for (let iy = 0; iy < ny; iy++) {
            this.sceneryGfx.circle(sx + ((ix + 0.5) / nx) * sw, sy + ((iy + 0.5) / ny) * sh, 2.2).fill({ color: FLOWER_BED_COLORS[(ix + iy * 3) % FLOWER_BED_COLORS.length], alpha: 0.75 });
          }
        }
      } else if (sc.kind === 'torii_gate' || sc.kind === 'torii') {
        const beamH = Math.max(6, sh * 0.55);
        this.sceneryGfx.rect(sx + 3, sy + 4, sw, beamH).fill({ color: 0x020617, alpha: 0.42 });
        if (reg.archProps.torii) {
          this.syncSprite(this.sceneryDecors, this.sceneryDecorPool, this.activeDecor, sc.id, reg.archProps.torii, cx, cy, sw + 10, Math.max(sh + 8, (sw + 10) * 0.34), true, 0.96);
        } else {
          this.sceneryGfx.rect(sx - 4, sy, sw + 8, beamH).fill({ color: 0xdc2626, alpha: 0.94 }).stroke({ color: 0x450a0a, width: 1.5 });
          this.sceneryGfx.circle(sx + sw * 0.16, cy, Math.max(5, beamH * 0.6)).fill({ color: 0xb91c1c }).stroke({ color: 0x450a0a, width: 1.5 });
          this.sceneryGfx.circle(sx + sw * 0.84, cy, Math.max(5, beamH * 0.6)).fill({ color: 0xb91c1c }).stroke({ color: 0x450a0a, width: 1.5 });
        }
      } else if (sc.kind === 'helipad') {
        const r = Math.min(sw, sh) * 0.46;
        const hs = r * 0.42;
        this.sceneryGfx.rect(sx, sy, sw, sh).fill({ color: 0x111827, alpha: 0.76 }).stroke({ color: 0x38bdf8, width: 1.5, alpha: 0.4 });
        this.sceneryGfx.circle(cx, cy, r).stroke({ color: 0xfacc15, width: 2.2, alpha: 0.72 });
        this.sceneryGfx.moveTo(cx - hs * 0.6, cy - hs).lineTo(cx - hs * 0.6, cy + hs).moveTo(cx + hs * 0.6, cy - hs).lineTo(cx + hs * 0.6, cy + hs).moveTo(cx - hs * 0.6, cy).lineTo(cx + hs * 0.6, cy).stroke({ color: 0xfacc15, width: 2.5, alpha: 0.78 });
      } else if (sc.kind === 'runic_circle') {
        if (skipFlatFills) continue;
        if (reg.archProps.runic_circle) {
          const d = Math.min(sw, sh) * 0.94;
          this.syncSprite(this.sceneryDecors, this.sceneryDecorPool, this.activeDecor, sc.id, reg.archProps.runic_circle, cx, cy, d, d, true, 0.82, nowSec * 0.14);
        } else {
          const r = Math.min(sw, sh) * 0.46;
          this.sceneryGfx.circle(cx, cy, r).fill({ color: 0x090d1a, alpha: 0.72 }).stroke({ color: 0x2dd4bf, width: 1.8, alpha: 0.46 });
          this.sceneryGfx.circle(cx, cy, r * 0.72).stroke({ color: 0x818cf8, width: 1.2, alpha: 0.42 });
          for (let k = 0; k < 6; k++) {
            const a = (k * Math.PI) / 3 + nowSec * 0.12;
            this.sceneryGfx.moveTo(cx + Math.cos(a) * r * 0.35, cy + Math.sin(a) * r * 0.35).lineTo(cx + Math.cos(a) * r * 0.94, cy + Math.sin(a) * r * 0.94);
          }
          this.sceneryGfx.stroke({ color: 0x38bdf8, width: 1.1, alpha: 0.34 });
        }
      } else {
        this.sceneryGfx.rect(sx, sy, sw, sh).fill({ color: 0x1e293b, alpha: 0.42 }).stroke({ color: 0x475569, width: 1, alpha: 0.35 });
      }
    }

    this.pruneTiling(this.sceneryTiles, this.sceneryTilePool, this.activeTiles);
    this.pruneSprites(this.sceneryDecors, this.sceneryDecorPool, this.activeDecor);
  }

  syncObstacles(snap: WorldSnapshot, reg: SpriteRegistry, currentBiomeId: BiomeId, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number, viewW: number, viewH: number, skipAllExact = false): void {
    this.obstacleGfx.clear();
    this.activeCrates.clear();
    this.activeWalls.clear();
    this.activeObsDecor.clear();
    if (skipAllExact) {
      this.pruneSprites(this.crates, this.cratePool, this.activeCrates);
      this.pruneTiling(this.wallTiles, this.wallTilePool, this.activeWalls);
      this.pruneSprites(this.propDecors, this.propDecorPool, this.activeObsDecor);
      return;
    }
    const cullMargin = Math.max(96, ppm * 2.5);
    const coverTex = reg.biomeCovers[currentBiomeId] ?? reg.coverCrate;
    const list = snap.obstacles ?? [];

    for (let i = 0; i < list.length; i++) {
      const ob = list[i];
      const ow = ob.w * ppm;
      const oh = ob.h * ppm;
      const sx = toScreenX(ob.x + ob.w * 0.5) - ow * 0.5;
      const sy = toScreenY(ob.y + ob.h * 0.5) - oh * 0.5;
      if (sx + ow < -cullMargin || sx > viewW + cullMargin || sy + oh < -cullMargin || sy > viewH + cullMargin) {
        const ws = this.wallTiles.get(ob.id);
        if (ws) { ws.visible = false; this.activeWalls.add(ob.id); }
        const spDec = this.propDecors.get(ob.id);
        if (spDec) { spDec.visible = false; this.activeObsDecor.add(ob.id); }
        const spCr = this.crates.get(ob.id);
        if (spCr) { spCr.visible = false; this.activeCrates.add(ob.id); }
        continue;
      }

      const kind = ob.kind || 'cover';
      if (kind === 'wall') {
        // Walls already painted directly into m00..m21 ground_base canvases keep pure physics/LOS/shadow hulls
        // without drawing ugly mismatched double-wall boxes over the artwork.
        if (ob.style === 'baked_wall') {
          continue;
        }
        const wf = WALL_PREFAB_STYLES[ob.style ?? ''] ?? WALL_PREFAB_STYLES.urban_wall;
        const bespokeWall = this.getTemplateWallTexture(snap.templateId);
        const wallTex = bespokeWall ?? resolvePrefabTexture(reg, wf.textureKey) ?? resolvePrefabTexture(reg, wf.fallbackTextureKey);
        this.obstacleGfx.rect(sx + 4, sy + 5, ow, oh).fill({ color: 0x020617, alpha: 0.45 });
        if (wallTex) {
          const tileScale = bespokeWall ? Math.max(0.18, (ppm * 3.0) / Math.max(1, wallTex.width)) : ppm / 56;
          this.syncTiling(this.wallTiles, this.wallTilePool, this.activeWalls, ob.id, wallTex, sx, sy, ow, oh, tileScale, bespokeWall ? 0xffffff : wf.tint, 1);
          this.obstacleGfx.rect(sx, sy, ow, oh).stroke({ color: 0x020617, width: 2, alpha: 0.92 });
          if (!bespokeWall && ow > 6 && oh > 6) this.obstacleGfx.rect(sx + 1, sy + 1, ow - 2, oh - 2).stroke({ color: wf.edge, width: 1, alpha: 0.36 });
        } else {
          this.obstacleGfx.rect(sx, sy, ow, oh).fill({ color: wf.body, alpha: 0.96 }).stroke({ color: 0x020617, width: 2, alpha: 0.9 });
          if (ow > 6 && oh > 6) {
            this.obstacleGfx.rect(sx + 2, sy + 2, ow - 4, Math.min(oh - 4, Math.max(3, oh * 0.34))).fill({ color: wf.top, alpha: 0.85 });
            this.obstacleGfx.rect(sx + 1, sy + 1, ow - 2, oh - 2).stroke({ color: wf.edge, width: 1, alpha: 0.42 });
          }
        }
      } else if (kind === 'pillar' || kind === 'fountain') {
        const cx = sx + ow * 0.5;
        const cy = sy + oh * 0.5;
        const rad = Math.min(ow, oh) * 0.48;
        this.obstacleGfx.circle(cx + 3, cy + 4, rad).fill({ color: 0x020617, alpha: 0.42 });
        if (kind === 'fountain') {
          if (reg.archProps.fountain) {
            this.syncSprite(this.propDecors, this.propDecorPool, this.activeObsDecor, ob.id, reg.archProps.fountain, cx, cy, rad * 2.15, rad * 2.15, true);
          } else {
            this.obstacleGfx.circle(cx, cy, rad).fill({ color: 0x0369a1, alpha: 0.9 }).stroke({ color: 0xe2e8f0, width: 2.5 });
            this.obstacleGfx.circle(cx, cy, rad * 0.42).fill({ color: 0x94a3b8 });
          }
        } else {
          const pf = PILLAR_PREFAB_STYLES[resolvePillarStyleKey(ob.style, currentBiomeId)];
          const pTex = resolvePrefabTexture(reg, pf.textureKey) ?? reg.archPillars.stone ?? reg.archPillars.moonless;
          if (pTex) {
            this.syncSprite(this.propDecors, this.propDecorPool, this.activeObsDecor, ob.id, pTex, cx, cy, rad * 2.18, rad * 2.18, true);
          } else {
            this.obstacleGfx.circle(cx, cy, rad).fill({ color: pf.fill, alpha: 0.95 }).stroke({ color: 0x020617, width: 2 });
            this.obstacleGfx.circle(cx, cy, rad * 0.62).stroke({ color: pf.rim, width: 1.5, alpha: 0.65 });
          }
        }
      } else if (kind === 'tree') {
        const cx = sx + ow * 0.5;
        const cy = sy + oh * 0.5;
        const trunkR = Math.max(4, Math.min(ow, oh) * 0.24);
        const canopyR = Math.max(10, Math.min(ow, oh) * 0.62);
        const tf = TREE_PREFAB_STYLES[ob.style ?? ''] ?? TREE_PREFAB_STYLES.forest;
        this.obstacleGfx.circle(cx + 4, cy + 5, canopyR * 0.95).fill({ color: 0x020617, alpha: 0.36 });
        const tTex = resolvePrefabTexture(reg, tf.textureKey);
        if (tTex) {
          this.syncSprite(this.propDecors, this.propDecorPool, this.activeObsDecor, ob.id, tTex, cx, cy, canopyR * 2.25, canopyR * 2.25, true);
        } else {
          this.obstacleGfx.circle(cx, cy, trunkR).fill({ color: 0x451a03 }).stroke({ color: 0x1c1917, width: 1.5 });
          this.obstacleGfx.circle(cx, cy, canopyR).fill({ color: tf.leafOuter, alpha: 0.84 }).stroke({ color: 0x052e16, width: 1.5, alpha: 0.55 });
          this.obstacleGfx.circle(cx - canopyR * 0.16, cy - canopyR * 0.16, canopyR * 0.58).fill({ color: tf.leafInner, alpha: 0.45 });
        }
      } else {
        const texKey = ob.style ? COVER_STYLE_TEXTURE_KEYS[ob.style] : undefined;
        const obCoverTex = (texKey ? resolvePrefabTexture(reg, texKey) : null) ?? coverTex ?? Texture.EMPTY;
        this.obstacleGfx.roundRect(sx + 4, sy + 5, Math.max(4, ow - 2), Math.max(4, oh - 2), Math.min(ow, oh) * 0.22).fill({ color: 0x020617, alpha: 0.26 });
        this.syncSprite(this.crates, this.cratePool, this.activeCrates, ob.id, obCoverTex, sx, sy, ow, oh, false);
      }
    }

    this.pruneSprites(this.crates, this.cratePool, this.activeCrates);
    this.pruneTiling(this.wallTiles, this.wallTilePool, this.activeWalls);
    this.pruneSprites(this.propDecors, this.propDecorPool, this.activeObsDecor);
  }

  syncBushes(snap: WorldSnapshot, reg: SpriteRegistry, selfX: number, selfY: number, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number, viewW: number, viewH: number, skipAllExact = false): void {
    this.activeBushes.clear();
    if (skipAllExact) {
      this.pruneSprites(this.bushes, this.bushPool, this.activeBushes);
      return;
    }
    const cullMargin = Math.max(96, ppm * 2.5);
    const list = snap.bushes ?? [];
    for (let i = 0; i < list.length; i++) {
      const b = list[i];
      const sx = toScreenX(b.x + b.w * 0.5);
      const sy = toScreenY(b.y + b.h * 0.5);
      const bw = b.w * ppm * 1.04;
      const bh = b.h * ppm * 1.04;
      if (sx + bw * 0.5 < -cullMargin || sx - bw * 0.5 > viewW + cullMargin || sy + bh * 0.5 < -cullMargin || sy - bh * 0.5 > viewH + cullMargin) {
        const spOld = this.bushes.get(b.id);
        if (spOld) { spOld.visible = false; this.activeBushes.add(b.id); }
        continue;
      }
      const isCurtain = Boolean(b.style && (b.style.includes('curtain') || b.style.includes('veil')));
      const customPath = (isCurtain ? TEMPLATE_CURTAIN_TEXTURE[snap.templateId ?? ''] : undefined) ?? TEMPLATE_BUSH_TEXTURE[snap.templateId ?? ''];
      let bespokeTex: Texture | null = null;
      if (customPath) {
        const cached = this.wallTexCache.get(customPath);
        if (cached && cached !== 'loading') {
          bespokeTex = cached;
        } else if (cached === undefined) {
          this.wallTexCache.set(customPath, 'loading');
          void Assets.load<Texture>(customPath)
            .then((t) => {
              this.wallTexCache.set(customPath, t ?? null);
            })
            .catch(() => {
              this.wallTexCache.set(customPath, null);
            });
        }
      }
      const tex = bespokeTex ?? (b.h > b.w ? (reg.grassBushPatchV ?? reg.grassBushPatch) : (reg.grassBushPatch ?? reg.grassBushPatchV)) ?? Texture.EMPTY;
      const selfInside = bushContains(b, selfX, selfY);
      this.syncSprite(this.bushes, this.bushPool, this.activeBushes, b.id, tex, sx, sy, bw, bh, true, selfInside ? 0.42 : 0.94);
    }
    this.pruneSprites(this.bushes, this.bushPool, this.activeBushes);
  }
}
