import { BitmapText, Container, Graphics, Sprite, Text, TextStyle, Texture, TilingSprite } from 'pixi.js';

export interface PoolStats {
  active: number;
  pooled: number;
  created: number;
}

export interface RenderPerfStats {
  frameMs: number;
  avgFrameMs: number;
  p95FrameMs: number;
  maxFrameMs: number;
  poolStats: Record<string, PoolStats>;
  activeGraphicsCount: number;
  activeSpriteCount: number;
  activeTextCount: number;
  activeMaskCount: number;
  mobilityParticles: number;
}

export interface ObjectPoolOptions<T> {
  factory: () => T;
  reset?: (item: T) => void;
  onRelease?: (item: T) => void;
  onDispose?: (item: T) => void;
  maxPooled?: number;
}

/**
 * Zero-destroy reusable pool for hot-path render objects.
 * Released items stay parked in memory up to `maxPooled` to eliminate GC churn.
 */
export class ObjectPool<T> {
  private readonly factory: () => T;
  private readonly reset?: (item: T) => void;
  private readonly onRelease?: (item: T) => void;
  private readonly onDispose?: (item: T) => void;
  private readonly maxPooled: number;
  private readonly idle: T[] = [];
  private activeCount = 0;
  private createdCount = 0;

  constructor(opts: ObjectPoolOptions<T>) {
    this.factory = opts.factory;
    this.reset = opts.reset;
    this.onRelease = opts.onRelease;
    this.onDispose = opts.onDispose;
    this.maxPooled = Math.max(0, opts.maxPooled ?? 256);
  }

  acquire(): T {
    let item: T;
    if (this.idle.length > 0) {
      item = this.idle.pop() as T;
    } else {
      item = this.factory();
      this.createdCount++;
    }
    this.activeCount++;
    this.reset?.(item);
    return item;
  }

  release(item: T): void {
    if (this.activeCount > 0) {
      this.activeCount--;
    }
    if (this.idle.length < this.maxPooled) {
      this.onRelease?.(item);
      this.idle.push(item);
    } else {
      this.onDispose?.(item);
    }
  }

  clear(): void {
    for (const item of this.idle) {
      this.onDispose?.(item);
    }
    this.idle.length = 0;
    this.activeCount = 0;
  }

  getStats(): PoolStats {
    return {
      active: this.activeCount,
      pooled: this.idle.length,
      created: this.createdCount,
    };
  }
}

/**
 * Flat Sprite pool attached permanently to a single layer Container.
 * Releasing simply flips `visible = false` to avoid container array churn.
 */
export class SpritePool {
  private readonly pool: ObjectPool<Sprite>;

  constructor(
    private readonly layer: Container,
    maxPooled = 256,
  ) {
    this.pool = new ObjectPool<Sprite>({
      maxPooled,
      factory: () => {
        const sp = new Sprite(Texture.EMPTY);
        sp.visible = false;
        this.layer.addChild(sp);
        return sp;
      },
      reset: (sp) => {
        sp.visible = true;
        sp.alpha = 1;
        sp.tint = 0xffffff;
        sp.rotation = 0;
        sp.scale.set(1, 1);
        sp.anchor.set(0.5, 0.5);
        sp.position.set(0, 0);
        sp.blendMode = 'normal';
        sp.mask = null;
      },
      onRelease: (sp) => {
        sp.visible = false;
        sp.mask = null;
        sp.blendMode = 'normal';
      },
      onDispose: (sp) => {
        if (sp.parent === this.layer) {
          this.layer.removeChild(sp);
        }
        sp.destroy();
      },
    });
  }

  acquire(tex?: Texture | null): Sprite {
    const sp = this.pool.acquire();
    const target = tex ?? Texture.EMPTY;
    if (sp.texture !== target) {
      sp.texture = target;
    }
    return sp;
  }

  release(sp: Sprite): void {
    this.pool.release(sp);
  }

  clear(): void {
    this.pool.clear();
  }

  getStats(): PoolStats {
    return this.pool.getStats();
  }
}

/**
 * Shared-style Text pool with dirty-guarded text/fill helpers so PixiJS never
 * re-rasterizes Canvas2D text when content or color has not actually changed.
 */
export class TextPool {
  private readonly pool: ObjectPool<Text>;

