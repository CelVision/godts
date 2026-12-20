<template>
  <div class="pt-3 border-t border-slate-800 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <span class="font-bold text-slate-200">DIY 技能模组组装器 ({{ modelValue.length }})</span>
        <span class="ml-2 text-[11px] text-slate-400">可自由搭配共享技能、NPC 独占技与初始 Buff；保存时严格校验权限</span>
      </div>
      <button
        v-if="hasLegacySkills"
        type="button"
        class="px-2.5 py-1 rounded bg-indigo-600/80 hover:bg-indigo-500 text-white text-[11px] font-medium"
        @click="migrateLegacySkills"
      >
        一键迁移旧版 clubSkills ({{ legacyKeys.length }})
      </button>
    </div>

    <div v-if="hasLegacySkills" class="rounded border border-indigo-500/40 bg-indigo-950/30 px-2.5 py-1.5 text-[11px] text-indigo-200">
      检测到旧版 <code class="font-mono">clubSkills</code>：{{ legacyKeys.join(', ') }}。运行期已自动兼容；可点击右上角迁移为结构化模组以便可视化微调。
    </div>

    <!-- Attached skill list -->
    <div v-if="modelValue.length === 0" class="rounded-lg border border-dashed border-slate-700 bg-slate-950/40 px-3 py-3 text-[11px] text-slate-400">
      当前未显式挂载自定义技能模组（仍会按社团 ID 与 AI 蓝图默认技能装配）。从下方目录点击添加即可自由组装。
    </div>
    <div v-else class="space-y-2">
      <div
        v-for="(g, idx) in modelValue"
        :key="`${g.id}-${idx}`"
        class="rounded-lg border border-slate-700/80 bg-slate-950/70 p-2.5 space-y-2"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <span class="font-bold text-slate-100">{{ skillMeta(g.id)?.name || g.id }}</span>
            <code class="text-[10px] text-slate-400 font-mono">{{ g.id }}</code>
            <span class="px-1.5 py-0.5 rounded text-[10px]" :class="scopeBadgeClass(skillMeta(g.id)?.scope)">
              {{ scopeLabel(skillMeta(g.id)?.scope) }}
            </span>
          </div>
          <div class="flex items-center gap-2">
            <label v-if="(skillMeta(g.id)?.maxLevel ?? 0) > 0" class="flex items-center gap-1 text-[11px] text-slate-300">
              <span>Lv</span>
              <input
                type="number"
                min="0"
                :max="skillMeta(g.id)?.maxLevel ?? 6"
                :value="g.level ?? 0"
                class="w-12 rounded bg-slate-900 border border-slate-700 px-1.5 py-0.5 text-slate-100"
                @input="updateGrant(idx, { level: Number(($event.target as HTMLInputElement).value || 0) })"
              />
            </label>
            <label class="flex items-center gap-1 text-[11px] text-slate-300 cursor-pointer">
              <input
                type="checkbox"
                :checked="g.active !== false"
                @change="updateGrant(idx, { active: ($event.target as HTMLInputElement).checked })"
              />
              <span>启用</span>
            </label>
            <button
              type="button"
              class="text-[11px] text-cyan-300 hover:text-cyan-200"
              @click="toggleTriggerPanel(g.id)"
            >
              {{ expandedTrigger[g.id] ? '收起 AI 触发' : 'AI 触发覆盖' }}
            </button>
            <button
              type="button"
              class="text-[11px] text-rose-400 hover:text-rose-300"
              @click="removeGrant(idx)"
            >
              移除
            </button>
          </div>
        </div>
        <div v-if="skillMeta(g.id)?.desc" class="text-[11px] text-slate-400">
          {{ skillMeta(g.id)?.desc }}
        </div>
        <div v-if="expandedTrigger[g.id]" class="grid grid-cols-2 sm:grid-cols-5 gap-2 pt-2 border-t border-slate-800/80 text-[11px]">
          <label class="space-y-0.5 block">
            <span class="text-slate-400">冷却 (s)</span>
            <input
              type="number"
              step="0.5"
              min="0"
              :value="g.aiOverride?.cdSec ?? skillMeta(g.id)?.defaultAiTrigger?.cdSec ?? ''"
              class="w-full rounded bg-slate-900 border border-slate-700 px-1.5 py-1 text-slate-100"
              @input="updateAIOverride(idx, 'cdSec', parseOptNum($event))"
            />
          </label>
          <label class="space-y-0.5 block">
            <span class="text-slate-400">最小距离 (m)</span>
            <input
              type="number"
              step="0.5"
              min="0"
              :value="g.aiOverride?.minRangeM ?? skillMeta(g.id)?.defaultAiTrigger?.minRangeM ?? ''"
              class="w-full rounded bg-slate-900 border border-slate-700 px-1.5 py-1 text-slate-100"
              @input="updateAIOverride(idx, 'minRangeM', parseOptNum($event))"
            />
          </label>
          <label class="space-y-0.5 block">
            <span class="text-slate-400">最大距离 (m)</span>
            <input
              type="number"
              step="0.5"
              min="0"
              :value="g.aiOverride?.maxRangeM ?? skillMeta(g.id)?.defaultAiTrigger?.maxRangeM ?? ''"
              class="w-full rounded bg-slate-900 border border-slate-700 px-1.5 py-1 text-slate-100"
              @input="updateAIOverride(idx, 'maxRangeM', parseOptNum($event))"
            />
          </label>
          <label class="space-y-0.5 block">
            <span class="text-slate-400">血量上限 (0~1)</span>
            <input
              type="number"
              step="0.05"
              min="0"
              max="1"
              :value="g.aiOverride?.hpPctMax ?? skillMeta(g.id)?.defaultAiTrigger?.hpPctMax ?? ''"
              class="w-full rounded bg-slate-900 border border-slate-700 px-1.5 py-1 text-slate-100"
              @input="updateAIOverride(idx, 'hpPctMax', parseOptNum($event))"
            />
          </label>
          <label class="flex items-end gap-1.5 pb-1 text-slate-300 cursor-pointer">
            <input
              type="checkbox"
              :checked="Boolean(g.aiOverride?.useRage ?? skillMeta(g.id)?.defaultAiTrigger?.useRage)"
              @change="updateAIOverride(idx, 'useRage', ($event.target as HTMLInputElement).checked)"
            />
            <span>消耗怒气</span>
          </label>
        </div>
      </div>
    </div>

    <!-- Picker catalog -->
    <div class="rounded-lg border border-slate-800 bg-slate-950/60 p-2.5 space-y-2">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap gap-1">
          <button
            v-for="tab in scopeTabs"
            :key="tab.key"
            type="button"
            class="px-2 py-0.5 rounded text-[11px] border transition"
            :class="activeTab === tab.key
              ? 'bg-amber-500/20 border-amber-400 text-amber-200'
              : 'bg-slate-900 border-slate-700 text-slate-400 hover:text-slate-200'"
            @click="activeTab = tab.key"
          >
            {{ tab.label }}
          </button>
        </div>
        <input
          v-model="searchQ"
          placeholder="搜索技能名或 ID..."
          class="rounded bg-slate-900 border border-slate-700 px-2 py-1 text-[11px] text-slate-100 w-48"
        />
      </div>
      <div class="max-h-44 overflow-y-auto grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-1.5 pr-1">
        <button
          v-for="sk in filteredCatalog"
          :key="sk.id"
          type="button"
          class="text-left rounded border border-slate-800 bg-slate-900/70 hover:border-amber-400/70 px-2 py-1.5 transition disabled:opacity-40"
          :disabled="attachedIds.has(sk.id)"
          @click="addSkill(sk)"
        >
          <div class="flex items-center justify-between gap-1">
            <span class="font-semibold text-slate-100 truncate">{{ sk.name }}</span>
            <span class="text-[10px] px-1 rounded shrink-0" :class="scopeBadgeClass(sk.scope)">
              {{ attachedIds.has(sk.id) ? '已添加' : scopeLabel(sk.scope) }}
            </span>
          </div>
          <div class="text-[10px] text-slate-400 truncate">{{ sk.id }} · {{ sk.kind }}</div>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import type { AdminConfigRefSkill, NpcSkillGrant, SkillAITriggerDef } from '../types';

