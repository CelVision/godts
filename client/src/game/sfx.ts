import { loadSoundEffect } from './api';

export type SfxCue =
  | 'slash_light'
  | 'slash_heavy'
  | 'hit_light'
  | 'hit_heavy'
  | 'hit_crit'
  | 'bow_draw'
  | 'bow_release'
  | 'gun_semi'
  | 'gun_shotgun'
  | 'gun_heavy'
  | 'gun_silenced'
  | 'reload'
  | 'deflect'
  | 'barrier_overheat'
  | 'mine_plant'
  | 'explosion'
  | 'wf_cast'
  | 'dash_roll'
  | 'door_toggle'
  | 'chest_open'
  | 'loot_pickup'
  | 'craft_ok'
  | 'enhance_ok'
  | 'enhance_fail'
  | 'teleport'
  | 'achievement';

export interface SfxPlayOptions {
  distM?: number;
  gainScale?: number;
  pitchJitter?: number;
}

interface CueProfile {
  wave: OscillatorType;
  freqStart: number;
  freqEnd: number;
  durSec: number;
  gain: number;
  noiseMix?: number;
  noiseCutoff?: number;
}

const CUE_PROFILES: Record<SfxCue, CueProfile> = {
  slash_light: { wave: 'triangle', freqStart: 540, freqEnd: 170, durSec: 0.08, gain: 0.35, noiseMix: 0.45, noiseCutoff: 1900 },
  slash_heavy: { wave: 'sawtooth', freqStart: 320, freqEnd: 95, durSec: 0.14, gain: 0.45, noiseMix: 0.55, noiseCutoff: 1100 },
  hit_light: { wave: 'square', freqStart: 240, freqEnd: 85, durSec: 0.06, gain: 0.32 },
  hit_heavy: { wave: 'sawtooth', freqStart: 190, freqEnd: 52, durSec: 0.11, gain: 0.48, noiseMix: 0.25, noiseCutoff: 700 },
  hit_crit: { wave: 'triangle', freqStart: 920, freqEnd: 260, durSec: 0.14, gain: 0.55, noiseMix: 0.2, noiseCutoff: 2400 },
  bow_draw: { wave: 'triangle', freqStart: 180, freqEnd: 310, durSec: 0.12, gain: 0.22 },
  bow_release: { wave: 'triangle', freqStart: 620, freqEnd: 165, durSec: 0.10, gain: 0.36, noiseMix: 0.35, noiseCutoff: 2200 },
  gun_semi: { wave: 'square', freqStart: 360, freqEnd: 105, durSec: 0.08, gain: 0.42, noiseMix: 0.4, noiseCutoff: 1600 },
  gun_shotgun: { wave: 'sawtooth', freqStart: 210, freqEnd: 58, durSec: 0.15, gain: 0.55, noiseMix: 0.75, noiseCutoff: 1200 },
  gun_heavy: { wave: 'sawtooth', freqStart: 150, freqEnd: 40, durSec: 0.20, gain: 0.62, noiseMix: 0.65, noiseCutoff: 850 },
  gun_silenced: { wave: 'sine', freqStart: 420, freqEnd: 140, durSec: 0.055, gain: 0.22, noiseMix: 0.5, noiseCutoff: 1100 },
  reload: { wave: 'triangle', freqStart: 480, freqEnd: 640, durSec: 0.09, gain: 0.26 },
  deflect: { wave: 'triangle', freqStart: 1120, freqEnd: 1780, durSec: 0.10, gain: 0.5 },
  barrier_overheat: { wave: 'sawtooth', freqStart: 780, freqEnd: 140, durSec: 0.24, gain: 0.48, noiseMix: 0.35, noiseCutoff: 1800 },
  mine_plant: { wave: 'sine', freqStart: 680, freqEnd: 520, durSec: 0.08, gain: 0.28 },
  explosion: { wave: 'sawtooth', freqStart: 130, freqEnd: 34, durSec: 0.28, gain: 0.68, noiseMix: 0.95, noiseCutoff: 540 },
  wf_cast: { wave: 'sine', freqStart: 620, freqEnd: 980, durSec: 0.16, gain: 0.34 },
  dash_roll: { wave: 'sine', freqStart: 220, freqEnd: 95, durSec: 0.11, gain: 0.25, noiseMix: 0.5, noiseCutoff: 900 },
  door_toggle: { wave: 'square', freqStart: 190, freqEnd: 135, durSec: 0.10, gain: 0.24 },
  chest_open: { wave: 'triangle', freqStart: 390, freqEnd: 620, durSec: 0.12, gain: 0.30 },
  loot_pickup: { wave: 'sine', freqStart: 580, freqEnd: 880, durSec: 0.07, gain: 0.24 },
  craft_ok: { wave: 'triangle', freqStart: 520, freqEnd: 780, durSec: 0.16, gain: 0.34 },
  enhance_ok: { wave: 'triangle', freqStart: 660, freqEnd: 1120, durSec: 0.18, gain: 0.36 },
  enhance_fail: { wave: 'sawtooth', freqStart: 280, freqEnd: 110, durSec: 0.20, gain: 0.36 },
  teleport: { wave: 'sine', freqStart: 300, freqEnd: 1080, durSec: 0.26, gain: 0.38 },
  achievement: { wave: 'triangle', freqStart: 587, freqEnd: 1175, durSec: 0.28, gain: 0.44 },
};

const MIN_REPLAY_GAP_MS = 40;

