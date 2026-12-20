import { Container, Graphics, Sprite } from 'pixi.js';
import type { SpriteRegistry } from '../assets';
import { easeOutCubic } from './math';
import { SpritePool, type PoolStats } from './objectPool';
import { resolvePrefabTexture, type PrefabRegistry } from './prefabRegistry';

export type ScreenFxKind = 'flash' | 'vignette' | 'blind' | 'meme_popup' | 'scanline_glitch';

export interface ScreenFxEvent {
  kind: ScreenFxKind;
  prefabId?: string;
  textureKey?: string;
  durationMs?: number;
  color?: number;
  alpha?: number;
  scale?: number;
}

interface ActiveScreenFx {
  kind: ScreenFxKind;
  elapsedMs: number;
  durationMs: number;
  color: number;
  alpha: number;
  scale: number;
  sprite: Sprite | null;
}

const MAX_ACTIVE_SCREEN_FX = 6;

/**
 * Screen-space interference overlay pass mounted strictly AFTER `weatherPass.root`
 * and BEFORE `itemSenseLayer` / `ringGfx` / `reticleLayer`.
 * Ready for meme popups ("我太酷啦"), Boss vision restriction vignettes, flashes,
 * and scanline glitches while respecting `prefers-reduced-motion`.
 */
export class ScreenFxPass {
  private readonly gfx = new Graphics();
  private readonly spritePool: SpritePool;
  private readonly active: ActiveScreenFx[] = [];

  constructor(
    private readonly layer: Container,
    private readonly prefabs: PrefabRegistry,
  ) {
    this.gfx.label = 'layer:screenFxGfx';
    this.layer.addChild(this.gfx);
    this.spritePool = new SpritePool(this.layer, 8);
  }

  getPoolStats(): PoolStats {
    return this.spritePool.getStats();
  }

  getActiveCount(): number {
    return this.active.length;
  }

  push(ev: ScreenFxEvent, reg: SpriteRegistry, reducedMotion: boolean): void {
    const def = ev.prefabId ? this.prefabs.get(ev.prefabId) : undefined;
    const part = def?.parts[0];
    const durationMs = Math.max(120, Math.min(5000, ev.durationMs ?? def?.durationMs ?? 600));
    const baseAlpha = ev.alpha ?? part?.alpha ?? (ev.kind === 'flash' ? 0.36 : 0.72);
    const alpha = reducedMotion && ev.kind === 'flash' ? Math.min(0.16, baseAlpha * 0.4) : Math.max(0.05, Math.min(0.95, baseAlpha));
    const color = ev.color ?? part?.tint ?? (ev.kind === 'vignette' ? 0x05060a : 0xffffff);
    const texKey = ev.textureKey ?? part?.textureKey;
    const tex = texKey ? resolvePrefabTexture(reg, texKey) : null;

    while (this.active.length >= MAX_ACTIVE_SCREEN_FX) {
      const dropped = this.active.shift();
      if (dropped?.sprite) this.spritePool.release(dropped.sprite);
    }

    let sprite: Sprite | null = null;
    if (tex && (ev.kind === 'meme_popup' || ev.kind === 'vignette')) {
      sprite = this.spritePool.acquire(tex);
      sprite.anchor.set(0.5);
      sprite.blendMode = part?.blendMode ?? 'normal';
      sprite.tint = color;
    }

    this.active.push({
      kind: ev.kind,
      elapsedMs: 0,
      durationMs,
      color,
      alpha,
      scale: ev.scale ?? part?.scale ?? 1,
      sprite,
    });
  }

  render(dtSec: number, viewW: number, viewH: number, nowSec: number, reducedMotion: boolean): void {
    this.gfx.clear();
    if (this.active.length === 0) return;

    const dtMs = Math.min(60, Math.max(1, dtSec * 1000));
    let writeLen = this.active.length;
    let i = 0;

    while (i < writeLen) {
      const fx = this.active[i];
      fx.elapsedMs += dtMs;
      if (fx.elapsedMs >= fx.durationMs) {
        if (fx.sprite) this.spritePool.release(fx.sprite);
        writeLen--;
        if (i < writeLen) this.active[i] = this.active[writeLen];
        continue;
      }

      const p = fx.elapsedMs / fx.durationMs;
      const fadeIn = Math.min(1, p / 0.14);
      const fadeOut = p > 0.65 ? Math.max(0, 1 - (p - 0.65) / 0.35) : 1;
      const env = fadeIn * fadeOut;

      if (fx.kind === 'flash') {
        const a = fx.alpha * (1 - easeOutCubic(p));
        this.gfx.rect(0, 0, viewW, viewH).fill({ color: fx.color, alpha: a });
      } else if (fx.kind === 'blind') {
        const a = fx.alpha * (p < 0.12 ? p / 0.12 : 1 - easeOutCubic((p - 0.12) / 0.88));
        this.gfx.rect(0, 0, viewW, viewH).fill({ color: fx.color, alpha: a });
      } else if (fx.kind === 'vignette') {
        const band = Math.max(48, Math.min(viewW, viewH) * 0.18);
        const a = fx.alpha * env;
        this.gfx
          .rect(0, 0, viewW, band).fill({ color: fx.color, alpha: a * 0.72 })
          .rect(0, viewH - band, viewW, band).fill({ color: fx.color, alpha: a * 0.72 })
          .rect(0, band, band, Math.max(0, viewH - band * 2)).fill({ color: fx.color, alpha: a * 0.62 })
          .rect(viewW - band, band, band, Math.max(0, viewH - band * 2)).fill({ color: fx.color, alpha: a * 0.62 });
        if (fx.sprite) {
          fx.sprite.visible = true;
          fx.sprite.position.set(viewW * 0.5, viewH * 0.5);
          fx.sprite.width = viewW * 1.15;
          fx.sprite.height = viewH * 1.15;
          fx.sprite.alpha = a * 0.45;
        }
      } else if (fx.kind === 'meme_popup' && fx.sprite) {
        const pop = reducedMotion ? 1 : 0.78 + easeOutCubic(Math.min(1, p / 0.18)) * 0.22;
        const size = Math.min(viewW, viewH) * 0.34 * fx.scale * pop;
        fx.sprite.visible = true;
        fx.sprite.position.set(viewW * 0.5, viewH * 0.46);
        fx.sprite.width = size;
        fx.sprite.height = size;
        fx.sprite.rotation = reducedMotion ? 0 : Math.sin(nowSec * 14) * 0.04 * env;
        fx.sprite.alpha = fx.alpha * env;
      } else if (fx.kind === 'scanline_glitch' && !reducedMotion) {
        const barCount = 5;
        for (let b = 0; b < barCount; b++) {
          const seed = Math.sin(nowSec * 37 + b * 9.13) * 0.5 + 0.5;
          const by = seed * viewH;
          const bh = 3 + (b % 3) * 4;
          this.gfx.rect(0, by, viewW, bh).fill({ color: fx.color, alpha: fx.alpha * env * 0.42 });
        }
      }
      i++;
    }

    this.active.length = writeLen;
  }

  clear(): void {
    for (let i = 0; i < this.active.length; i++) {
      const sp = this.active[i].sprite;
      if (sp) this.spritePool.release(sp);
    }
    this.active.length = 0;
    this.gfx.clear();
  }

  destroy(): void {
    this.clear();
    this.spritePool.clear();
  }
}
