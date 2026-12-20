import { Container, Graphics, Sprite, Texture } from 'pixi.js';
import type { SpriteRegistry } from '../assets';
import type { WeatherQualityMode } from '../weatherSettings';
import {
  computeOuterMistFactor,
  computeVisionWeatherFactor,
  getMapWeatherExposure,
  getWeatherProfile,
  lerpHexColor,
} from './weatherProfiles';

const MAX_MIST = 26;
const MAX_CLOUDS = 10;
const MAX_SUNBEAMS = 4;
const MAX_STREAKS = 210;
const MAX_DRIFTS = 150;
const MAX_AURORA = 3;
const MAX_LIGHTNING = 2;

interface MistPuff {
  sp: Sprite;
  nx: number;
  ny: number;
  scaleMul: number;
  rotSpeed: number;
  phase: number;
  depth: number;
}

interface EdgeCloud {
  sp: Sprite;
  edge: number; // 0=top, 1=bottom, 2=left, 3=right
  along: number; // 0..1 position along edge
  speedMul: number;
  scaleMul: number;
  alphaMul: number;
  insetMul: number;
}

interface StreakParticle {
  sp: Sprite;
  nx: number;
  ny: number;
  depth: number;
  lenFrac: number;
  alphaMul: number;
}

interface DriftParticle {
  sp: Sprite;
  nx: number;
  ny: number;
  phase: number;
  sizeFrac: number;
  rotSpeed: number;
  speedMul: number;
  alt: boolean;
}

interface LightningBolt {
  sp: Sprite;
  active: boolean;
  elapsed: number;
  duration: number;
  edge: number;
  along: number;
  baseScale: number;
}

function seededRand(seed: number): () => number {
  let s = seed >>> 0;
  return () => {
    s = (s * 1664525 + 1013904223) >>> 0;
    return s / 0xffffffff;
  };
}

function makeRadialCanvasTex(size: number, coreStop: number): Texture {
  const c = document.createElement('canvas');
  c.width = size;
  c.height = size;
  const ctx = c.getContext('2d');
  if (ctx) {
    const h = size * 0.5;
    const g = ctx.createRadialGradient(h, h, size * coreStop, h, h, h - 1);
    g.addColorStop(0, 'rgba(255,255,255,0.95)');
    g.addColorStop(0.45, 'rgba(255,255,255,0.45)');
    g.addColorStop(1, 'rgba(255,255,255,0)');
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, size, size);
  }
  return Texture.from(c);
}

function makeStreakCanvasTex(): Texture {
  const c = document.createElement('canvas');
  c.width = 12;
  c.height = 64;
  const ctx = c.getContext('2d');
  if (ctx) {
    const g = ctx.createLinearGradient(0, 0, 0, 64);
    g.addColorStop(0, 'rgba(255,255,255,0)');
    g.addColorStop(0.75, 'rgba(255,255,255,0.9)');
    g.addColorStop(1, 'rgba(255,255,255,0.15)');
    ctx.fillStyle = g;
    ctx.fillRect(4, 0, 4, 64);
  }
  return Texture.from(c);
}

export class WeatherPass {
  public readonly root = new Container();

  private ambientSprite = new Sprite(Texture.WHITE);
  private auroraLayer = new Container();
  private outerMistLayer = new Container();
  private sunbeamLayer = new Container();
  private streakLayer = new Container();
  private driftLayer = new Container();
  private edgeCloudLayer = new Container();
  private lightningLayer = new Container();
  private lightningGlowGfx = new Graphics();

  private auroras: Sprite[] = [];
  private mists: MistPuff[] = [];
  private sunbeams: Sprite[] = [];
  private streaks: StreakParticle[] = [];
  private drifts: DriftParticle[] = [];
  private edgeClouds: EdgeCloud[] = [];
  private bolts: LightningBolt[] = [];

  private fallbackTexs: Texture[] = [];
  private mistTex: Texture = Texture.WHITE;
  private cloudTex: Texture = Texture.WHITE;
  private sunbeamTex: Texture = Texture.WHITE;
  private lightningTex: Texture = Texture.WHITE;
  private rainTex: Texture = Texture.WHITE;
  private snowTex: Texture = Texture.WHITE;
  private orbTex: Texture = Texture.WHITE;

