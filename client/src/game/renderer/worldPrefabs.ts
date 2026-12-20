/**
 * Declarative terrain, wall, pillar, tree, and cover prefab tables.
 * Decouples StaticWorldPass from hardcoded switch statements so new map
 * landmarks, biome props, and interactive devices (#26) register cleanly as data.
 */

export interface WallPrefabStyle {
  id: string;
  textureKey: string;
  fallbackTextureKey: string;
  tint: number;
  body: number;
  top: number;
  edge: number;
}

export interface PillarPrefabStyle {
  id: string;
  textureKey: string;
  fill: number;
  rim: number;
}

export interface TreePrefabStyle {
  id: string;
  textureKey: string;
  leafOuter: number;
  leafInner: number;
}

export interface FloorPrefabStyle {
  id: string;
  textureKey: string;
  tint: number;
  fill: number;
  lineCol: number;
  spacingMul: number;
  gridAlpha: number;
  horizontalOnly?: boolean;
}

export const FLOOR_PREFAB_STYLES: Readonly<Record<string, FloorPrefabStyle>> = {
  floor_wood: { id: 'floor_wood', textureKey: 'arch.floor.wood', tint: 0xffffff, fill: 0x2c241d, lineCol: 0x5c4738, spacingMul: 1.4, gridAlpha: 0.24, horizontalOnly: true },
  floor_shrine: { id: 'floor_shrine', textureKey: 'arch.floor.wood', tint: 0xf5d0c5, fill: 0x3b1d1a, lineCol: 0xd97706, spacingMul: 1.4, gridAlpha: 0.24 },
  floor_metal: { id: 'floor_metal', textureKey: 'arch.floor.metal', tint: 0xffffff, fill: 0x162230, lineCol: 0x22d3ee, spacingMul: 2.5, gridAlpha: 0.16 },
  floor_stone: { id: 'floor_stone', textureKey: 'arch.floor.tile', tint: 0xcbd5e1, fill: 0x252830, lineCol: 0x64748b, spacingMul: 2.5, gridAlpha: 0.24 },
  floor_tile: { id: 'floor_tile', textureKey: 'arch.floor.tile', tint: 0xffffff, fill: 0x283142, lineCol: 0x4b5c78, spacingMul: 2.5, gridAlpha: 0.24 },
};

export const PLAZA_PREFAB_STYLES: Readonly<Record<string, { fill: number; rim: number }>> = {
  plaza: { fill: 0x273244, rim: 0x64748b },
  snow_plaza: { fill: 0x334155, rim: 0x93c5fd },
  ruin_pad: { fill: 0x292524, rim: 0x78716c },
};

export const ROAD_PREFAB_STYLES: Readonly<Record<string, { base: number; border: number; dashed: boolean }>> = {
  snow: { base: 0x334155, border: 0x64748b, dashed: false },
  dirt: { base: 0x3f2e21, border: 0x6b4f35, dashed: false },
  asphalt: { base: 0x1e293b, border: 0x475569, dashed: true },
};

export const WALL_PREFAB_STYLES: Readonly<Record<string, WallPrefabStyle>> = {
  shrine_wall: { id: 'shrine_wall', textureKey: 'arch.wall.shrine', fallbackTextureKey: 'arch.wall.urban', tint: 0xffffff, body: 0x451a03, top: 0x7c2d12, edge: 0xf87171 },
  scifi_bulkhead: { id: 'scifi_bulkhead', textureKey: 'arch.wall.scifi', fallbackTextureKey: 'arch.wall.urban', tint: 0xffffff, body: 0x1e293b, top: 0x334155, edge: 0x22d3ee },
  snow_wall: { id: 'snow_wall', textureKey: 'arch.wall.urban', fallbackTextureKey: 'arch.wall.urban', tint: 0xe0f2fe, body: 0x334155, top: 0xcbd5e1, edge: 0x7dd3fc },
  ruin_wall: { id: 'ruin_wall', textureKey: 'arch.wall.ruin', fallbackTextureKey: 'arch.wall.urban', tint: 0xffffff, body: 0x44403c, top: 0x57534e, edge: 0xa8a29e },
  moonless_wall: { id: 'moonless_wall', textureKey: 'arch.wall.ruin', fallbackTextureKey: 'arch.wall.scifi', tint: 0xcfd8dc, body: 0x0f172a, top: 0x1e293b, edge: 0x2dd4bf },
  wood_wall: { id: 'wood_wall', textureKey: 'arch.wall.shrine', fallbackTextureKey: 'arch.wall.urban', tint: 0xf5deb3, body: 0x422006, top: 0x713f12, edge: 0xd97706 },
  urban_wall: { id: 'urban_wall', textureKey: 'arch.wall.urban', fallbackTextureKey: 'arch.wall.urban', tint: 0xffffff, body: 0x334155, top: 0x64748b, edge: 0xcbd5e1 },
};

