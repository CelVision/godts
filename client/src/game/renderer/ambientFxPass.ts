import { Assets, Container, Graphics, Sprite, type Texture } from 'pixi.js';
import type { WorldSnapshot } from '../types';
import { MAP_SIZE, wrapDelta } from './math';

interface StarSeed {
  x: number;
  y: number;
  r: number;
  speedX: number;
  speedY: number;
  phase: number;
  twinklePeriod: number;
  color: number;
}

const STAR_COUNT = 52;
// Aligned to exact m17_tokiwadai.json placement of landmark_m17_wind_turbine_base.png.
const M17_TURBINE_X = 66.09;
const M17_TURBINE_Y = 64.86;

function buildStarSeeds(): StarSeed[] {
  const palette = [0xe0f2fe, 0xc7d2fe, 0xfef3c7, 0xddd6fe];
  const out: StarSeed[] = [];
  for (let i = 0; i < STAR_COUNT; i++) {
    const h = Math.sin(i * 127.1 + 311.7) * 43758.5453;
    const f1 = h - Math.floor(h);
    const h2 = Math.sin(i * 269.5 + 183.3) * 43758.5453;
    const f2 = h2 - Math.floor(h2);
    const h3 = Math.sin(i * 419.2 + 73.1) * 43758.5453;
    const f3 = h3 - Math.floor(h3);
    // Ultra-slow starlight motion & twinkle (10x slower per user art direction: ~24-38s twinkle cycles).
    out.push({
      x: f1 * MAP_SIZE,
      y: f2 * MAP_SIZE,
      r: 0.9 + f3 * 1.9,
      speedX: (f3 - 0.5) * 0.085,
      speedY: (f1 - 0.5) * 0.055,
      phase: f2 * Math.PI * 2,
      twinklePeriod: 22 + f3 * 18,
      color: palette[i % palette.length],
    });
  }
  return out;
}

/**
 * Authored ambient ground/prop effects for special showcase maps:
 * - m24_eternal_world: ultra-slow celestial starlight shimmer & drift across the mirror floor.
 * - m28_fargo_base: slow pulsing underground energy conduit traces (SE branch unlocks at Stage 1+).
 * - m17_tokiwadai: continuously spinning wind turbine rotor centered on its tower base.
 */
export class AmbientFxPass {
  public readonly root = new Container();
  private readonly gfx = new Graphics();
  private readonly stars = buildStarSeeds();
  private readonly texCache = new Map<string, Texture | 'loading' | null>();
  private turbineBase: Sprite | null = null;
  private turbineRotor: Sprite | null = null;

  constructor() {
    this.root.addChild(this.gfx);
  }

