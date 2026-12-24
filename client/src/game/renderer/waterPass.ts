import { Assets, Container, Graphics, Texture, TilingSprite } from 'pixi.js';
import type { ActorView, ObstacleView, WorldSnapshot } from '../types';
import { obstacleContains } from '../obstacleGeometry';
import { MAP_SIZE, wrapDelta } from './math';

const WATER_TILE_BY_STYLE: Record<string, string> = {
  ocean: '/assets/tiles/m04_colloidal_ocean.png',
  ocean_amber: '/assets/tiles/m04_colloidal_ocean_amber.png',
  ocean_iridescent: '/assets/tiles/m04_colloidal_ocean_iridescent.png',
  pool: '/assets/tiles/m07_clear_pool_water.png',
  pond: '/assets/tiles/m08_koi_pond_water.png',
  methane: '/assets/tiles/m10_methane_river.png',
  summer_sea: '/assets/tiles/m12_summer_sea_shallows.png',
  rehydration: '/assets/tiles/m13_rehydration_water.png',
  wind_lake: '/assets/tiles/m15_wind_lake_water.png',
  brook: '/assets/tiles/m29_forest_brook_water.png',
};

const DEFAULT_WATER_TILE = '/assets/tiles/m07_clear_pool_water.png';
const MAX_RIPPLES = 96;
const MAX_DROPLETS = 128;

interface WaterRipple {
  active: boolean;
  wx: number;
  wy: number;
  age: number;
  life: number;
  startR: number;
  endR: number;
  color: number;
}

interface SplashDroplet {
  active: boolean;
  wx: number;
  wy: number;
  vx: number;
  vy: number;
  age: number;
  life: number;
  size: number;
  color: number;
}

interface ActorTrack {
  lastX: number;
  lastY: number;
  strideAccum: number;
  idleTimer: number;
  seenTick: number;
}

/**
 * Dynamic scrolling water surface pass with zero-GC pooled physical footstep ripples,
 * velocity-fanned splash droplets, idle breathing rings, and wading ankle meniscus rings.
 */
export class WaterPass {
  public readonly tileLayer = new Container();
  public readonly fxLayer = new Container();
  private readonly fillSprite = new TilingSprite({ texture: Texture.EMPTY, width: 1280, height: 720 });
  private readonly fxGfx = new Graphics();
  private readonly texCache = new Map<string, Texture | 'loading' | null>();
  private readonly zoneSprites = new Map<string, TilingSprite>();
  private readonly zoneMasks = new Map<string, { shape: Graphics; zone: ObstacleView }>();
  private readonly activeZoneIds = new Set<string>();
  private readonly actorTracks = new Map<number, ActorTrack>();
  private readonly ripples: WaterRipple[] = Array.from({ length: MAX_RIPPLES }, () => ({
    active: false, wx: 0, wy: 0, age: 0, life: 0.85, startR: 0.25, endR: 1.4, color: 0xe0f2fe,
  }));
  private readonly droplets: SplashDroplet[] = Array.from({ length: MAX_DROPLETS }, () => ({
    active: false, wx: 0, wy: 0, vx: 0, vy: 0, age: 0, life: 0.36, size: 2.2, color: 0xf0f9ff,
  }));
  private rippleCursor = 0;
  private dropletCursor = 0;
  private frameSeq = 0;
  private lastMapId = -1;
  private zones: ObstacleView[] = [];

  /** Reports whether all requested water tile textures finished loading. */
  isSettled(): boolean {
    for (const v of this.texCache.values()) {
      if (v === 'loading') return false;
    }
    return true;
  }

  constructor() {
    this.fillSprite.visible = false;
    this.tileLayer.addChild(this.fillSprite);
    this.fxLayer.addChild(this.fxGfx);
  }

