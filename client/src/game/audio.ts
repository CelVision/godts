import { reactive } from 'vue';
import type { AudioCatalog, AudioTrack } from './types';
import type { WeatherQualityMode } from './weatherSettings';

export interface PlaylistTrack extends AudioTrack {
  id: number;
}

export type SoundChannel = 'master' | 'fx' | 'amb' | 'bgm';
type SubChannel = Exclude<SoundChannel, 'master'>;
const mixKeys = { fx: 'dts2d_fx_level', amb: 'dts2d_amb_level', bgm: 'dts2d_bgm_level' };

export interface AudioStateView {
  levels: Record<SubChannel, number>;
  ready: boolean;
  playing: boolean;
  pausedByUser: boolean;
  autoplayBlocked: boolean;
  loadError: boolean;
  volumePct: number;
  muted: boolean;
  autoEvent: boolean;
  weatherAmbience: boolean;
  currentTrackName: string;
  currentTrackIndex: number;
  playlistLength: number;
  activeBooks: string[];
  bookReason: string;
}

const KEY_VOL = 'dts2d_bgm_volume';
const KEY_MUTED = 'dts2d_bgm_muted';
const KEY_AUTO_EVENT = 'dts2d_bgm_auto_event';
const KEY_PAUSED = 'dts2d_bgm_paused';
const KEY_WEATHER_AMB = 'dts2d_weather_ambience';

function readBoolLS(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(key);
    if (v === '1') return true;
    if (v === '0') return false;
  } catch {
    // ignore storage restriction
  }
  return fallback;
}

function readNumLS(key: string, fallback: number | null): number | null {
  try {
    const raw = localStorage.getItem(key);
    if (raw !== null) {
      const n = Number(raw);
      if (Number.isFinite(n)) return n;
    }
  } catch {
    // ignore storage restriction
  }
  return fallback;
}

function readLevel(channel: SubChannel): number {
  return Math.max(0, Math.min(100, Math.round(readNumLS(mixKeys[channel], 100) ?? 100)));
}

function writeLS(key: string, val: string): void {
  try {
    localStorage.setItem(key, val);
  } catch {
    // ignore storage restriction
  }
}

function isCombatEventBook(books: string[]): boolean {
  return books.includes('realcrimzure') || books.includes('event');
}

function isDiscreteEventBook(books: string[]): boolean {
  return books.includes('notYMCA') || books.includes('wth18');
}

export class GameAudioManager {
  private audioEl: HTMLAudioElement | null = null;
  private sfxCtx: AudioContext | null = null;
  private catalog: AudioCatalog | null = null;
  private playlist: PlaylistTrack[] = [];
  private activeBooksKey = '';
  private lastMapId = -1;
  private pendingBooks: string[] | null = null;
  private pendingReason = '';
  private switchTimer: number | null = null;
  private consecutiveErrors = 0;
  private gestureBound = false;
  private userGestured = false;
  private ambNoiseSrc: AudioBufferSourceNode | null = null;
  private ambFilter: BiquadFilterNode | null = null;
  private ambGain: GainNode | null = null;
  private ambTargetWeatherId = -1;
  private ambTargetExposure = 1.0;
  private ambTargetQuality: WeatherQualityMode = 'full';

  public state = reactive<AudioStateView>({
    levels: { fx: readLevel('fx'), amb: readLevel('amb'), bgm: readLevel('bgm') },
    ready: false,
    playing: false,
    pausedByUser: readBoolLS(KEY_PAUSED, false),
    autoplayBlocked: false,
    loadError: false,
    volumePct: Math.max(0, Math.min(100, Math.round(readNumLS(KEY_VOL, 20) ?? 20))),
    muted: readBoolLS(KEY_MUTED, false),
    autoEvent: readBoolLS(KEY_AUTO_EVENT, true),
    weatherAmbience: readBoolLS(KEY_WEATHER_AMB, true),
    currentTrackName: '等待曲目加载',
    currentTrackIndex: 0,
    playlistLength: 0,
    activeBooks: [],
    bookReason: '常态探索',
  });

  private onFirstGesture = (): void => {
    this.userGestured = true;
    this.refreshWeatherAmbience();
    if (!this.audioEl || this.state.pausedByUser) return;
    if (this.state.autoplayBlocked || (this.audioEl.paused && this.playlist.length > 0)) {
      this.tryPlay();
    }
  };