const props = defineProps<{
  modelValue: NpcSkillGrant[];
  legacyClubSkills?: Record<string, unknown>;
  skillsCatalog: Record<string, AdminConfigRefSkill>;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', next: NpcSkillGrant[]): void;
  (e: 'clear-legacy-skills'): void;
}>();

const activeTab = ref<'all' | 'shared' | 'npc_only' | 'status'>('all');
const searchQ = ref('');
const expandedTrigger = ref<Record<string, boolean>>({});

const scopeTabs = [
  { key: 'all', label: '全部 DIY 可选' },
  { key: 'shared', label: '共享技能' },
  { key: 'npc_only', label: 'NPC 独占' },
  { key: 'status', label: '初始 Buff' },
] as const;

const legacyKeys = computed(() => Object.keys(props.legacyClubSkills || {}));
const hasLegacySkills = computed(() => legacyKeys.value.length > 0);
const attachedIds = computed(() => new Set(props.modelValue.map((g) => g.id)));

const filteredCatalog = computed(() => {
  const q = searchQ.value.trim().toLowerCase();
  return Object.values(props.skillsCatalog)
    .filter((sk) => sk.diyAllowed)
    .filter((sk) => activeTab.value === 'all' || sk.scope === activeTab.value)
    .filter((sk) => !q || sk.id.toLowerCase().includes(q) || sk.name.toLowerCase().includes(q) || sk.desc.toLowerCase().includes(q))
    .sort((a, b) => a.id.localeCompare(b.id));
});