  private getTexture(style?: string): Texture | null {
    const path = (style && WATER_TILE_BY_STYLE[style]) || DEFAULT_WATER_TILE;
    const cached = this.texCache.get(path);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.texCache.set(path, 'loading');
      void Assets.load<Texture>(path)
        .then((tex) => {
          this.texCache.set(path, tex ?? null);
        })
        .catch(() => {
          this.texCache.set(path, null);
        });
    }
    return null;
  }

  private spawnRipple(wx: number, wy: number, startR: number, endR: number, life: number, color: number): void {
    const rp = this.ripples[this.rippleCursor];
    this.rippleCursor = (this.rippleCursor + 1) % MAX_RIPPLES;
    rp.active = true;
    rp.wx = wx;
    rp.wy = wy;
    rp.age = 0;
    rp.life = life;
    rp.startR = startR;
    rp.endR = endR;
    rp.color = color;
  }

  private spawnDroplet(wx: number, wy: number, vx: number, vy: number, size: number, life: number, color: number): void {
    const d = this.droplets[this.dropletCursor];
    this.dropletCursor = (this.dropletCursor + 1) % MAX_DROPLETS;
    d.active = true;
    d.wx = wx;
    d.wy = wy;
    d.vx = vx;
    d.vy = vy;
    d.age = 0;
    d.life = life;
    d.size = size;
    d.color = color;
  }

  private isInWadeableWater(wx: number, wy: number): boolean {
    for (let i = 0; i < this.zones.length; i++) {
      const z = this.zones[i];
      if (z.kind !== 'water_wadeable') continue;
      if (obstacleContains(wx, wy, z)) {
        return true;
      }
    }
    return false;
  }

  private traceZone(g: Graphics, z: ObstacleView, x: number, y: number, w: number, h: number, scale: number): Graphics {
    if (!z.points) return g.rect(x, y, w, h);
    for (let i = 0; i < z.points.length; ++i) {
      const px = x + (z.points[i].x - z.x) * scale;
      const py = y + (z.points[i].y - z.y) * scale;
      if (i === 0) g.moveTo(px, py);
      else g.lineTo(px, py);
    }
    return g.closePath();
  }

  // Reuse a mask in local meters while the camera pans or zooms.
  private syncMask(sp: TilingSprite, z: ObstacleView, sx: number, sy: number, ppm: number): void {
    let mask = this.zoneMasks.get(z.id);
    if (mask && mask.zone !== z) {
      sp.mask = null;
      mask.shape.destroy();
      this.zoneMasks.delete(z.id);
      mask = undefined;
    }
    if (!z.points) {
      if (sp.parent !== this.tileLayer) this.tileLayer.addChild(sp);
      return;
    }
    if (!mask) {
      // The cutout in a tiled floor can be smaller than the opening in its rim.
      // A masked surface can safely sit above the floor and below props.
      this.fxLayer.addChildAt(sp, 0);
      const shape = this.traceZone(new Graphics(), z, 0, 0, z.w, z.h, 1).fill(0xffffff);
      this.fxLayer.addChild(shape);
      sp.mask = shape;
      mask = { shape, zone: z };
      this.zoneMasks.set(z.id, mask);
    }
    mask.shape.position.set(sx, sy);
    mask.shape.scale.set(ppm);
  }

  private clearAll(): void {
    for (const sp of this.zoneSprites.values()) sp.destroy();
    this.zoneSprites.clear();
    for (const mask of this.zoneMasks.values()) mask.shape.destroy();
    this.zoneMasks.clear();
    this.actorTracks.clear();
    for (let i = 0; i < MAX_RIPPLES; i++) this.ripples[i].active = false;
    for (let i = 0; i < MAX_DROPLETS; i++) this.droplets[i].active = false;
    this.fxGfx.clear();
  }

  render(
    snap: WorldSnapshot,
    actors: ActorView[],
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    dtSec: number,
    nowSec: number,
    hasFullBase = false,
    unwrappedCamX = 45,
    unwrappedCamY = 45,
    viewW = 1280,
    viewH = 720,
  ): void {
    if (snap.mapId !== this.lastMapId) {
      this.clearAll();
      this.lastMapId = snap.mapId;
      this.zones = snap.terrainZones ?? [];
    } else if (snap.staticIncluded) {
      this.zones = snap.terrainZones ?? [];
    }

    this.fxGfx.clear();
    this.activeZoneIds.clear();

    // 1. Dynamic scrolling seamless water surface.
    // For m00..m21 RGBA-cutout ground_base canvases (hasFullBase === true), fill the entire viewport
    // with one seamless scrolling water TilingSprite UNDERNEATH groundBasePass so curved beaches,
    // pool coping, and riverbanks mask water pixel-perfectly with zero wrap-boundary tears or seams!
    let primaryWaterStyle: string | undefined;
    let primaryIsDeep = false;
    for (let i = 0; i < this.zones.length; i++) {
      const tz = this.zones[i];
      if (tz.kind === 'water_wadeable' || tz.kind === 'water_deep') {
        primaryWaterStyle = tz.style;
        primaryIsDeep = tz.kind === 'water_deep';
        break;
      }
    }

    if (hasFullBase && primaryWaterStyle !== undefined) {
      const tex = this.getTexture(primaryWaterStyle);
      if (tex) {
        this.fillSprite.visible = true;
        if (this.fillSprite.texture !== tex) this.fillSprite.texture = tex;
        this.fillSprite.position.set(0, 0);
        this.fillSprite.width = Math.max(viewW, 64);
        this.fillSprite.height = Math.max(viewH, 64);
        const scale = Math.max(0.25, ppm / 42);
        this.fillSprite.tileScale.set(scale, scale);
        const driftX = nowSec * (primaryIsDeep ? 6 : 11);
        const driftY = nowSec * (primaryIsDeep ? 4 : 7) + Math.sin(nowSec * 0.9) * 3;
        this.fillSprite.tilePosition.set(-unwrappedCamX * ppm + driftX, -unwrappedCamY * ppm + driftY);
        this.fillSprite.alpha = 1.0;
      } else {
        this.fillSprite.visible = false;
      }
      for (const sp of this.zoneSprites.values()) sp.visible = false;
    } else {
      this.fillSprite.visible = false;
      for (let i = 0; i < this.zones.length; i++) {
        const tz = this.zones[i];
        if (tz.kind !== 'water_wadeable' && tz.kind !== 'water_deep') continue;
        this.activeZoneIds.add(tz.id);
        // Wrap around zone center (and clamp full-span 90m rivers/seas to full viewport) so nothing snaps at 0/90.
        const sw = tz.w >= MAP_SIZE - 1 ? Math.max(viewW, 64) : Math.max(2, tz.w * ppm);
        const sh = tz.h >= MAP_SIZE - 1 ? Math.max(viewH, 64) : Math.max(2, tz.h * ppm);
        const sx = tz.w >= MAP_SIZE - 1 ? 0 : toScreenX(tz.x + tz.w * 0.5) - sw * 0.5;
        const sy = tz.h >= MAP_SIZE - 1 ? 0 : toScreenY(tz.y + tz.h * 0.5) - sh * 0.5;
        const tex = this.getTexture(tz.style);
        const isDeep = tz.kind === 'water_deep';
        const driftX = nowSec * (isDeep ? 6 : 11);
        const driftY = nowSec * (isDeep ? 4 : 7) + Math.sin(nowSec * 0.9 + i) * 3;

        let sp = this.zoneSprites.get(tz.id);
        if (tex) {
          if (!sp) {
            sp = new TilingSprite({ texture: tex, width: sw, height: sh });
            this.tileLayer.addChild(sp);
            this.zoneSprites.set(tz.id, sp);
          } else if (sp.texture !== tex) {
            sp.texture = tex;
          }
          sp.visible = true;
          sp.position.set(sx, sy);
          sp.width = sw;
          sp.height = sh;
          const scale = Math.max(0.25, ppm / 42);
          sp.tileScale.set(scale, scale);
          sp.tilePosition.set(driftX, driftY);
          sp.alpha = isDeep ? 0.96 : 0.86;
          if (tz.points || this.zoneMasks.has(tz.id)) this.syncMask(sp, tz, sx, sy, ppm);
        } else {
          this.traceZone(this.fxGfx, tz, sx, sy, sw, sh, ppm).fill({ color: isDeep ? 0x0c4a6e : 0x0e7490, alpha: isDeep ? 0.9 : 0.65 });
        }
        // Only draw shoreline indicator border on non-baked tile maps (m22..m34).
        this.traceZone(this.fxGfx, tz, sx, sy, sw, sh, ppm).stroke({
          color: isDeep ? 0x38bdf8 : 0x99f6e4,
          width: isDeep ? 2.0 : 1.3,
          alpha: 0.25 + 0.12 * Math.sin(nowSec * 2.1 + i),
        });
      }
    }

    for (const [id, sp] of this.zoneSprites.entries()) {
      if (!this.activeZoneIds.has(id)) {
        sp.destroy();
        this.zoneSprites.delete(id);
        this.zoneMasks.get(id)?.shape.destroy();
        this.zoneMasks.delete(id);
      }
    }

    // 2. Physical water interaction for every actor wading in water (footstep ripples + splash droplets)
    this.frameSeq++;
    const dt = Math.min(0.08, Math.max(0, dtSec));
    for (let i = 0; i < actors.length; i++) {
      const a = actors[i];
      if (!a.alive) continue;
      const wading = Boolean(a.inWater) || this.isInWadeableWater(a.x, a.y);
      let tr = this.actorTracks.get(a.id);
      if (!tr) {
        tr = { lastX: a.x, lastY: a.y, strideAccum: 0, idleTimer: 0.4, seenTick: this.frameSeq };
        this.actorTracks.set(a.id, tr);
      }
      const dx = wrapDelta(a.x - tr.lastX, MAP_SIZE);
      const dy = wrapDelta(a.y - tr.lastY, MAP_SIZE);
      const moved = Math.hypot(dx, dy);
      tr.lastX = a.x;
      tr.lastY = a.y;
      tr.seenTick = this.frameSeq;

      if (!wading) {
        tr.strideAccum = 0;
        continue;
      }

      // Soft wading ankle meniscus ring hugging the actor base
      const ax = toScreenX(a.x);
      const ay = toScreenY(a.y);
      const menR = (0.48 + 0.06 * Math.sin(nowSec * 4.5 + a.id)) * ppm;
      this.fxGfx.ellipse(ax, ay + 2, menR, menR * 0.72).stroke({ color: 0xe0f2fe, width: 1.5, alpha: 0.48 });

      if (moved > 0.01 && moved < 5.0) {
        tr.strideAccum += moved;
        tr.idleTimer = 0.7;
        const speed = dt > 0.001 ? moved / dt : 0;
        const strideLen = a.sprinting ? 0.52 : 0.68;
        if (tr.strideAccum >= strideLen) {
          tr.strideAccum %= strideLen;
          this.spawnRipple(a.x, a.y, 0.24, a.sprinting ? 1.65 : 1.32, 0.85, 0xe0f2fe);
          this.spawnRipple(a.x, a.y, 0.14, a.sprinting ? 1.05 : 0.85, 0.62, 0x99f6e4);
          const dirX = -dx / moved;
          const dirY = -dy / moved;
          const drops = a.sprinting || speed > 5.5 ? 5 : 3;
          for (let k = 0; k < drops; k++) {
            const spread = (k / Math.max(1, drops - 1) - 0.5) * 1.45;
            const cs = Math.cos(spread);
            const sn = Math.sin(spread);
            const bvx = (dirX * cs - dirY * sn) * (1.8 + 0.55 * (k % 2));
            const bvy = (dirX * sn + dirY * cs) * (1.8 + 0.55 * (k % 2));
            this.spawnDroplet(a.x, a.y, bvx, bvy, a.sprinting ? 2.6 : 2.0, 0.34, k % 2 === 0 ? 0xf0f9ff : 0x7dd3fc);
          }
        }
      } else {
        tr.idleTimer -= dt;
        if (tr.idleTimer <= 0) {
          tr.idleTimer = 1.15;
          this.spawnRipple(a.x, a.y, 0.28, 1.02, 0.95, 0xbae6fd);
        }
      }
    }

    for (const [id, tr] of this.actorTracks.entries()) {
      if (this.frameSeq - tr.seenTick > 180) this.actorTracks.delete(id);
    }

    // 3. Advance and draw expanding ripple rings
    for (let i = 0; i < MAX_RIPPLES; i++) {
      const rp = this.ripples[i];
      if (!rp.active) continue;
      rp.age += dt;
      if (rp.age >= rp.life) {
        rp.active = false;
        continue;
      }
      const t = rp.age / rp.life;
      const eased = 1 - (1 - t) * (1 - t);
      const rad = (rp.startR + (rp.endR - rp.startR) * eased) * ppm;
      const alpha = (1 - t) * (1 - t) * 0.62;
      this.fxGfx.ellipse(toScreenX(rp.wx), toScreenY(rp.wy), rad, rad * 0.78).stroke({
        color: rp.color,
        width: Math.max(0.8, 2.0 * (1 - t)),
        alpha,
      });
    }

    // 4. Advance and draw splash droplets
    for (let i = 0; i < MAX_DROPLETS; i++) {
      const d = this.droplets[i];
      if (!d.active) continue;
      d.age += dt;
      if (d.age >= d.life) {
        d.active = false;
        continue;
      }
      const drag = Math.exp(-d.age * 4.5);
      d.wx += d.vx * drag * dt;
      d.wy += d.vy * drag * dt;
      const t = d.age / d.life;
      const liftY = Math.sin(t * Math.PI) * 5.0;
      this.fxGfx.circle(toScreenX(d.wx), toScreenY(d.wy) - liftY, Math.max(1, d.size * (1 - 0.35 * t))).fill({
        color: d.color,
        alpha: (1 - t) * 0.85,
      });
    }
  }

  destroy(): void {
    this.clearAll();
    this.fillSprite.destroy();
    this.fxGfx.destroy();
    this.tileLayer.destroy({ children: true });
    this.fxLayer.destroy({ children: true });
  }
}
