<template>
  <div class="space-y-4">
    <div class="subtitle2 border-b border-[#2e5946] pb-1">虚拟幻境地图百科（35 区 + 全图随机刷新池）</div>

    <!-- Filter Toolbar -->
    <div class="flex flex-wrap items-center gap-2 text-xs">
      <button
        v-for="f in filters"
        :key="f.key"
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': activeFilter === f.key }"
        @click="activeFilter = f.key"
      >{{ f.label }}</button>
      <input
        v-model.trim="searchQuery"
        type="text"
        placeholder="搜索区域名、掉落物品或 NPC..."
        class="ml-auto w-full sm:w-64 px-2 py-1 text-xs border border-[#3a4254] bg-[#0d1017]"
      />
    </div>

    <div v-if="loading" class="text-xs grey py-6 text-center">正在加载全图区域百科...</div>

    <div v-else class="space-y-3">
      <div v-for="m in filteredMaps" :key="m.id" class="p-3 bg-[#101318] border border-[#2c3342] space-y-2">
        <div class="flex flex-col sm:flex-row gap-3 items-start">
          <img
            v-if="m.bgUrl"
            :src="m.bgUrl"
            :alt="m.name"
            class="w-full sm:w-36 h-24 object-cover border border-[#3a4254] shrink-0 bg-[#080a0f]"
          />
          <div class="flex-1 min-w-0 space-y-1.5 w-full">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2">
                <span class="font-mono text-xs clan">[{{ m.id === 99 ? '全图随机池' : `#${m.id}` }}]</span>
                <span class="yellow b text-sm">{{ m.name }}</span>
                <span v-if="m.gridCoord" class="font-mono text-xs grey">({{ m.gridCoord }})</span>
                <span v-if="m.isIndoor" class="px-1.5 py-0.5 text-[10px] border border-[#3a4254] clan">室内区域</span>
                <span v-if="m.hasShop" class="px-1.5 py-0.5 text-[10px] border border-[#2e5946] evergreen">商店枢纽</span>
                <span v-if="m.events?.length" class="px-1.5 py-0.5 text-[10px] border border-amber-500/60 yellow">特殊事件</span>
              </div>
              <button
                type="button"
                class="dts-classic-btn !py-0.5 !px-2 text-[11px]"
                @click="toggleExpand(m.id)"
              >{{ expandedMapIds.has(m.id) ? '收起掉落详情 ▲' : `展开刷新明细 (${m.itemSpawns.length} 物 / ${m.npcSpawns.length} 怪) ▼` }}</button>
            </div>

            <p class="text-xs leading-relaxed text-slate-300 m-0">{{ m.description || '暂无该区域的详细地形简介。' }}</p>

            <div class="flex flex-wrap gap-3 text-[11px] font-mono grey">
              <span>攻击修正: {{ fmtMod(m.attackMod) }}</span>
              <span>防御修正: {{ fmtMod(m.defendMod) }}</span>
              <span>发现修正: {{ fmtMod(m.findMod) }}</span>
              <span>隐蔽修正: {{ fmtMod(m.hideMod) }}</span>
            </div>
          </div>
        </div>

        <!-- Expanded Spawns -->
        <div v-if="expandedMapIds.has(m.id)" class="pt-2 border-t border-dashed border-[#2c3342] grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
          <!-- Item Spawns -->
          <div class="space-y-1">
            <div class="evergreen b">区域地面 / 箱物刷新（{{ m.itemSpawns.length }} 项）</div>
            <div v-if="m.itemSpawns.length === 0" class="grey">本区无固定区域掉落登记。</div>
            <div v-else class="max-h-56 overflow-y-auto space-y-1 pr-1">
              <div
                v-for="(sp, si) in m.itemSpawns"
                :key="si"
                class="flex items-center justify-between gap-2 px-2 py-1 border border-[#252c39]"
              >
                <span class="truncate">
                  <span class="yellow">{{ sp.item.name }}</span>
                  <span class="grey font-mono ml-1">({{ sp.item.kind }} 效{{ sp.item.effect }}/耐{{ sp.item.stack < 0 ? '∞' : sp.item.stack }})</span>
                </span>
                <span class="font-mono grey shrink-0">{{ sp.areaStage }}禁 ×{{ sp.count }}</span>
              </div>
            </div>
          </div>

          <!-- NPC Spawns -->
          <div class="space-y-1">
            <div class="clan b">常驻 / 阶段刷新 NPC（{{ m.npcSpawns.length }} 组）</div>
            <div v-if="m.npcSpawns.length === 0" class="grey">本区无指定常驻 NPC。</div>
            <div v-else class="max-h-56 overflow-y-auto space-y-1 pr-1">
              <div
                v-for="(np, ni) in m.npcSpawns"
                :key="ni"
                class="flex items-center justify-between gap-2 px-2 py-1 border border-[#252c39]"
              >
                <span class="truncate">
                  <span class="yellow">{{ np.name }}</span>
                  <span class="grey ml-1">[{{ npcTierLabel(np.tier) }}]</span>
                </span>
                <span class="font-mono grey shrink-0">{{ npcStageLabel(np.stage) }} ×{{ np.count }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { getConfigMaps } from '../../game/configCache';
import type { EncyclopediaMapEntry } from '../../game/types';

const filters = [
  { key: 'all', label: '全部区域' },
  { key: 'shop', label: '含商店' },
  { key: 'indoor', label: '室内地图' },
  { key: 'events', label: '含特殊事件' },
] as const;

const activeFilter = ref<(typeof filters)[number]['key']>('all');
const searchQuery = ref('');
const loading = ref(true);
const maps = ref<EncyclopediaMapEntry[]>([]);
const expandedMapIds = ref<Set<number>>(new Set());

const sortedMaps = computed(() => {
  const regular = maps.value.filter((m) => m.id !== 99).sort((a, b) => a.id - b.id);
  const pool99 = maps.value.filter((m) => m.id === 99);
  return [...regular, ...pool99];
});

const filteredMaps = computed(() => {
  const q = searchQuery.value.toLowerCase();
  return sortedMaps.value.filter((m) => {
    if (activeFilter.value === 'shop' && !m.hasShop) return false;
    if (activeFilter.value === 'indoor' && !m.isIndoor) return false;
    if (activeFilter.value === 'events' && !(m.events && m.events.length > 0)) return false;
    if (!q) return true;
    if (m.name.toLowerCase().includes(q) || (m.description || '').toLowerCase().includes(q)) return true;
    if (m.itemSpawns.some((s) => s.item.name.toLowerCase().includes(q))) return true;
    if (m.npcSpawns.some((n) => n.name.toLowerCase().includes(q))) return true;
    return false;
  });
});

function toggleExpand(id: number): void {
  const next = new Set(expandedMapIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  expandedMapIds.value = next;
}

function fmtMod(v: number): string {
  return v >= 0 ? `+${v}%` : `${v}%`;
}

function npcTierLabel(tier: string): string {
  switch (tier) {
    case 'boss': return '首领';
    case 'artisan': return '真职人';
    case 'hologram': return '全息幻象';
    case 'minion': return '杂兵';
    case 'special': return '特殊';
    default: return 'NPC';
  }
}

function npcStageLabel(stage: string): string {
  switch (stage) {
    case 'fixed': return '常驻定点';
    case 'init': return '开局刷新';
    case 'add': return '禁区增援';
    default: return stage;
  }
}

onMounted(async () => {
  try {
    const res = await getConfigMaps();
    maps.value = res.maps ?? [];
  } finally {
    loading.value = false;
  }
});
</script>
