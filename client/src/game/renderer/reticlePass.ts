import { Container, Graphics, Sprite, Texture } from 'pixi.js';
import type { SpriteRegistry } from '../assets';
import type { ActorView } from '../types';
import { drawArcProgress, drawDashedCircle } from './primitives';

const SCOPE_LENS_RIM = 0.8437;

/**
 * Debug telemetry rings + weapon-specific tactical cursor reticle + WJ scope lens bezel.
 */
export class ReticlePass {
  private cursorPxX = -999;
  private cursorPxY = -999;
  private cursorHasPos = false;
  private cursorReticleVisible = false;
  private cursorReticleSprite: Sprite | null = null;
  private scopeLensSprite: Sprite | null = null;
  private reticleSpreadPx = 0;
  private reticleSpreadInit = false;
  private reticleLastWepKey = '';

  constructor(
    private readonly ringGfx: Graphics,
    private readonly reticleGfx: Graphics,
    private readonly reticleLayer: Container,
  ) {}

  setCursorLocal(px: number, py: number): void {
    this.cursorPxX = px;
    this.cursorPxY = py;
    this.cursorHasPos = true;
  }

  getCursorState(): { hasPos: boolean; px: number; py: number } {
    return { hasPos: this.cursorHasPos, px: this.cursorPxX, py: this.cursorPxY };
  }

  setVisible(visible: boolean): void {
    this.cursorReticleVisible = visible;
    if (!visible && this.cursorReticleSprite) {
      this.cursorReticleSprite.visible = false;
    }
  }

  renderDebugRings(
    self: ActorView,
    sxSelf: number,
    sySelf: number,
    smoothVisionM: number,
    ppm: number,
    showDebugRings: boolean,
  ): void {
    this.ringGfx.clear();
    if (!showDebugRings) return;
    drawDashedCircle(this.ringGfx, sxSelf, sySelf, smoothVisionM * ppm, 36, 0.42, { color: 0x7dd3fc, width: 1.0, alpha: 0.24 });
    drawDashedCircle(this.ringGfx, sxSelf, sySelf, self.itemSenseM * ppm, 24, 0.36, { color: 0x98fb98, width: 1.0, alpha: 0.2 });
    if (self.detectRadiusM > 0) {
      drawDashedCircle(this.ringGfx, sxSelf, sySelf, self.detectRadiusM * ppm, 20, 0.48, {
        color: self.stealth ? 0xa3e635 : 0xe5c17b,
        width: 1.1,
        alpha: self.stealth ? 0.44 : 0.22,
      });
    }
    const trapR = self.trapDetectRadiusM ?? 1.3;
    drawDashedCircle(this.ringGfx, sxSelf, sySelf, trapR * ppm, 12, 0.45, {
      color: trapR >= 2.5 ? 0xfb923c : 0xf87171,
      width: trapR >= 2.5 ? 1.2 : 1.0,
      alpha: trapR >= 2.5 ? 0.38 : 0.24,
    });
  }

  renderReticle(self: ActorView, reg: SpriteRegistry, dtSec: number, nowSec: number, ppm: number): void {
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

    const scopeR = (self.scopeFogRadiusM ?? 0) > 0.1 ? (self.scopeFogRadiusM ?? 1.0) * ppm : 0;
    if (scopeR > 4) {
      if (reg.aimScopeLens) {
        if (!this.scopeLensSprite) {
          this.scopeLensSprite = new Sprite(reg.aimScopeLens);
          this.scopeLensSprite.anchor.set(0.5);
          this.scopeLensSprite.blendMode = 'add';
          this.reticleLayer.addChild(this.scopeLensSprite);
        } else if (this.scopeLensSprite.texture !== reg.aimScopeLens) {
          this.scopeLensSprite.texture = reg.aimScopeLens;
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
      if (!this.showCursorSprite(reg.reticles.wg, cx, cy, outerR * 2.55, 0, locked ? 0xfef9c3 : 0xffffff, 0.92)) {
        this.reticleGfx.circle(cx, cy, outerR).stroke({ color: 0xe5c17b, width: 1.1, alpha: 0.4 });
      }

      const spreadCol = locked ? 0x98fb98 : 0xf87171;
      if (spreadR > 5.5) {
        for (let k = 0; k < 4; k++) {
          const a0 = k * (Math.PI * 0.5) + 0.28;
          const a1 = (k + 1) * (Math.PI * 0.5) - 0.28;
          this.reticleGfx.moveTo(cx + Math.cos(a0) * spreadR, cy + Math.sin(a0) * spreadR).arc(cx, cy, spreadR, a0, a1);
        }
        this.reticleGfx.stroke({ color: spreadCol, width: locked ? 1.8 : 1.5, alpha: locked ? 0.92 : 0.82 });
      }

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
      const rot = aiming ? Math.PI * 0.25 + Math.sin(nowSec * 6) * 0.04 : 0;
      if (!this.showCursorSprite(reg.reticles.wc, cx, cy, aiming ? 34 : 38, rot, aiming ? 0xfef08a : 0xffffff, aiming ? 0.96 : 0.88)) {
        this.reticleGfx.circle(cx, cy, 5).stroke({ color: 0xfde68a, width: 1.3, alpha: 0.85 });
      }
    } else if (wk === 'WD') {
      const hasArmed = (self.armedMines ?? 0) > 0;
      const rot = hasArmed ? Math.sin(nowSec * 2.4) * 0.08 : 0;
      if (!this.showCursorSprite(reg.reticles.wd, cx, cy, 36, rot, hasArmed ? 0xfef08a : 0xffffff, 0.9)) {
        this.reticleGfx.circle(cx, cy, 5).stroke({ color: 0xfb923c, width: 1.3, alpha: 0.85 });
      }
    } else if (wk === 'WF') {
      if (!this.showCursorSprite(reg.reticles.wf, cx, cy, 38, nowSec * 0.42, 0xffffff, 0.9)) {
        this.reticleGfx.circle(cx, cy, 5).stroke({ color: 0x67e8f9, width: 1.3, alpha: 0.85 });
      }
    } else {
      const charging = Boolean(self.attackCharging);
      const full = (self.attackChargePct ?? 0) >= 0.999;
      const size = charging ? (full ? 42 : 38) : 36;
      const tint = full ? 0xfef08a : charging ? 0xfbbf24 : 0xffffff;
      if (!this.showCursorSprite(reg.reticles.melee, cx, cy, size, self.aimYaw, tint, charging ? 0.96 : 0.88)) {
        this.reticleGfx.circle(cx, cy, 4).stroke({ color: 0x98fb98, width: 1.4, alpha: 0.85 });
      }
    }
  }

  private showCursorSprite(
    tex: Texture | undefined,
    cx: number,
    cy: number,
    sizePx: number,
    rotation = 0,
    tint = 0xffffff,
    alpha = 0.94,
  ): boolean {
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
  }

  destroy(): void {
    this.cursorReticleSprite = null;
    this.scopeLensSprite = null;
  }
}
