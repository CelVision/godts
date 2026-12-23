import type { Texture } from 'pixi.js';
import type { SpriteRegistry } from '../assets';

export type PrefabLayerSlot =
  | 'scenery'
  | 'prop'
  | 'telegraph'
  | 'actorGround'
  | 'actorHud'
  | 'swing'
  | 'fx'
  | 'screenFx';

export type PrefabCategory =
  | 'burst'
  | 'swing'
  | 'prop'
  | 'projectile'
  | 'actorAura'
  | 'scenery'
  | 'screenFx';

export interface PrefabPartDef {
  layer: PrefabLayerSlot;
  textureKey: string;
  anchorX?: number;
  anchorY?: number;
  scale?: number;
  tint?: number;
  alpha?: number;
  blendMode?: 'normal' | 'add' | 'multiply';
  rotationOffset?: number;
}

export interface PrefabDef {
  id: string;
  category: PrefabCategory;
  durationMs?: number;
  parts: readonly PrefabPartDef[];
}

export interface SceneryPrefabStyle {
  id: string;
  textureKey?: string;
  fill: number;
  fillAlpha: number;
  stroke: number;
  strokeWidth: number;
  strokeAlpha: number;
  tint?: number;
  gridSpacingMul?: number;
  gridAlpha?: number;
  cornerRadius?: number;
  animatedSpin?: number;
  tileScrollX?: number;
  tileScrollY?: number;
}

export interface CoverPrefabStyle {
  id: string;
  textureKey: string;
  shadowAlpha?: number;
  tint?: number;
}

/**
 * Resolve a declarative texture key (e.g. `vfx.explosionFire`, `arch.floor.wood`,
 * `biome.cover.school_urban`, `prop.chest`) against the live SpriteRegistry.
 */
export function resolvePrefabTexture(reg: SpriteRegistry, key: string): Texture | null {
  switch (key) {
    case 'prop.chest':
      return reg.chestSupply;
    case 'prop.corpse':
      return reg.propCorpse;
    case 'prop.bushH':
      return reg.grassBushPatch;
    case 'prop.bushV':
      return reg.grassBushPatchV;
    case 'vfx.explosionFire':
      return reg.vfxExplosionFire;
    case 'vfx.explosionRing':
      return reg.vfxExplosionRing;
    case 'vfx.splashBurst':
      return reg.vfxSplashBurst;
    case 'vfx.shockRipple':
      return reg.vfxShockRipple;
    case 'aim.lobRing':
      return reg.aimLobRing;
    case 'aim.chargeArc':
      return reg.aimChargeArc;
    case 'aim.scopeLens':
      return reg.aimScopeLens;
    case 'aim.mineRing':
      return reg.aimMineRing;
    case 'weather.mistPuff':
      return reg.weatherMistPuff;
    case 'weather.cloudEdge':
      return reg.weatherCloudEdge;
    case 'weather.sunbeam':
      return reg.weatherSunbeam;
    case 'weather.lightningArc':
      return reg.weatherLightningArc;
    case 'weather.orbGlow':
      return reg.weatherOrbGlow;
    default:
      break;
  }

  if (key.startsWith('arch.floor.')) {
    const k = key.slice('arch.floor.'.length) as keyof SpriteRegistry['archFloors'];
    return reg.archFloors[k] ?? null;
  }
  if (key.startsWith('arch.wall.')) {
    const k = key.slice('arch.wall.'.length) as keyof SpriteRegistry['archWalls'];
    return reg.archWalls[k] ?? null;
  }
  if (key.startsWith('arch.pillar.')) {
    const k = key.slice('arch.pillar.'.length) as keyof SpriteRegistry['archPillars'];
    return reg.archPillars[k] ?? null;
  }
  if (key.startsWith('arch.prop.')) {
    const k = key.slice('arch.prop.'.length) as keyof SpriteRegistry['archProps'];
    return reg.archProps[k] ?? null;
  }
  if (key.startsWith('biome.cover.')) {
    const k = key.slice('biome.cover.'.length) as keyof SpriteRegistry['biomeCovers'];
    return reg.biomeCovers[k] ?? reg.coverCrate;
  }
  if (key.startsWith('biome.ground.')) {
    const k = key.slice('biome.ground.'.length) as keyof SpriteRegistry['biomeGrounds'];
    return reg.biomeGrounds[k] ?? reg.groundMoonless;
  }
  if (key.startsWith('reticle.')) {
    const k = key.slice('reticle.'.length) as keyof SpriteRegistry['reticles'];
    return reg.reticles[k] ?? null;
  }
  return null;
}