/**
 * Zero-asset multi-layer WebAudio SFX engine with optional AudioBuffer URL overrides,
 * distance attenuation, pitch jitter, and per-cue rate limiting.
 */
export class SfxEngine {
  private ctx: AudioContext | null = null;
  private noiseBuf: AudioBuffer | null = null;
  private volumePct = 65;
  private muted = false;
  private readonly lastPlayedAt = new Map<SfxCue, number>();
  private readonly overrideUrls = new Map<SfxCue, string>();
  private readonly overrideBuffers = new Map<SfxCue, AudioBuffer | 'loading' | null>();

  setVolume(pct: number): void {
    this.volumePct = Math.max(0, Math.min(100, Number.isFinite(pct) ? pct : 65));
  }

  setMuted(muted: boolean): void {
    this.muted = Boolean(muted);
  }

  registerOverrideUrl(cue: SfxCue, url: string): void {
    this.overrideUrls.set(cue, url);
    this.overrideBuffers.delete(cue);
  }

  private ensureContext(): AudioContext | null {
    if (typeof window === 'undefined' || this.muted || this.volumePct <= 0) return null;
    const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return null;
    if (!this.ctx) this.ctx = new AC();
    if (this.ctx.state === 'suspended') {
      void this.ctx.resume();
    }
    return this.ctx;
  }

  private getNoiseBuffer(ctx: AudioContext): AudioBuffer {
    if (this.noiseBuf) return this.noiseBuf;
    const len = Math.floor(ctx.sampleRate * 0.35);
    const buf = ctx.createBuffer(1, len, ctx.sampleRate);
    const ch = buf.getChannelData(0);
    for (let i = 0; i < len; i++) {
      ch[i] = Math.random() * 2 - 1;
    }
    this.noiseBuf = buf;
    return buf;
  }

  private maybeLoadOverride(ctx: AudioContext, cue: SfxCue): AudioBuffer | null {
    const url = this.overrideUrls.get(cue);
    if (!url) return null;
    const cached = this.overrideBuffers.get(cue);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.overrideBuffers.set(cue, 'loading');
      void loadSoundEffect(url)
        .then((arr) => ctx.decodeAudioData(arr))
        .then((buf) => this.overrideBuffers.set(cue, buf))
        .catch(() => this.overrideBuffers.set(cue, null));
    }
    return null;
  }

  play(cue: SfxCue, opts: SfxPlayOptions = {}): boolean {
    const ctx = this.ensureContext();
    if (!ctx) return false;

    const nowMs = typeof performance !== 'undefined' ? performance.now() : Date.now();
    const prevMs = this.lastPlayedAt.get(cue) ?? -9999;
    if (nowMs - prevMs < MIN_REPLAY_GAP_MS) return false;
    this.lastPlayedAt.set(cue, nowMs);

    const distM = Math.max(0, opts.distM ?? 0);
    const atten = Math.max(0.16, 1 - Math.min(22, distM) / 26);
    const scale = Math.max(0.05, Math.min(2.0, opts.gainScale ?? 1.0));
    const jitterSpan = opts.pitchJitter ?? 0.04;
    const pitchMul = 1 + (Math.random() * 2 - 1) * jitterSpan;
    const baseGain = Math.max(0.015, Math.min(0.65, (this.volumePct / 100) * 0.5 * atten * scale));

    try {
      const override = this.maybeLoadOverride(ctx, cue);
      if (override) {
        const src = ctx.createBufferSource();
        src.buffer = override;
        src.playbackRate.value = pitchMul;
        const g = ctx.createGain();
        g.gain.value = baseGain;
        src.connect(g).connect(ctx.destination);
        src.start(ctx.currentTime);
        return true;
      }

      const prof = CUE_PROFILES[cue];
      const now = ctx.currentTime;
      const dur = prof.durSec;
      const finalGain = baseGain * prof.gain;

      const osc = ctx.createOscillator();
      const oscGain = ctx.createGain();
      osc.type = prof.wave;
      osc.frequency.setValueAtTime(Math.max(20, prof.freqStart * pitchMul), now);
      osc.frequency.exponentialRampToValueAtTime(Math.max(20, prof.freqEnd * pitchMul), now + dur);
      oscGain.gain.setValueAtTime(finalGain, now);
      oscGain.gain.exponentialRampToValueAtTime(0.001, now + dur);
      osc.connect(oscGain).connect(ctx.destination);
      osc.start(now);
      osc.stop(now + dur + 0.015);

      if (prof.noiseMix && prof.noiseMix > 0) {
        const nSrc = ctx.createBufferSource();
        nSrc.buffer = this.getNoiseBuffer(ctx);
        const filt = ctx.createBiquadFilter();
        filt.type = 'lowpass';
        const cutoff = prof.noiseCutoff ?? 1200;
        filt.frequency.setValueAtTime(cutoff * pitchMul, now);
        filt.frequency.exponentialRampToValueAtTime(Math.max(90, cutoff * 0.25), now + dur);
        const nGain = ctx.createGain();
        nGain.gain.setValueAtTime(finalGain * prof.noiseMix, now);
        nGain.gain.exponentialRampToValueAtTime(0.001, now + dur);
        nSrc.connect(filt).connect(nGain).connect(ctx.destination);
        nSrc.start(now);
        nSrc.stop(now + dur + 0.015);
      }
      return true;
    } catch {
      return false;
    }
  }
}

export const sfxEngine = new SfxEngine();