  constructor(
    private readonly layer: Container,
    private readonly defaultStyle: TextStyle,
    private readonly resolution: () => number,
    maxPooled = 128,
  ) {
    this.pool = new ObjectPool<Text>({
      maxPooled,
      factory: () => {
        const t = new Text({
          text: '',
          resolution: this.resolution(),
          style: this.defaultStyle,
        });
        t.visible = false;
        this.layer.addChild(t);
        return t;
      },
      reset: (t) => {
        t.visible = true;
        t.alpha = 1;
        t.tint = 0xffffff;
        t.rotation = 0;
        t.scale.set(1, 1);
        t.anchor.set(0.5, 0.5);
        t.position.set(0, 0);
        if (t.text !== '') {
          t.text = '';
        }
      },
      onRelease: (t) => {
        t.visible = false;
      },
      onDispose: (t) => {
        if (t.parent === this.layer) {
          this.layer.removeChild(t);
        }
        t.destroy();
      },
    });
  }

  acquire(): Text {
    return this.pool.acquire();
  }

  release(t: Text): void {
    this.pool.release(t);
  }

  clear(): void {
    this.pool.clear();
  }

  getStats(): PoolStats {
    return this.pool.getStats();
  }
}

/** Dirty-guarded text update to prevent unnecessary Canvas2D re-rasterization. */
export function setTextIfChanged(node: Text, value: string): void {
  if (node.text !== value) {
    node.text = value;
  }
}

/** Dirty-guarded tint update (uses GPU multiply instead of mutating shared TextStyle.fill). */
export function setTintIfChanged(node: Text | Sprite, tint: number): void {
  if (node.tint !== tint) {
    node.tint = tint;
  }
}

/**
 * Reusable per-frame scratch collections shared across render passes to keep
 * hot-path JS heap allocations near zero.
 */
export class ScratchFrame {
  readonly numSetA = new Set<number>();
  readonly numSetB = new Set<number>();
  readonly strSetA = new Set<string>();
  readonly actorScreenPos = new Map<number, { sx: number; sy: number }>();

  reset(): void {
    this.numSetA.clear();
    this.numSetB.clear();
    this.strSetA.clear();
    this.actorScreenPos.clear();
  }
}

export class FrameTimeRing {
  private readonly samples = new Float32Array(120);
  private idx = 0;
  private count = 0;
  lastMs = 0;

  push(ms: number): void {
    this.lastMs = ms;
    this.samples[this.idx] = ms;
    this.idx = (this.idx + 1) % this.samples.length;
    if (this.count < this.samples.length) this.count++;
  }

  summarize(): { frameMs: number; avgFrameMs: number; p95FrameMs: number; maxFrameMs: number } {
    const n = this.count;
    if (n === 0) return { frameMs: this.lastMs, avgFrameMs: 0, p95FrameMs: 0, maxFrameMs: 0 };
    let sum = 0;
    let maxMs = 0;
    const sorted: number[] = [];
    for (let i = 0; i < n; i++) {
      const v = this.samples[i];
      sum += v;
      if (v > maxMs) maxMs = v;
      sorted.push(v);
    }
    sorted.sort((a, b) => a - b);
    return {
      frameMs: this.lastMs,
      avgFrameMs: sum / n,
      p95FrameMs: sorted[Math.min(n - 1, Math.floor(n * 0.95))],
      maxFrameMs: maxMs,
    };
  }
}

export function collectScenePerfStats(root: Container): {
  activeGraphicsCount: number;
  activeSpriteCount: number;
  activeTextCount: number;
  activeMaskCount: number;
} {
  let activeGraphicsCount = 0;
  let activeSpriteCount = 0;
  let activeTextCount = 0;
  let activeMaskCount = 0;
  const visit = (node: Container): void => {
    if (!node.visible) return;
    if (node.mask) activeMaskCount++;
    if (node instanceof Graphics) activeGraphicsCount++;
    else if (node instanceof Sprite || node instanceof TilingSprite) activeSpriteCount++;
    else if (node instanceof Text || node instanceof BitmapText) activeTextCount++;
    for (let i = 0; i < node.children.length; i++) visit(node.children[i]);
  };
  visit(root);
  return { activeGraphicsCount, activeSpriteCount, activeTextCount, activeMaskCount };
}