  init(): void {
    if (typeof window === 'undefined') return;
    if (!this.audioEl) {
      const el = document.createElement('audio');
      el.preload = 'auto';
      el.volume = this.effectiveVolume();
      el.addEventListener('play', () => {
        this.state.playing = true;
        this.state.autoplayBlocked = false;
        this.state.loadError = false;
        this.consecutiveErrors = 0;
      });
      el.addEventListener('pause', () => {
        this.state.playing = false;
      });
      el.addEventListener('ended', () => {
        if (this.playlist.length > 0) {
          this.nextTrack();
        }
      });
      el.addEventListener('error', () => {
        this.consecutiveErrors += 1;
        if (this.playlist.length > 1 && this.consecutiveErrors < this.playlist.length) {
          this.nextTrack();
        } else {
          this.state.loadError = true;
          this.state.playing = false;
        }
      });
      this.audioEl = el;
    }

    if (!this.gestureBound) {
      window.addEventListener('pointerdown', this.onFirstGesture, { passive: true });
      window.addEventListener('keydown', this.onFirstGesture, { passive: true });
      this.gestureBound = true;
    }
  }

  destroy(): void {
    if (this.switchTimer !== null) {
      clearTimeout(this.switchTimer);
      this.switchTimer = null;
    }
    if (this.gestureBound && typeof window !== 'undefined') {
      window.removeEventListener('pointerdown', this.onFirstGesture);
      window.removeEventListener('keydown', this.onFirstGesture);
      this.gestureBound = false;
    }
    if (this.audioEl) {
      this.audioEl.pause();
      this.audioEl.removeAttribute('src');
      this.audioEl.load();
      this.audioEl = null;
    }
    if (this.ambNoiseSrc) {
      try {
        this.ambNoiseSrc.stop();
        this.ambNoiseSrc.disconnect();
      } catch {
        // ignore if already stopped
      }
      this.ambNoiseSrc = null;
    }
    if (this.ambFilter) {
      this.ambFilter.disconnect();
      this.ambFilter = null;
    }
    if (this.ambGain) {
      this.ambGain.disconnect();
      this.ambGain = null;
    }
    if (this.sfxCtx) {
      void this.sfxCtx.close();
      this.sfxCtx = null;
    }
  }

  setCatalog(catalog: AudioCatalog): void {
    this.init();
    this.catalog = catalog;
    if (readNumLS(KEY_VOL, null) === null && typeof catalog.defaultVolume === 'number') {
      this.state.volumePct = Math.max(0, Math.min(100, Math.round(catalog.defaultVolume)));
    }
    this.applyVolume();
    this.state.ready = true;
    if (this.playlist.length === 0) {
      const regular = catalog.regularBgm?.length ? catalog.regularBgm : ['besynthed'];
      this.applyBooksNow(regular, '常态探索');
    }
  }

  syncBooks(books: string[] | undefined, reason: string | undefined, mapId: number): void {
    if (!this.catalog) return;
    const mapChanged = mapId !== this.lastMapId;
    this.lastMapId = mapId;

    const cleanBooks = books && books.length > 0
      ? books
      : (this.catalog.regularBgm?.length ? this.catalog.regularBgm : ['besynthed']);
    const cleanReason = reason || '常态探索';

    if (!this.state.autoEvent && this.playlist.length > 0) {
      return;
    }

    const nextKey = [...cleanBooks].sort().join(',');
    if (nextKey === this.activeBooksKey) {
      this.state.bookReason = cleanReason;
      this.clearPendingSwitch();
      return;
    }

    // Immediate switch when:
    // - first initialization, OR
    // - entering a discrete/combat event BGM, OR
    // - switching maps (e.g., 无月之影 / 雏菊之丘 / 离开)
    const shouldDelayExit =
      this.playlist.length > 0 &&
      !mapChanged &&
      isCombatEventBook(this.state.activeBooks) &&
      !isCombatEventBook(cleanBooks) &&
      !isDiscreteEventBook(cleanBooks);

    if (shouldDelayExit) {
      this.pendingBooks = [...cleanBooks];
      this.pendingReason = cleanReason;
      if (this.switchTimer === null) {
        this.switchTimer = window.setTimeout(() => {
          this.switchTimer = null;
          if (this.pendingBooks) {
            const b = this.pendingBooks;
            const r = this.pendingReason;
            this.pendingBooks = null;
            this.applyBooksNow(b, r);
          }
        }, 3200);
      }
      return;
    }

    this.clearPendingSwitch();
    this.applyBooksNow(cleanBooks, cleanReason);
  }

