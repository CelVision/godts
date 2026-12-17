<template>
  <div class="space-y-4">
    <div class="subtitle2 border-b border-[#2e5946] pb-1">道具、区域掉落与全服商店货架图鉴</div>

    <!-- 3 Sub-Views Switch + Search -->
    <div class="flex flex-wrap items-center gap-2 text-xs">
      <button
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': subView === 'shop' }"
        @click="subView = 'shop'"
      >商店货架目录 ({{ shopItems.length }})</button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': subView === 'area' }"
        @click="subView = 'area'"
      >区域刷物索引</button>
      <button
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': subView === 'all' }"
        @click="subView = 'all'"
      >全量物品检索 ({{ allItems.length }})</button>
      <input
        v-model.trim="searchQuery"
        type="text"
        placeholder="搜索道具名、类型或属性..."
        class="ml-auto w-full sm:w-64 px-2 py-1 text-xs border border-[#3a4254] bg-[#0d1017]"
        @input="itemPage = 1"
      />
    </div>

    <div v-if="loading" class="text-xs grey py-6 text-center">正在加载物品与商店目录...</div>

    <!-- 1. Shop Catalog -->
    <template v-else-if="subView === 'shop'">
      <div class="flex flex-wrap gap-1.5 text-xs">
        <button
          type="button"
          class="dts-classic-btn"
          :class="{ 'dts-tab-active': shopKindFilter === -1 }"
          @click="shopKindFilter = -1"
        >全部货架</button>
        <button
          v-for="cat in shopCategories"
          :key="cat.kind"
          type="button"
          class="dts-classic-btn"
          :class="{ 'dts-tab-active': shopKindFilter === cat.kind }"
          @click="shopKindFilter = cat.kind"
        >{{ cat.name }}</button>
      </div>

      <div class="overflow-x-auto">
        <table class="dts-table w-full text-xs">
          <thead>
            <tr><td class="b1" colspan="6">商 店 货 架 目 录（共 {{ filteredShopItems.length }} 件）</td></tr>
            <tr>
              <td class="b2">商品名称</td>
              <td class="b2">货架分类</td>
              <td class="b2">类型</td>
              <td class="b2">效果 / 耐久</td>
              <td class="b2">价格 / 库存 / 解锁</td>
              <td class="b2">属性词条</td>
            </tr>
          </thead>
          <tbody>
            <tr v-if="filteredShopItems.length === 0">
              <td class="b3 grey py-6 text-center" colspan="6">未找到匹配的商店商品。</td>
            </tr>
            <tr v-for="(si, idx) in filteredShopItems" :key="`${si.item.name}-${idx}`">
              <td class="b3 yellow b">{{ si.item.name }}</td>
              <td class="b3 whitespace-nowrap">{{ shopCatName(si.kind) }}</td>
              <td class="b3 font-mono">{{ si.item.kind }}</td>
              <td class="b3 font-mono">效{{ si.item.effect }} / 耐{{ si.item.stack < 0 ? '∞' : si.item.stack }}</td>
              <td class="b3 font-mono">
                <span class="gold">{{ si.price }} 元</span>
                <span class="grey mx-1">·</span>
                <span>库存 {{ si.num }}</span>
                <span class="grey mx-1">·</span>
                <span class="clan">{{ si.area }}禁解锁</span>
              </td>
              <td class="b3 text-[11px] evergreen">{{ formatFlags(si.item.flags) || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 2. Area Loot Index -->
    <template v-else-if="subView === 'area'">
      <div class="flex flex-wrap items-center gap-3 text-xs">
        <label class="flex items-center gap-1.5">
          <span class="grey">选择地图：</span>
          <select v-model.number="areaMapId" class="px-2 py-1 border border-[#3a4254] bg-[#0d1017]">
            <option v-for="m in mapsList" :key="m.id" :value="m.id">
              {{ m.id === 99 ? '[99] 全图随机刷新池' : `[${m.id}] ${m.name}` }}
            </option>
          </select>
        </label>
        <label class="flex items-center gap-1.5">
          <span class="grey">禁区阶段：</span>
          <select v-model.number="areaStageFilter" class="px-2 py-1 border border-[#3a4254] bg-[#0d1017]">
            <option :value="-1">全部阶段</option>
            <option v-for="st in [0, 1, 2, 3, 4, 5]" :key="st" :value="st">{{ st }} 禁阶段</option>
          </select>
        </label>
      </div>

      <div class="overflow-x-auto">
        <table class="dts-table w-full text-xs">
          <thead>
            <tr><td class="b1" colspan="5">{{ currentAreaMap?.name || '区域' }} 可拾取掉落索引（{{ filteredAreaSpawns.length }} 项）</td></tr>
            <tr>
              <td class="b2">道具名称</td>
              <td class="b2">类型</td>
              <td class="b2">效果 / 耐久</td>
              <td class="b2">刷新阶段 / 数量</td>
              <td class="b2">属性词条</td>
            </tr>
          </thead>
          <tbody>
            <tr v-if="filteredAreaSpawns.length === 0">
              <td class="b3 grey py-6 text-center" colspan="5">当前筛选条件下暂无地面或箱物刷新。</td>
            </tr>
            <tr v-for="(sp, idx) in filteredAreaSpawns" :key="idx">
              <td class="b3 yellow b">{{ sp.item.name }}</td>
              <td class="b3">{{ sp.item.kindLabel }} ({{ sp.item.kind }})</td>
              <td class="b3 font-mono">效{{ sp.item.effect }} / 耐{{ sp.item.stack < 0 ? '∞' : sp.item.stack }}</td>
              <td class="b3 font-mono clan">{{ sp.areaStage }} 禁 · ×{{ sp.count }}</td>
              <td class="b3 text-[11px] evergreen">{{ formatFlags(sp.item.flags) || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 3. All Items Encyclopedia + Flag Legend -->
    <template v-else>
      <div class="flex flex-wrap items-center gap-1.5 text-xs">
        <button
          v-for="c in itemCatTabs"
          :key="c.key"
          type="button"
          class="dts-classic-btn"
          :class="{ 'dts-tab-active': itemCat === c.key }"
          @click="itemCat = c.key; itemPage = 1"
        >{{ c.label }}</button>
        <button
          type="button"
          class="dts-classic-btn ml-auto"
          @click="showFlagLegend = !showFlagLegend"
        >{{ showFlagLegend ? '隐藏属性代码表' : '查看属性代码对照' }}</button>
      </div>

      <div v-if="showFlagLegend" class="p-3 bg-[#101318] border border-[#2e5946] grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-1.5 text-xs">
        <div v-for="(desc, code) in flagLabels" :key="code" class="flex items-start gap-1.5">
          <span class="font-mono yellow b shrink-0">[{{ code }}]</span>
          <span>{{ desc }}</span>
        </div>
      </div>

      <div class="text-xs grey flex items-center justify-between">
        <span>匹配道具：{{ filteredAllItems.length }} 件</span>
        <span v-if="allTotalPages > 1" class="font-mono">第 {{ itemPage }} / {{ allTotalPages }} 页</span>
      </div>

      <div class="overflow-x-auto">
        <table class="dts-table w-full text-xs">
          <thead>
            <tr><td class="b1" colspan="5">全量道具图鉴与来源</td></tr>
            <tr>
              <td class="b2">名称</td>
              <td class="b2">类目 / 代码</td>
              <td class="b2">效果 / 耐久</td>
              <td class="b2">属性词条</td>
              <td class="b2">获取途径摘要</td>
            </tr>
          </thead>
          <tbody>
            <tr v-if="pagedAllItems.length === 0">
              <td class="b3 grey py-6 text-center" colspan="5">没有找到匹配的道具条目。</td>
            </tr>
            <tr v-for="it in pagedAllItems" :key="it.templateId">
              <td class="b3 yellow b">{{ it.name }}</td>
              <td class="b3 whitespace-nowrap">{{ it.kindLabel }} <span class="font-mono grey">({{ it.kind }})</span></td>
              <td class="b3 font-mono">效{{ it.effect }} / 耐{{ it.stack < 0 ? '∞' : it.stack }}</td>
              <td class="b3 text-[11px] evergreen">{{ formatFlags(it.flags) || '-' }}</td>
              <td class="b3 text-[11px]">
                <span v-if="!it.sources?.length" class="grey">事件 / 礼盒 / 隐藏</span>
                <div v-else class="space-y-0.5">
                  <div v-for="(src, si) in it.sources.slice(0, 3)" :key="si">
                    <span class="clan">{{ src.label }}</span>
                    <span v-if="src.detail" class="grey ml-1">({{ src.detail }})</span>
                  </div>
                  <div v-if="it.sources.length > 3" class="grey">等共 {{ it.sources.length }} 处来源</div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="allTotalPages > 1" class="flex items-center justify-center gap-2 text-xs">
        <button type="button" class="dts-classic-btn" :disabled="itemPage <= 1" @click="itemPage--">上一页</button>
        <span class="font-mono">{{ itemPage }} / {{ allTotalPages }}</span>
        <button type="button" class="dts-classic-btn" :disabled="itemPage >= allTotalPages" @click="itemPage++">下一页</button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { getConfigItems, getConfigMaps, getShopsCatalog } from '../../game/configCache';
import type { EncyclopediaItemEntry, EncyclopediaMapEntry, ShopCatalog } from '../../game/types';

const subView = ref<'shop' | 'area' | 'all'>('shop');
const searchQuery = ref('');
const loading = ref(true);

const shopCatalog = ref<ShopCatalog | null>(null);
const shopKindFilter = ref(-1);

const mapsList = ref<EncyclopediaMapEntry[]>([]);
const areaMapId = ref(0);
const areaStageFilter = ref(-1);

const allItems = ref<EncyclopediaItemEntry[]>([]);
const flagLabels = ref<Record<string, string>>({});
const itemCat = ref('all');
const itemPage = ref(1);
const showFlagLegend = ref(false);
const PAGE_SIZE = 50;

const itemCatTabs = [
  { key: 'all', label: '全部分类' },
  { key: 'weapon', label: '武器' },
  { key: 'armor', label: '防具' },
  { key: 'accessory', label: '饰品' },
  { key: 'supply', label: '补给' },
  { key: 'ammo', label: '弹药' },
  { key: 'poison', label: '毒药' },
  { key: 'trap', label: '陷阱' },
  { key: 'special', label: '特殊/素材' },
];

const shopCategories = computed(() => shopCatalog.value?.categories ?? []);
const shopItems = computed(() => shopCatalog.value?.items ?? []);

function shopCatName(kind: number): string {
  return shopCategories.value.find((c) => c.kind === kind)?.name ?? `货架 #${kind}`;
}

const filteredShopItems = computed(() => {
  const q = searchQuery.value.toLowerCase();
  return shopItems.value.filter((si) => {
    if (shopKindFilter.value !== -1 && si.kind !== shopKindFilter.value) return false;
    if (!q) return true;
    return (
      si.item.name.toLowerCase().includes(q) ||
      si.item.kind.toLowerCase().includes(q) ||
      formatFlags(si.item.flags).toLowerCase().includes(q)
    );
  });
});

const currentAreaMap = computed(() => mapsList.value.find((m) => m.id === areaMapId.value) ?? mapsList.value[0]);

const filteredAreaSpawns = computed(() => {
  const list = currentAreaMap.value?.itemSpawns ?? [];
  const q = searchQuery.value.toLowerCase();
  return list.filter((sp) => {
    if (areaStageFilter.value !== -1 && sp.areaStage !== areaStageFilter.value) return false;
    if (!q) return true;
    return sp.item.name.toLowerCase().includes(q) || sp.item.kind.toLowerCase().includes(q);
  });
});

const filteredAllItems = computed(() => {
  const q = searchQuery.value.toLowerCase();
  return allItems.value.filter((it) => {
    if (itemCat.value !== 'all' && it.category !== itemCat.value) return false;
    if (!q) return true;
    return (
      it.name.toLowerCase().includes(q) ||
      it.kind.toLowerCase().includes(q) ||
      formatFlags(it.flags).toLowerCase().includes(q)
    );
  });
});

const allTotalPages = computed(() => Math.max(1, Math.ceil(filteredAllItems.value.length / PAGE_SIZE)));
const pagedAllItems = computed(() => {
  const start = (itemPage.value - 1) * PAGE_SIZE;
  return filteredAllItems.value.slice(start, start + PAGE_SIZE);
});

function formatFlags(flags?: string[]): string {
  if (!flags?.length) return '';
  return flags
    .map((f) => {
      const lbl = flagLabels.value[f];
      return lbl ? `${f}(${lbl.split('（')[0]})` : f;
    })
    .join(' · ');
}

onMounted(async () => {
  try {
    const [sRes, mRes, iRes] = await Promise.all([
      getShopsCatalog(),
      getConfigMaps(),
      getConfigItems(),
    ]);
    shopCatalog.value = sRes;
    const regular = (mRes.maps ?? []).filter((m) => m.id !== 99).sort((a, b) => a.id - b.id);
    const pool99 = (mRes.maps ?? []).filter((m) => m.id === 99);
    mapsList.value = [...regular, ...pool99];
    if (mapsList.value.length > 0) {
      areaMapId.value = mapsList.value[0].id;
    }
    allItems.value = iRes.items ?? [];
    flagLabels.value = iRes.flagLabels ?? {};
  } finally {
    loading.value = false;
  }
});
</script>
