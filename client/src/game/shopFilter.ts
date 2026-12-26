import { formatItemFlags, itemKindLabel } from './itemMeta';
import type { ShopCatalog } from './types';

export type ShopCatalogEntry = ShopCatalog['items'][number];

export interface ShopFilterOptions {
  /** Pass null/undefined to search across all categories. */
  categoryKind?: number | null;
  keyword?: string;
  onlyBuyable?: boolean;
  shopStock?: number[];
  restrictStage?: number;
  isDemo?: boolean;
}

export interface FilteredShopRow {
  origIdx: number;
  it: ShopCatalogEntry;
  stock: number;
  hasStockInfo: boolean;
  soldOut: boolean;
  locked: boolean;
}

/**
 * Filters shop catalog rows with optional cross-category keyword search
 * (matching item name, Chinese kind label, or flag badge labels) and buyable-only mode.
 */
export function filterShopItems(list: ShopCatalogEntry[], opts: ShopFilterOptions = {}): FilteredShopRow[] {
  const kw = (opts.keyword ?? '').trim().toLowerCase();
  const hasKeyword = kw.length > 0;
  const stockArr = opts.shopStock;
  const isDemo = Boolean(opts.isDemo);
  const stage = opts.restrictStage ?? 0;
  const filterCat = opts.categoryKind !== undefined && opts.categoryKind !== null && !hasKeyword ? opts.categoryKind : null;
  const out: FilteredShopRow[] = [];

  for (let i = 0; i < list.length; i++) {
    const it = list[i];
    if (filterCat !== null && it.kind !== filterCat) {
      continue;
    }
    const hasStockInfo = Array.isArray(stockArr) && i < stockArr.length;
    const stock = hasStockInfo ? stockArr![i] : it.num;
    const soldOut = hasStockInfo && stock === 0;
    const locked = !isDemo && it.area > stage;

    if (opts.onlyBuyable && (locked || soldOut)) {
      continue;
    }

    if (hasKeyword) {
      const nameHit = (it.item.name ?? '').toLowerCase().includes(kw);
      const kindHit = itemKindLabel(it.item.kind).toLowerCase().includes(kw) || (it.item.kind ?? '').toLowerCase().includes(kw);
      const flagHit = formatItemFlags(it.item.flags).some((fl) => fl.label.toLowerCase().includes(kw));
      if (!nameHit && !kindHit && !flagHit) {
        continue;
      }
    }

    out.push({ origIdx: i, it, stock, hasStockInfo, soldOut, locked });
  }
  return out;
}
