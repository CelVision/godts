<template>
  <div class="space-y-4">
    <div class="subtitle2 border-b border-[#2e5946] pb-1">NPC 势力、头目属性与刷新掉落图鉴</div>

    <!-- Tier Filter & Search -->
    <div class="flex flex-wrap items-center gap-2 text-xs">
      <button
        v-for="t in tiers"
        :key="t.key"
        type="button"
        class="dts-classic-btn"
        :class="{ 'dts-tab-active': activeTier === t.key }"
        @click="activeTier = t.key"
      >{{ t.label }}</button>
      <input
        v-model.trim="searchQuery"
        type="text"
        placeholder="搜索 NPC 名称、掉落物或出没地点..."
        class="ml-auto w-full sm:w-64 px-2 py-1 text-xs border border-[#3a4254] bg-[#0d1017]"
      />
    </div>

    <div v-if="loading" class="text-xs grey py-6 text-center">正在加载 NPC 图鉴...</div>
    <div v-else class="text-xs grey">匹配 NPC：{{ filteredNpcs.length }} 名（点击头像可放大预览）</div>

    <div v-if="!loading" class="grid grid-cols-1 md:grid-cols-2 gap-3">
      <div
        v-for="n in filteredNpcs"
        :key="n.id"
        class="p-3 bg-[#101318] border border-[#2c3342] flex gap-3 items-start text-xs"
      >
        <button
          type="button"
          class="shrink-0 cursor-pointer border border-[#3a4254] bg-[#080a0f] hover:border-[#98fb98]"
          title="点击放大头像"
          @click="zoomAvatarUrl = n.avatarUrl; zoomAvatarName = n.name"
        >
          <img :src="n.avatarUrl" :alt="n.name" class="w-16 h-16 object-cover block" />
        </button>

        <div class="flex-1 min-w-0 space-y-1">
          <div class="flex flex-wrap items-center justify-between gap-1">
            <div class="flex flex-wrap items-center gap-1.5 min-w-0">
              <span class="yellow b text-sm truncate">{{ n.name }}</span>
              <span class="px-1.5 py-0.5 text-[10px] border border-[#3a4254] clan">{{ tierLabel(n.tier) }}</span>
              <span v-if="n.evolveTo" class="px-1.5 py-0.5 text-[10px] border border-amber-500/60 yellow">可演化 → {{ n.evolveTo }}</span>
            </div>
            <span class="font-mono grey shrink-0">Lv.{{ n.level }}</span>
          </div>

          <div class="font-mono text-[11px] flex flex-wrap gap-x-2.5 gap-y-0.5">
            <span class="evergreen">生命 {{ n.maxHp }}</span>
            <span class="clan">体力 {{ n.maxSp }}</span>
            <span>基础攻 {{ n.att }} / 防 {{ n.def }} (护甲+{{ n.armorDef }})</span>
            <span class="gold">金钱 {{ n.money }}</span>
          </div>

          <div class="text-[11px] grey">
            社团：<span class="evergreen">{{ n.clubName || '无' }}</span>
            <span v-if="n.weapon" class="ml-2">
              主武装：<span class="yellow">{{ n.weapon.name }}</span> ({{ n.weapon.kind }} 效{{ n.weapon.effect }})
            </span>
          </div>

          <div v-if="n.drops?.length" class="text-[11px] flex flex-wrap gap-1 items-center">
            <span class="grey">掉落：</span>
            <span
              v-for="(d, di) in n.drops"
              :key="di"
              class="px-1.5 py-0.5 border border-[#2b3342] text-amber-200"
            >{{ d.name }}</span>
          </div>

          <div v-if="n.spawnSummary?.length" class="text-[11px] clan">
            出没：{{ n.spawnSummary.join('；') }}
          </div>

          <p v-if="n.description" class="text-[11px] text-slate-300 m-0 pt-0.5">{{ n.description }}</p>

          <div v-if="n.quotes?.meet || n.quotes?.death" class="pt-1 border-t border-dashed border-[#252c39] text-[11px] grey space-y-0.5">
            <div v-if="n.quotes?.meet">遭遇：「{{ n.quotes.meet }}」</div>
            <div v-if="n.quotes?.death">遗言：「{{ n.quotes.death }}」</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Avatar Lightbox Preview -->
    <div
      v-if="zoomAvatarUrl"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
      @click.self="zoomAvatarUrl = ''"
    >
      <div class="p-4 bg-[#101318] border border-[#3a4254] text-center space-y-2">
        <div class="yellow b text-sm">{{ zoomAvatarName }}</div>
        <img :src="zoomAvatarUrl" :alt="zoomAvatarName" class="w-40 h-40 object-contain mx-auto border border-[#2c3342]" />
        <div>
          <button type="button" class="dts-classic-btn" @click="zoomAvatarUrl = ''">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { getConfigNpcs } from '../../game/configCache';
import type { EncyclopediaNpcEntry } from '../../game/types';

const tiers = [
  { key: 'all', label: '全部 NPC' },
  { key: 'boss', label: 'Boss 首领' },
  { key: 'artisan', label: '真职人' },
  { key: 'hologram', label: '全息幻象' },
  { key: 'special', label: '特殊与演化体' },
  { key: 'minion', label: '普通杂兵' },
] as const;

const activeTier = ref<(typeof tiers)[number]['key']>('all');
const searchQuery = ref('');
const loading = ref(true);
const npcs = ref<EncyclopediaNpcEntry[]>([]);
const zoomAvatarUrl = ref('');
const zoomAvatarName = ref('');

const filteredNpcs = computed(() => {
  const q = searchQuery.value.toLowerCase();
  return npcs.value.filter((n) => {
    if (activeTier.value !== 'all' && n.tier !== activeTier.value) return false;
    if (!q) return true;
    if (n.name.toLowerCase().includes(q) || (n.description || '').toLowerCase().includes(q)) return true;
    if (n.weapon?.name.toLowerCase().includes(q)) return true;
    if (n.drops?.some((d) => d.name.toLowerCase().includes(q))) return true;
    if (n.spawnSummary?.some((s) => s.toLowerCase().includes(q))) return true;
    return false;
  });
});

function tierLabel(tier: string): string {
  switch (tier) {
    case 'boss': return 'Boss 首领';
    case 'artisan': return '真职人';
    case 'hologram': return '全息幻象';
    case 'special': return '特殊档案';
    case 'minion': return '普通杂兵';
    default: return tier || 'NPC';
  }
}

onMounted(async () => {
  try {
    const res = await getConfigNpcs();
    npcs.value = res.npcs ?? [];
  } finally {
    loading.value = false;
  }
});
</script>
