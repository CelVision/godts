<template>
  <div class="space-y-4">
    <div class="subtitle2 border-b border-[#2e5946] pb-1">道具与装备合成公式一览（已过滤隐藏配方）</div>

    <!-- Filter & Search Bar -->
    <div class="flex flex-wrap items-center gap-2 text-xs">
      <button
        v-for="cat in categories"
        :key="cat.key"
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': activeCat === cat.key }"
        @click="selectCategory(cat.key)"
      >{{ cat.label }}</button>
      <input
        v-model.trim="searchQuery"
        type="text"
        placeholder="搜索产物名称或任意素材..."
        class="ml-auto w-full sm:w-64 px-2 py-1 text-xs border border-[#3a4254] bg-[#0d1017]"
        @input="page = 1"
      />
    </div>

    <!-- Material Source Inspector Banner (aligned with legacy get_item_place) -->
    <div
      v-if="inspectedMaterial"
      class="p-3 bg-[#101318] border border-[#2e5946] space-y-2 text-xs"
    >
      <div class="flex items-center justify-between gap-2">
        <div>
          <span class="grey">素材出处反查：</span>
          <span class="yellow b">{{ inspectedMaterial }}</span>
          <span class="grey ml-2">（共 {{ inspectedSources.length }} 处来源）</span>
        </div>
        <button type="button" class="dts-classic-btn !py-0.5 !px-2" @click="inspectedMaterial = ''">关闭</button>
      </div>
      <div v-if="inspectedSources.length === 0" class="grey">
        暂无常规地图、商店或 NPC 掉落登记（可能通过特殊事件、礼物盒或隐藏合成获得）。
      </div>
      <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-1.5">
        <div
          v-for="(src, idx) in inspectedSources"
          :key="idx"
          class="px-2 py-1 border border-[#2b3342] flex items-center justify-between gap-2"
        >
          <span class="evergreen font-bold truncate">{{ src.label }}</span>
          <span class="grey font-mono shrink-0">{{ src.detail || sourceKindLabel(src.kind) }}</span>
        </div>
      </div>
    </div>

    <div v-if="loading" class="text-xs grey py-6 text-center">正在加载合成配方图鉴...</div>

    <!-- Normal Recipes Table -->
    <template v-else-if="activeCat !== 'special'">
      <div class="text-xs grey flex items-center justify-between">
        <span>匹配配方：{{ filteredRecipes.length }} 条（点击任意黄色素材按钮可反查获取途径）</span>
        <span v-if="totalPages > 1" class="font-mono">第 {{ page }} / {{ totalPages }} 页</span>
      </div>

      <div class="overflow-x-auto">
        <table class="dts-table w-full text-xs">
          <thead>
            <tr>
              <td class="b1" colspan="4">合 成 公 式 清 单</td>
            </tr>
            <tr>
              <td class="b2">合成产物</td>
              <td class="b2">配方类别</td>
              <td class="b2">所需素材（点击查来源）</td>
              <td class="b2">效果 / 耐久 / 属性</td>
            </tr>
          </thead>
          <tbody>
            <tr v-if="pagedRecipes.length === 0">
              <td class="b3 grey py-6 text-center" colspan="4">没有符合条件的合成配方。</td>
            </tr>
            <tr v-for="(rec, idx) in pagedRecipes" :key="`${rec.result.name}-${idx}`">
              <td class="b3 yellow b">{{ rec.result.name }}</td>
              <td class="b3 whitespace-nowrap">{{ recipeClassLabel(rec.class) }}</td>
              <td class="b3">
                <div class="flex flex-wrap gap-1 items-center">
                  <template v-for="(mat, mi) in rec.stuff" :key="mi">
                    <span v-if="mi > 0" class="grey">+</span>
                    <button
                      type="button"
                      class="underline cursor-pointer hover:opacity-80"
                      :class="inspectedMaterial === mat ? 'evergreen b' : 'clan'"
                      @click="inspectMaterial(mat)"
                    >{{ mat }}</button>
                  </template>
                </div>
              </td>
              <td class="b3 font-mono">
                <span>{{ rec.result.kind }}</span>
                <span class="mx-1 grey">·</span>
                <span>效{{ rec.result.effect }}/耐{{ rec.result.stack < 0 ? '∞' : rec.result.stack }}</span>
                <span v-if="rec.result.flags?.length" class="ml-1.5 evergreen">[{{ formatFlags(rec.result.flags) }}]</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="totalPages > 1" class="flex items-center justify-center gap-2 text-xs">
        <button type="button" class="dts-classic-btn" :disabled="page <= 1" @click="page--">上一页</button>
        <span class="font-mono">{{ page }} / {{ totalPages }}</span>
        <button type="button" class="dts-classic-btn" :disabled="page >= totalPages" @click="page++">下一页</button>
      </div>
    </template>

    <!-- Special Craft Tab (Synchro / Overlay / WepChange) -->
    <template v-else>
      <div class="space-y-4">
        <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs">
            <thead>
              <tr><td class="b1" colspan="4">同调合成 (Synchro · 需调整怪兽素材 + 星级总和匹配)</td></tr>
              <tr>
                <td class="b2">星级</td>
                <td class="b2">调整要求</td>
                <td class="b2">附加素材</td>
                <td class="b2">同调产物</td>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(s, idx) in filteredSynchro" :key="idx">
                <td class="b3 yellow b font-mono">★{{ s.star }}</td>
                <td class="b3 clan">
                  <button type="button" class="underline cursor-pointer" @click="inspectMaterial(s.reqTuner || '')">
                    {{ s.reqTuner || '任意调整' }}
                  </button>
                </td>
                <td class="b3">
                  <span v-if="!s.reqMaterials?.length" class="grey">满足星数之和的非调整素材</span>
                  <div v-else class="flex flex-wrap gap-1">
                    <button
                      v-for="(m, mi) in s.reqMaterials"
                      :key="mi"
                      type="button"
                      class="clan underline cursor-pointer"
                      @click="inspectMaterial(m)"
                    >{{ m }}</button>
                  </div>
                </td>
                <td class="b3 yellow b">
                  {{ s.result.name }}
                  <span class="grey font-mono ml-1">({{ s.result.kind }} 效{{ s.result.effect }}/耐{{ s.result.stack < 0 ? '∞' : s.result.stack }})</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs">
            <thead>
              <tr><td class="b1" colspan="3">超量叠放 (Overlay / XYZ)</td></tr>
              <tr>
                <td class="b2">阶级</td>
                <td class="b2">所需同星素材数</td>
                <td class="b2">超量产物</td>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(o, idx) in filteredOverlay" :key="idx">
                <td class="b3 yellow b font-mono">★{{ o.star }}</td>
                <td class="b3 font-mono">{{ o.materialCount }} 个</td>
                <td class="b3 yellow b">
                  {{ o.result.name }}
                  <span class="grey font-mono ml-1">({{ o.result.kind }} 效{{ o.result.effect }}/耐{{ o.result.stack < 0 ? '∞' : o.result.stack }})</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="overflow-x-auto">
          <table class="dts-table w-full text-xs">
            <thead>
              <tr><td class="b1" colspan="3">武器变形 / 形态转换</td></tr>
              <tr>
                <td class="b2">原武器（点击查来源）</td>
                <td class="b2">目标形态</td>
                <td class="b2">可逆性</td>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(w, idx) in filteredWepChange" :key="idx">
                <td class="b3">
                  <button
                    v-if="w.from"
                    type="button"
                    class="clan underline cursor-pointer"
                    @click="inspectMaterial(w.from)"
                  >{{ w.from }}</button>
                </td>
                <td class="b3 yellow b">
                  {{ w.result.name }}
                  <span class="grey font-mono ml-1">({{ w.result.kind }} 效{{ w.result.effect }}/耐{{ w.result.stack < 0 ? '∞' : w.result.stack }})</span>
                </td>
                <td class="b3 font-mono">{{ w.reversible ? '双向可逆' : '单向转换' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { getConfigItems, getRecipesCatalog, getSpecialCraftCatalog } from '../../game/configCache';
import type { ItemSourceRef, RecipeDef, SpecialCraftCatalog } from '../../game/types';

const categories = [
  { key: 'all', label: '全部公式' },
  { key: 'weapon', label: '兵器合成' },
  { key: 'armor', label: '防具饰品' },
  { key: 'supply', label: '补给与道具' },
  { key: 'special', label: '同调 / 超量 / 变形' },
] as const;

const activeCat = ref<(typeof categories)[number]['key']>('all');
const searchQuery = ref('');
const page = ref(1);
const PAGE_SIZE = 60;

const loading = ref(true);
const recipes = ref<RecipeDef[]>([]);
const specialCraft = ref<SpecialCraftCatalog | null>(null);
const sourcesByName = ref<Record<string, ItemSourceRef[]>>({});
const flagLabels = ref<Record<string, string>>({});
const inspectedMaterial = ref('');

const visibleRecipes = computed(() =>
  recipes.value.filter((r) => (r.class || '').toLowerCase() !== 'hidden'),
);

function matchesCategory(rec: RecipeDef, cat: string): boolean {
  if (cat === 'all') return true;
  const k = (rec.result.kind || '').toUpperCase();
  const c = (rec.class || '').toLowerCase();
  if (cat === 'weapon') return k.startsWith('W') || c === 'weapon';
  if (cat === 'armor') return k.startsWith('D') || k.startsWith('A') || c === 'equip';
  if (cat === 'supply') return !k.startsWith('W') && !k.startsWith('D') && !k.startsWith('A');
  return true;
}

const filteredRecipes = computed(() => {
  const q = searchQuery.value.toLowerCase();
  return visibleRecipes.value.filter((r) => {
    if (!matchesCategory(r, activeCat.value)) return false;
    if (!q) return true;
    if (r.result.name.toLowerCase().includes(q)) return true;
    return r.stuff.some((s) => s.toLowerCase().includes(q));
  });
});

const totalPages = computed(() => Math.max(1, Math.ceil(filteredRecipes.value.length / PAGE_SIZE)));
const pagedRecipes = computed(() => {
  const start = (page.value - 1) * PAGE_SIZE;
  return filteredRecipes.value.slice(start, start + PAGE_SIZE);
});

const filteredSynchro = computed(() => {
  const list = specialCraft.value?.synchro ?? [];
  const q = searchQuery.value.toLowerCase();
  if (!q) return list;
  return list.filter(
    (s) =>
      s.result.name.toLowerCase().includes(q) ||
      (s.reqTuner || '').toLowerCase().includes(q) ||
      (s.reqMaterials ?? []).some((m) => m.toLowerCase().includes(q)),
  );
});

const filteredOverlay = computed(() => {
  const list = specialCraft.value?.overlay ?? [];
  const q = searchQuery.value.toLowerCase();
  if (!q) return list;
  return list.filter((o) => o.result.name.toLowerCase().includes(q));
});

const filteredWepChange = computed(() => {
  const list = specialCraft.value?.wepchange ?? [];
  const q = searchQuery.value.toLowerCase();
  if (!q) return list;
  return list.filter(
    (w) => w.result.name.toLowerCase().includes(q) || (w.from || '').toLowerCase().includes(q),
  );
});

const inspectedSources = computed(() => {
  if (!inspectedMaterial.value) return [];
  return sourcesByName.value[inspectedMaterial.value] ?? [];
});

function selectCategory(key: (typeof categories)[number]['key']): void {
  activeCat.value = key;
  page.value = 1;
}

function inspectMaterial(name: string): void {
  if (!name) return;
  inspectedMaterial.value = inspectedMaterial.value === name ? '' : name;
}

function recipeClassLabel(cls: string): string {
  switch ((cls || '').toLowerCase()) {
    case 'weapon': return '兵器';
    case 'equip': return '防具/饰品';
    case 'item': return '消耗/杂项';
    case 'ygo': return '游戏王';
    case 'key': return 'KEY';
    case 'cube': return '方块';
    case 'pokemon': return '种火/幻想';
    default: return cls || '合成';
  }
}

function sourceKindLabel(kind: string): string {
  switch (kind) {
    case 'map': return '地图掉落';
    case 'shop': return '商店购买';
    case 'npc': return 'NPC 掉落';
    case 'recipe': return '合成产出';
    case 'special': return '特殊合成';
    default: return kind;
  }
}

function formatFlags(flags?: string[]): string {
  if (!flags?.length) return '';
  return flags
    .map((f) => {
      const label = flagLabels.value[f];
      return label ? `${f}:${label.split('（')[0]}` : f;
    })
    .join(' / ');
}

onMounted(async () => {
  try {
    const [rRes, scRes, iRes] = await Promise.all([
      getRecipesCatalog(),
      getSpecialCraftCatalog(),
      getConfigItems(),
    ]);
    recipes.value = rRes.recipes ?? [];
    specialCraft.value = scRes;
    sourcesByName.value = iRes.sourcesByName ?? {};
    flagLabels.value = iRes.flagLabels ?? {};
  } finally {
    loading.value = false;
  }
});
</script>