function skillMeta(id: string): AdminConfigRefSkill | undefined {
  return props.skillsCatalog[id];
}

function scopeLabel(scope?: string): string {
  switch (scope) {
    case 'npc_only': return 'NPC独占';
    case 'status': return 'Buff';
    case 'shared': return '共享';
    default: return scope || '未知';
  }
}

function scopeBadgeClass(scope?: string): string {
  switch (scope) {
    case 'npc_only': return 'bg-rose-500/20 text-rose-300';
    case 'status': return 'bg-cyan-500/20 text-cyan-300';
    default: return 'bg-emerald-500/20 text-emerald-300';
  }
}

function toggleTriggerPanel(id: string) {
  expandedTrigger.value[id] = !expandedTrigger.value[id];
}

function addSkill(sk: AdminConfigRefSkill) {
  if (attachedIds.value.has(sk.id)) return;
  emit('update:modelValue', [...props.modelValue, { id: sk.id, level: sk.maxLevel ? 1 : undefined, active: true }]);
}

function removeGrant(idx: number) {
  const next = [...props.modelValue];
  next.splice(idx, 1);
  emit('update:modelValue', next);
}

function updateGrant(idx: number, patch: Partial<NpcSkillGrant>) {
  const next = props.modelValue.map((g, i) => (i === idx ? { ...g, ...patch } : g));
  emit('update:modelValue', next);
}

function parseOptNum(ev: Event): number | undefined {
  const raw = (ev.target as HTMLInputElement).value;
  if (raw === '') return undefined;
  const n = Number(raw);
  return Number.isFinite(n) ? n : undefined;
}

function updateAIOverride<K extends keyof SkillAITriggerDef>(idx: number, key: K, val: SkillAITriggerDef[K]) {
  const cur = props.modelValue[idx];
  const nextOv: SkillAITriggerDef = { ...(cur.aiOverride || {}) };
  if (val === undefined) {
    delete nextOv[key];
  } else {
    nextOv[key] = val;
  }
  updateGrant(idx, { aiOverride: Object.keys(nextOv).length > 0 ? nextOv : undefined });
}

function migrateLegacySkills() {
  const next = [...props.modelValue];
  const seen = new Set(next.map((g) => g.id));
  for (const [id, raw] of Object.entries(props.legacyClubSkills || {})) {
    if (seen.has(id) || !props.skillsCatalog[id]?.diyAllowed) continue;
    const grant: NpcSkillGrant = { id, active: true };
    if (raw && typeof raw === 'object' && !Array.isArray(raw)) {
      const m = raw as Record<string, unknown>;
      if (typeof m.lvl === 'number' && m.lvl > 0) grant.level = m.lvl;
      if (typeof m.active === 'number') grant.active = m.active > 0;
    }
    next.push(grant);
    seen.add(id);
  }
  emit('update:modelValue', next);
  emit('clear-legacy-skills');
}
</script>
