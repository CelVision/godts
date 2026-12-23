import { Assets, Container, Sprite, Texture, TilingSprite } from 'pixi.js';
import type { WorldSnapshot } from '../types';
import { MAP_SIZE, wrapDelta } from './math';

interface GroundSpec {
  path: string;
  tileMeters: number;
  isFullMapBase: boolean;
}

const TEMPLATE_GROUND_SPECS: Record<string, GroundSpec> = {
  // Maps 00..21: full 90m x 90m hand-painted torus-wrapped L0 ground_base canvases.
  m00_moonless_shadow: { path: '/assets/tiles/m00_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m01_terminus: { path: '/assets/tiles/m01_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m02_rf_school: { path: '/assets/tiles/m02_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m03_snow_town: { path: '/assets/tiles/m03_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m04_solaris: { path: '/assets/tiles/m04_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m05_command: { path: '/assets/tiles/m05_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m06_dream_manor: { path: '/assets/tiles/m06_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m07_clear_pool: { path: '/assets/tiles/m07_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m08_shiraho_shrine: { path: '/assets/tiles/m08_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m09_graveyard: { path: '/assets/tiles/m09_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m10_mesklin: { path: '/assets/tiles/m10_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m11_anti_angel_hq: { path: '/assets/tiles/m11_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m12_summer_town: { path: '/assets/tiles/m12_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m13_trisolaris: { path: '/assets/tiles/m13_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m14_hikarizaka: { path: '/assets/tiles/m14_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m15_moriya_shrine: { path: '/assets/tiles/m15_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m16_viridian_forest: { path: '/assets/tiles/m16_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m17_tokiwadai: { path: '/assets/tiles/m17_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m18_autumn_town: { path: '/assets/tiles/m18_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m19_pokecenter: { path: '/assets/tiles/m19_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m20_spring_town: { path: '/assets/tiles/m20_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  m21_st_gradius: { path: '/assets/tiles/m21_ground_base.png', tileMeters: MAP_SIZE, isFullMapBase: true },
  // Maps 22..34: seamless repeating authored base floor tiles.
  m22_origin_tree: { path: '/assets/tiles/m22_emerald_meadow_grass.png', tileMeters: 15, isFullMapBase: false },
  m23_fantasy_world: { path: '/assets/tiles/m23_desolate_snowfield.png', tileMeters: 15, isFullMapBase: false },
  m24_eternal_world: { path: '/assets/tiles/m24_eternal_sky_mirror.png', tileMeters: 15, isFullMapBase: false },
  m25_fairy_station: { path: '/assets/tiles/m25_fairy_glade_meadow.png', tileMeters: 15, isFullMapBase: false },
  m26_keyblade_graveyard: { path: '/assets/tiles/m26_ochre_wasteland_dust.png', tileMeters: 15, isFullMapBase: false },
  m27_hanabishi_mall: { path: '/assets/tiles/m27_ruined_mall_terrazzo.png', tileMeters: 15, isFullMapBase: false },
  m28_fargo_base: { path: '/assets/tiles/m28_fargo_ruined_floor.png', tileMeters: 15, isFullMapBase: false },
  m29_kazamatsuri_forest: { path: '/assets/tiles/m29_kazamatsuri_moss_floor.png', tileMeters: 15, isFullMapBase: false },
  m30_angel_hangar: { path: '/assets/tiles/m30_hangar_steel_grating.png', tileMeters: 15, isFullMapBase: false },
  m31_wadamachi_lab: { path: '/assets/tiles/m31_institute_lawn_paving.png', tileMeters: 15, isFullMapBase: false },
  m32_scp_facility: { path: '/assets/tiles/m32_scp_sterile_corridor.png', tileMeters: 15, isFullMapBase: false },
  m33_daisy_hill: { path: '/assets/tiles/m33_white_daisy_sea.png', tileMeters: 15, isFullMapBase: false },
  m34_valhalla: { path: '/assets/tiles/m34_valhalla_marble_plaza.png', tileMeters: 15, isFullMapBase: false },
};

interface OverlayPatch {
  path: string;
  x: number;
  y: number;
  w: number;
  h: number;
  tileMeters: number;
}

// All 35 maps (m00..m34) author floor decals & room pads directly in L4 outdoorEntities / ExactScenePass (single source of truth).
const TEMPLATE_FLOOR_OVERLAYS: Record<string, OverlayPatch[]> = {};

/**
 * Renders the active template's authored L0 ground_base canvas (or seamless floor tile)
 * aligned strictly to world torus coordinates [0..90). Mounted above the generic biome
 * ground and below waterPass so alpha=0 cutouts in m04/m07/m08/m10/m12/m13/m15 reveal
 * scrolling animated water and footstep ripples underneath.
 */
export class GroundBasePass {
  public readonly root = new Container();
  private readonly baseTiling = new TilingSprite({ texture: Texture.EMPTY, width: 1280, height: 720 });
  private readonly overlayLayer = new Container();
  private readonly texCache = new Map<string, Texture | 'loading' | null>();
  private readonly overlayNodes = new Map<string, TilingSprite | Sprite>();
  private lastTemplateId = '';

  constructor() {
    this.baseTiling.anchor.set(0.5);
    this.baseTiling.visible = false;
    this.root.addChild(this.baseTiling);
    this.root.addChild(this.overlayLayer);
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

  private clearOverlays(): void {
    for (const node of this.overlayNodes.values()) node.destroy();
    this.overlayNodes.clear();
  }

  /** Reports whether this snapshot has a loaded full 90x90 baked ground_base image. */
  hasFullMapBase(snap: WorldSnapshot): boolean {
    const tid = snap.templateId ?? '';
    const spec = TEMPLATE_GROUND_SPECS[tid];
    return !!(spec && spec.isFullMapBase && this.texCache.get(spec.path) instanceof Texture);
  }

  /** Reports whether base canvas and overlay patch textures for this template finished loading. */
  isSettled(snap: WorldSnapshot): boolean {
    const tid = snap.templateId ?? '';
    const spec = TEMPLATE_GROUND_SPECS[tid];
    if (!spec) return true;
    if (this.texCache.get(spec.path) === 'loading' || this.texCache.get(spec.path) === undefined) return false;
    const patches = TEMPLATE_FLOOR_OVERLAYS[tid] ?? [];
    for (let i = 0; i < patches.length; i++) {
      const state = this.texCache.get(patches[i].path);
      if (state === 'loading' || state === undefined) return false;
    }
    return true;
  }

  render(
    snap: WorldSnapshot,
    camX: number,
    camY: number,
    unwrappedCamX: number,
    unwrappedCamY: number,
    ppm: number,
    viewW: number,
    viewH: number,
  ): void {
    const tid = snap.templateId ?? '';
    if (tid !== this.lastTemplateId) {
      this.clearOverlays();
      this.lastTemplateId = tid;
    }

    const spec = TEMPLATE_GROUND_SPECS[tid];
    if (!spec) {
      this.baseTiling.visible = false;
      return;
    }

    const tex = this.getTexture(spec.path);
    if (!tex) {
      this.baseTiling.visible = false;
      return;
    }

    this.baseTiling.visible = true;
    if (this.baseTiling.texture !== tex) this.baseTiling.texture = tex;
    this.baseTiling.width = Math.max(viewW, 64);
    this.baseTiling.height = Math.max(viewH, 64);
    this.baseTiling.position.set(viewW * 0.5, viewH * 0.5);

    const tileScale = (spec.tileMeters * ppm) / Math.max(1, tex.width);
    this.baseTiling.tileScale.set(tileScale, tileScale);
    if (spec.isFullMapBase) {
      // Align world (0,0) precisely to the top-left corner of the 90m x 90m base tile.
      const ox = viewW * 0.5 - camX * ppm;
      const oy = viewH * 0.5 - camY * ppm;
      this.baseTiling.tilePosition.set(ox, oy);
    } else {
      this.baseTiling.tilePosition.set(-unwrappedCamX * ppm, -unwrappedCamY * ppm);
    }

    const patches = TEMPLATE_FLOOR_OVERLAYS[tid] ?? [];
    for (let i = 0; i < patches.length; i++) {
      const p = patches[i];
      const ptex = this.getTexture(p.path);
      if (!ptex) continue;
      const key = `${tid}_${i}`;
      let node = this.overlayNodes.get(key);
      const sx = viewW * 0.5 + wrapDelta(p.x + p.w * 0.5 - camX, MAP_SIZE) * ppm - (p.w * ppm) * 0.5;
      const sy = viewH * 0.5 + wrapDelta(p.y + p.h * 0.5 - camY, MAP_SIZE) * ppm - (p.h * ppm) * 0.5;
      const sw = p.w * ppm;
      const sh = p.h * ppm;

      if (p.tileMeters > 0) {
        if (!(node instanceof TilingSprite)) {
          node = new TilingSprite({ texture: ptex, width: sw, height: sh });
          this.overlayLayer.addChild(node);
          this.overlayNodes.set(key, node);
        }
        node.position.set(sx, sy);
        node.width = sw;
        node.height = sh;
        const sc = (p.tileMeters * ppm) / Math.max(1, ptex.width);
        node.tileScale.set(sc, sc);
        node.tilePosition.set(0, 0);
      } else {
        if (!(node instanceof Sprite)) {
          node = new Sprite(ptex);
          node.anchor.set(0.5);
          this.overlayLayer.addChild(node);
          this.overlayNodes.set(key, node);
        }
        node.position.set(sx + sw * 0.5, sy + sh * 0.5);
        node.width = sw;
        node.height = sh;
      }
    }
  }

  destroy(): void {
    this.clearOverlays();
    this.baseTiling.destroy();
    this.overlayLayer.destroy({ children: true });
    this.root.destroy({ children: true });
  }
}
