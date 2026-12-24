import { Assets, Container, Rectangle, Sprite, Texture } from 'pixi.js';
import { loadSceneLayout } from '../configCache';
import type { ActorView, ObstacleView, WorldSnapshot } from '../types';
import { bushContains } from './bushMask';
import { MAP_SIZE, wrapDelta } from './math';

export interface ExactSceneItem {
  url: string;
  layer: 'floor' | 'prop' | 'bush' | 'canopy' | 'container' | 'door';
  cx: number;
  cy: number;
  w: number;
  h: number;
  rotDeg: number;
  crop?: boolean;
  uv?: [number, number, number, number];
}

export interface ExactSceneManifest {
  templateId: string;
  slotId: number;
  items: ExactSceneItem[];
}

interface PlacedNode {
  bush?: ObstacleView;
  item: ExactSceneItem;
  sprite: Sprite;
  alpha: number;
  texKey: string;
}

const SKIP_STATIC_URLS = new Set<string>([
  // Rendered live with smooth rotation by AmbientFxPass.
  '/assets/props/prop_m17_wind_turbine_rotor.png',
]);

/**
 * Renders the bit-exact sprite layout captured directly from each map's approved
 * process_and_compose_mXX.py script (floor/prop/bush/canopy layers) so in-game visual
 * placement matches the approved design previews down to the pixel.
 * Doors and containers remain owned by live interactive passes (doorDevicePass / propDevicePass).
 */
export class ExactScenePass {
  public readonly floorLayer = new Container();
  public readonly propLayer = new Container();
  public readonly bushLayer = new Container();
  public readonly canopyLayer = new Container();

  private readonly texCache = new Map<string, Texture | 'loading' | null>();
  private readonly subTexCache = new Map<string, Texture>();
  private readonly manifests = new Map<string, ExactSceneManifest | 'loading' | null>();
  private readonly renderedBasenames = new Set<string>();
  private nodes: PlacedNode[] = [];
  private boundBushes?: ObstacleView[];
  private activeTemplateId = '';