  private activeWeatherId = -1;
  private weatherFade = 1;
  private currentFogTint = 0x020306;
  private currentExposure = -1;
  private currentAmbientColor = 0x000000;
  private currentAmbientAlpha = 0;
  private lastCamX = Number.NaN;
  private lastCamY = Number.NaN;
  private lastMapId = -1;
  private lightningTimer = 5.5;
  private lastDriftKind: 'snow' | 'orb' = 'snow';
  private rng = seededRand(20261220);

  init(reg: SpriteRegistry): void {
    const ownFallback = (tex: Texture): Texture => {
      this.fallbackTexs.push(tex);
      return tex;
    };
    this.mistTex = reg.weatherMistPuff ?? ownFallback(makeRadialCanvasTex(128, 0.08));
    this.cloudTex = reg.weatherCloudEdge ?? ownFallback(makeRadialCanvasTex(128, 0.14));
    this.sunbeamTex = reg.weatherSunbeam ?? ownFallback(makeRadialCanvasTex(128, 0.05));
    this.lightningTex = reg.weatherLightningArc ?? ownFallback(makeStreakCanvasTex());
    this.rainTex = reg.weatherRainDrop ?? ownFallback(makeStreakCanvasTex());
    this.orbTex = reg.weatherOrbGlow ?? ownFallback(makeRadialCanvasTex(48, 0.12));
    this.snowTex = reg.weatherSnowflake ?? this.orbTex;

    this.ambientSprite.alpha = 0;
    this.root.addChild(
      this.ambientSprite,
      this.auroraLayer,
      this.outerMistLayer,
      this.sunbeamLayer,
      this.streakLayer,
      this.driftLayer,
      this.edgeCloudLayer,
      this.lightningLayer,
    );

    for (let i = 0; i < MAX_AURORA; i++) {
      const sp = new Sprite(this.orbTex);
      sp.anchor.set(0.5);
      sp.blendMode = 'add';
      sp.visible = false;
      this.auroraLayer.addChild(sp);
      this.auroras.push(sp);
    }

    for (let i = 0; i < MAX_MIST; i++) {
      const sp = new Sprite(this.mistTex);
      sp.anchor.set(0.5);
      sp.rotation = this.rng() * Math.PI * 2;
      sp.visible = false;
      this.outerMistLayer.addChild(sp);
      this.mists.push({
        sp,
        nx: this.rng(),
        ny: this.rng(),
        scaleMul: 0.72 + this.rng() * 0.56,
        rotSpeed: (this.rng() - 0.5) * 0.08,
        phase: this.rng() * Math.PI * 2,
        depth: 0.45 + this.rng() * 0.35,
      });
    }

    for (let i = 0; i < MAX_SUNBEAMS; i++) {
      const sp = new Sprite(this.sunbeamTex);
      sp.anchor.set(0.5);
      sp.blendMode = 'add';
      sp.visible = false;
      this.sunbeamLayer.addChild(sp);
      this.sunbeams.push(sp);
    }

    for (let i = 0; i < MAX_STREAKS; i++) {
      const sp = new Sprite(this.rainTex);
      sp.anchor.set(0.5);
      sp.visible = false;
      this.streakLayer.addChild(sp);
      this.streaks.push({
        sp,
        nx: this.rng(),
        ny: this.rng(),
        depth: 0.7 + this.rng() * 0.55,
        lenFrac: this.rng(),
        alphaMul: 0.72 + this.rng() * 0.28,
      });
    }

    for (let i = 0; i < MAX_DRIFTS; i++) {
      const sp = new Sprite(this.snowTex);
      sp.anchor.set(0.5);
      sp.rotation = this.rng() * Math.PI * 2;
      sp.visible = false;
      this.driftLayer.addChild(sp);
      this.drifts.push({
        sp,
        nx: this.rng(),
        ny: this.rng(),
        phase: this.rng() * Math.PI * 2,
        sizeFrac: this.rng(),
        rotSpeed: (this.rng() - 0.5) * 1.4,
        speedMul: 0.72 + this.rng() * 0.56,
        alt: i % 2 === 1,
      });
    }

    for (let i = 0; i < MAX_CLOUDS; i++) {
      const sp = new Sprite(this.cloudTex);
      sp.anchor.set(0.5);
      sp.visible = false;
      this.edgeCloudLayer.addChild(sp);
      this.edgeClouds.push({
        sp,
        edge: i % 4,
        along: ((Math.floor(i / 4) + 0.35 + this.rng() * 0.3) % 1),
        speedMul: 0.7 + this.rng() * 0.6,
        scaleMul: 0.8 + this.rng() * 0.5,
        alphaMul: 0.72 + this.rng() * 0.28,
        insetMul: 0.8 + this.rng() * 0.4,
      });
    }

    this.lightningLayer.addChild(this.lightningGlowGfx);
    for (let i = 0; i < MAX_LIGHTNING; i++) {
      const sp = new Sprite(this.lightningTex);
      sp.anchor.set(0.5, 0.08);
      sp.blendMode = 'add';
      sp.visible = false;
      this.lightningLayer.addChild(sp);
      this.bolts.push({
        sp,
        active: false,
        elapsed: 0,
        duration: 0.22,
        edge: 0,
        along: 0.5,
        baseScale: 1,
      });
    }
  }

