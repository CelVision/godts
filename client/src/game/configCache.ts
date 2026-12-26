import {
  apiAchievementsCatalog,
  apiConfigCombatMath,
  apiConfigItemIcons,
  apiConfigItems,
  apiConfigMaps,
  apiConfigNpcs,
  apiTitlesCatalog,
} from './api';
import type {
  AchievementsCatalog,
  ClubInfoSummary,
  ConfigCombatMathResponse,
  ConfigItemIconsResponse,
  ConfigItemsResponse,
  ConfigMapsResponse,
  ConfigNpcsResponse,
  RecipeDef,
  ShopCatalog,
  SpecialCraftCatalog,
  TitlesCatalogResponse,
} from './types';

function makeCachedLoader<T>(fetcher: () => Promise<T>): {
  get: () => Promise<T>;
  clear: () => void;
} {
  let cached: T | null = null;
  let hasCache = false;
  let inflight: Promise<T> | null = null;
  return {
    get(): Promise<T> {
      if (hasCache && cached !== null) {
        return Promise.resolve(cached);
      }
      if (!inflight) {
        inflight = fetcher()
          .then((data) => {
            cached = data;
            hasCache = true;
            return data;
          })
          .finally(() => {
            inflight = null;
          });
      }
      return inflight;
    },
    clear(): void {
      cached = null;
      hasCache = false;
    },
  };
}

async function fetchConfigJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const resp = await fetch(url, init);
  if (!resp.ok) {
    throw new Error(`HTTP ${resp.status}`);
  }
  return (await resp.json()) as T;
}

const titlesLoader = makeCachedLoader<TitlesCatalogResponse>(() => apiTitlesCatalog());
const recipesLoader = makeCachedLoader<{ recipes?: RecipeDef[] }>(() =>
  fetchConfigJSON('/api/config/recipes'),
);
const specialCraftLoader = makeCachedLoader<SpecialCraftCatalog | null>(() =>
  fetch('/api/config/special-craft')
    .then((res) => (res.ok ? (res.json() as Promise<SpecialCraftCatalog>) : null))
    .catch(() => null),
);
const shopsLoader = makeCachedLoader<ShopCatalog>(() => fetchConfigJSON('/api/config/shops'));
const clubsLoader = makeCachedLoader<{ clubs?: ClubInfoSummary[]; universalSkills?: any[] }>(() =>
  fetchConfigJSON('/api/config/clubs'),
);
const mapsLoader = makeCachedLoader<ConfigMapsResponse>(() => apiConfigMaps());
const npcsLoader = makeCachedLoader<ConfigNpcsResponse>(() => apiConfigNpcs());
import { setItemIconManifest } from './itemArtRegistry';

const itemsLoader = makeCachedLoader<ConfigItemsResponse>(() => apiConfigItems());
const itemIconsLoader = makeCachedLoader<ConfigItemIconsResponse>(() =>
  apiConfigItemIcons().then((data) => {
    setItemIconManifest(data);
    return data;
  }),
);
const combatMathLoader = makeCachedLoader<ConfigCombatMathResponse>(() => apiConfigCombatMath());

let achCacheKey = '';
let achCacheData: AchievementsCatalog | null = null;
let achInflight: Promise<AchievementsCatalog> | null = null;
let achInflightKey = '';

export function getTitlesCatalog(): Promise<TitlesCatalogResponse> {
  return titlesLoader.get();
}

export function getAchievementsCatalog(token?: string): Promise<AchievementsCatalog> {
  const key = token ? `auth:${token.slice(-16)}` : 'anon';
  if (achCacheData && achCacheKey === key) {
    return Promise.resolve(achCacheData);
  }
  if (achInflight && achInflightKey === key) {
    return achInflight;
  }
  achInflightKey = key;
  achInflight = apiAchievementsCatalog(token)
    .then((data) => {
      achCacheKey = key;
      achCacheData = data;
      return data;
    })
    .finally(() => {
      if (achInflightKey === key) {
        achInflight = null;
      }
    });
  return achInflight;
}

export function invalidateAchievementsCatalogCache(): void {
  achCacheKey = '';
  achCacheData = null;
}

export function getRecipesCatalog(): Promise<{ recipes?: RecipeDef[] }> {
  return recipesLoader.get();
}

const sceneLayoutCache = new Map<string, unknown>();
const sceneLayoutInflight = new Map<string, Promise<unknown>>();

export function loadSceneLayout<T>(templateId: string): Promise<T | null> {
  if (!templateId) return Promise.resolve(null);
  if (sceneLayoutCache.has(templateId)) {
    return Promise.resolve(sceneLayoutCache.get(templateId) as T | null);
  }
  const existing = sceneLayoutInflight.get(templateId);
  if (existing) return existing as Promise<T | null>;
  const p = fetchConfigJSON<T>(`/assets/scene_layouts/${encodeURIComponent(templateId)}.json`, { cache: 'no-cache' })
    .then((data) => {
      sceneLayoutCache.set(templateId, data);
      return data;
    })
    .catch(() => {
      sceneLayoutCache.set(templateId, null);
      return null;
    })
    .finally(() => {
      sceneLayoutInflight.delete(templateId);
    });
  sceneLayoutInflight.set(templateId, p);
  return p;
}

export function getSpecialCraftCatalog(): Promise<SpecialCraftCatalog | null> {
  return specialCraftLoader.get();
}

export function getShopsCatalog(): Promise<ShopCatalog> {
  return shopsLoader.get();
}

export function getClubsCatalog(): Promise<{ clubs?: ClubInfoSummary[]; universalSkills?: any[] }> {
  return clubsLoader.get();
}

export function getConfigMaps(): Promise<ConfigMapsResponse> {
  return mapsLoader.get();
}

export function getConfigNpcs(): Promise<ConfigNpcsResponse> {
  return npcsLoader.get();
}

export function getConfigItems(): Promise<ConfigItemsResponse> {
  return itemsLoader.get();
}

export function getConfigItemIcons(): Promise<ConfigItemIconsResponse> {
  return itemIconsLoader.get();
}

export function invalidateItemIconsCache(): void {
  itemIconsLoader.clear();
}

export function getConfigCombatMath(): Promise<ConfigCombatMathResponse> {
  return combatMathLoader.get();
}