  private getBaseTexture(url: string): Texture | null {
    const cached = this.texCache.get(url);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.texCache.set(url, 'loading');
      void Assets.load<Texture>(url)
        .then((tex) => {
          this.texCache.set(url, tex ?? null);
        })
        .catch(() => {
          this.texCache.set(url, null);
        });
    }
    return null;
  }

  private getTexture(item: ExactSceneItem, texKey: string): Texture | null {
    const base = this.getBaseTexture(item.url);
    if (!base) return null;
    const uv = item.uv;
    if (!uv) return base;
    const existing = this.subTexCache.get(texKey);
    if (existing) return existing;
    const sw = Math.max(1, base.width);
    const sh = Math.max(1, base.height);
    const x = Math.max(0, Math.min(sw - 1, uv[0] * sw));
    const y = Math.max(0, Math.min(sh - 1, uv[1] * sh));
    const w = Math.max(1, Math.min(sw - x, (uv[2] - uv[0]) * sw));
    const h = Math.max(1, Math.min(sh - y, (uv[3] - uv[1]) * sh));
    const sub = new Texture({ source: base.source, frame: new Rectangle(x, y, w, h) });
    this.subTexCache.set(texKey, sub);
    return sub;
  }

  private ensureManifest(templateId: string): ExactSceneManifest | null {
    if (!templateId) return null;
    const cached = this.manifests.get(templateId);
    if (cached && cached !== 'loading') return cached;
    if (cached === undefined) {
      this.manifests.set(templateId, 'loading');
      void loadSceneLayout<ExactSceneManifest>(templateId).then((m) => {
        this.manifests.set(templateId, m ?? null);
        if (m && this.activeTemplateId === templateId) {
          this.rebuildNodes(m);
        }
      });
    }
    return null;
  }

  private clearNodes(): void {
    for (let i = 0; i < this.nodes.length; i++) {
      this.nodes[i].sprite.destroy();
    }
    this.nodes = [];
    this.boundBushes = undefined;
    this.renderedBasenames.clear();
  }

  private rebuildNodes(manifest: ExactSceneManifest): void {
    this.clearNodes();
    for (let i = 0; i < manifest.items.length; i++) {
      const item = manifest.items[i];
      // Skip live interactive doors, containers, and animated rotor so they never double-render.
      if (item.layer === 'door' || item.layer === 'container' || SKIP_STATIC_URLS.has(item.url)) continue;
      const sprite = new Sprite();
      sprite.anchor.set(0.5);
      sprite.visible = false;
      if (item.layer === 'floor') this.floorLayer.addChild(sprite);
      else if (item.layer === 'bush') this.bushLayer.addChild(sprite);
      else if (item.layer === 'canopy') this.canopyLayer.addChild(sprite);
      else this.propLayer.addChild(sprite);
      const texKey = item.uv ? `${item.url}|${item.uv.join(',')}` : item.url;
      this.nodes.push({ item, sprite, alpha: 1.0, texKey });
      const slashIdx = item.url.lastIndexOf('/');
      this.renderedBasenames.add(slashIdx >= 0 ? item.url.slice(slashIdx + 1) : item.url);
    }
  }

  /** Reports whether this snapshot has a loaded bit-exact scene layout manifest. */
  hasExactScene(snap: WorldSnapshot): boolean {
    const tid = snap.templateId ?? '';
    return this.activeTemplateId === tid && this.nodes.length > 0;
  }

  /** Reports whether the active exact layout already draws the given asset URL/basename. */
  hasAsset(pathOrName: string): boolean {
    if (!pathOrName || this.renderedBasenames.size === 0) return false;
    const slashIdx = pathOrName.lastIndexOf('/');
    return this.renderedBasenames.has(slashIdx >= 0 ? pathOrName.slice(slashIdx + 1) : pathOrName);
  }

  getRenderedBasenames(): ReadonlySet<string> {
    return this.renderedBasenames;
  }

  /** Returns all manifest items (including door/container anchors) for diagnostic overlays. */
  getAllManifestItems(snap: WorldSnapshot): readonly ExactSceneItem[] {
    const tid = snap.templateId ?? '';
    const cached = this.manifests.get(tid);
    if (cached && cached !== 'loading') return cached.items;
    return [];
  }

  /** Toggles visibility of all exactScenePass display layers simultaneously. */
  setLayerVisibility(visible: boolean): void {
    this.floorLayer.visible = visible;
    this.propLayer.visible = visible;
    this.bushLayer.visible = visible;
    this.canopyLayer.visible = visible;
  }

  /** Reports whether manifest and all referenced textures for this template finished loading. */
  isSettled(snap: WorldSnapshot): boolean {
    const tid = snap.templateId ?? '';
    if (!tid) return true;
    const m = this.manifests.get(tid);
    if (m === undefined || m === 'loading') return false;
    if (!m) return true;
    for (let i = 0; i < this.nodes.length; i++) {
      const state = this.texCache.get(this.nodes[i].item.url);
      if (state === undefined || state === 'loading') return false;
    }
    return true;
  }

  render(
    snap: WorldSnapshot,
    selfX: number,
    selfY: number,
    actors: ActorView[],
    toScreenX: (wx: number) => number,
    toScreenY: (wy: number) => number,
    ppm: number,
    viewW: number,
    viewH: number,
    dtSec: number,
  ): void {
    const tid = snap.templateId ?? '';
    if (tid !== this.activeTemplateId) {
      this.activeTemplateId = tid;
      this.clearNodes();
      const loaded = this.ensureManifest(tid);
      if (loaded) this.rebuildNodes(loaded);
    } else if (this.nodes.length === 0) {
      const loaded = this.ensureManifest(tid);
      if (loaded) this.rebuildNodes(loaded);
    }

    if (snap.bushes !== this.boundBushes) {
      this.boundBushes = snap.bushes;
      for (const node of this.nodes) {
        if (node.item.layer !== 'bush') continue;
        node.bush = snap.bushes?.find(b =>
          Math.abs(b.x + b.w * 0.5 - node.item.cx) <= 0.001 &&
          Math.abs(b.y + b.h * 0.5 - node.item.cy) <= 0.001);
      }
    }
    const cullMargin = Math.max(128, ppm * 4.0);
    const fadeLerp = Math.min(1, Math.max(0.08, dtSec * 8.0));

    for (let i = 0; i < this.nodes.length; i++) {
      const n = this.nodes[i];
      const it = n.item;
      const tex = this.getTexture(it, n.texKey);
      if (!tex) {
        n.sprite.visible = false;
        continue;
      }
      if (n.sprite.texture !== tex) n.sprite.texture = tex;

      const sx = toScreenX(it.cx);
      const sy = toScreenY(it.cy);
      const sw = it.w * ppm;
      const sh = it.h * ppm;
      const pad = Math.max(sw, sh) * 0.65;
      if (sx + pad < -cullMargin || sx - pad > viewW + cullMargin || sy + pad < -cullMargin || sy - pad > viewH + cullMargin) {
        n.sprite.visible = false;
        continue;
      }

      n.sprite.visible = true;
      n.sprite.position.set(sx, sy);
      // Set local unrotated scale directly so PixiJS v8 Container.width/height
      // never distort against the previous frame's rotation matrix.
      n.sprite.scale.set(sw / Math.max(1, tex.width), sh / Math.max(1, tex.height));
      // PIL rotates counter-clockwise (+deg); PixiJS rotates clockwise (-rad).
      n.sprite.rotation = -(it.rotDeg * Math.PI) / 180;

      if (it.layer === 'canopy' || it.layer === 'bush') {
        const rx = it.w * 0.5 + 0.85;
        const ry = it.h * 0.5 + 0.85;
        let overlapped = it.layer === 'bush'
          ? !!n.bush && bushContains(n.bush, selfX, selfY)
          : Math.abs(wrapDelta(selfX - it.cx, MAP_SIZE)) <= rx && Math.abs(wrapDelta(selfY - it.cy, MAP_SIZE)) <= ry;
        if (!overlapped && it.layer === 'canopy') {
          for (let j = 0; j < actors.length; j++) {
            const a = actors[j];
            if (!a.alive) continue;
            if (Math.hypot(wrapDelta(a.x - selfX, MAP_SIZE), wrapDelta(a.y - selfY, MAP_SIZE)) > 14) continue;
            if (Math.abs(wrapDelta(a.x - it.cx, MAP_SIZE)) <= rx * 0.85 && Math.abs(wrapDelta(a.y - it.cy, MAP_SIZE)) <= ry * 0.85) {
              overlapped = true;
              break;
            }
          }
        }
        const targetAlpha = overlapped ? (it.layer === 'canopy' ? 0.28 : 0.42) : 1.0;
        n.alpha += (targetAlpha - n.alpha) * fadeLerp;
        if (Math.abs(targetAlpha - n.alpha) < 0.01) n.alpha = targetAlpha;
        n.sprite.alpha = n.alpha;
      } else {
        n.sprite.alpha = 1.0;
      }
    }
  }

  destroy(): void {
    this.clearNodes();
    for (const sub of this.subTexCache.values()) {
      sub.destroy(false);
    }
    this.subTexCache.clear();
    this.floorLayer.destroy({ children: true });
    this.propLayer.destroy({ children: true });
    this.bushLayer.destroy({ children: true });
    this.canopyLayer.destroy({ children: true });
  }
}
