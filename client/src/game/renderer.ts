import { Application, Container, TilingSprite } from 'pixi.js';
import {
  createEmptySpriteRegistry,
  destroyCircularPortraits,
  getBiomeForMap,
  loadArenaTextures,
  type BiomeId,
  type SpriteRegistry,
} from './assets';
import type { ActorView, SpeechEvent, WorldSnapshot } from './types';
import { ActorPass } from './renderer/actorPass';
import { CombatFxPass } from './renderer/combatFxPass';
import { FloatSpeechPass } from './renderer/floatSpeechPass';
import { FogPass } from './renderer/fogPass';
import { createRenderLayerSlots, type RenderLayerSlots } from './renderer/layerSlots';
import { BASE_PPM, MAP_SIZE, MAX_PPM, MIN_PPM, wrapCoord, wrapDelta } from './renderer/math';
import { collectScenePerfStats, FrameTimeRing, ScratchFrame, type RenderPerfStats } from './renderer/objectPool';
import { PrefabRegistry } from './renderer/prefabRegistry';
import { ProjectilePass } from './renderer/projectilePass';
import { PropDevicePass } from './renderer/propDevicePass';
import { ReticlePass } from './renderer/reticlePass';
import { ScreenFxPass, type ScreenFxEvent } from './renderer/screenFxPass';
import { StaticWorldPass } from './renderer/staticWorldPass';
import { WeatherPass } from './renderer/weatherPass';
import { prefersReducedMotion, weatherQuality } from './weatherSettings';

export { MAP_SIZE, wrapCoord, wrapDelta };
export type { RenderPerfStats, ScreenFxEvent };

type PerfWindow = { __dtsGetRenderStats?: () => RenderPerfStats };

/**
 * Battlefield PixiJS v8 orchestrator / facade.
 * Preserves the exact 26-layer + Split-Layer stack and full API compatibility for GameArena.vue.
 */
export class ArenaRenderer {
  private readonly app = new Application();
  private reg: SpriteRegistry = createEmptySpriteRegistry();
  private readonly worldLayer = new Container();
  private readonly prefabs = new PrefabRegistry();
  private readonly scratch = new ScratchFrame();
  private readonly visibleActorsScratch: ActorView[] = [];
  private readonly frameRing = new FrameTimeRing();

  private groundTiling: TilingSprite | null = null;
  private slots: RenderLayerSlots | null = null;
  private readonly staticWorldPass = new StaticWorldPass();
  private readonly fogPass = new FogPass();
  private readonly weatherPass = new WeatherPass();
  private actorPass: ActorPass | null = null;
  private propDevicePass: PropDevicePass | null = null;
  private combatFxPass: CombatFxPass | null = null;
  private projectilePass: ProjectilePass | null = null;
  private floatSpeechPass: FloatSpeechPass | null = null;
  private reticlePass: ReticlePass | null = null;
  private screenFxPass: ScreenFxPass | null = null;

