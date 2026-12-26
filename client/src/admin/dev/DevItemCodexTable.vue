<template>
  <div class="space-y-3 text-xs">
    <!-- Summary Completion Bar -->
    <div v-if="summary && viewMode === 'items'" class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-3.5 space-y-2.5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-3">
          <span class="text-slate-300">
            定制贴图覆盖：<strong class="text-emerald-300">{{ summary.customMappedCount }}</strong> / {{ summary.totalTemplates }}
            （{{ completionPct }}%）
          </span>
          <span class="text-slate-400">独立图元：<strong class="text-amber-300">{{ summary.uniqueIconsCount }}</strong></span>
          <span class="text-slate-400">双视图 (2×1)：<strong class="text-cyan-300">{{ summary.dualViewCount }}</strong></span>
          <span v-if="summary.warnAngleCount > 0" class="text-rose-300">
            角度告警：<strong>{{ summary.warnAngleCount }}</strong>
          </span>
        </div>
        <div class="flex items-center gap-2">
          <button class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 border border-slate-700 text-slate-200" @click="exportCsv">
            导出当前页 CSV
          </button>
          <button class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 border border-slate-700 text-slate-200" @click="exportJson">
            导出当前页 JSON
          </button>
        </div>
      </div>
      <div class="h-1.5 w-full rounded-full bg-slate-950 overflow-hidden">
        <div class="h-full bg-gradient-to-r from-emerald-500 to-cyan-400 transition-all" :style="{ width: `${completionPct}%` }" />
      </div>
      <div class="flex flex-wrap gap-1.5">
        <button
          v-for="cat in categoryDefs"
          :key="cat.id"
          type="button"
          class="px-2 py-0.5 rounded border text-[11px] transition"
          :class="filters.category === cat.id
            ? 'bg-amber-500/20 border-amber-400 text-amber-200'
            : 'bg-slate-950 border-slate-800 text-slate-400 hover:text-slate-200'"
          @click="toggleCategory(cat.id)"
        >
          {{ cat.label }} {{ summary.byCategory[cat.id]?.mapped ?? 0 }}/{{ summary.byCategory[cat.id]?.total ?? 0 }}
        </button>
      </div>
    </div>

    <!-- Filters Bar (Items Mode) -->
    <div v-if="viewMode === 'items'" class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-3 flex flex-wrap items-center gap-2">
      <input
        v-model="filters.q"
        placeholder="搜名称 / templateId / iconId / 系列 / NPC / Neta..."
        class="rounded-lg bg-slate-950 border border-slate-700 px-3 py-1.5 text-slate-100 w-72"
        @input="resetAndLoad"
      />
      <select v-model="filters.category" class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" @change="resetAndLoad">
        <option value="">全部分域 (6)</option>
        <option v-for="cat in categoryDefs" :key="cat.id" :value="cat.id">{{ cat.label }} ({{ cat.id }})</option>
      </select>
      <input v-model="filters.kind" placeholder="Kind 如 WK/WG/DB" class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100 w-28 font-mono" @input="resetAndLoad" />
      <select v-model="filters.artStatus" class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" @change="resetAndLoad">
        <option value="">全部贴图状态</option>
        <option value="custom">已有自定义贴图</option>
        <option value="missing">待生图（旧大类兜底）</option>
        <option value="dual_view">2×1 双视图武器</option>
        <option value="npc_only">NPC 穿戴装备</option>
        <option value="poison_disguise">毒补给伪装</option>
        <option value="angle_warn">角度告警</option>
      </select>
      <select v-model.number="filters.npcId" class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100 max-w-[190px]" @change="resetAndLoad">
        <option :value="0">全部 NPC 归属</option>
        <option v-for="npc in summary?.npcOptions || []" :key="npc.npcId" :value="npc.npcId">
          #{{ npc.npcId }} {{ npc.name }}
        </option>
      </select>
      <select v-model="filters.sortBy" class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" @change="loadItems">
        <option value="templateId">按 ID 排序</option>
        <option value="name">按名称排序</option>
        <option value="kind">按 Kind 排序</option>
        <option value="effect">按威力排序</option>
        <option value="artStatus">按贴图状态排序</option>
        <option value="whereUsed">按引用数排序</option>
      </select>
      <select v-model.number="limit" class="rounded-lg bg-slate-950 border border-slate-700 px-2.5 py-1.5 text-slate-100" @change="resetAndLoad">
        <option :value="50">50/页</option>
        <option :value="100">100/页</option>
        <option :value="200">200/页</option>
        <option :value="500">500/页</option>
      </select>
    </div>

    <!-- Items Table -->
    <div v-if="viewMode === 'items'" class="rounded-xl border border-slate-700/60 bg-slate-900/75 overflow-x-auto max-h-[620px] overflow-y-auto">
      <table class="w-full text-left border-collapse">
        <thead class="bg-slate-950/95 text-slate-400 border-b border-slate-800 sticky top-0 z-10 text-[11px]">
          <tr>
            <th class="px-2.5 py-2 w-16">图标</th>
            <th class="px-2.5 py-2">名称 / templateId</th>
            <th class="px-2 py-2">分域 / Kind</th>
            <th class="px-2 py-2">子类 / 弹幕</th>
            <th class="px-2 py-2">Eff / Stk</th>
            <th class="px-2 py-2">NPC 归属</th>
            <th class="px-2 py-2">系列 / Neta</th>
            <th class="px-2 py-2">贴图状态 / 角度</th>
            <th class="px-2 py-2">引用</th>
            <th class="px-2.5 py-2 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/70">
          <tr v-for="entry in items" :key="entry.template.templateId" class="hover:bg-slate-800/40 transition">
            <td class="px-2.5 py-1.5">
              <button
                type="button"
                class="relative w-12 h-12 rounded-lg border border-slate-700 checkerboard flex items-center justify-center hover:border-amber-400 overflow-hidden"
                :title="'点击检视 128×128 与角度轴线'"
                @click="$emit('inspect', entry)"
              >
                <img :src="thumbUrl(entry)" class="w-10 h-10 object-contain" alt="" loading="lazy" />
                <span
                  v-if="entry.codex?.viewLayout === 'dual_side_top'"
                  class="absolute bottom-0 right-0 px-1 rounded-tl bg-amber-500 text-slate-950 text-[8px] font-bold"
                >
                  2×1
                </span>
              </button>
            </td>
            <td class="px-2.5 py-1.5">
              <div class="font-semibold text-slate-100 flex items-center gap-1.5">
                <span>{{ entry.template.name }}</span>
                <span v-if="entry.codex?.poisonDisguiseOf" class="px-1 rounded bg-rose-900/70 text-rose-200 text-[9px]">毒伪装</span>
                <span v-if="entry.template.deprecated" class="px-1 rounded bg-slate-700 text-slate-300 text-[9px]">废</span>
              </div>
              <div class="text-[10px] font-mono text-slate-500">{{ entry.template.templateId }}</div>
              <div v-if="entry.template.flags?.length" class="text-[9px] font-mono text-slate-400">
                flags: {{ entry.template.flags.join(',') }}
              </div>
            </td>
            <td class="px-2 py-1.5">
              <div class="text-[10px] text-slate-400">{{ entry.codex?.category }}</div>
              <div class="font-mono text-cyan-300">{{ entry.template.kind }}</div>
            </td>
            <td class="px-2 py-1.5 font-mono text-[10px]">
              <div class="text-slate-300">{{ entry.template.weaponClass || '-' }}</div>
              <div v-if="entry.codex?.barrageShape" class="text-purple-300">{{ entry.codex.barrageShape }}</div>
            </td>
            <td class="px-2 py-1.5 font-mono text-[11px] text-slate-200">
              {{ entry.template.effect }} / {{ entry.template.stack < 0 ? '∞' : entry.template.stack }}
            </td>
            <td class="px-2 py-1.5">
              <div v-if="entry.codex?.npcOwners?.length" class="flex items-center -space-x-1">
                <img
                  v-for="ow in entry.codex.npcOwners.slice(0, 3)"
                  :key="`${ow.npcId}_${ow.slot}`"
                  :src="`/img/${ow.avatar}`"
                  :title="`#${ow.npcId} ${ow.name} (${ow.slot})`"
                  class="w-6 h-6 rounded-full object-cover border border-slate-600"
                />
                <span v-if="entry.codex.npcOwners.length > 3" class="pl-2 text-[10px] text-slate-400">
                  +{{ entry.codex.npcOwners.length - 3 }}
                </span>
              </div>
              <span v-else class="text-slate-600">-</span>
            </td>
            <td class="px-2 py-1.5 max-w-[160px]">
              <div class="font-mono text-[10px] text-amber-300 truncate">{{ entry.codex?.seriesId || '-' }}</div>
              <div class="text-[10px] text-slate-400 truncate">{{ entry.codex?.netaSource || '' }}</div>
            </td>
            <td class="px-2 py-1.5">
              <div v-if="entry.codex?.artStatus === 'custom'" class="space-y-0.5">
                <span class="inline-block px-1.5 py-0.5 rounded bg-emerald-500/20 text-emerald-300 text-[10px]">
                  已定制<template v-if="(entry.codex?.sharedTemplateCount ?? 0) > 1"> · 1:{{ entry.codex?.sharedTemplateCount }}</template>
                </span>
                <div class="font-mono text-[10px]" :class="entry.codex?.angleStatus === 'warn' ? 'text-rose-300' : 'text-slate-400'">
                  {{ entry.codex?.measuredAngleDeg !== undefined ? `${entry.codex.measuredAngleDeg.toFixed(1)}°` : (entry.codex?.anglePolicy || 'exempt') }}
                </div>
              </div>
              <span v-else class="px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 text-[10px]">待生图</span>
            </td>
            <td class="px-2 py-1.5 font-mono text-slate-300">{{ entry.whereUsedCount }}</td>
            <td class="px-2.5 py-1.5 text-right whitespace-nowrap space-x-1">
              <button type="button" class="px-2 py-1 rounded bg-slate-800 hover:bg-slate-700 text-slate-200" @click="$emit('inspect', entry)">
                检视
              </button>
              <button type="button" class="px-2 py-1 rounded bg-amber-600/80 hover:bg-amber-500 text-white" @click="$emit('edit', entry)">
                编辑
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div v-if="viewMode === 'items'" class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-slate-400">
      <div>共 <strong class="text-slate-200">{{ total }}</strong> 条匹配，第 {{ currentPage }} / {{ totalPages }} 页</div>
      <div class="flex items-center gap-2">
        <button class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 disabled:opacity-40" :disabled="offset === 0" @click="goPage(currentPage - 1)">
          上一页
        </button>
        <input
          v-model.number="jumpPage"
          type="number"
          min="1"
          :max="totalPages"
          class="w-16 rounded bg-slate-950 border border-slate-700 px-2 py-1 text-center text-slate-100"
          @keydown.enter="goPage(jumpPage)"
        />
        <button class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700" @click="goPage(jumpPage)">跳转</button>
        <button class="px-2.5 py-1 rounded bg-slate-800 hover:bg-slate-700 disabled:opacity-40" :disabled="offset + limit >= total" @click="goPage(currentPage + 1)">
          下一页
        </button>
      </div>
    </div>

    <!-- Projectiles & WF Barrage Shapes Codex -->
    <div v-if="viewMode === 'projectiles'" class="space-y-4">
      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 p-4 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="text-sm font-bold text-slate-100">已注册射弹贴图 ({{ projData?.sprites.length ?? 0 }})</div>
          <div class="flex items-center gap-1.5">
            <span class="text-slate-400 mr-1">Tint 试色：</span>
            <button
              v-for="sw in tintSwatches"
              :key="sw"
              type="button"
              class="w-5 h-5 rounded-full border"
              :class="activeTint === sw ? 'border-white scale-110' : 'border-slate-600'"
              :style="{ backgroundColor: sw }"
              @click="activeTint = sw"
            />
          </div>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-2.5">
          <div
            v-for="sp in projData?.sprites || []"
            :key="sp.spriteKey"
            class="rounded-lg bg-slate-950 border border-slate-800 p-2.5 flex flex-col items-center gap-1.5"
          >
            <div class="w-20 h-20 rounded checkerboard flex items-center justify-center relative">
              <img :src="`/assets/${sp.asset}`" class="w-16 h-16 object-contain" alt="" />
              <div
                v-if="sp.tintable && activeTint !== '#ffffff'"
                class="w-3 h-3 rounded-full absolute top-1 right-1 border border-slate-900"
                :style="{ backgroundColor: activeTint }"
                title="运行期可叠加该色相 Tint"
              />
            </div>
            <div class="font-mono text-[10px] text-cyan-300 text-center break-all">{{ sp.spriteKey }}</div>
            <div class="text-[9px] text-slate-400">{{ sp.group.toUpperCase() }} · {{ sp.tintable ? '可染色' : '固有色' }}</div>
          </div>
        </div>
      </div>

      <div class="rounded-xl border border-slate-700/60 bg-slate-900/75 overflow-x-auto">
        <div class="px-4 py-2.5 border-b border-slate-800 text-sm font-bold text-slate-100">
          灵系 WF 全量 barrage.shape 分级清单 (A/B/C)
        </div>
        <table class="w-full text-left">
          <thead class="bg-slate-950 text-slate-400 border-b border-slate-800 text-[11px]">
            <tr>
              <th class="px-3 py-2">形状 shape</th>
              <th class="px-3 py-2">分级</th>
              <th class="px-3 py-2">武器数</th>
              <th class="px-3 py-2">贴图状态</th>
              <th class="px-3 py-2">示例武器</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/70">
            <tr v-for="sh in projData?.barrageShapes || []" :key="sh.shape">
              <td class="px-3 py-2 font-mono text-purple-300">{{ sh.shape }}</td>
              <td class="px-3 py-2">
                <span
                  class="px-1.5 py-0.5 rounded text-[10px] font-bold"
                  :class="sh.tier === 'A' ? 'bg-emerald-500/20 text-emerald-300' : sh.tier === 'B' ? 'bg-amber-500/20 text-amber-300' : 'bg-slate-700 text-slate-300'"
                >
                  {{ sh.tier === 'A' ? 'A 具象拼盘' : sh.tier === 'B' ? 'B 动态试画' : 'C 程序化光束' }}
                </span>
              </td>
              <td class="px-3 py-2 font-mono text-slate-200">{{ sh.count }}</td>
              <td class="px-3 py-2">
                <div v-if="sh.asset" class="flex items-center gap-2">
                  <img :src="`/assets/${sh.asset}`" class="w-7 h-7 object-contain rounded bg-slate-950 border border-slate-700" alt="" />
                  <span class="font-mono text-[10px] text-emerald-300">{{ sh.spriteKey }}</span>
                </div>
                <span v-else class="text-slate-500 text-[10px]">{{ sh.tier === 'C' ? '保留程序化 VFX' : '待生图' }}</span>
              </td>
              <td class="px-3 py-2 text-slate-300 text-[11px]">{{ (sh.examples || []).join('、') }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { apiAdminCatalogItems, apiAdminCatalogProjectiles } from '../api';
import { itemIconUrl } from '../../game/assets';
import type {
  AdminCatalogItemEntry,
  AdminItemArtSummary,
  AdminProjectilesCatalogResponse,
} from '../../game/types';

const props = defineProps<{
  token: string;
  viewMode: 'items' | 'projectiles';
  reloadTick: number;
}>();

defineEmits<{
  inspect: [entry: AdminCatalogItemEntry];
  edit: [entry: AdminCatalogItemEntry];
}>();

const categoryDefs = [
  { id: 'weapons', label: '武器' },
  { id: 'armor', label: '防具' },
  { id: 'accessories', label: '饰品' },
  { id: 'consumables', label: '补给药剂' },
  { id: 'ammo_traps', label: '弹药陷阱' },
  { id: 'special_materials', label: '特殊素材' },
];

const filters = reactive({
  q: '',
  category: '',
  kind: '',
  artStatus: '',
  npcId: 0,
  sortBy: 'templateId',
});

const items = ref<AdminCatalogItemEntry[]>([]);
const summary = ref<AdminItemArtSummary | null>(null);
const total = ref(0);
const offset = ref(0);
const limit = ref(100);
const jumpPage = ref(1);
const projData = ref<AdminProjectilesCatalogResponse | null>(null);

const tintSwatches = ['#ffffff', '#38bdf8', '#f97316', '#ef4444', '#a855f7', '#4ade80', '#facc15'];
const activeTint = ref('#ffffff');

const completionPct = computed(() => {
  if (!summary.value || summary.value.totalTemplates <= 0) return '0.0';
  return ((summary.value.customMappedCount / summary.value.totalTemplates) * 100).toFixed(1);
});

const currentPage = computed(() => Math.floor(offset.value / limit.value) + 1);
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit.value)));