export const PILLAR_PREFAB_STYLES: Readonly<Record<string, PillarPrefabStyle>> = {
  shrine_pillar: { id: 'shrine_pillar', textureKey: 'arch.pillar.shrine', fill: 0x991b1b, rim: 0xfbbf24 },
  grave_monolith: { id: 'grave_monolith', textureKey: 'arch.pillar.grave', fill: 0x57534e, rim: 0xcbd5e1 },
  moonless_wall: { id: 'moonless_wall', textureKey: 'arch.pillar.moonless', fill: 0x475569, rim: 0x2dd4bf },
  stone: { id: 'stone', textureKey: 'arch.pillar.stone', fill: 0x475569, rim: 0xcbd5e1 },
};

export const TREE_PREFAB_STYLES: Readonly<Record<string, TreePrefabStyle>> = {
  sakura: { id: 'sakura', textureKey: 'arch.prop.tree_sakura', leafOuter: 0xf472b6, leafInner: 0xfbcfe8 },
  snow_pine: { id: 'snow_pine', textureKey: 'arch.prop.tree_snow', leafOuter: 0xbae6fd, leafInner: 0xe0f2fe },
  forest: { id: 'forest', textureKey: 'arch.prop.tree_forest', leafOuter: 0x166534, leafInner: 0x22c55e },
};

export const COVER_STYLE_TEXTURE_KEYS: Readonly<Record<string, string>> = {
  school_desk: 'biome.cover.school_urban',
  forest_stone: 'biome.cover.daisy_forest',
  shrine_pillar: 'biome.cover.shrine_eastern',
  scifi_unit: 'biome.cover.scifi_facility',
  snow_bench: 'biome.cover.snow_frost',
  grave_monolith: 'biome.cover.wasteland_grave',
  moonless_wall: 'biome.cover.moonless',
  crate: 'biome.cover.moonless',
};

export const FLOWER_BED_COLORS = [0xfef08a, 0xf9a8d4, 0xf8fafc, 0x93c5fd] as const;

export function resolveFloorPrefab(kind: string, style?: string): FloorPrefabStyle {
  if (kind === 'floor_wood' || kind === 'floor_shrine' || style === 'shrine') {
    return kind === 'floor_shrine' ? FLOOR_PREFAB_STYLES.floor_shrine : FLOOR_PREFAB_STYLES.floor_wood;
  }
  if (kind === 'floor_metal' || style === 'scifi') {
    return FLOOR_PREFAB_STYLES.floor_metal;
  }
  return kind === 'floor_stone' ? FLOOR_PREFAB_STYLES.floor_stone : FLOOR_PREFAB_STYLES.floor_tile;
}

export function resolvePillarStyleKey(style: string | undefined, biomeId: string): string {
  if (style && PILLAR_PREFAB_STYLES[style]) return style;
  if (biomeId === 'shrine_eastern') return 'shrine_pillar';
  if (biomeId === 'wasteland_grave') return 'grave_monolith';
  if (biomeId === 'moonless') return 'moonless_wall';
  return 'stone';
}