const DEFAULT_PREFABS: readonly PrefabDef[] = [
  // Burst / Explosion VFX prefabs (used by CombatFxPass in B2+)
  {
    id: 'burst.explosion',
    category: 'burst',
    durationMs: 360,
    parts: [
      { layer: 'fx', textureKey: 'vfx.explosionFire', blendMode: 'add', tint: 0xf97316, alpha: 1 },
      { layer: 'fx', textureKey: 'vfx.explosionRing', blendMode: 'add', tint: 0xf97316, alpha: 0.9 },
    ],
  },
  {
    id: 'burst.splash',
    category: 'burst',
    durationMs: 280,
    parts: [
      { layer: 'fx', textureKey: 'vfx.splashBurst', blendMode: 'add', tint: 0xfb923c, alpha: 1 },
      { layer: 'fx', textureKey: 'vfx.explosionRing', blendMode: 'add', tint: 0xfb923c, alpha: 0.85 },
    ],
  },
  {
    id: 'burst.ripple.song',
    category: 'burst',
    durationMs: 650,
    parts: [
      { layer: 'fx', textureKey: 'vfx.shockRipple', blendMode: 'normal', tint: 0xf472b6, alpha: 0.9 },
    ],
  },
  {
    id: 'burst.ripple.wf_charge',
    category: 'burst',
    durationMs: 650,
    parts: [
      { layer: 'fx', textureKey: 'vfx.shockRipple', blendMode: 'add', tint: 0xfacc15, alpha: 0.95 },
    ],
  },
  // Prop / Device prefabs (used by PropDevicePass in B3+)
  {
    id: 'prop.chest_large',
    category: 'prop',
    parts: [
      { layer: 'prop', textureKey: 'prop.chest', tint: 0xffe49e, scale: 1.75, alpha: 1 },
    ],
  },
  {
    id: 'prop.chest_small',
    category: 'prop',
    parts: [
      { layer: 'prop', textureKey: 'prop.chest', tint: 0xa5f3fc, scale: 1.2, alpha: 1 },
    ],
  },
  // Scene container prefabs (LootPrefab L3: distinct placeholders until bespoke container art lands in #35/L4)
  {
    id: 'container.med_cabinet',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0x86efac, scale: 1.55, alpha: 1 }],
  },
  {
    id: 'container.street_stall',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xfdba74, scale: 1.85, alpha: 1 }],
  },
  {
    id: 'container.shelf',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xfde68a, scale: 1.65, alpha: 1 }],
  },
  {
    id: 'container.weapon_rack',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xfca5a5, scale: 1.7, alpha: 1 }],
  },
  {
    id: 'container.gun_rack',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0x93c5fd, scale: 1.7, alpha: 1 }],
  },
  {
    id: 'container.armor_rack',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xc4b5fd, scale: 1.6, alpha: 1 }],
  },
  {
    id: 'container.ammo_crate',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xfbbf24, scale: 1.35, alpha: 1 }],
  },
  {
    id: 'container.locker',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xcbd5e1, scale: 1.5, alpha: 1 }],
  },
  {
    id: 'container.safe',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xf59e0b, scale: 1.55, alpha: 1 }],
  },
  {
    id: 'container.cardboard_box',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0xd6b08c, scale: 1.12, alpha: 1 }],
  },
  {
    id: 'container.trash_can',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0x94a3b8, scale: 1.0, alpha: 1 }],
  },
  {
    id: 'container.storage_crate',
    category: 'prop',
    parts: [{ layer: 'prop', textureKey: 'prop.chest', tint: 0x67e8f9, scale: 1.3, alpha: 1 }],
  },
  {
    id: 'prop.corpse',
    category: 'prop',
    parts: [
      { layer: 'prop', textureKey: 'prop.corpse', scale: 1.0, alpha: 1 },
    ],
  },
  // Telegraph prefabs (used by ProjectilePass)
  {
    id: 'telegraph.mine_ring',
    category: 'projectile',
    parts: [
      { layer: 'telegraph', textureKey: 'aim.mineRing', blendMode: 'add', tint: 0xf87171, alpha: 0.56 },
    ],
  },
  {
    id: 'telegraph.lob_ring',
    category: 'projectile',
    parts: [
      { layer: 'telegraph', textureKey: 'aim.lobRing', blendMode: 'add', tint: 0xfde68a, alpha: 0.72 },
    ],
  },
  // Scenery landmark prefabs (used by StaticWorldPass in B4+)
  {
    id: 'scenery.torii_gate',
    category: 'scenery',
    parts: [
      { layer: 'scenery', textureKey: 'arch.prop.torii', alpha: 0.96 },
    ],
  },
  {
    id: 'scenery.runic_circle',
    category: 'scenery',
    parts: [
      { layer: 'scenery', textureKey: 'arch.prop.runic_circle', alpha: 0.82 },
    ],
  },
  // Actor aura markers (used by ActorPass in B3+)
  {
    id: 'aura.boss',
    category: 'actorAura',
    parts: [
      { layer: 'actorGround', textureKey: 'aim.lobRing', blendMode: 'add', tint: 0xf43f5e, alpha: 0.55 },
    ],
  },
  // Screen-space interference prefabs (used by ScreenFxPass in B4+)
  {
    id: 'screenfx.flash_white',
    category: 'screenFx',
    durationMs: 420,
    parts: [
      { layer: 'screenFx', textureKey: 'weather.orbGlow', blendMode: 'add', tint: 0xffffff, alpha: 0.48 },
    ],
  },
  {
    id: 'screenfx.vision_vignette',
    category: 'screenFx',
    durationMs: 1200,
    parts: [
      { layer: 'screenFx', textureKey: 'weather.mistPuff', blendMode: 'multiply', tint: 0x090d16, alpha: 0.85 },
    ],
  },
];