  private getTexture(path: string): Texture | null {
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

  private hideTurbine(): void {
    if (this.turbineBase) this.turbineBase.visible = false;
    if (this.turbineRotor) this.turbineRotor.visible = false;
  }

  render(
    snap: WorldSnapshot,
    camX: number,
    camY: number,
    ppm: number,
    viewW: number,
    viewH: number,
    nowSec: number,
    hasExactTurbineBase = false,
  ): void {
    this.gfx.clear();
    const tid = snap.templateId ?? '';

    if (tid !== 'm17_tokiwadai') {
      this.hideTurbine();
    }

    if (tid === 'm24_eternal_world') {
      for (let i = 0; i < this.stars.length; i++) {
        const s = this.stars[i];
        const wx = ((s.x + nowSec * s.speedX) % MAP_SIZE + MAP_SIZE) % MAP_SIZE;
        const wy = ((s.y + nowSec * s.speedY) % MAP_SIZE + MAP_SIZE) % MAP_SIZE;
        const sx = viewW * 0.5 + wrapDelta(wx - camX, MAP_SIZE) * ppm;
        const sy = viewH * 0.5 + wrapDelta(wy - camY, MAP_SIZE) * ppm;
        if (sx < -24 || sx > viewW + 24 || sy < -24 || sy > viewH + 24) continue;
        const tw = 0.25 + 0.75 * (0.5 + 0.5 * Math.sin((nowSec * Math.PI * 2) / s.twinklePeriod + s.phase));
        this.gfx.circle(sx, sy, s.r * (0.9 + tw * 0.6)).fill({ color: s.color, alpha: 0.16 * tw });
        this.gfx.circle(sx, sy, s.r * 0.52).fill({ color: 0xffffff, alpha: 0.58 * tw });
      }
      return;
    }

    if (tid === 'm28_fargo_base') {
      // Slow ~24s subterranean energy conduit pulse; SE branch flips from dormant amber -> active cyan at 1禁+.
      const pulse = 0.5 + 0.5 * Math.sin((nowSec * Math.PI * 2) / 24.0);
      const baseAlpha = 0.14 + 0.24 * pulse;
      const seActive = (snap.restrictStage ?? 0) >= 1;
      const conduits: Array<[number, number, number, number, number]> = [
        [45, 2, 45, 88, 0x38bdf8], // N-S trunk
        [2, 45, 88, 45, 0x38bdf8], // W-E trunk
        [45, 45, 18, 18, 0xf59e0b], // NW branch
        [45, 45, 72, 18, 0xf59e0b], // NE branch
        [45, 45, 18, 72, 0xf59e0b], // SW branch
        [45, 45, 74, 74, seActive ? 0x22d3ee : 0xf59e0b], // SE branch linked to Stage 1+
      ];
      for (let i = 0; i < conduits.length; i++) {
        const [x1, y1, x2, y2, color] = conduits[i];
        const sx1 = viewW * 0.5 + wrapDelta(x1 - camX, MAP_SIZE) * ppm;
        const sy1 = viewH * 0.5 + wrapDelta(y1 - camY, MAP_SIZE) * ppm;
        const sx2 = sx1 + (x2 - x1) * ppm;
        const sy2 = sy1 + (y2 - y1) * ppm;
        this.gfx.moveTo(sx1, sy1).lineTo(sx2, sy2).stroke({ color, width: Math.max(2, ppm * 0.18), alpha: baseAlpha * 0.5 });
        this.gfx.moveTo(sx1, sy1).lineTo(sx2, sy2).stroke({ color, width: Math.max(1, ppm * 0.06), alpha: baseAlpha });
      }
      return;
    }

    if (tid === 'm17_tokiwadai') {
      const bTex = this.getTexture('/assets/props/landmark_m17_wind_turbine_base.png');
      const rTex = this.getTexture('/assets/props/prop_m17_wind_turbine_rotor.png');
      if (!bTex || !rTex) return;
      if (!this.turbineBase) {
        this.turbineBase = new Sprite(bTex);
        this.turbineBase.anchor.set(0.5);
        this.root.addChild(this.turbineBase);
      }
      if (!this.turbineRotor) {
        this.turbineRotor = new Sprite(rTex);
        this.turbineRotor.anchor.set(0.5);
        this.root.addChild(this.turbineRotor);
      }
      const sx = viewW * 0.5 + wrapDelta(M17_TURBINE_X - camX, MAP_SIZE) * ppm;
      const sy = viewH * 0.5 + wrapDelta(M17_TURBINE_Y - camY, MAP_SIZE) * ppm;
      this.turbineBase.visible = !hasExactTurbineBase;
      this.turbineRotor.visible = true;
      this.turbineBase.position.set(sx, sy);
      this.turbineBase.width = 11.25 * ppm;
      this.turbineBase.height = 11.25 * ppm;
      this.turbineRotor.position.set(sx, sy);
      this.turbineRotor.width = 17.4 * ppm;
      this.turbineRotor.height = 17.4 * ppm;
      this.turbineRotor.rotation = nowSec * 0.85;
    }
  }

  destroy(): void {
    this.gfx.destroy();
    this.turbineBase?.destroy();
    this.turbineRotor?.destroy();
    this.root.destroy({ children: true });
  }
}
