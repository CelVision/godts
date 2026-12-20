import { BitmapFont, BitmapText, Container, Text, TextStyle } from 'pixi.js';
import type { CombatFloatView, SpeechEvent } from '../types';
import { ObjectPool, TextPool, setTextIfChanged, setTintIfChanged, type PoolStats } from './objectPool';

const BITMAP_FONT_NAME = 'dts2d-float-num';
const ASCII_FLOAT_RE = /^[\d+\-!?.,·/xX%()A-Za-z ]+$/;
let installedBitmapDpr = -1;

const FLOAT_FILL_MAP: Readonly<Record<string, number>> = {
  phys: 0xf8fafc,
  elem: 0xc084fc,
  crit: 0xfacc15,
  shield: 0x38bdf8,
  recoil: 0xf43f5e,
  heal: 0x4ade80,
};

const SPEECH_COLOR_MAP: Readonly<Record<string, number>> = {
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

interface ActiveFloatNode {
  isBitmap: boolean;
  dmgNode: BitmapText | Text;
  tag: Text;
}

interface SpeechBubbleNode {
  id: number;
  actorId: number;
  mapId: number;
  x: number;
  y: number;
  expiresAtMs: number;
  fadeStartMs: number;
  text: Text;
}

/**
 * Combat float numbers + speech bubble render pass:
 *   - Numeric / ASCII damage floats render through a lightweight BitmapFont (zero Canvas2D rasterization)
 *   - Non-ASCII floats, float suffix tags, and speech bubbles reuse shared-style TextPools with GPU tint multiply
 */
export class FloatSpeechPass {
  private readonly bitmapPool: ObjectPool<BitmapText>;
  private readonly fallbackDmgPool: TextPool;
  private readonly tagPool: TextPool;
  private readonly speechPool: TextPool;
  private readonly activeFloats = new Map<number, ActiveFloatNode>();
  private readonly speechBubbles = new Map<number, SpeechBubbleNode>();
  private bitmapReady = false;
  private dpr = 1;

  constructor(
    private readonly floatBitmapLayer: Container,
    floatTagLayer: Container,
    speechLayer: Container,
  ) {
    const baseDmgStyle = new TextStyle({
      fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
      fontSize: 14,
      fontWeight: 'bold',
      fill: 0xffffff,
      stroke: { color: 0x020617, width: 3.5 },
    });
    const baseTagStyle = new TextStyle({
      fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
      fontSize: 11,
      fontWeight: 'bold',
      fill: 0xffffff,
      stroke: { color: 0x020617, width: 3 },
    });
    const baseSpeechStyle = new TextStyle({
      fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
      fontSize: 10,
      fill: 0xffffff,
      stroke: { color: 0x020617, width: 2.5 },
    });

    this.bitmapPool = new ObjectPool<BitmapText>({
      maxPooled: 96,
      factory: () => {
        const bt = new BitmapText({
          text: '',
          style: { fontFamily: BITMAP_FONT_NAME, fontSize: 14 },
        });
        bt.anchor.set(0.5, 1);
        bt.visible = false;
        this.floatBitmapLayer.addChild(bt);
        return bt;
      },
      reset: (bt) => {
        bt.visible = true;
        bt.alpha = 1;
        bt.tint = 0xffffff;
        bt.scale.set(1, 1);
        bt.anchor.set(0.5, 1);
      },
      onRelease: (bt) => {
        bt.visible = false;
      },
      onDispose: (bt) => {
        if (bt.parent === this.floatBitmapLayer) {
          this.floatBitmapLayer.removeChild(bt);
        }
        bt.destroy();
      },
    });

    this.fallbackDmgPool = new TextPool(floatBitmapLayer, baseDmgStyle, () => this.dpr, 48);
    this.tagPool = new TextPool(floatTagLayer, baseTagStyle, () => this.dpr, 96);
    this.speechPool = new TextPool(speechLayer, baseSpeechStyle, () => this.dpr, 16);
  }

  init(dpr: number): void {
    this.dpr = Math.min(2, Math.max(1, dpr));
    if (installedBitmapDpr === this.dpr) {
      this.bitmapReady = true;
      return;
    }
    try {
      BitmapFont.install({
        name: BITMAP_FONT_NAME,
        resolution: this.dpr,
        style: {
          fontFamily: 'Microsoft YaHei, Tahoma, sans-serif',
          fontSize: 18,
          fontWeight: 'bold',
          fill: 0xffffff,
          stroke: { color: 0x020617, width: 4 },
        },
        chars: '0123456789+-!?.,·/xX%()ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz ',
      });
      installedBitmapDpr = this.dpr;
      this.bitmapReady = true;
    } catch {
      this.bitmapReady = false;
    }
  }

  setDpr(dpr: number): void {
    this.dpr = Math.min(2, Math.max(1, dpr));
  }

  getPoolStats(): Record<string, PoolStats> {
    return {
      floatBitmap: this.bitmapPool.getStats(),
      floatFallbackText: this.fallbackDmgPool.getStats(),
      floatTags: this.tagPool.getStats(),
      speechPool: this.speechPool.getStats(),
      floats: { active: this.activeFloats.size, pooled: 0, created: this.activeFloats.size },
      speech: { active: this.speechBubbles.size, pooled: 0, created: this.speechBubbles.size },
    };
  }

  syncCombatFloats(
    floats: readonly CombatFloatView[],
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    activeScratch: Set<number>,
  ): void {
    activeScratch.clear();
    for (let i = 0; i < floats.length; i++) {
      const f = floats[i];
      activeScratch.add(f.id);
      const wantBitmap = this.bitmapReady && ASCII_FLOAT_RE.test(f.text);
      let node = this.activeFloats.get(f.id);
      if (node && node.isBitmap !== wantBitmap) {
        this.releaseFloatNode(node);
        node = undefined;
      }
      if (!node) {
        const dmgNode = wantBitmap ? this.bitmapPool.acquire() : this.fallbackDmgPool.acquire();
        dmgNode.anchor.set(0.5, 1);
        const tag = this.tagPool.acquire();
        tag.anchor.set(0.5, 0);
        node = { isBitmap: wantBitmap, dmgNode, tag };
        this.activeFloats.set(f.id, node);
      }

      const progress = Math.max(0, Math.min(1, 1 - f.ttl));
      const sx = toScreenX(f.x);
      const sy = toScreenY(f.y) - progress * 34;
      const alpha = Math.min(1, f.ttl * 2.2);
      const isCrit = f.color === 'crit';
      const dmgTint = FLOAT_FILL_MAP[f.color] ?? 0xf8fafc;
      const tagTint = f.color === 'shield' ? 0x7dd3fc : f.color === 'recoil' ? 0xfda4af : 0xfef08a;

      node.dmgNode.position.set(sx, sy);
      node.dmgNode.alpha = alpha;
      const scaleVal = node.isBitmap ? (isCrit ? 16 / 18 : 14 / 18) : (isCrit ? 16 / 14 : 1);
      node.dmgNode.scale.set(scaleVal, scaleVal);
      if (node.dmgNode.tint !== dmgTint) {
        node.dmgNode.tint = dmgTint;
      }
      if (node.dmgNode.text !== f.text) {
        node.dmgNode.text = f.text;
      }

      const tags = f.tags ?? [];
      const tagText = tags.length === 0 ? '' : tags.length === 1 ? tags[0] : `${tags[0]} · ${tags[1]}`;
      if (tagText) {
        node.tag.visible = true;
        node.tag.position.set(sx, sy + 1);
        node.tag.alpha = alpha;
        setTintIfChanged(node.tag, tagTint);
        setTextIfChanged(node.tag, tagText);
      } else if (node.tag.visible) {
        node.tag.visible = false;
      }
    }

    for (const [id, node] of this.activeFloats.entries()) {
      if (!activeScratch.has(id)) {
        this.releaseFloatNode(node);
        this.activeFloats.delete(id);
      }
    }
  }

  private releaseFloatNode(node: ActiveFloatNode): void {
    if (node.isBitmap) {
      this.bitmapPool.release(node.dmgNode as BitmapText);
    } else {
      this.fallbackDmgPool.release(node.dmgNode as Text);
    }
    this.tagPool.release(node.tag);
  }

  pushSpeechBubble(ev: SpeechEvent): void {
    const raw = (ev.text || '').replace(/\s+/g, ' ').trim();
    if (!raw || ev.global) return;

    for (const [id, existing] of this.speechBubbles.entries()) {
      if (existing.actorId === ev.actorId) {
        this.speechPool.release(existing.text);
        this.speechBubbles.delete(id);
      }
    }
    while (this.speechBubbles.size >= 4) {
      const oldest = this.speechBubbles.keys().next();
      if (oldest.done) break;
      const oldNode = this.speechBubbles.get(oldest.value);
      if (oldNode) {
        this.speechPool.release(oldNode.text);
      }
      this.speechBubbles.delete(oldest.value);
    }

    const snippet = raw.length > 26 ? `${raw.slice(0, 25)}…` : raw;
    const fillHex = ev.kind === 'lastword' ? 0xfef08a : (SPEECH_COLOR_MAP[ev.color ?? ''] ?? 0xf1f5f9);
    const txt = this.speechPool.acquire();
    txt.anchor.set(0.5, 1);
    txt.alpha = 0.88;
    setTintIfChanged(txt, fillHex);
    setTextIfChanged(txt, snippet);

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

  clearSpeechBubbles(): void {
    for (const b of this.speechBubbles.values()) {
      this.speechPool.release(b.text);
    }
    this.speechBubbles.clear();
  }

  syncSpeechBubbles(
    mapId: number,
    actorScreenPos: ReadonlyMap<number, { sx: number; sy: number }>,
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
  ): void {
    if (this.speechBubbles.size === 0) return;
    const nowMs = performance.now();
    for (const [id, b] of this.speechBubbles.entries()) {
      if (nowMs >= b.expiresAtMs || b.mapId !== mapId) {
        this.speechPool.release(b.text);
        this.speechBubbles.delete(id);
        continue;
      }
      const actorPos = actorScreenPos.get(b.actorId);
      if (actorPos) {
        b.text.position.set(actorPos.sx, actorPos.sy - 34);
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

  clearAllFloats(): void {
    for (const node of this.activeFloats.values()) {
      this.releaseFloatNode(node);
    }
    this.activeFloats.clear();
  }

  destroy(): void {
    this.clearAllFloats();
    this.clearSpeechBubbles();
    this.bitmapPool.clear();
    this.fallbackDmgPool.clear();
    this.tagPool.clear();
    this.speechPool.clear();
  }
}