  togglePlay(): void {
    if (!this.audioEl) return;
    if (this.audioEl.paused || this.state.pausedByUser) {
      this.state.pausedByUser = false;
      writeLS(KEY_PAUSED, '0');
      this.tryPlay();
    } else {
      this.state.pausedByUser = true;
      writeLS(KEY_PAUSED, '1');
      this.audioEl.pause();
    }
  }

  nextTrack(): void {
    this.stepTrack(1);
  }

  prevTrack(): void {
    this.stepTrack(-1);
  }

  setVolumePct(pct: number): void {
    const clamped = Math.max(0, Math.min(100, Math.round(pct)));
    this.state.volumePct = clamped;
    if (clamped > 0 && this.state.muted) {
      this.state.muted = false;
      writeLS(KEY_MUTED, '0');
    }
    writeLS(KEY_VOL, String(clamped));
    this.applyVolume();
  }

  nudgeVolumePct(delta: number): void {
    this.setVolumePct(this.state.volumePct + delta);
  }

  toggleMute(): void {
    this.state.muted = !this.state.muted;
    writeLS(KEY_MUTED, this.state.muted ? '1' : '0');
    this.applyVolume();
  }

  setAutoEvent(enabled: boolean): void {
    this.state.autoEvent = enabled;
    writeLS(KEY_AUTO_EVENT, enabled ? '1' : '0');
    if (enabled && this.pendingBooks) {
      const b = this.pendingBooks;
      const r = this.pendingReason;
      this.clearPendingSwitch();
      this.applyBooksNow(b, r);
    }
  }

  switchBookManually(book: string): void {
    if (!this.catalog || !this.catalog.bgmBook?.[book]?.length) return;
    this.clearPendingSwitch();
    this.applyBooksNow([book], `手动切集 · ${book}`);
  }

  private clearPendingSwitch(): void {
    this.pendingBooks = null;
    if (this.switchTimer !== null) {
      clearTimeout(this.switchTimer);
      this.switchTimer = null;
    }
  }

  private applyBooksNow(books: string[], reason: string): void {
    if (!this.catalog) return;
    const tracks = this.resolvePlaylist(books);
    if (tracks.length === 0) return;

    this.activeBooksKey = [...books].sort().join(',');
    this.state.activeBooks = [...books];
    this.state.bookReason = reason;

    const currentTrack = this.playlist[this.state.currentTrackIndex];
    if (currentTrack && tracks.some((t) => t.id === currentTrack.id) && tracks.length === 1 && this.playlist.length === 1) {
      return;
    }

    this.shuffleInPlace(tracks);
    this.playlist = tracks;
    this.state.playlistLength = tracks.length;
    this.consecutiveErrors = 0;
    this.loadTrack(0, !this.state.pausedByUser);
  }

  private resolvePlaylist(books: string[]): PlaylistTrack[] {
    if (!this.catalog) return [];
    const seen = new Set<number>();
    const out: PlaylistTrack[] = [];
    for (const book of books) {
      const ids = this.catalog.bgmBook?.[book];
      if (!Array.isArray(ids)) continue;
      for (const id of ids) {
        if (seen.has(id)) continue;
        const t = this.catalog.bgmList?.[id];
        if (!t?.url) continue;
        seen.add(id);
        out.push({ id, name: t.name, url: t.url, type: t.type });
      }
    }
    return out;
  }

  private shuffleInPlace<T>(arr: T[]): void {
    for (let i = arr.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [arr[i], arr[j]] = [arr[j], arr[i]];
    }
  }

  private stepTrack(delta: number): void {
    if (this.playlist.length === 0) return;
    const n = this.playlist.length;
    const nextIdx = (((this.state.currentTrackIndex + delta) % n) + n) % n;
    this.loadTrack(nextIdx, !this.state.pausedByUser);
  }

  private loadTrack(idx: number, autoplay: boolean): void {
    const tr = this.playlist[idx];
    if (!tr || !this.audioEl) return;
    this.state.currentTrackIndex = idx;
    this.state.currentTrackName = tr.name;
    this.state.loadError = false;
    this.audioEl.src = tr.url;
    this.audioEl.volume = this.effectiveVolume();
    this.audioEl.loop = this.playlist.length === 1;
    this.audioEl.load();
    if (autoplay) {
      this.tryPlay();
    }
  }

  effectiveVolume(channel: SoundChannel = 'bgm'): number {
    if (this.state.muted) return 0;
    const ratio = channel === 'master' ? 1 : this.state.levels[channel] / 100;
    return Math.max(0, Math.min(1, this.state.volumePct * ratio / 100));
  }

