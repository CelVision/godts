import { Assets, Container, Sprite, type Texture } from 'pixi.js';
import type { ActorView, WorldSnapshot } from '../types';
import { wrapDelta } from './math';

const CANOPY_ASSET_BY_STYLE: Record<string, string> = {
  m02_campus: '/assets/props/prop_m02_campus_tree_canopy.png',
  m08_sakura: '/assets/props/prop_m08_sakura_canopy_decor.png',
  m14_sakura: '/assets/props/prop_m14_sakura_canopy_decor.png',
  m15_cedar: '/assets/props/prop_m15_cedar_canopy_decor.png',
  m16_forest: '/assets/props/prop_m16_ancient_forest_tree.png',
  m17_academy: '/assets/props/prop_m17_academy_tree_canopy.png',
  m18_autumn: '/assets/props/prop_m18_autumn_tree_canopy.png',
  m20_spring: '/assets/props/prop_m20_spring_tree_canopy.png',
  m21_academy: '/assets/props/prop_m21_academy_tree_canopy.png',
  m22_origin: '/assets/props/landmark_m22_origin_world_tree.png',
  m25_fairy_1: '/assets/props/scenery_m25_fairy_canopy_v1.png',
  m25_fairy_2: '/assets/props/scenery_m25_fairy_canopy_v2.png',
  m25_fairy_3: '/assets/props/scenery_m25_fairy_canopy_v3.png',
  m29_forest_1: '/assets/props/scenery_m29_forest_canopy_v1.png',
  m29_forest_2: '/assets/props/scenery_m29_forest_canopy_v2.png',
  m29_forest_3: '/assets/props/scenery_m29_forest_canopy_v3.png',
  m29_forest_4: '/assets/props/scenery_m29_forest_canopy_v4.png',
};

const DEFAULT_CANOPY_ASSET = '/assets/props/prop_m16_ancient_forest_tree.png';

interface CanopyEntry {
  sprite: Sprite;
  alpha: number;
}

/**
 * Rule #17 canopyLayer pass: mounted above actors so characters walk beneath solid tree crowns.
 * Canopies outside the player's local FOV/body overlap stay opaque (1.0), while any overlapping
 * canopy fades smoothly to 0.28 so items, traps, and NPCs underneath remain readable.
 */
export class CanopyPass {
  public readonly root = new Container();
  private readonly texCache = new Map<string, Texture | 'loading' | null>();
  private readonly entries = new Map<string, CanopyEntry>();
  private readonly activeIds = new Set<string>();
  private lastMapId = -1;

  private getTexture(style?: string): Texture | null {
    const path = (style && CANOPY_ASSET_BY_STYLE[style]) || DEFAULT_CANOPY_ASSET;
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

  private clearAll(): void {
    for (const e of this.entries.values()) e.sprite.destroy();
    this.entries.clear();
  }

  render(
    snap: WorldSnapshot,
    selfX: number,
    selfY: number,
    actors: ActorView[],
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    dtSec: number,
  ): void {
    if (snap.mapId !== this.lastMapId) {
      this.clearAll();
      this.lastMapId = snap.mapId;
    }

    this.activeIds.clear();
    const scenery = snap.scenery ?? [];
    const fadeLerp = Math.min(1, Math.max(0.08, dtSec * 8.0));

    for (let i = 0; i < scenery.length; i++) {
      const sc = scenery[i];
      if (sc.kind !== 'canopy') continue;
      this.activeIds.add(sc.id);
      const tex = this.getTexture(sc.style);
      if (!tex) continue;

      let entry = this.entries.get(sc.id);
      if (!entry) {
        const sprite = new Sprite(tex);
        sprite.anchor.set(0.5);
        this.root.addChild(sprite);
        entry = { sprite, alpha: 1.0 };
        this.entries.set(sc.id, entry);
      } else if (entry.sprite.texture !== tex) {
        entry.sprite.texture = tex;
      }

      const cx = sc.x + sc.w * 0.5;
      const cy = sc.y + sc.h * 0.5;
      const rx = sc.w * 0.5 + 0.85;
      const ry = sc.h * 0.5 + 0.85;

      // Fade whenever the player or any nearby visible actor steps underneath this canopy crown.
      let overlapped = Math.abs(wrapDelta(selfX - cx, 90)) <= rx && Math.abs(wrapDelta(selfY - cy, 90)) <= ry;
      if (!overlapped) {
        for (let j = 0; j < actors.length; j++) {
          const a = actors[j];
          if (!a.alive) continue;
          const distSelf = Math.hypot(wrapDelta(a.x - selfX, 90), wrapDelta(a.y - selfY, 90));
          if (distSelf > 14) continue;
          if (Math.abs(wrapDelta(a.x - cx, 90)) <= rx * 0.85 && Math.abs(wrapDelta(a.y - cy, 90)) <= ry * 0.85) {
            overlapped = true;
            break;
          }
        }
      }

      const targetAlpha = overlapped ? 0.28 : 1.0;
      entry.alpha += (targetAlpha - entry.alpha) * fadeLerp;
      if (Math.abs(targetAlpha - entry.alpha) < 0.01) entry.alpha = targetAlpha;

      entry.sprite.position.set(toScreenX(cx), toScreenY(cy));
      entry.sprite.width = sc.w * ppm;
      entry.sprite.height = sc.h * ppm;
      entry.sprite.alpha = entry.alpha;
    }

    for (const [id, entry] of this.entries.entries()) {
      if (!this.activeIds.has(id)) {
        entry.sprite.destroy();
        this.entries.delete(id);
      }
    }
  }

  destroy(): void {
    this.clearAll();
    this.root.destroy({ children: true });
  }
}