function thumbUrl(entry: AdminCatalogItemEntry): string {
  if (entry.codex?.asset) return `/assets/${entry.codex.asset}`;
  return itemIconUrl(entry.template);
}

function toggleCategory(catId: string) {
  filters.category = filters.category === catId ? '' : catId;
  resetAndLoad();
}

function resetAndLoad() {
  offset.value = 0;
  jumpPage.value = 1;
  void loadItems();
}

function goPage(page: number) {
  const clamped = Math.max(1, Math.min(totalPages.value, Math.floor(page || 1)));
  offset.value = (clamped - 1) * limit.value;
  jumpPage.value = clamped;
  void loadItems();
}

async function loadItems() {
  const res = await apiAdminCatalogItems(props.token, {
    q: filters.q.trim() || undefined,
    category: filters.category || undefined,
    kind: filters.kind.trim() || undefined,
    artStatus: filters.artStatus || undefined,
    npcId: filters.npcId || undefined,
    sortBy: filters.sortBy,
    limit: limit.value,
    offset: offset.value,
  });
  items.value = res.items;
  total.value = res.total;
  if (res.summary) summary.value = res.summary;
}

async function loadProjectiles() {
  projData.value = await apiAdminCatalogProjectiles(props.token);
}

function downloadFile(name: string, content: string, mime: string) {
  const blob = new Blob([content], { type: mime });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}

