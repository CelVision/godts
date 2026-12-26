<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/80 backdrop-blur-sm p-4"
    @click.self="$emit('close')"
  >
    <div class="w-full max-w-4xl max-h-[90vh] overflow-y-auto rounded-2xl border border-slate-700 bg-slate-900 shadow-2xl text-xs text-slate-200">
      <!-- Header -->
      <div class="flex items-center justify-between border-b border-slate-800 px-5 py-3.5">
        <div>
          <div class="flex items-center gap-2">
            <h3 class="text-base font-bold text-slate-100">{{ entry.template.name }}</h3>
            <span class="px-2 py-0.5 rounded bg-slate-800 font-mono text-[11px] text-cyan-300">{{ entry.template.kind }}</span>
            <span
              v-if="entry.codex?.viewLayout === 'dual_side_top'"
              class="px-2 py-0.5 rounded bg-amber-500/20 text-amber-300 border border-amber-500/40 text-[10px] font-semibold"
            >
              2×1 双视图
            </span>
          </div>
          <div class="mt-0.5 text-[11px] font-mono text-slate-400">
            templateId: {{ entry.template.templateId }}
            <span v-if="entry.codex?.iconId" class="ml-3 text-emerald-300">iconId: {{ entry.codex.iconId }}</span>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-600 text-slate-200"
            @click="showGuides = !showGuides"
          >
            {{ showGuides ? '隐藏基准轴线' : '显示基准轴线' }}
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 font-semibold"
            @click="$emit('edit', entry)"
          >
            编辑模板
          </button>
          <button
            type="button"
            class="px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-rose-700 text-slate-300 hover:text-white"
            @click="$emit('close')"
          >
            关闭
          </button>
        </div>
      </div>

      <!-- Body -->
      <div class="p-5 space-y-5">
        <!-- 128x128 Previews + Angle Guide Overlay -->
        <div class="flex flex-wrap gap-5 items-start">
          <div class="space-y-1.5">
            <div class="text-[11px] text-slate-400 font-semibold">
              UI 图标 / 侧视图 (128×128)
            </div>
            <div class="relative w-[160px] h-[160px] rounded-xl border border-slate-700 overflow-hidden checkerboard flex items-center justify-center">
              <img :src="mainAssetUrl" class="w-[128px] h-[128px] object-contain" alt="" />
              <svg v-if="showGuides" class="pointer-events-none absolute inset-0 w-full h-full" viewBox="0 0 160 160">
                <line x1="80" y1="0" x2="80" y2="160" stroke="rgba(148,163,184,0.35)" stroke-dasharray="3 3" />
                <line x1="0" y1="80" x2="160" y2="80" stroke="rgba(148,163,184,0.35)" stroke-dasharray="3 3" />
                <line
                  v-if="guideMode === 'diag_45'"
                  x1="16"
                  y1="144"
                  x2="144"
                  y2="16"
                  stroke="rgba(56,189,248,0.85)"
                  stroke-width="1.5"
                />
                <line
                  v-else-if="guideMode === 'horiz_0'"
                  x1="12"
                  y1="80"
                  x2="148"
                  y2="80"
                  stroke="rgba(250,204,21,0.9)"
                  stroke-width="1.5"
                />
                <circle cx="80" cy="80" r="3" fill="rgba(244,63,94,0.8)" />
              </svg>
            </div>
          </div>

          <div v-if="worldAssetUrl" class="space-y-1.5">
            <div class="text-[11px] text-amber-300 font-semibold">
              战场俯视图 worldAsset (128×128)
            </div>
            <div class="relative w-[160px] h-[160px] rounded-xl border border-amber-500/40 overflow-hidden checkerboard flex items-center justify-center">
              <img :src="worldAssetUrl" class="w-[128px] h-[128px] object-contain" alt="" />
              <svg v-if="showGuides" class="pointer-events-none absolute inset-0 w-full h-full" viewBox="0 0 160 160">
                <line x1="80" y1="0" x2="80" y2="160" stroke="rgba(148,163,184,0.3)" stroke-dasharray="3 3" />
                <line x1="12" y1="80" x2="148" y2="80" stroke="rgba(250,204,21,0.9)" stroke-width="1.5" />
                <polygon points="146,80 136,75 136,85" fill="rgba(250,204,21,0.9)" />
              </svg>
            </div>
          </div>

          <!-- Context Mini Previews -->
          <div class="space-y-1.5">
            <div class="text-[11px] text-slate-400 font-semibold">战场多态缩略预览</div>
            <div class="grid grid-cols-2 gap-2">
              <div class="w-20 h-20 rounded-lg bg-slate-950 border border-slate-800 flex flex-col items-center justify-center gap-1">
                <img :src="mainAssetUrl" class="w-7 h-7 object-contain drop-shadow" alt="" />
                <span class="text-[9px] text-slate-500">地面掉落</span>
              </div>
              <div class="w-20 h-20 rounded-lg bg-slate-950 border border-slate-800 flex flex-col items-center justify-center gap-1">
                <img :src="worldAssetUrl || mainAssetUrl" class="w-9 h-9 object-contain" alt="" />
                <span class="text-[9px] text-slate-500">{{ worldAssetUrl ? '俯视手持' : '挥砍/投掷' }}</span>
              </div>
            </div>
          </div>

          <!-- NPC Reference Portraits -->
          <div v-if="entry.codex?.npcOwners?.length" class="space-y-1.5">
            <div class="text-[11px] text-cyan-300 font-semibold">关联 NPC 原头像参考</div>
            <div class="flex flex-wrap gap-2">
              <div
                v-for="ow in entry.codex.npcOwners"
                :key="`${ow.npcId}_${ow.slot}`"
                class="flex items-center gap-2 rounded-lg bg-slate-950 border border-slate-700 px-2 py-1.5"
              >
                <img :src="`/img/${ow.avatar}`" class="w-10 h-10 rounded-full object-cover border border-slate-600" alt="" />
                <div>
                  <div class="text-[11px] font-semibold text-slate-100">{{ ow.name }}</div>
                  <div class="text-[10px] font-mono text-slate-400">#{{ ow.npcId }} · {{ ow.slot }}</div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Metadata Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-3 rounded-xl bg-slate-950/70 border border-slate-800 p-4">
          <div><span class="text-slate-500">分域 / 子类：</span><span class="font-mono text-slate-200">{{ entry.codex?.category }} / {{ entry.template.weaponClass || '-' }}</span></div>
          <div><span class="text-slate-500">威力 / 耐久：</span><span class="text-slate-200">{{ entry.template.effect }} / {{ entry.template.stack < 0 ? '∞ (-1)' : entry.template.stack }}</span></div>
          <div><span class="text-slate-500">系列 ID：</span><span class="font-mono text-amber-300">{{ entry.codex?.seriesId || '-' }}</span></div>
          <div><span class="text-slate-500">弹幕形状：</span><span class="font-mono text-purple-300">{{ entry.codex?.barrageShape || '-' }}</span></div>
          <div><span class="text-slate-500">角度策略：</span><span class="font-mono text-slate-200">{{ entry.codex?.anglePolicy || '未校验' }} ({{ entry.codex?.angleStatus || '-' }})</span></div>
          <div>
            <span class="text-slate-500">实测 / 校准：</span>
            <span class="font-mono text-slate-200">
              {{ fmtDeg(entry.codex?.measuredAngleDeg) }} / 期望 {{ fmtDeg(entry.codex?.expectedAngleDeg) }} / 旋正 {{ fmtDeg(entry.codex?.calibratedDeg) }}
            </span>
          </div>
          <div class="md:col-span-2"><span class="text-slate-500">Neta 来源：</span><span class="text-slate-200">{{ entry.codex?.netaSource || '-' }}</span></div>
          <div v-if="entry.codex?.poisonDisguiseOf" class="md:col-span-2 text-rose-300">
            毒补给伪装：强制共享正常补给 <code>{{ entry.codex.poisonDisguiseOf }}</code> 的贴图，严禁泄露毒性。
          </div>
          <div class="md:col-span-2"><span class="text-slate-500">Flags：</span><span class="font-mono text-slate-300">{{ (entry.template.flags || []).join(', ') || '-' }}</span></div>
        </div>

        <!-- 1:N Shared TemplateIds -->
        <div v-if="entry.codex?.sharedTemplateIds?.length" class="space-y-2">
          <div class="text-[11px] font-semibold text-slate-300">
            1:N 复用清单（共 {{ entry.codex.sharedTemplateIds.length }} 个 templateId 共享此物理贴图）
          </div>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="tid in entry.codex.sharedTemplateIds"
              :key="tid"
              type="button"
              class="px-2 py-1 rounded font-mono text-[10px] border transition"
              :class="tid === entry.template.templateId
                ? 'bg-emerald-500/20 border-emerald-500/50 text-emerald-200'
                : 'bg-slate-950 border-slate-700 text-slate-300 hover:border-amber-400'"
              @click="$emit('jump-template', tid)"
            >
              {{ tid }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { itemIconUrl } from '../../game/assets';
import type { AdminCatalogItemEntry } from '../../game/types';

const props = defineProps<{
  entry: AdminCatalogItemEntry;
}>();

defineEmits<{
  close: [];
  edit: [entry: AdminCatalogItemEntry];
  'jump-template': [templateId: string];
}>();

const showGuides = ref(true);

const mainAssetUrl = computed(() => {
  if (props.entry.codex?.asset) {
    return `/assets/${props.entry.codex.asset}`;
  }
  return itemIconUrl(props.entry.template);
});

const worldAssetUrl = computed(() => {
  if (props.entry.codex?.worldAsset) {
    return `/assets/${props.entry.codex.worldAsset}`;
  }
  return '';
});

const guideMode = computed(() => {
  const p = props.entry.codex?.anglePolicy;
  if (p === 'diag_45' || p === 'horiz_0' || p === 'exempt') return p;
  const k = props.entry.template.kind || '';
  if (k.startsWith('WG') || k.startsWith('WJ')) return 'horiz_0';
  if (k.startsWith('WK') || k.startsWith('WP') || k.startsWith('WB')) return 'diag_45';
  return 'exempt';
});

function fmtDeg(v?: number): string {
  if (v === undefined || v === null || Number.isNaN(v)) return '-';
  return `${v.toFixed(1)}°`;
}
</script>

<style scoped>
.checkerboard {
  background-color: #1e293b;
  background-image:
    linear-gradient(45deg, #0f172a 25%, transparent 25%),
    linear-gradient(-45deg, #0f172a 25%, transparent 25%),
    linear-gradient(45deg, transparent 75%, #0f172a 75%),
    linear-gradient(-45deg, transparent 75%, #0f172a 75%);
  background-size: 16px 16px;
  background-position: 0 0, 0 8px, 8px -8px, -8px 0;
}
</style>