  destroy(): void {
    for (const tex of this.fallbackTexs) {
      tex.destroy(true);
    }
    this.fallbackTexs = [];
    this.root.destroy({ children: true });
  }

  stepFogTint(weatherId: number, quality: WeatherQualityMode, dtSec: number, mapId = -1, exposureOverride?: number): number {
    let targetTint = 0x020306;
    if (quality !== 'off') {
      const baseTint = getWeatherProfile(weatherId).fogTint;
      if (exposureOverride !== undefined && Number.isFinite(exposureOverride)) {
        const exp = Math.max(0, Math.min(1, exposureOverride));
        targetTint = lerpHexColor(0x020306, baseTint, 0.4 + 0.6 * exp);
      } else if (mapId >= 0) {
        const exp = getMapWeatherExposure(mapId);
        targetTint = lerpHexColor(0x020306, baseTint, 0.4 + 0.6 * exp);
      } else {
        targetTint = baseTint;
      }
    }
    const t = 1 - Math.exp(-2.4 * Math.max(0.001, Math.min(0.1, dtSec)));
    this.currentFogTint = lerpHexColor(this.currentFogTint, targetTint, t);
    return this.currentFogTint;
  }

  render(
    weatherId: number,
    quality: WeatherQualityMode,
    reducedMotion: boolean,
    mapId: number,
    dtSec: number,
    nowSec: number,
    sw: number,
    sh: number,
    camPxX: number,
    camPxY: number,
    selfSx: number,
    selfSy: number,
    baseVisionPx: number,
    bonusVisionPx: number,
    hasSector: boolean,
    aimYaw: number,
    halfRad: number,
    exposureOverride?: number,
  ): void {
    if (quality === 'off' || sw <= 0 || sh <= 0) {
      this.root.visible = false;
      this.lightningGlowGfx.clear();
      return;
    }
    this.root.visible = true;

    const dt = Math.max(0.001, Math.min(0.08, dtSec));
    const motionMult = reducedMotion ? 0.72 : 1.0;
    const isSimple = quality === 'simple' || reducedMotion;
    const profile = getWeatherProfile(weatherId);

    if (this.activeWeatherId !== weatherId) {
      this.activeWeatherId = weatherId;
      this.weatherFade = 0;
      if (profile.lightning) {
        this.lightningTimer = 1.6 + this.rng() * 2.4;
      }
    }
    this.weatherFade = Math.min(1, this.weatherFade + dt / 1.5);
    const fade = this.weatherFade;

    const targetExposure = exposureOverride !== undefined && Number.isFinite(exposureOverride)
      ? Math.max(0, Math.min(1, exposureOverride))
      : getMapWeatherExposure(mapId);
    if (this.currentExposure < 0) {
      this.currentExposure = targetExposure;
    } else {
      const expT = 1 - Math.exp(-3.5 * dt);
      this.currentExposure += (targetExposure - this.currentExposure) * expT;
      if (Math.abs(targetExposure - this.currentExposure) < 0.005) {
        this.currentExposure = targetExposure;
      }
    }
    const exp = this.currentExposure;

    let dCamX = 0;
    let dCamY = 0;
    if (mapId === this.lastMapId && Number.isFinite(this.lastCamX) && Number.isFinite(this.lastCamY)) {
      const dx = camPxX - this.lastCamX;
      const dy = camPxY - this.lastCamY;
      if (Math.hypot(dx, dy) < 400) {
        dCamX = dx;
        dCamY = dy;
      }
    }
    this.lastMapId = mapId;
    this.lastCamX = camPxX;
    this.lastCamY = camPxY;

    // 1. Ambient tint
    const targetAmbColor = profile.ambientTint?.color ?? 0x000000;
    const targetAmbAlpha = (profile.ambientTint?.alpha ?? 0) * (0.45 + 0.55 * exp);
    const ambT = 1 - Math.exp(-2.4 * dt);
    this.currentAmbientColor = lerpHexColor(this.currentAmbientColor, targetAmbColor, ambT);
    this.currentAmbientAlpha += (targetAmbAlpha - this.currentAmbientAlpha) * ambT;
    this.ambientSprite.visible = this.currentAmbientAlpha > 0.003;
    this.ambientSprite.position.set(0, 0);
    this.ambientSprite.width = sw;
    this.ambientSprite.height = sh;
    this.ambientSprite.tint = this.currentAmbientColor;
    this.ambientSprite.alpha = this.currentAmbientAlpha;

    // 2. Aurora / ozone sky glow bands (top edge)
    const aur = exp >= 0.05 ? profile.aurora : undefined;
    for (let i = 0; i < MAX_AURORA; i++) {
      const sp = this.auroras[i];
      if (!aur) {
        sp.visible = false;
        continue;
      }
      sp.visible = true;
      sp.tint = i % 2 === 0 ? aur.colorA : aur.colorB;
      sp.width = sw * (0.72 + i * 0.16);
      sp.height = Math.max(110, sh * (0.24 + i * 0.05));
      const driftX = Math.sin(nowSec * (0.22 + i * 0.08) * motionMult + i * 2.1) * sw * 0.12;
      sp.position.set(sw * (0.28 + i * 0.22) + driftX, sh * (0.04 + i * 0.03));
      sp.alpha = aur.alpha * fade * exp * (0.78 + 0.22 * Math.sin(nowSec * 0.5 + i * 1.7));
    }

    // 3. Outer white/tinted rolling mist strictly outside player vision circle
    const mist = profile.outerMist;
    const activeMist = mist ? Math.min(MAX_MIST, Math.max(4, Math.round(mist.count * (isSimple ? 0.55 : 1)))) : 0;
    const mistMargin = 180;
    const mistSpanW = sw + mistMargin * 2;
    const mistSpanH = sh + mistMargin * 2;
    for (let i = 0; i < MAX_MIST; i++) {
      const m = this.mists[i];
      if (!mist || i >= activeMist) {
        m.sp.visible = false;
        continue;
      }
      const pxShift = (mist.speedX * motionMult * dt - dCamX * 0.55 * m.depth) / mistSpanW;
      const pyShift = (mist.speedY * motionMult * dt - dCamY * 0.55 * m.depth) / mistSpanH;
      m.nx = ((m.nx + pxShift) % 1 + 1) % 1;
      m.ny = ((m.ny + pyShift) % 1 + 1) % 1;
      const px = -mistMargin + m.nx * mistSpanW;
      const py = -mistMargin + m.ny * mistSpanH;
      const factor = computeOuterMistFactor(
        px, py, selfSx, selfSy, baseVisionPx, bonusVisionPx, hasSector, aimYaw, halfRad, mist.innerLeakAlpha,
      );
      if (factor <= 0.008) {
        m.sp.visible = false;
        continue;
      }
      m.sp.visible = true;
      const sc = (mist.scaleMin + (mist.scaleMax - mist.scaleMin) * ((m.scaleMul - 0.72) / 0.56)) * 0.9;
      m.sp.tint = mist.color;
      m.sp.position.set(px, py);
      m.sp.scale.set(sc);
      m.sp.rotation += m.rotSpeed * motionMult * dt;
      m.sp.alpha = mist.alpha * fade * factor * (0.35 + 0.65 * exp) * (0.86 + 0.14 * Math.sin(nowSec * 0.45 + m.phase));
    }

    // 4. Diagonal golden sunbeams framing the 4 viewport borders/corners (0/1 sunny)
    const sun = exp >= 0.05 ? profile.sunbeams : undefined;
    const activeSun = sun ? Math.min(MAX_SUNBEAMS, sun.count) : 0;
    const minDim = Math.min(sw, sh);
    for (let i = 0; i < MAX_SUNBEAMS; i++) {
      const sp = this.sunbeams[i];
      if (!sun || i >= activeSun) {
        sp.visible = false;
        continue;
      }
      sp.visible = true;
      let ax: number;
      let ay: number;
      let sizeFrac: number;
      let rotDegOffset: number;
      if (i === 0) {
        // Top-left corner streaming softly inward
        ax = sw * 0.08;
        ay = sh * 0.04;
        sizeFrac = 0.54;
        rotDegOffset = 0;
      } else if (i === 1) {
        // Top-right corner peeking diagonally inward
        ax = sw * 0.88;
        ay = sh * 0.04;
        sizeFrac = 0.46;
        rotDegOffset = 14;
      } else if (i === 2) {
        // Left border gentle diagonal shaft
        ax = sw * 0.02;
        ay = sh * 0.56;
        sizeFrac = 0.44;
        rotDegOffset = -6;
      } else {
        // Bottom-right counter-glow (active on 大晴)
        ax = sw * 0.94;
        ay = sh * 0.82;
        sizeFrac = 0.42;
        rotDegOffset = 180;
      }
      const driftX = Math.sin(nowSec * (0.28 + i * 0.06) * motionMult + i * 1.9) * 14;
      const driftY = Math.cos(nowSec * (0.24 + i * 0.05) * motionMult + i * 1.3) * 10;
      const beamSize = Math.max(220, minDim * sizeFrac);
      sp.tint = sun.color;
      sp.position.set(ax + driftX, ay + driftY);
      sp.width = beamSize;
      sp.height = beamSize;
      sp.rotation = ((sun.angleDeg - 45 + rotDegOffset) * Math.PI) / 180;
      const shimmer = 0.84 + 0.16 * Math.sin(nowSec * (0.62 + i * 0.14) * motionMult + i * 1.4);
      sp.alpha = sun.alpha * fade * exp * shimmer * (isSimple ? 0.72 : 1.0);
    }

    // 5. High-speed streak precipitation (attenuated sharply inside vision circle)
    const strk = exp >= 0.35 ? profile.streaks : undefined;
    const activeStreaks = strk ? Math.min(MAX_STREAKS, Math.max(12, Math.round(strk.count * (isSimple ? 0.45 : 1)))) : 0;
    if (strk) {
      const rad = (strk.angleDeg * Math.PI) / 180;
      const vx = Math.cos(rad) * strk.speedPx * motionMult;
      const vy = Math.sin(rad) * strk.speedPx * motionMult;
      const rot = rad - Math.PI * 0.5;
      const pad = 64;
      const spanW = sw + pad * 2;
      const spanH = sh + pad * 2;
      for (let i = 0; i < MAX_STREAKS; i++) {
        const p = this.streaks[i];
        if (i >= activeStreaks) {
          p.sp.visible = false;
          continue;
        }
        p.nx = ((p.nx + (vx * p.depth * dt - dCamX * 0.35 * p.depth) / spanW) % 1 + 1) % 1;
        p.ny = ((p.ny + (vy * p.depth * dt - dCamY * 0.35 * p.depth) / spanH) % 1 + 1) % 1;
        const px = -pad + p.nx * spanW;
        const py = -pad + p.ny * spanH;
        const vis = computeVisionWeatherFactor(
          px, py, selfSx, selfSy, baseVisionPx, bonusVisionPx, hasSector, aimYaw, halfRad, strk.innerAlphaMult,
        );
        p.sp.visible = true;
        p.sp.tint = strk.color;
        p.sp.position.set(px, py);
        p.sp.rotation = rot;
        p.sp.width = strk.widthPx * (0.85 + p.depth * 0.3);
        p.sp.height = (strk.lenMin + (strk.lenMax - strk.lenMin) * p.lenFrac) * (0.8 + p.depth * 0.3);
        p.sp.alpha = strk.outerAlpha * p.alphaMul * fade * exp * vis;
      }
    } else {
      for (let i = 0; i < MAX_STREAKS; i++) {
        this.streaks[i].sp.visible = false;
      }
    }

    // 6. Soft drifting particles: snow / hail / dust / light orbs (attenuated inside vision)
    const dr = exp >= 0.35 ? profile.drifts : undefined;
    const activeDrifts = dr ? Math.min(MAX_DRIFTS, Math.max(10, Math.round(dr.count * (isSimple ? 0.45 : 1)))) : 0;
    if (dr) {
      if (dr.spriteKind !== this.lastDriftKind) {
        this.lastDriftKind = dr.spriteKind;
        const nextTex = dr.spriteKind === 'snow' ? this.snowTex : this.orbTex;
        for (let i = 0; i < MAX_DRIFTS; i++) {
          this.drifts[i].sp.texture = nextTex;
        }
      }
      const pad = 40;
      const spanW = sw + pad * 2;
      const spanH = sh + pad * 2;
      const blend = dr.additive ? 'add' : 'normal';
      for (let i = 0; i < MAX_DRIFTS; i++) {
        const p = this.drifts[i];
        if (i >= activeDrifts) {
          p.sp.visible = false;
          continue;
        }
        p.nx = ((p.nx + (dr.vx * p.speedMul * motionMult * dt - dCamX * 0.25) / spanW) % 1 + 1) % 1;
        p.ny = ((p.ny + (dr.vy * p.speedMul * motionMult * dt - dCamY * 0.25) / spanH) % 1 + 1) % 1;
        const sway = Math.sin(nowSec * dr.swayFreq * motionMult + p.phase) * dr.swayAmp;
        const px = -pad + p.nx * spanW + sway;
        const py = -pad + p.ny * spanH;
        const vis = computeVisionWeatherFactor(
          px, py, selfSx, selfSy, baseVisionPx, bonusVisionPx, hasSector, aimYaw, halfRad, dr.innerAlphaMult,
        );
        const sz = dr.sizeMin + (dr.sizeMax - dr.sizeMin) * p.sizeFrac;
        p.sp.visible = true;
        p.sp.blendMode = blend;
        p.sp.tint = p.alt && dr.altColor !== undefined ? dr.altColor : dr.color;
        p.sp.position.set(px, py);
        p.sp.width = sz;
        p.sp.height = sz;
        p.sp.rotation += (dr.spriteKind === 'snow' ? p.rotSpeed * motionMult * dt : 0);
        p.sp.alpha = dr.outerAlpha * fade * exp * vis * (0.78 + 0.22 * Math.sin(nowSec * 1.1 + p.phase));
      }
    } else {
      for (let i = 0; i < MAX_DRIFTS; i++) {
        this.drifts[i].sp.visible = false;
      }
    }

    // 7. Sparse tinted clouds tucked along all 4 viewport borders
    const cl = exp >= 0.05 ? profile.edgeClouds : undefined;
    const activeClouds = cl ? Math.min(MAX_CLOUDS, Math.max(4, Math.round(cl.count * (isSimple ? 0.6 : 1)))) : 0;
    for (let i = 0; i < MAX_CLOUDS; i++) {
      const c = this.edgeClouds[i];
      if (!cl || i >= activeClouds) {
        c.sp.visible = false;
        continue;
      }
      const isHoriz = c.edge === 0 || c.edge === 1;
      const edgeLen = isHoriz ? sw : sh;
      c.along = ((c.along + (cl.speedX * c.speedMul * motionMult * dt) / Math.max(240, edgeLen)) % 1 + 1) % 1;
      const baseW = Math.min(460, Math.max(240, edgeLen * 0.36)) * c.scaleMul;
      const baseH = baseW * 0.5;
      const inset = (isHoriz ? sh : sw) * cl.edgeInsetPct * c.insetMul;
      const posAlong = -baseW * 0.25 + c.along * (edgeLen + baseW * 0.5);
      c.sp.visible = true;
      c.sp.tint = cl.color;
      c.sp.width = baseW;
      c.sp.height = baseH;
      c.sp.alpha = cl.alpha * c.alphaMul * fade * exp;
      if (c.edge === 0) {
        c.sp.position.set(posAlong, inset - baseH * 0.34);
        c.sp.rotation = 0;
      } else if (c.edge === 1) {
        c.sp.position.set(posAlong, sh - inset + baseH * 0.34);
        c.sp.rotation = Math.PI;
      } else if (c.edge === 2) {
        c.sp.position.set(inset - baseH * 0.34, posAlong);
        c.sp.rotation = Math.PI * 0.5;
      } else {
        c.sp.position.set(sw - inset + baseH * 0.34, posAlong);
        c.sp.rotation = -Math.PI * 0.5;
      }
    }

    // 8. Peripheral storm lightning along 4 viewport borders (full quality + !reducedMotion + outdoor only)
    this.lightningGlowGfx.clear();
    const lt = !isSimple && exp >= 0.45 ? profile.lightning : undefined;
    if (!lt) {
      for (let i = 0; i < MAX_LIGHTNING; i++) {
        this.bolts[i].active = false;
        this.bolts[i].sp.visible = false;
      }
      return;
    }

    this.lightningTimer -= dt;
    if (this.lightningTimer <= 0) {
      this.lightningTimer = lt.minIntervalSec + this.rng() * (lt.maxIntervalSec - lt.minIntervalSec);
      const count = this.rng() < 0.22 ? 2 : 1;
      for (let k = 0; k < count; k++) {
        const b = this.bolts[k];
        b.active = true;
        b.elapsed = 0;
        b.duration = 0.20 + this.rng() * 0.08;
        b.edge = Math.floor(this.rng() * 4);
        b.along = 0.14 + this.rng() * 0.72;
        b.baseScale = 0.48 + this.rng() * 0.24;
      }
    }

    let maxGlow = 0;
    for (let i = 0; i < MAX_LIGHTNING; i++) {
      const b = this.bolts[i];
      if (!b.active) {
        b.sp.visible = false;
        continue;
      }
      b.elapsed += dt;
      if (b.elapsed >= b.duration) {
        b.active = false;
        b.sp.visible = false;
        continue;
      }
      const p = b.elapsed / b.duration;
      // Brief double-flicker envelope (photosensitive safe)
      let env: number;
      if (p < 0.22) env = 1.0 - p * 2.2;
      else if (p >= 0.36 && p < 0.65) env = (1.0 - (p - 0.36) / 0.29) * 0.9;
      else env = Math.max(0, (1.0 - p) * 0.22);

      const sz = Math.min(sw, sh) * b.baseScale * 0.56;
      b.sp.visible = env > 0.02;
      b.sp.tint = lt.color;
      b.sp.width = sz;
      b.sp.height = sz;
      b.sp.alpha = lt.boltAlpha * env * fade;
      if (b.edge === 0) {
        b.sp.position.set(sw * b.along, -12);
        b.sp.rotation = 0;
      } else if (b.edge === 1) {
        b.sp.position.set(sw * b.along, sh + 12);
        b.sp.rotation = Math.PI;
      } else if (b.edge === 2) {
        b.sp.position.set(-12, sh * b.along);
        b.sp.rotation = -Math.PI * 0.5;
      } else {
        b.sp.position.set(sw + 12, sh * b.along);
        b.sp.rotation = Math.PI * 0.5;
      }
      if (env > maxGlow) maxGlow = env;
    }

    if (maxGlow > 0.02) {
      const a = Math.min(0.14, lt.edgeGlowAlpha * maxGlow * fade);
      const t = Math.max(24, Math.min(64, Math.min(sw, sh) * 0.065));
      this.lightningGlowGfx
        .rect(0, 0, sw, t)
        .rect(0, sh - t, sw, t)
        .rect(0, t, t, Math.max(0, sh - t * 2))
        .rect(sw - t, t, t, Math.max(0, sh - t * 2))
        .fill({ color: lt.color, alpha: a });
    }
  }
}