function exportJson() {
  downloadFile(`item_codex_p${currentPage.value}.json`, JSON.stringify(items.value, null, 2), 'application/json');
}

function exportCsv() {
  const headers = ['templateId', 'name', 'category', 'kind', 'weaponClass', 'effect', 'stack', 'artStatus', 'iconId', 'viewLayout', 'seriesId', 'angleStatus', 'measuredAngleDeg', 'whereUsedCount'];
  const esc = (v: unknown) => `"${String(v ?? '').replace(/"/g, '""')}"`;
  const rows = items.value.map((e) => [
    e.template.templateId,
    e.template.name,
    e.codex?.category ?? '',
    e.template.kind,
    e.template.weaponClass ?? '',
    e.template.effect,
    e.template.stack,
    e.codex?.artStatus ?? 'missing',
    e.codex?.iconId ?? '',
    e.codex?.viewLayout ?? '',
    e.codex?.seriesId ?? '',
    e.codex?.angleStatus ?? '',
    e.codex?.measuredAngleDeg ?? '',
    e.whereUsedCount,
  ].map(esc).join(','));
  downloadFile(`item_codex_p${currentPage.value}.csv`, '\uFEFF' + [headers.join(','), ...rows].join('\n'), 'text/csv;charset=utf-8');
}

watch(() => props.viewMode, (m) => {
  if (m === 'projectiles') void loadProjectiles();
  else void loadItems();
});

watch(() => props.reloadTick, () => {
  void loadItems();
  if (props.viewMode === 'projectiles') void loadProjectiles();
});

onMounted(() => {
  void loadItems();
  void loadProjectiles();
});
</script>

<style scoped>
.checkerboard {
  background-color: #1e293b;
  background-image:
    linear-gradient(45deg, #0f172a 25%, transparent 25%),
    linear-gradient(-45deg, #0f172a 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #0f172a 75%),
    linear-gradient(-45deg, transparent 75%, #0f172a 75%);
  background-size: 12px 12px;
  background-position: 0 0, 0 6px, 6px -6px, -6px 0;
}
</style>
