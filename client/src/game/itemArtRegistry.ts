import { Texture } from 'pixi.js';
import { ref } from 'vue';
import {
  getWeaponSpriteMeta,
  resolveItemIconKey,
  type ItemIconKey,
  type SpriteRegistry,
  type WeaponSpriteMeta,
} from './assets';
import type {
  ConfigItemIconsResponse,
  PublicItemIconEntry,
  PublicProjectileSpriteEntry,
} from './types';

export interface ItemArtRef {
  iconId?: string;
  templateId?: string;
  originName?: string;
  name?: string;
  kind?: string;
  weaponClass?: string;
}

let activeManifest: ConfigItemIconsResponse | null = null;
const loadingAssetUrls = new Set<string>();
const failedAssetUrls = new Set<string>();

/** Reactive counter bumped whenever the item icon manifest updates so DOM tiles re-render automatically. */
export const itemArtManifestVersion = ref(0);

export function setItemIconManifest(manifest: ConfigItemIconsResponse | null): void {
  activeManifest = manifest;
  failedAssetUrls.clear();
  itemArtManifestVersion.value++;
}

export function getItemIconManifest(): ConfigItemIconsResponse | null {
  return activeManifest;
}

export function resolveCustomIconId(item: ItemArtRef): string {
  if (!activeManifest) return '';
  if (item.iconId && activeManifest.icons[item.iconId]) {
    return item.iconId;
  }
  if (item.templateId) {
    const mapped = activeManifest.templateToIcon[item.templateId];
    if (mapped && activeManifest.icons[mapped]) return mapped;
  }
  const orig = item.originName?.trim();
  if (orig) {
    const mapped = activeManifest.nameToIcon[orig];
    if (mapped && activeManifest.icons[mapped]) return mapped;
  }
  const nm = item.name?.trim();
  if (nm) {
    const mapped = activeManifest.nameToIcon[nm];
    if (mapped && activeManifest.icons[mapped]) return mapped;
  }
  return '';
}

export function resolveCustomIconEntry(item: ItemArtRef): PublicItemIconEntry | null {
  const id = resolveCustomIconId(item);
  if (!id || !activeManifest) return null;
  return activeManifest.icons[id] ?? null;
}

export function resolveItemAssetUrl(item: ItemArtRef, preferWorld = false): string {
  // Touch reactive version so Vue computed/templates re-evaluate once manifest loads.
  void itemArtManifestVersion.value;
  const entry = resolveCustomIconEntry(item);
  if (entry) {
    const rel = preferWorld && entry.worldAsset ? entry.worldAsset : entry.asset;
    if (rel) return `/assets/${rel}`;
  }
  return `/assets/items/${resolveItemIconKey(item)}.png`;
}

export function resolveWorldOnlyAssetUrl(item: ItemArtRef): string {
  const entry = resolveCustomIconEntry(item);
  if (entry?.worldAsset) {
    return `/assets/${entry.worldAsset}`;
  }
  return '';
}

export function resolveCustomWeaponSpriteMeta(
  item: ItemArtRef,
  fallbackKey: ItemIconKey,
): WeaponSpriteMeta {
  const base = getWeaponSpriteMeta(fallbackKey);
  const custom = resolveCustomIconEntry(item)?.spriteMeta;
  if (!custom) return base;
  return {
    nativeAngle: custom.nativeAngle ?? base.nativeAngle,
    anchorX: custom.anchorX ?? base.anchorX,
    anchorY: custom.anchorY ?? base.anchorY,
    lengthSpan: custom.lengthSpan ?? base.lengthSpan,
    groundRotation: custom.groundRotation ?? base.groundRotation,
  };
}

export function getOrLoadCustomTexture(reg: SpriteRegistry, assetUrl: string): Texture | null {
  if (!assetUrl) return null;
  const cached = reg.customTextures.get(assetUrl);
  if (cached) return cached;
  if (loadingAssetUrls.has(assetUrl) || failedAssetUrls.has(assetUrl)) return null;

  loadingAssetUrls.add(assetUrl);
  const img = new Image();
  img.crossOrigin = 'anonymous';
  img.onload = () => {
    try {
      const tex = Texture.from(img);
      tex.source.autoGenerateMipmaps = false;
      tex.source.scaleMode = 'linear';
      reg.customTextures.set(assetUrl, tex);
    } catch {
      failedAssetUrls.add(assetUrl);
    } finally {
      loadingAssetUrls.delete(assetUrl);
    }
  };
  img.onerror = () => {
    failedAssetUrls.add(assetUrl);
    loadingAssetUrls.delete(assetUrl);
  };
  img.src = assetUrl;
  return null;
}

/**
 * Resolves a PixiJS texture for an item/weapon: triggers lazy WebP loading if a custom
 * icon exists, while returning the preloaded 38-class fallback immediately on frame 0.
 */
export function getOrLoadItemTexture(
  reg: SpriteRegistry,
  item: ItemArtRef,
  preferWorld = false,
): Texture | null {
  const entry = resolveCustomIconEntry(item);
  if (entry) {
    const rel = preferWorld && entry.worldAsset ? entry.worldAsset : entry.asset;
    if (rel) {
      const custom = getOrLoadCustomTexture(reg, `/assets/${rel}`);
      if (custom) return custom;
    }
  }
  const fallbackKey = resolveItemIconKey(item);
  return reg.itemIcons[fallbackKey] ?? null;
}

export function getOrLoadProjectileSprite(
  reg: SpriteRegistry,
  spriteKey?: string,
): { texture: Texture; meta: PublicProjectileSpriteEntry } | null {
  if (!spriteKey || !activeManifest) return null;
  const meta = activeManifest.projectiles[spriteKey];
  if (!meta?.asset) return null;
  const texture = getOrLoadCustomTexture(reg, `/assets/${meta.asset}`);
  if (!texture) return null;
  return { texture, meta };
}