export const SCENERY_PREFAB_STYLES: Readonly<Record<string, SceneryPrefabStyle>> = {
  plaza: { id: 'plaza', fill: 0x273244, fillAlpha: 0.65, stroke: 0x64748b, strokeWidth: 2, strokeAlpha: 0.52, gridSpacingMul: 4, gridAlpha: 0.2 },
  snow_plaza: { id: 'snow_plaza', fill: 0x334155, fillAlpha: 0.65, stroke: 0x93c5fd, strokeWidth: 2, strokeAlpha: 0.52, gridSpacingMul: 4, gridAlpha: 0.2 },
  ruin_pad: { id: 'ruin_pad', fill: 0x292524, fillAlpha: 0.65, stroke: 0x78716c, strokeWidth: 2, strokeAlpha: 0.52, gridSpacingMul: 4, gridAlpha: 0.2 },
  floor_wood: { id: 'floor_wood', textureKey: 'arch.floor.wood', fill: 0x2c241d, fillAlpha: 0.88, stroke: 0x5c4738, strokeWidth: 1.5, strokeAlpha: 0.45, gridSpacingMul: 1.4, gridAlpha: 0.24 },
  floor_shrine: { id: 'floor_shrine', textureKey: 'arch.floor.wood', tint: 0xf5d0c5, fill: 0x3b1d1a, fillAlpha: 0.88, stroke: 0xd97706, strokeWidth: 1.5, strokeAlpha: 0.45, gridSpacingMul: 1.4, gridAlpha: 0.24 },
  floor_metal: { id: 'floor_metal', textureKey: 'arch.floor.metal', fill: 0x162230, fillAlpha: 0.88, stroke: 0x22d3ee, strokeWidth: 1.5, strokeAlpha: 0.45, gridSpacingMul: 2.5, gridAlpha: 0.16 },
  floor_stone: { id: 'floor_stone', textureKey: 'arch.floor.tile', tint: 0xcbd5e1, fill: 0x252830, fillAlpha: 0.88, stroke: 0x64748b, strokeWidth: 1.5, strokeAlpha: 0.45, gridSpacingMul: 2.5, gridAlpha: 0.24 },
  floor_tile: { id: 'floor_tile', textureKey: 'arch.floor.tile', fill: 0x283142, fillAlpha: 0.88, stroke: 0x4b5c78, strokeWidth: 1.5, strokeAlpha: 0.45, gridSpacingMul: 2.5, gridAlpha: 0.24 },
  water_pond: { id: 'water_pond', textureKey: 'arch.floor.water', fill: 0x0c4a6e, fillAlpha: 0.88, stroke: 0x38bdf8, strokeWidth: 2.2, strokeAlpha: 0.65, cornerRadius: 4, tileScrollX: 0.45, tileScrollY: 0.35 },
  torii_gate: { id: 'torii_gate', textureKey: 'arch.prop.torii', fill: 0xdc2626, fillAlpha: 0.94, stroke: 0x450a0a, strokeWidth: 1.5, strokeAlpha: 0.9 },
  runic_circle: { id: 'runic_circle', textureKey: 'arch.prop.runic_circle', fill: 0x090d1a, fillAlpha: 0.72, stroke: 0x2dd4bf, strokeWidth: 1.8, strokeAlpha: 0.46, animatedSpin: 0.14 },
};

export const COVER_PREFAB_STYLES: Readonly<Record<string, CoverPrefabStyle>> = {
  school_desk: { id: 'school_desk', textureKey: 'biome.cover.school_urban' },
  forest_stone: { id: 'forest_stone', textureKey: 'biome.cover.daisy_forest' },
  shrine_pillar: { id: 'shrine_pillar', textureKey: 'biome.cover.shrine_eastern' },
  scifi_unit: { id: 'scifi_unit', textureKey: 'biome.cover.scifi_facility' },
  snow_bench: { id: 'snow_bench', textureKey: 'biome.cover.snow_frost' },
  grave_monolith: { id: 'grave_monolith', textureKey: 'biome.cover.wasteland_grave' },
};

/**
 * Lightweight declarative Prefab registry.
 * Maps string `prefabId`s to layer-split visual part definitions so content
 * additions do not require editing core render loops and can later map 1:1 to
 * `/dev` editors or Unity/Godot prefabs.
 */
export class PrefabRegistry {
  private readonly defs = new Map<string, PrefabDef>();

  constructor(initial: readonly PrefabDef[] = DEFAULT_PREFABS) {
    for (const def of initial) {
      this.defs.set(def.id, def);
    }
  }

  register(def: PrefabDef): void {
    this.defs.set(def.id, def);
  }

  get(id: string): PrefabDef | undefined {
    return this.defs.get(id);
  }

  has(id: string): boolean {
    return this.defs.has(id);
  }

  listByCategory(category: PrefabCategory): PrefabDef[] {
    const out: PrefabDef[] = [];
    for (const def of this.defs.values()) {
      if (def.category === category) out.push(def);
    }
    return out;
  }

  size(): number {
    return this.defs.size;
  }
}