  setLevel(channel: SoundChannel, pct: number): void {
    if (!Number.isFinite(pct)) return;
    const value = Math.max(0, Math.min(100, Math.round(pct)));
    if (channel === 'master') {
      this.state.volumePct = value;
      writeLS(KEY_VOL, String(value));
    } else {
      this.state.levels[channel] = value;
      writeLS(mixKeys[channel], String(value));
    }
    this.applyVolume();
  }

  preview(channel: SoundChannel): boolean {
    const volume = this.effectiveVolume(channel);
    if (!volume || typeof window === 'undefined') return false;
    try {
      const ctx = this.sfxCtx ??= new AudioContext();
      if (ctx.state === 'suspended') void ctx.resume();
      const now = ctx.currentTime;
      const tone = ctx.createOscillator();
      const gain = ctx.createGain();
      tone.frequency.value = { master: 540, fx: 790, amb: 340, bgm: 480 }[channel];
      tone.type = channel === 'fx' ? 'triangle' : 'sine';
      gain.gain.setValueAtTime(0, now);
      gain.gain.linearRampToValueAtTime(volume * 0.18, now + 0.015);
      gain.gain.linearRampToValueAtTime(0, now + 0.32);
      tone.connect(gain).connect(ctx.destination);
      tone.start(now);
      tone.stop(now + 0.34);
      return true;
    } catch { return false; }
  }

  private applyVolume(): void {
    if (this.audioEl) {
      this.audioEl.volume = this.effectiveVolume();
    }
    this.refreshWeatherAmbience();
  }

  setWeatherAmbience(enabled: boolean): void {
    this.state.weatherAmbience = enabled;
    writeLS(KEY_WEATHER_AMB, enabled ? '1' : '0');
    this.refreshWeatherAmbience();
  }

  syncWeatherAmbience(weatherId: number, exposure: number, quality: WeatherQualityMode): void {
    this.ambTargetWeatherId = weatherId;
    this.ambTargetExposure = Math.max(0, Math.min(1, exposure));
    this.ambTargetQuality = quality;
    this.refreshWeatherAmbience();
  }

  private resolveAmbienceProfile(weatherId: number): { type: BiquadFilterType; freq: number; q: number; gain: number } {
    switch (weatherId) {
      case 3: // 小雨
        return { type: 'bandpass', freq: 1450, q: 0.7, gain: 0.045 };
      case 4: // 暴雨
      case 6: // 雷雨
        return { type: 'lowpass', freq: 1150, q: 0.8, gain: 0.085 };
      case 5: // 台风
      case 11: // 龙卷风
      case 12: // 暴风雪
        return { type: 'bandpass', freq: 420, q: 1.6, gain: 0.075 };
      case 7: // 下雪
      case 8: // 起雾
      case 9: // 浓雾
      case 13: // 冰雹
        return { type: 'lowpass', freq: 520, q: 0.7, gain: 0.032 };
      case 14: // 离子暴
      case 15: // 辐射尘
        return { type: 'bandpass', freq: 680, q: 1.8, gain: 0.038 };
      default:
        return { type: 'lowpass', freq: 600, q: 0.7, gain: 0 };
    }
  }

  private refreshWeatherAmbience(): void {
    if (typeof window === 'undefined') return;
    const prof = this.resolveAmbienceProfile(this.ambTargetWeatherId);
    const active = this.state.weatherAmbience && !this.state.muted && this.ambTargetQuality !== 'off' && prof.gain > 0;
    const finalGain = active
      ? prof.gain * this.effectiveVolume('amb') * (this.ambTargetQuality === 'simple' ? 0.65 : 1.0) * (0.25 + 0.75 * this.ambTargetExposure)
      : 0;

    if (finalGain <= 0.0005) {
      if (this.ambGain && this.sfxCtx) {
        this.ambGain.gain.setTargetAtTime(0, this.sfxCtx.currentTime, 0.18);
      }
      return;
    }
    if (!this.userGestured) return;

    const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return;
    try {
      if (!this.sfxCtx) this.sfxCtx = new AC();
      if (this.sfxCtx.state === 'suspended') {
        void this.sfxCtx.resume();
      }
      const ctx = this.sfxCtx;
      if (!this.ambNoiseSrc || !this.ambFilter || !this.ambGain) {
        const len = ctx.sampleRate * 2;
        const buf = ctx.createBuffer(1, len, ctx.sampleRate);
        const ch = buf.getChannelData(0);
        // Gentle 1-pole filtered pink-ish noise for soft rain/wind texture
        let last = 0;
        for (let i = 0; i < len; i++) {
          const white = Math.random() * 2 - 1;
          last = last * 0.92 + white * 0.08;
          ch[i] = Math.max(-1, Math.min(1, last * 4.5));
        }
        const src = ctx.createBufferSource();
        src.buffer = buf;
        src.loop = true;
        const filt = ctx.createBiquadFilter();
        filt.type = prof.type;
        filt.frequency.value = prof.freq;
        filt.Q.value = prof.q;
        const gain = ctx.createGain();
        gain.gain.value = 0;
        src.connect(filt).connect(gain).connect(ctx.destination);
        src.start();
        this.ambNoiseSrc = src;
        this.ambFilter = filt;
        this.ambGain = gain;
      }
      const now = ctx.currentTime;
      const finalFreq = prof.freq * (0.45 + 0.55 * this.ambTargetExposure);
      this.ambFilter.type = prof.type;
      this.ambFilter.frequency.setTargetAtTime(finalFreq, now, 0.25);
      this.ambFilter.Q.setTargetAtTime(prof.q, now, 0.25);
      this.ambGain.gain.setTargetAtTime(finalGain, now, 0.25);
    } catch {
      // ignore WebAudio restrictions silently
    }
  }