  public showDebugRings = false;
  private basePpm = BASE_PPM;
  private ppm = BASE_PPM;
  private userZoomed = false;
  private camX = 30;
  private camY = 30;
  private unwrappedCamX = 30;
  private unwrappedCamY = 30;
  private lastMapId = -1;
  private smoothVisionM = -1;
  private smoothSectorBonusM = 0;
  private smoothSectorHalfDeg = 0;
  private interpTick = 0;
  private interpInitialized = false;
  private currentBiomeId: BiomeId = 'moonless';
  private dpr = 1;
  private canvasRect = { left: 0, top: 0, width: 1, height: 1 };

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
      this.groundTiling = new TilingSprite({ texture: this.reg.groundMoonless, width: 5000, height: 5000 });
      this.groundTiling.anchor.set(0.5);
      this.updateGroundScale();
      this.worldLayer.addChild(this.groundTiling);
    }

    this.fogPass.init(this.dpr);
    this.weatherPass.init(this.reg);

    const slots = createRenderLayerSlots(this.worldLayer, {
      groundTiling: this.groundTiling,
      sceneryLayer: this.staticWorldPass.sceneryLayer,
      sceneryGfx: this.staticWorldPass.sceneryGfx,
      obstacleGfx: this.staticWorldPass.obstacleGfx,
      propLayer: this.staticWorldPass.propLayer,
      bushLayer: this.staticWorldPass.bushLayer,
      fogSprite: this.fogPass.fogSprite,
      fogGfx: this.fogPass.fogGfx,
      wallCapGfx: this.fogPass.wallCapGfx,
      weatherRoot: this.weatherPass.root,
    });
    this.slots = slots;

    this.propDevicePass = new PropDevicePass(
      slots.propGroundGfx, slots.propSpriteLayer, slots.propLabelLayer,
      slots.corpseGroundGfx, slots.corpseSpriteLayer, slots.corpseLabelLayer,
      slots.itemGroundGfx, slots.itemSpriteLayer, slots.itemLabelLayer,
      this.prefabs,
    );
    this.propDevicePass.setDpr(this.dpr);
    this.actorPass = new ActorPass(slots.actorGroundGfx, slots.actorPortraitLayer, slots.actorHudGfx, slots.actorLabelLayer);
    this.actorPass.setDpr(this.dpr);
    this.combatFxPass = new CombatFxPass(slots.swingLayer, slots.fxLayer, slots.mobilityGfx, slots.vfxGfx, slots.smokeGfx, this.prefabs);
    this.projectilePass = new ProjectilePass(slots.mineGfx, slots.telegraphLayer, slots.telegraphGfx, slots.vfxGfx);
    this.floatSpeechPass = new FloatSpeechPass(slots.floatBitmapLayer, slots.floatTagLayer, slots.speechLayer);
    this.floatSpeechPass.init(this.dpr);
    this.reticlePass = new ReticlePass(slots.ringGfx, slots.reticleGfx, slots.reticleLayer);
    this.screenFxPass = new ScreenFxPass(slots.screenFxLayer, this.prefabs);

    this.app.stage.addChild(this.worldLayer);
    (window as unknown as PerfWindow).__dtsGetRenderStats = () => this.getPerfStats();
  }

  public getPerfStats(): RenderPerfStats {
    return {
      ...this.frameRing.summarize(),
      ...collectScenePerfStats(this.worldLayer),
      poolStats: {
        prefabs: { active: this.prefabs.size(), pooled: 0, created: this.prefabs.size() },
        ...(this.actorPass ? this.actorPass.getPoolStats() : {}),
        ...(this.propDevicePass ? this.propDevicePass.getPoolStats() : {}),
        ...(this.combatFxPass ? this.combatFxPass.getPoolStats() : {}),
        ...(this.floatSpeechPass ? this.floatSpeechPass.getPoolStats() : {}),
        ...(this.projectilePass ? { telegraphSprites: this.projectilePass.getPoolStats() } : {}),
        ...this.staticWorldPass.getPoolStats(),
        ...(this.screenFxPass ? { screenFx: this.screenFxPass.getPoolStats() } : {}),
      },
      mobilityParticles: this.combatFxPass ? this.combatFxPass.getMobilityCount() : 0,
    };
  }

  destroy(): void {
    this.actorPass?.destroy();
    this.actorPass = null;
    this.propDevicePass?.destroy();
    this.propDevicePass = null;
    this.combatFxPass?.destroy();
    this.combatFxPass = null;
    this.projectilePass?.destroy();
    this.projectilePass = null;
    this.floatSpeechPass?.destroy();
    this.floatSpeechPass = null;
    this.reticlePass?.destroy();
    this.reticlePass = null;
    this.screenFxPass?.destroy();
    this.screenFxPass = null;
    this.staticWorldPass.clearPools();
    this.scratch.reset();
    this.visibleActorsScratch.length = 0;
    this.slots = null;
    destroyCircularPortraits(this.reg);
    this.fogPass.destroy();
    this.weatherPass.destroy();
    this.smoothVisionM = -1;
    this.smoothSectorBonusM = 0;
    this.smoothSectorHalfDeg = 0;
    delete (window as unknown as PerfWindow).__dtsGetRenderStats;
    this.app.destroy(true, { children: true });
  }

  public refreshCanvasRect(): void {
    const r = this.app?.canvas?.getBoundingClientRect();
    if (r && r.width > 0 && r.height > 0) {
      this.canvasRect = { left: r.left, top: r.top, width: r.width, height: r.height };
    }
  }

  private getCanvasRect() {
    if (this.canvasRect.width <= 1 || this.canvasRect.height <= 1) this.refreshCanvasRect();
    return this.canvasRect;
  }

  resize(): void {
    if (!this.app?.renderer) return;
    const nextDpr = Math.min(2, Math.max(1, window.devicePixelRatio || 1));
    if (Math.abs(nextDpr - this.dpr) > 0.01) {
      this.dpr = nextDpr;
      this.app.renderer.resolution = nextDpr;
      this.fogPass.setDpr(nextDpr);
      this.actorPass?.setDpr(nextDpr);
      this.propDevicePass?.setDpr(nextDpr);
      this.floatSpeechPass?.setDpr(nextDpr);
    }
    this.app.resize();
    this.refreshCanvasRect();
  }

  setViewportBasePpm(canvasHeightPx: number | null): number {
    this.basePpm = canvasHeightPx != null && canvasHeightPx > 0 ? Math.max(18, Math.min(BASE_PPM, Math.round(canvasHeightPx / 28))) : BASE_PPM;
    if (!this.userZoomed) {
      this.ppm = this.basePpm;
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
    if (!this.groundTiling?.texture) return;
    const scale = (6 * this.ppm) / Math.max(1, this.groundTiling.texture.width);
    this.groundTiling.tileScale.set(scale, scale);
  }

  getAimYawFromScreen(clientX: number, clientY: number): number {
    const r = this.getCanvasRect();
    return Math.atan2(clientY - r.top - r.height * 0.5, clientX - r.left - r.width * 0.5);
  }

  getAimDistMetersFromScreen(clientX: number, clientY: number): number {
    const r = this.getCanvasRect();
    return Math.hypot(clientX - r.left - r.width * 0.5, clientY - r.top - r.height * 0.5) / this.ppm;
  }

  setCursorFromScreen(clientX: number, clientY: number): void {
    const r = this.getCanvasRect();
    this.reticlePass?.setCursorLocal(clientX - r.left, clientY - r.top);
  }

  setCursorReticleVisible(visible: boolean): void {
    this.reticlePass?.setVisible(visible);
  }

  hitTestEnemyAtScreen(clientX: number, clientY: number): ActorView | null {
    if (!this.actorPass) return null;
    const r = this.getCanvasRect();
    return this.actorPass.hitTestEnemyAtScreen(clientX - r.left, clientY - r.top);
  }

  public pushSpeechBubble(ev: SpeechEvent): void {
    this.floatSpeechPass?.pushSpeechBubble(ev);
  }

  public clearSpeechBubbles(): void {
    this.floatSpeechPass?.clearSpeechBubbles();
  }

  public pushScreenFx(ev: ScreenFxEvent): void {
    this.screenFxPass?.push(ev, this.reg, prefersReducedMotion.value);
  }

  render(snap: WorldSnapshot, predictedSelf?: { x: number; y: number }, dtSec = 1 / 60, localAim?: { yaw: number; distM: number }): void {
    const nowMs = performance.now();
    const nowSec = nowMs * 0.001;
    const sw = this.app.screen.width;
    const sh = this.app.screen.height;
    const ppm = this.ppm;
    const selfX = predictedSelf?.x ?? snap.self.x;
    const selfY = predictedSelf?.y ?? snap.self.y;
    const effectiveAimYaw = localAim && snap.self.alive && !snap.self.stunned && !snap.self.staggered ? localAim.yaw : snap.self.aimYaw;
    const effectiveAimDistM = localAim && snap.self.alive ? localAim.distM : (snap.self.aimDistM ?? 4.0);

    const biome = getBiomeForMap(snap.mapId);
    if (biome.id !== this.currentBiomeId || snap.mapId !== this.lastMapId) {
      this.currentBiomeId = biome.id;
      const nextGround = this.reg.biomeGrounds[biome.id] ?? this.reg.groundMoonless;
      if (this.groundTiling && nextGround && this.groundTiling.texture !== nextGround) {
        this.groundTiling.texture = nextGround;
        this.updateGroundScale();
      }
    }

    const clampedDt = Math.max(0.001, Math.min(0.1, dtSec));
    if (snap.mapId !== this.lastMapId) {
      this.lastMapId = snap.mapId;
      this.smoothVisionM = -1;
      this.smoothSectorBonusM = 0;
      this.smoothSectorHalfDeg = 0;
      this.combatFxPass?.clearActiveAnims();
      this.projectilePass?.clearInterp();
      this.floatSpeechPass?.clearAllFloats();
      this.screenFxPass?.clear();
      this.staticWorldPass.releaseMapEntries();
      this.camX = this.unwrappedCamX = selfX;
      this.camY = this.unwrappedCamY = selfY;
      this.interpInitialized = false;
      this.actorPass?.resetHistory();
    } else {
      const a = 1 - Math.exp(-22 * clampedDt);
      const dx = wrapDelta(selfX - this.camX, MAP_SIZE) * a;
      const dy = wrapDelta(selfY - this.camY, MAP_SIZE) * a;
      this.unwrappedCamX += dx;
      this.unwrappedCamY += dy;
      this.camX = wrapCoord(this.camX + dx, MAP_SIZE);
      this.camY = wrapCoord(this.camY + dy, MAP_SIZE);
    }

    const targetTick = snap.tick - 2.4;
    if (!this.interpInitialized || Math.abs(targetTick - this.interpTick) > 6) {
      this.interpTick = targetTick;
      this.interpInitialized = true;
    } else {
      this.interpTick += clampedDt * 30 + (targetTick - this.interpTick) * Math.min(1, clampedDt * 6.0);
    }

    const toScreenX = (wx: number) => sw * 0.5 + wrapDelta(wx - this.camX, MAP_SIZE) * ppm;
    const toScreenY = (wy: number) => sh * 0.5 + wrapDelta(wy - this.camY, MAP_SIZE) * ppm;

    if (this.groundTiling) {
      this.groundTiling.position.set(sw * 0.5, sh * 0.5);
      this.groundTiling.tilePosition.set(-this.unwrappedCamX * ppm, -this.unwrappedCamY * ppm);
    }
    if (this.slots) {
      this.slots.gridGfx.clear();
      for (let m = 0; m < MAP_SIZE; m += 10) {
        const gx = toScreenX(m);
        const gy = toScreenY(m);
        const major = m === 0;
        this.slots.gridGfx.moveTo(gx, 0).lineTo(gx, sh).stroke({ color: biome.gridColor, width: major ? 2 : 1, alpha: major ? 0.48 : 0.24 });
        this.slots.gridGfx.moveTo(0, gy).lineTo(sw, gy).stroke({ color: biome.gridColor, width: major ? 2 : 1, alpha: major ? 0.48 : 0.24 });
      }
    }

    this.staticWorldPass.renderScenery(snap, this.reg, toScreenX, toScreenY, ppm, nowSec, sw, sh);
    this.staticWorldPass.syncObstacles(snap, this.reg, this.currentBiomeId, toScreenX, toScreenY, ppm, sw, sh);
    this.staticWorldPass.syncBushes(snap, this.reg, selfX, selfY, toScreenX, toScreenY, ppm, sw, sh);
    this.propDevicePass?.syncChests(snap, this.reg, toScreenX, toScreenY, ppm, this.showDebugRings, this.scratch.numSetA);
    this.propDevicePass?.syncCorpses(snap, this.reg, toScreenX, toScreenY, ppm, this.showDebugRings, this.scratch.numSetA);

    const renderSelf: ActorView = { ...snap.self, x: selfX, y: selfY, aimYaw: effectiveAimYaw, aimDistM: effectiveAimDistM };
    const visibleActors = this.visibleActorsScratch;
    visibleActors.length = 0;
    visibleActors.push(renderSelf);
    const remote = snap.actors ?? [];
    for (let i = 0; i < remote.length; i++) visibleActors.push(remote[i]);

    const sxSelf = toScreenX(selfX);
    const sySelf = toScreenY(selfY);
    if (this.actorPass) {
      this.actorPass.render(visibleActors, this.reg, snap.tick, this.interpTick, dtSec, nowMs, snap.self.id, snap.self.teamId ?? '', toScreenX, toScreenY, ppm, this.scratch.numSetA);
      this.actorPass.populateScreenPos(this.scratch.actorScreenPos, snap.self.id, sxSelf, sySelf);
      this.combatFxPass?.renderMobility(visibleActors, (a) => this.actorPass!.getMotion(a), dtSec, toScreenX, toScreenY, ppm);
    }

    this.projectilePass?.render(snap, this.reg, selfX, selfY, effectiveAimYaw, effectiveAimDistM, toScreenX, toScreenY, ppm, nowMs, nowSec, this.showDebugRings, this.scratch.numSetA);
    this.combatFxPass?.renderSlashesAndBursts(snap.slashes ?? [], this.reg, this.scratch.actorScreenPos, toScreenX, toScreenY, ppm, clampedDt, nowMs, this.scratch.numSetA);
    this.floatSpeechPass?.syncCombatFloats(snap.combatFloats ?? [], toScreenX, toScreenY, this.scratch.numSetB);
    this.floatSpeechPass?.syncSpeechBubbles(snap.mapId, this.scratch.actorScreenPos, toScreenX, toScreenY);
    this.combatFxPass?.renderSmokes(snap.smokes ?? [], toScreenX, toScreenY, ppm);

    this.stepSmoothVision(renderSelf, clampedDt);
    const wq = weatherQuality.value;
    const fogTint = this.weatherPass.stepFogTint(snap.weatherId, wq, clampedDt, snap.mapId);
    const cursor = this.reticlePass?.getCursorState() ?? { hasPos: false, px: -999, py: -999 };
    this.fogPass.render(snap, renderSelf, selfX, selfY, sw, sh, sxSelf, sySelf, toScreenX, toScreenY, ppm, cursor.hasPos, cursor.px, cursor.py, fogTint, this.smoothVisionM, this.smoothSectorBonusM, this.smoothSectorHalfDeg);

    const baseVisionPx = Math.max(24, this.smoothVisionM * ppm);
    const hasSector = this.smoothSectorBonusM > 0.01 && this.smoothSectorHalfDeg > 0.5;
    const bonusVisionPx = hasSector ? (this.smoothVisionM + this.smoothSectorBonusM) * ppm : baseVisionPx;
    this.weatherPass.render(snap.weatherId, wq, prefersReducedMotion.value, snap.mapId, clampedDt, nowSec, sw, sh, this.unwrappedCamX * ppm, this.unwrappedCamY * ppm, sxSelf, sySelf, baseVisionPx, bonusVisionPx, hasSector, renderSelf.aimYaw, (this.smoothSectorHalfDeg * Math.PI) / 180);
    this.screenFxPass?.render(clampedDt, sw, sh, nowSec, prefersReducedMotion.value);

    this.propDevicePass?.syncItemSense(snap.items ?? [], this.reg, toScreenX, toScreenY, nowMs, this.scratch.numSetA);
    this.reticlePass?.renderDebugRings(renderSelf, sxSelf, sySelf, this.smoothVisionM, ppm, this.showDebugRings);
    this.reticlePass?.renderReticle(renderSelf, this.reg, dtSec, nowSec, ppm);
    this.app.render();
    this.frameRing.push(performance.now() - nowMs);
  }

  private stepSmoothVision(renderSelf: ActorView, clampedDt: number): void {
    const tV = renderSelf.enemyVisionM;
    const tB = renderSelf.sectorBonusM;
    const tH = renderSelf.sectorHalfDeg;
    if (this.smoothVisionM < 0 || prefersReducedMotion.value) {
      this.smoothVisionM = tV;
      this.smoothSectorBonusM = tB;
      this.smoothSectorHalfDeg = tH;
      return;
    }
    const visT = 1 - Math.exp(-11.0 * clampedDt);
    this.smoothVisionM += (tV - this.smoothVisionM) * visT;
    if (Math.abs(tV - this.smoothVisionM) < 0.015) this.smoothVisionM = tV;
    this.smoothSectorBonusM += (tB - this.smoothSectorBonusM) * visT;
    if (Math.abs(tB - this.smoothSectorBonusM) < 0.015) this.smoothSectorBonusM = tB;
    if (tH > 0.5) {
      this.smoothSectorHalfDeg = this.smoothSectorHalfDeg <= 0.5 ? tH : this.smoothSectorHalfDeg + (tH - this.smoothSectorHalfDeg) * visT;
      if (Math.abs(tH - this.smoothSectorHalfDeg) < 0.1) this.smoothSectorHalfDeg = tH;
    } else if (this.smoothSectorBonusM <= 0.01) {
      this.smoothSectorHalfDeg = 0;
    }
  }
}
