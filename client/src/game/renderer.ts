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
  getWeaponSpriteMeta,
  loadArenaTextures,
  resolveItemIconKey,
  resolveSwingWeaponIconKey,
  resolveSwingWeaponTexture,
  type BiomeId,
  type SpriteRegistry,
} from './assets';
import type { ActorView, CombatFloatView, GroundItemView, SpeechEvent, WorldSnapshot } from './types';
import {
  BASE_PPM,
  CLUB_COLORS,
  ELEM_HEX,
  MAP_SIZE,
  MAX_PPM,
  MIN_PPM,
  easeOutCubic,
  formatShortStatus,
  parseHexColor,
  wrapCoord,
  wrapDelta,
} from './renderer/math';
import {
  drawArcProgress,
  drawDashedArc,
  drawDashedCircle,
  drawExactCrescentArc,
} from './renderer/primitives';
import {
  drawOrientedBeamFX,
  drawStyledProjectileFX,
  renderBurstVfxAnim,
  renderMeleeSwingAnim,
  type BurstVfxAnim,
  type MeleeSwingAnim,
  type MobilityParticle,
  type SmoothedPos,
} from './renderer/vfxDraw';
import { FogPass } from './renderer/fogPass';
import { StaticWorldPass } from './renderer/staticWorldPass';

