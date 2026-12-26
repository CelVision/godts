export interface ShakeOffset {
  x: number;
  y: number;
}

/**
 * Pure presentation-layer hit feedback state:
 * - Per-actor hit flash alpha
 * - Damped micro screen-shake offset
 * - Visual-only micro hitstop flag (never blocks movement prediction or network ticks)
 */
export class HitFeedbackController {
  private readonly flashEndMs = new Map<number, number>();
  private readonly flashDurMs = new Map<number, number>();
  private shakeIntensityPx = 0;
  private shakeStartMs = 0;
  private shakeEndMs = 0;
  private hitstopEndMs = 0;
  private reducedMotion = false;

  setReducedMotion(reduced: boolean): void {
    this.reducedMotion = Boolean(reduced);
    if (this.reducedMotion) {
      this.shakeIntensityPx = 0;
      this.shakeEndMs = 0;
      this.hitstopEndMs = 0;
    }
  }

  triggerActorFlash(actorId: number, durSec = 0.08, nowMs = nowTime()): void {
    if (durSec <= 0) return;
    const durMs = durSec * 1000;
    this.flashDurMs.set(actorId, durMs);
    this.flashEndMs.set(actorId, nowMs + durMs);
  }

  getActorFlashAlpha(actorId: number, nowMs = nowTime()): number {
    const end = this.flashEndMs.get(actorId);
    if (end === undefined) return 0;
    const rem = end - nowMs;
    if (rem <= 0) {
      this.flashEndMs.delete(actorId);
      this.flashDurMs.delete(actorId);
      return 0;
    }
    const dur = this.flashDurMs.get(actorId) || 80;
    return Math.min(1, Math.max(0, rem / dur));
  }

  triggerShake(intensityPx: number, durSec = 0.12, nowMs = nowTime()): void {
    if (this.reducedMotion || intensityPx <= 0 || durSec <= 0) return;
    const clampedPx = Math.min(8, Math.max(0.5, intensityPx));
    const currentRem = Math.max(0, this.shakeEndMs - nowMs);
    if (currentRem > 0 && this.shakeIntensityPx > clampedPx) return;
    this.shakeIntensityPx = clampedPx;
    this.shakeStartMs = nowMs;
    this.shakeEndMs = nowMs + durSec * 1000;
  }

  getShakeOffset(nowMs = nowTime()): ShakeOffset {
    if (this.reducedMotion || nowMs >= this.shakeEndMs || this.shakeIntensityPx <= 0) {
      return { x: 0, y: 0 };
    }
    const total = Math.max(1, this.shakeEndMs - this.shakeStartMs);
    const t = Math.min(1, Math.max(0, (nowMs - this.shakeStartMs) / total));
    const decay = (1 - t) * (1 - t);
    const amp = this.shakeIntensityPx * decay;
    const phase = nowMs * 0.095;
    return {
      x: Math.sin(phase * 1.7) * amp,
      y: Math.cos(phase * 2.3) * amp,
    };
  }

  triggerVisualHitstop(durSec = 0.04, nowMs = nowTime()): void {
    if (this.reducedMotion || durSec <= 0) return;
    const end = nowMs + Math.min(80, durSec * 1000);
    if (end > this.hitstopEndMs) {
      this.hitstopEndMs = end;
    }
  }

  isVisualFrozen(nowMs = nowTime()): boolean {
    if (this.reducedMotion) return false;
    return nowMs < this.hitstopEndMs;
  }

  clear(): void {
    this.flashEndMs.clear();
    this.flashDurMs.clear();
    this.shakeIntensityPx = 0;
    this.shakeStartMs = 0;
    this.shakeEndMs = 0;
    this.hitstopEndMs = 0;
  }
}

function nowTime(): number {
  return typeof performance !== 'undefined' ? performance.now() : Date.now();
}
