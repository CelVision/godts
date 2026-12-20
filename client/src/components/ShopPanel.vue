<template>
  <div class="space-y-2">
    <div
      class="p-2.5 border text-xs rounded-xs"
      :class="snap.self.inShopMap ? 'bg-[#12221a] border-[#98fb98]/50 text-[#98fb98]' : 'bg-rose-950/40 border-rose-700/60 text-rose-300'"
    >
      {{
        snap.self.inShopMap
          ? `当前区域已接入常磐补给商店｜持有金钱 ￥${snap.self.money ?? 0}（每次交易耗时 0.6s 短读条）`
          : '当前地图无商店！请先通过「区域传送」前往无月之影或带有商店标记的区域。'
      }}
    </div>

    <!-- Original unmerged category tabs -->
    <div class="flex flex-wrap gap-1.5">
      <button
        v-for="cat in shop?.categories ?? []"
        :key="cat.kind"
        type="button"
        class="dts-btn !py-1 !px-2 text-xs"
        :class="{ active: shopCat === cat.kind }"
        @click="shopCat = cat.kind"
      >{{ cat.name }}</button>
    </div>

    <div class="space-y-1.5">
      <div
        v-for="entry in filteredShopItems"
        :key="entry.origIdx"
        class="flex items-center justify-between gap-2 p-2.5 border"
        :class="entry.locked || entry.soldOut ? 'bg-[#0b0d12] border-[#222836] opacity-75' : 'bg-[#0e1118] border-[#2c3342]'"
      >
        <div class="min-w-0">
          <div class="font-bold text-slate-100 flex items-center gap-1.5 flex-wrap">
            <span class="text-xs px-1 py-0.2 bg-[#14231b] border border-[#3b5244] text-[#98fb98] font-normal">
              {{ itemKindLabel(entry.it.item.kind) }}
            </span>
            <span>{{ entry.it.item.name }}</span>
            <span class="text-slate-300 font-normal text-xs font-mono">
              效{{ entry.it.item.effect }}/耐{{ formatDurability(entry.it.item.stack, entry.it.item.kind) }}
            </span>
            <span
              v-for="fl in formatItemFlags(entry.it.item.flags)"
              :key="'sf-' + entry.origIdx + '-' + fl.code"
              class="px-1 py-0.2 text-[10px] bg-[#1a2234] border border-[#475569] text-cyan-200 font-normal"
            >{{ fl.label }}</span>
            <span
              v-if="entry.locked"
              class="px-1 py-0.2 text-[10px] bg-amber-950/70 border border-amber-500/50 text-amber-300 font-normal font-mono"
            >{{ entry.it.area }}禁开放</span>
            <span
              v-if="entry.hasStockInfo"
              class="px-1 py-0.2 text-[10px] font-mono font-normal border"
              :class="entry.soldOut ? 'bg-rose-950/70 border-rose-500/50 text-rose-300' : 'bg-slate-900 border-slate-700 text-slate-300'"
            >{{ entry.soldOut ? '售罄' : `余 ${entry.stock}` }}</span>
          </div>
          <div class="text-xs text-amber-300 font-mono">
            单价: ￥{{ entry.it.price }}
            <template v-if="shopQtyFor(entry) > 1">
              ｜合计: <b class="text-amber-200">￥{{ entry.it.price * shopQtyFor(entry) }}</b>
            </template>
          </div>
        </div>
        <div class="flex items-center gap-1.5 shrink-0">
          <input
            type="number"
            min="1"
            :max="maxShopQtyFor(entry)"
            step="1"
            inputmode="numeric"
            :disabled="entry.locked || entry.soldOut"
            class="w-14 bg-[#0b0e14] border border-[#3b4252] focus:border-[#98fb98] px-1.5 py-1 text-xs font-mono text-center text-slate-100 outline-none disabled:opacity-50"
            :value="shopQtyInput[entry.origIdx] ?? '1'"
            title="购买数量（默认 1，可自定义输入）"
            @click.stop
            @input="onShopQtyInput(entry, ($event.target as HTMLInputElement).value)"
            @blur="normalizeShopQty(entry)"
            @keydown.enter.prevent="submitShopBuy(entry)"
          />
          <button
            type="button"
            class="dts-btn shrink-0"
            :disabled="isBuyDisabled(entry)"
            @click="submitShopBuy(entry)"
          >{{ entry.soldOut ? '售罄' : entry.locked ? '未开放' : '购买' }}</button>
        </div>
      </div>

      <div
        v-if="!filteredShopItems.length"
        class="p-4 text-center text-xs text-slate-500 border border-[#2c3342] bg-[#0c0f15]"
      >
        没有匹配的商店物品
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { formatDurability, formatItemFlags, itemKindLabel } from '../game/itemMeta';
import type { ShopCatalog, WorldSnapshot } from '../game/types';