export { MAP_SIZE, wrapCoord, wrapDelta };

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
  private staticWorldPass = new StaticWorldPass();
  private fogPass = new FogPass();
  private smokeGfx = new Graphics();
  private mineGfx = new Graphics();
  private telegraphLayer = new Container();
  private telegraphGfx = new Graphics();
  private mobilityGfx = new Graphics();
  private corpseLayer = new Container();
  private actorLayer = new Container();
  private swingLayer = new Container();
  private vfxGfx = new Graphics();
  private fxLayer = new Container();
  private floatLayer = new Container();
  private speechLayer = new Container();
  private itemSenseLayer = new Container();
  private ringGfx = new Graphics();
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
    moveYaw: number;
    moveIdleSec: number;
  }>();
  private itemNodes = new Map<number, {
    root: Container;
    aura: Graphics;
    sprite: Sprite | null;
    label: Text;
    groundRotation: number;
  }>();
  private projInterp = new Map<number, {
    snapTick: number;
    x: number;
    y: number;
    vx: number;
    vy: number;
    snapMs: number;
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
  private dpr = 1;
  private canvasRect = { left: 0, top: 0, width: 1, height: 1 };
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
    this.dpr = Math.min(2, Math.max(1, window.devicePixelRatio || 1));
    await this.app.init({
      resizeTo: container,
      antialias: true,
      autoDensity: true,
      resolution: this.dpr,
      autoStart: false,
      powerPreference: 'high-performance',
      backgroundColor: 0x05060a,
    });
    container.appendChild(this.app.canvas);
    this.refreshCanvasRect();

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

    this.fogPass.init(this.dpr);

    const children = [
      this.gridGfx,
      this.staticWorldPass.sceneryLayer,
      this.staticWorldPass.sceneryGfx,
      this.staticWorldPass.obstacleGfx,
      this.staticWorldPass.propLayer,
      this.corpseLayer,
      this.mineGfx,
      this.telegraphLayer,
      this.telegraphGfx,
      this.mobilityGfx,
      this.actorLayer,
      this.staticWorldPass.bushLayer,
      this.swingLayer,
      this.vfxGfx,
      this.fxLayer,
      this.floatLayer,
      this.speechLayer,
      this.smokeGfx,
      this.fogPass.fogSprite,
      this.fogPass.fogGfx,
      this.fogPass.wallCapGfx,
      this.itemSenseLayer,
      this.ringGfx,
      this.reticleGfx,
      this.reticleLayer,
    ].filter((c): c is Container => Boolean(c));

    this.worldLayer.addChild(...children);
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

  private destroyPooledRoot(layer: Container, root: Container): void {
    layer.removeChild(root);
    root.destroy({ children: true });
  }

  private clearPooledNodes(): void {
    for (const node of this.chestNodes.values()) {
      this.destroyPooledRoot(this.staticWorldPass.propLayer, node.root);
    }
    this.chestNodes.clear();
    for (const node of this.corpseNodes.values()) {
      this.destroyPooledRoot(this.corpseLayer, node.root);
    }
    this.corpseNodes.clear();
    for (const node of this.actorNodes.values()) {
      this.destroyPooledRoot(this.actorLayer, node.root);
    }
    this.actorNodes.clear();
    for (const node of this.itemNodes.values()) {
      this.destroyPooledRoot(this.itemSenseLayer, node.root);
    }
    this.itemNodes.clear();
    for (const node of this.floatNodes.values()) {
      this.destroyPooledRoot(this.floatLayer, node.root);
    }
    this.floatNodes.clear();
  }

  destroy(): void {
    this.clearActiveVfxAnims();
    this.seenSlashIds.clear();
    this.seenBurstIds.clear();
    this.projInterp.clear();
    this.clearPooledNodes();
    this.mobilityParticles = [];
    this.staticWorldPass.clearPools();
    this.telegraphSprites = [];
    this.telegraphSpriteUsed = 0;
    this.cursorReticleSprite = null;
    this.scopeLensSprite = null;
    this.clearSpeechBubbles();
    this.fogPass.destroy();
    this.app.destroy(true, { children: true });
  }

  public refreshCanvasRect(): void {
    const canvas = this.app?.canvas;
    if (!canvas) return;
    const r = canvas.getBoundingClientRect();
    if (r.width > 0 && r.height > 0) {
      this.canvasRect = { left: r.left, top: r.top, width: r.width, height: r.height };
    }
  }

  private getCanvasRect(): { left: number; top: number; width: number; height: number } {
    if (this.canvasRect.width <= 1 || this.canvasRect.height <= 1) {
      this.refreshCanvasRect();
    }
    return this.canvasRect;
  }

  resize(): void {
    if (this.app?.renderer) {
      const nextDpr = Math.min(2, Math.max(1, window.devicePixelRatio || 1));
      if (Math.abs(nextDpr - this.dpr) > 0.01) {
        this.dpr = nextDpr;
        this.app.renderer.resolution = nextDpr;
        this.fogPass.setDpr(nextDpr);
      }
      this.app.resize();
      this.refreshCanvasRect();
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
    const rect = this.getCanvasRect();
    const sx = clientX - rect.left - rect.width * 0.5;
    const sy = clientY - rect.top - rect.height * 0.5;
    return Math.atan2(sy, sx);
  }

  getAimDistMetersFromScreen(clientX: number, clientY: number): number {
    const rect = this.getCanvasRect();
    const sx = clientX - rect.left - rect.width * 0.5;
    const sy = clientY - rect.top - rect.height * 0.5;
    return Math.hypot(sx, sy) / this.ppm;
  }

  setCursorFromScreen(clientX: number, clientY: number): void {
    const rect = this.getCanvasRect();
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
    const rect = this.getCanvasRect();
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

  render(
    snap: WorldSnapshot,
    predictedSelf?: { x: number; y: number },
    dtSec = 1 / 60,
    localAim?: { yaw: number; distM: number },
  ): void {
    const sw = this.app.screen.width;
    const sh = this.app.screen.height;
    const ppm = this.ppm;
    const selfX = predictedSelf?.x ?? snap.self.x;
    const selfY = predictedSelf?.y ?? snap.self.y;
    const effectiveAimYaw =
      localAim && snap.self.alive && !snap.self.stunned && !snap.self.staggered
        ? localAim.yaw
        : snap.self.aimYaw;
    const effectiveAimDistM =
      localAim && snap.self.alive ? localAim.distM : (snap.self.aimDistM ?? 4.0);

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
      this.projInterp.clear();
      this.mobilityParticles = [];
      this.camX = selfX;
      this.camY = selfY;
      this.unwrappedCamX = selfX;
      this.unwrappedCamY = selfY;
      this.interpInitialized = false;
      for (const node of this.actorNodes.values()) {
        node.history.length = 0;
        node.lastSampleTick = -1;
        node.moveIdleSec = 1;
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
    this.staticWorldPass.renderScenery(snap, this.reg, toScreenX, toScreenY, ppm, nowSec, sw, sh);
    this.staticWorldPass.syncObstacles(snap, this.reg, this.currentBiomeId, toScreenX, toScreenY, ppm, sw, sh);
    this.staticWorldPass.syncBushes(snap, this.reg, selfX, selfY, toScreenX, toScreenY, ppm, sw, sh);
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

    const renderSelf: ActorView = {
      ...snap.self,
      x: selfX,
      y: selfY,
      aimYaw: effectiveAimYaw,
      aimDistM: effectiveAimDistM,
    };
    const visibleActors = [renderSelf, ...(snap.actors ?? [])];
    this.syncActors(visibleActors, snap.tick, dtSec, snap.self.id, snap.self.teamId ?? '', toScreenX, toScreenY, ppm);
    this.syncMobilityFX(visibleActors, dtSec, toScreenX, toScreenY, ppm);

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
      const yaw = effectiveAimYaw;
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
      const pullDist = effectiveAimDistM;
      const yaw = effectiveAimYaw;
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

    const activeProjIDs = new Set<number>();
    const nowPerfMs = performance.now();
    for (const p of snap.projectiles ?? []) {
      activeProjIDs.add(p.id);
      let entry = this.projInterp.get(p.id);
      if (!entry || entry.snapTick !== snap.tick) {
        entry = {
          snapTick: snap.tick,
          x: p.x,
          y: p.y,
          vx: p.vx,
          vy: p.vy,
          snapMs: nowPerfMs,
        };
        this.projInterp.set(p.id, entry);
      }
      const leadSec = Math.min(0.055, Math.max(0, (nowPerfMs - entry.snapMs) / 1000));
      const worldX = wrapCoord(entry.x + entry.vx * leadSec, MAP_SIZE);
      const worldY = wrapCoord(entry.y + entry.vy * leadSec, MAP_SIZE);
      const px = toScreenX(worldX);
      const py = toScreenY(worldY);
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
    for (const id of this.projInterp.keys()) {
      if (!activeProjIDs.has(id)) {
        this.projInterp.delete(id);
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
          const iconKey = resolveSwingWeaponIconKey(s.subKind, s.kind);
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
            spriteMeta: getWeaponSpriteMeta(iconKey),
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

    this.fogPass.render(snap, renderSelf, selfX, selfY, sw, sh, toScreenX(selfX), toScreenY(selfY), toScreenX, toScreenY, ppm, this.cursorHasPos, this.cursorPxX, this.cursorPxY);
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
    this.drawReticle(renderSelf, dtSec, nowSec, ppm);
    this.app.render();
  }

  private drawReticle(self: ActorView, dtSec: number, nowSec: number, ppm: number): void {
    this.reticleGfx.clear();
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
          resolution: this.dpr,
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
        this.staticWorldPass.propLayer.addChild(root);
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
        this.destroyPooledRoot(this.staticWorldPass.propLayer, node.root);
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
          resolution: this.dpr,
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
        this.destroyPooledRoot(this.corpseLayer, node.root);
        this.corpseNodes.delete(id);
      }
    }
  }

  private syncActors(actors: ActorView[], snapTick: number, dtSec: number, selfId: number, selfTeamId: string, toScreenX: (x: number) => number, toScreenY: (y: number) => number, ppm: number): void {
    const aliveIDs = new Set<number>();
    this.lastScreenActors = [];
    const safeDt = Math.max(0.001, Math.min(0.1, dtSec));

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
          resolution: this.dpr,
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
          resolution: this.dpr,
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
          moveYaw: a.aimYaw,
          moveIdleSec: 1,
        };
        this.actorNodes.set(a.id, node);
      }

      const prevSmoothX = node.smoothed.x;
      const prevSmoothY = node.smoothed.y;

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

      const mdx = wrapDelta(node.smoothed.x - prevSmoothX, MAP_SIZE);
      const mdy = wrapDelta(node.smoothed.y - prevSmoothY, MAP_SIZE);
      const mStep = Math.hypot(mdx, mdy);
      if (mStep > 0.002 && mStep < 4.5) {
        node.moveYaw = Math.atan2(mdy, mdx);
        node.moveIdleSec = 0;
      } else {
        node.moveIdleSec = Math.min(1, node.moveIdleSec + safeDt);
        if (a.id !== selfId && node.history.length >= 2 && node.moveIdleSec > 0.08) {
          const prev = node.history[node.history.length - 2];
          const last = node.history[node.history.length - 1];
          const hdx = wrapDelta(last.x - prev.x, MAP_SIZE);
          const hdy = wrapDelta(last.y - prev.y, MAP_SIZE);
          const hStep = Math.hypot(hdx, hdy);
          if (hStep > 0.004 && hStep < 4.5) {
            node.moveYaw = Math.atan2(hdy, hdx);
            node.moveIdleSec = 0;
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
        const dy = node.moveIdleSec < 0.15 ? node.moveYaw : a.aimYaw;
        node.ring.arc(0, 0, radiusPx + 8, dy - 1.05, dy + 1.05).stroke({ color: 0xf8fafc, width: 2.8, alpha: 0.86 });
      }
      if (a.charging) {
        const fy = node.moveIdleSec < 0.12 ? node.moveYaw : a.aimYaw;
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
        this.destroyPooledRoot(this.actorLayer, node.root);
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
      const node = this.actorNodes.get(a.id);
      const ax = node ? node.smoothed.x : a.x;
      const ay = node ? node.smoothed.y : a.y;
      const moveYaw = node ? node.moveYaw : a.aimYaw;
      const isMoving = node ? node.moveIdleSec < 0.09 : true;
      if (a.dashing || a.sprinting) {
        if ((a.dashing || isMoving) && (a.dashing || Math.random() < 0.55)) {
          const backYaw = moveYaw + Math.PI;
          const spreadSide = (Math.random() - 0.5) * 0.72;
          const rx = -Math.sin(moveYaw) * spreadSide;
          const ry = Math.cos(moveYaw) * spreadSide;
          const speed = a.dashing ? 2.4 : 1.4;
          const maxLife = a.dashing ? 0.24 : 0.20;
          this.mobilityParticles.push({
            kind: 'wind',
            x: wrapCoord(ax + Math.cos(backYaw) * 0.25 + rx, MAP_SIZE),
            y: wrapCoord(ay + Math.sin(backYaw) * 0.25 + ry, MAP_SIZE),
            vx: Math.cos(backYaw) * speed,
            vy: Math.sin(backYaw) * speed,
            yaw: moveYaw,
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
          const backYaw = moveYaw + Math.PI + (Math.random() - 0.5) * 0.8;
          const maxLife = 0.34;
          this.mobilityParticles.push({
            kind: 'dust',
            x: wrapCoord(ax + Math.cos(backYaw) * 0.28 + (Math.random() - 0.5) * 0.32, MAP_SIZE),
            y: wrapCoord(ay + Math.sin(backYaw) * 0.28 + (Math.random() - 0.5) * 0.32, MAP_SIZE),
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
      const groundRotation = getWeaponSpriteMeta(iconKey).groundRotation;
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
          sprite.rotation = groundRotation;
        }
        const label = new Text({
          text: it.name,
          resolution: this.dpr,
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
        node = { root, aura, sprite, label, groundRotation };
        this.itemNodes.set(it.id, node);
      }
      if (!node.sprite && iconTex) {
        const spr = new Sprite(iconTex);
        spr.anchor.set(0.5);
        spr.width = 24;
        spr.height = 24;
        spr.rotation = groundRotation;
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
        this.destroyPooledRoot(this.itemSenseLayer, node.root);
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
          resolution: this.dpr,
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
          resolution: this.dpr,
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
        this.destroyPooledRoot(this.floatLayer, node.root);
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
      resolution: this.dpr,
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