  /** Synthesize concise zero-asset combat sound effects (explosion, laser, gunshot, deflect). */
  playSoundPing(kind: string, distM = 0): void {
    const volume = this.effectiveVolume('fx');
    if (typeof window === 'undefined' || volume === 0) return;
    const AC = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return;
    try {
      if (!this.sfxCtx) this.sfxCtx = new AC();
      if (this.sfxCtx.state === 'suspended') {
        void this.sfxCtx.resume();
      }
      const ctx = this.sfxCtx;
      const now = ctx.currentTime;
      const atten = Math.max(0.18, 1 - Math.min(20, distM) / 24);
      const gainVal = volume * 0.45 * atten;

      if (kind === 'explosion') {
        // Noise burst + lowpunch sweep
        const dur = 0.28;
        const bufSize = Math.floor(ctx.sampleRate * dur);
        const buf = ctx.createBuffer(1, bufSize, ctx.sampleRate);
        const ch = buf.getChannelData(0);
        for (let i = 0; i < bufSize; i++) ch[i] = (Math.random() * 2 - 1) * Math.exp((-i / bufSize) * 4.5);
        const noise = ctx.createBufferSource();
        noise.buffer = buf;
        const filt = ctx.createBiquadFilter();
        filt.type = 'lowpass';
        filt.frequency.setValueAtTime(520, now);
        filt.frequency.exponentialRampToValueAtTime(90, now + dur);
        const g = ctx.createGain();
        g.gain.setValueAtTime(gainVal, now);
        g.gain.exponentialRampToValueAtTime(gainVal * 0.002, now + dur);
        noise.connect(filt).connect(g).connect(ctx.destination);
        noise.start(now);
        return;
      }

      const osc = ctx.createOscillator();
      const g = ctx.createGain();
      if (kind === 'laser') {
        osc.type = 'sawtooth';
        osc.frequency.setValueAtTime(920, now);
        osc.frequency.exponentialRampToValueAtTime(240, now + 0.14);
        g.gain.setValueAtTime(gainVal * 0.55, now);
        g.gain.exponentialRampToValueAtTime(gainVal * 0.002, now + 0.15);
        osc.connect(g).connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.16);
      } else if (kind === 'deflect') {
        osc.type = 'triangle';
        osc.frequency.setValueAtTime(1100, now);
        osc.frequency.exponentialRampToValueAtTime(1760, now + 0.09);
        g.gain.setValueAtTime(gainVal * 0.6, now);
        g.gain.exponentialRampToValueAtTime(gainVal * 0.002, now + 0.10);
        osc.connect(g).connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.11);
      } else {
        // gunshot
        osc.type = 'square';
        osc.frequency.setValueAtTime(360, now);
        osc.frequency.exponentialRampToValueAtTime(110, now + 0.07);
        g.gain.setValueAtTime(gainVal * 0.45, now);
        g.gain.exponentialRampToValueAtTime(gainVal * 0.002, now + 0.08);
        osc.connect(g).connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.09);
      }
    } catch {
      // ignore autoplay-restricted AudioContext errors
    }
  }

  private tryPlay(): void {
    if (!this.audioEl || this.playlist.length === 0) return;
    this.audioEl.volume = this.effectiveVolume();
    const p = this.audioEl.play();
    if (p && typeof p.catch === 'function') {
      p.catch(() => {
        this.state.autoplayBlocked = true;
        this.state.playing = false;
      });
    }
  }
}