const props = defineProps<{
  snap: WorldSnapshot;
  shop: ShopCatalog | null;
}>();

const emit = defineEmits<{
  (e: 'buy', itemIdx: number, quantity: number): void;
}>();

const shopCat = ref<number>(1);
const shopQtyInput = reactive<Record<number, string>>({});

watch(
  () => props.shop?.categories,
  (cats) => {
    if (cats?.length && !cats.some((c) => c.kind === shopCat.value)) {
      shopCat.value = cats[0].kind;
    }
  },
  { immediate: true },
);

interface ShopListRow {
  origIdx: number;
  it: ShopCatalog['items'][number];
  stock: number;
  hasStockInfo: boolean;
  soldOut: boolean;
  locked: boolean;
}

const filteredShopItems = computed<ShopListRow[]>(() => {
  const list = props.shop?.items ?? [];
  const stockArr = props.snap.shopStock;
  const isDemo = props.snap.roomMode === 'demo';
  const stage = props.snap.restrictStage ?? 0;
  const out: ShopListRow[] = [];

  for (let i = 0; i < list.length; i++) {
    const it = list[i];
    if (it.kind !== shopCat.value) {
      continue;
    }
    const hasStockInfo = Array.isArray(stockArr) && i < stockArr.length;
    const stock = hasStockInfo ? stockArr![i] : it.num;
    const soldOut = hasStockInfo && stock === 0;
    const locked = !isDemo && it.area > stage;
    out.push({ origIdx: i, it, stock, hasStockInfo, soldOut, locked });
  }
  return out;
});

function isShopItemStackable(it: ShopCatalog['items'][number]['item']): boolean {
  if (!it || (it.stack ?? 0) <= 0) return false;
  const k = it.kind || '';
  if (/^(HH|HS|HB|HR|HM|HT|PH|PS|PB|PR|PM)/.test(k) || k === 'P') return true;
  if (/^(WC|WD|WF|GA|GB|TN)/.test(k)) return true;
  return ['C', 'M', 'V', 'B', 'Y'].includes(k.charAt(0));
}

function maxShopQtyFor(entry: ShopListRow): number {
  const baseMax = isShopItemStackable(entry.it.item) ? 99 : 20;
  if (entry.hasStockInfo && entry.stock >= 0) {
    return Math.max(1, Math.min(baseMax, entry.stock));
  }
  return baseMax;
}

function shopQtyFor(entry: ShopListRow): number {
  const maxQty = maxShopQtyFor(entry);
  const raw = shopQtyInput[entry.origIdx];
  if (raw === undefined || raw === '') return 1;
  const parsed = Number.parseInt(raw, 10);
  if (!Number.isFinite(parsed) || parsed < 1) return 1;
  return Math.min(maxQty, parsed);
}

function onShopQtyInput(entry: ShopListRow, raw: string): void {
  const digits = raw.replace(/\D+/g, '');
  if (!digits) {
    shopQtyInput[entry.origIdx] = '';
    return;
  }
  const parsed = Number.parseInt(digits, 10);
  shopQtyInput[entry.origIdx] = String(Math.min(maxShopQtyFor(entry), Math.max(1, parsed)));
}

function normalizeShopQty(entry: ShopListRow): void {
  shopQtyInput[entry.origIdx] = String(shopQtyFor(entry));
}

function isBuyDisabled(entry: ShopListRow): boolean {
  if (!props.snap.self.inShopMap || entry.locked || entry.soldOut) return true;
  const qty = shopQtyFor(entry);
  if (entry.hasStockInfo && entry.stock >= 0 && qty > entry.stock) return true;
  return (props.snap.self.money ?? 0) < entry.it.price * qty;
}

function submitShopBuy(entry: ShopListRow): void {
  if (isBuyDisabled(entry)) return;
  const qty = shopQtyFor(entry);
  shopQtyInput[entry.origIdx] = String(qty);
  emit('buy', entry.origIdx, qty);
}
</script>
