<template>
  <div
    v-if="open && report"
    data-ui-panel="true"
    class="fixed inset-0 z-[58] bg-black/70 backdrop-blur-[2px] flex items-center justify-center p-3 sm:p-5"
    @click.self="$emit('close')"
  >
    <div
      class="w-full max-w-4xl max-h-[86vh] flex flex-col overflow-hidden shadow-2xl"
      :class="isNeo ? 'neo-frame-9slice bg-[#090d14]/96 text-slate-100' : 'dts-panel border-[#98fb98]/80 bg-[#0d1118]/98 text-slate-100'"
    >
      <!-- Header -->
      <div
        class="px-4 py-2.5 flex items-center justify-between gap-2 shrink-0 border-b"
        :class="isNeo ? 'border-amber-400/25 bg-[#0d131d]/90' : 'border-[#3b4252] bg-[#141923]'"
      >
        <div class="flex items-center gap-2 min-w-0 flex-wrap">
          <span
            class="px-1.5 py-0.5 text-[10px] font-mono font-bold rounded-xs border shrink-0"
            :class="report.isWide
              ? 'border-emerald-400/70 bg-emerald-950/60 text-emerald-200'
              : 'border-amber-400/70 bg-amber-950/60 text-amber-200'"
          >
            {{ report.isWide ? '广域探测' : '本区探测' }}
          </span>
          <h3 class="font-bold text-sm sm:text-base tracking-wide text-[#98fb98] truncate">
            {{ report.deviceName }} · 生命体分布表
          </h3>
          <span
            v-if="report.chargeLeft >= 0"
            class="text-[11px] font-mono text-slate-300 bg-black/40 border border-slate-700/70 px-1.5 py-0.5 rounded-xs"
          >
            {{ isConsoleReport ? `剩余信道 ${report.chargeLeft}` : `剩余电力 ${report.chargeLeft}` }}
          </span>
          <span
            v-if="report.hacked"
            class="text-[10px] font-mono px-1.5 py-0.5 rounded-xs border border-cyan-400/60 bg-cyan-950/50 text-cyan-200"
          >
            禁区已解封
          </span>
          <span
            v-if="report.duelMode"
            class="text-[10px] font-mono px-1.5 py-0.5 rounded-xs border border-rose-400/60 bg-rose-950/50 text-rose-200"
          >
            死斗模式 · 仅探测参战者
          </span>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <label class="inline-flex items-center gap-1.5 text-xs text-slate-300 cursor-pointer select-none">
            <input
              v-model="onlyActiveRows"
              type="checkbox"
              class="accent-emerald-400 cursor-pointer"
            />
            <span>仅看有目标区域</span>
          </label>
          <button
            type="button"
            class="dts-btn !py-1 !px-2.5 text-xs cursor-pointer"
            @click="$emit('close')"
          >
            关闭 [Esc]
          </button>
        </div>
      </div>

      <!-- Authentic PHPDTS Legend Bar -->
      <div
        class="px-4 py-1.5 text-[11px] flex flex-wrap items-center justify-between gap-2 shrink-0 border-b"
        :class="isNeo ? 'border-slate-800/80 bg-[#070b11] text-slate-400' : 'border-[#2c3342] bg-[#0b0e14] text-slate-400'"
      >
        <div class="flex flex-wrap items-center gap-x-3 gap-y-0.5">
          <span><b class="text-amber-300">黄色数字</b>：自己所在区域</span>
          <span><b class="text-slate-100">亮色数字</b>：该区域存活数量</span>
          <span><b class="text-rose-400">×</b>：禁区</span>
          <span v-if="!report.isWide"><b class="text-slate-400">？</b>：普通探测器无法查看远端区域</span>
        </div>
        <div class="font-mono text-[10.5px] text-slate-400">
          已探测 {{ scannedZoneCount }} 区 · 禁区 {{ restrictedZoneCount }} 区 · 目标合计 {{ grandTotal }}
        </div>
      </div>

      <!-- Species Distribution Table -->
      <div class="flex-1 min-h-0 overflow-auto p-2.5">
        <table
          class="w-full border-collapse text-xs"
          :class="isNeo ? 'neo-radar-table' : 'dts-table'"
        >
          <thead class="sticky top-0 z-10">
            <tr>
              <th
                class="py-1.5 px-2 text-left whitespace-nowrap sticky left-0 z-20 min-w-[124px]"
                :class="isNeo ? 'bg-[#111824] border border-slate-700/80 text-amber-200/90' : 'b1'"
              >
                区域
              </th>
              <th
                v-for="col in report.columns"
                :key="'rh-' + col.key"
                class="py-1.5 px-1.5 text-center whitespace-nowrap min-w-[64px]"
                :class="headerCellClass(col.key)"
              >
                {{ col.label }}
              </th>
              <th
                v-if="canTeleport"
                class="py-1.5 px-1.5 text-center whitespace-nowrap w-[58px]"
                :class="isNeo ? 'bg-[#111824] border border-slate-700/80 text-slate-300' : 'b1'"
              >
                操作
              </th>
            </tr>
            <!-- Summary Totals Row pinned below headers -->
            <tr :class="isNeo ? 'bg-[#0e1b1a]' : 'bg-[#13201b]'">
              <td
                class="py-1 px-2 text-left font-bold text-[#98fb98] whitespace-nowrap sticky left-0 z-20"
                :class="isNeo ? 'bg-[#0e1b1a] border border-slate-700/80' : 'b2 !bg-[#13201b]'"
              >
                可见区域总计
              </td>
              <td
                v-for="col in report.columns"
                :key="'rt-' + col.key"
                class="py-1 px-1.5 text-center font-mono font-bold neo-tabular"
                :class="isNeo ? 'border border-slate-700/80' : 'b2 !bg-[#13201b]'"
              >
                <span :class="totalCellTextClass(col.key, report.totals?.[col.key] ?? 0)">
                  {{ (report.totals?.[col.key] ?? 0) > 0 ? report.totals?.[col.key] : '-' }}
                </span>
              </td>
              <td
                v-if="canTeleport"
                class="py-1 px-1.5 text-center text-[10px] text-slate-500"
                :class="isNeo ? 'border border-slate-700/80' : 'b2 !bg-[#13201b]'"
              >
                —
              </td>
            </tr>
          </thead>

          <tbody>
            <tr
              v-for="row in visibleRows"
              :key="'rr-' + row.mapId"
              :class="rowBgClass(row)"
            >
              <td
                class="py-1 px-2 text-left whitespace-nowrap sticky left-0 z-10"
                :class="mapNameCellClass(row)"
              >
                <div class="flex items-center gap-1.5">
                  <span
                    v-if="row.gridCoord"
                    class="text-[10px] font-mono px-1 rounded-xs border"
                    :class="row.isCurrent
                      ? 'border-amber-400/70 bg-amber-950/60 text-amber-300'
                      : row.restricted
                        ? 'border-rose-500/40 bg-rose-950/40 text-rose-400'
                        : 'border-slate-700/70 bg-black/35 text-slate-400'"
                  >{{ row.gridCoord }}</span>
                  <span
                    :class="row.isCurrent
                      ? 'font-bold text-amber-300'
                      : row.restricted
                        ? 'text-rose-300/75 line-through'
                        : 'text-slate-200'"
                  >{{ row.mapName }}</span>
                </div>
              </td>

              <td
                v-for="col in report.columns"
                :key="'rc-' + row.mapId + '-' + col.key"
                class="py-1 px-1.5 text-center font-mono neo-tabular"
                :class="isNeo ? 'border border-slate-800/75' : 'b3'"
                :title="col.key === '-1' && row.otherNote ? row.otherNote : undefined"
              >
                <span v-if="row.restricted" class="text-rose-500 font-bold">×</span>
                <span v-else-if="row.masked" class="text-slate-500">？</span>
                <span
                  v-else
                  :class="countCellTextClass(row, col.key, row.counts?.[col.key] ?? 0)"
                >
                  {{ (row.counts?.[col.key] ?? 0) > 0 ? row.counts?.[col.key] : '-' }}
                </span>
              </td>

              <td
                v-if="canTeleport"
                class="py-0.5 px-1 text-center whitespace-nowrap"
                :class="isNeo ? 'border border-slate-800/75' : 'b3'"
              >
                <span v-if="row.isCurrent" class="text-[10px] font-bold text-amber-300">当前</span>
                <span v-else-if="row.restricted" class="text-[10px] text-rose-400/75">禁区</span>
                <button
                  v-else
                  type="button"
                  class="px-1.5 py-0.5 text-[10.5px] rounded-xs border border-teal-500/55 bg-teal-950/50 text-teal-200 hover:border-emerald-300 hover:text-white cursor-pointer"
                  :title="`传送至 ${row.mapName}（消耗 15 体力）`"
                  @click="$emit('teleport', row.mapId)"
                >
                  传送
                </button>
              </td>
            </tr>

            <tr v-if="visibleRows.length === 0">
              <td
                :colspan="report.columns.length + (canTeleport ? 2 : 1)"
                class="py-6 text-center text-slate-400"
              >
                当前筛选条件下没有包含存活目标的区域。
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { RadarMapRowView, RadarReportView } from '../game/types';

const props = defineProps<{
  open: boolean;
  report: RadarReportView | null;
  isNeo: boolean;
  canTeleport?: boolean;
}>();

defineEmits<{
  (e: 'close'): void;
  (e: 'teleport', mapId: number): void;
}>();

const onlyActiveRows = ref(false);

watch(
  () => props.report?.scanSeq,
  () => {
    onlyActiveRows.value = false;
  },
);

const isConsoleReport = computed(() =>
  Boolean(props.report?.deviceName && props.report.deviceName.includes('控制模块')),
);

const scannedZoneCount = computed(() =>
  (props.report?.rows ?? []).filter((r) => !r.restricted && !r.masked).length,
);

const restrictedZoneCount = computed(() =>
  (props.report?.rows ?? []).filter((r) => r.restricted).length,
);

const grandTotal = computed(() => {
  let sum = 0;
  for (const v of Object.values(props.report?.totals ?? {})) {
    sum += v;
  }
  return sum;
});

const visibleRows = computed<RadarMapRowView[]>(() => {
  const rows = props.report?.rows ?? [];
  if (!onlyActiveRows.value) return rows;
  return rows.filter((r) => r.isCurrent || (!r.restricted && !r.masked && (r.total ?? 0) > 0));
});

function headerCellClass(colKey: string): string {
  const base = props.isNeo ? 'bg-[#111824] border border-slate-700/80' : 'b1';
  if (colKey === '0') return `${base} text-emerald-300`;
  if (colKey === '5' || colKey === '6' || colKey === '14') return `${base} text-rose-300`;
  if (colKey === '2' || colKey === '11' || colKey === '13') return `${base} text-amber-200`;
  return `${base} text-slate-200`;
}

function rowBgClass(row: RadarMapRowView): string {
  if (row.isCurrent) return 'bg-amber-950/35 hover:bg-amber-950/50';
  if (row.restricted) return 'bg-rose-950/20';
  return 'hover:bg-slate-800/35';
}

function mapNameCellClass(row: RadarMapRowView): string {
  if (!props.isNeo) {
    if (row.isCurrent) return 'b2 !bg-[#261f0b]';
    if (row.restricted) return 'b2 !bg-[#1a0d12]';
    return 'b2';
  }
  if (row.isCurrent) return 'border border-slate-800/75 bg-[#1e1809]';
  if (row.restricted) return 'border border-slate-800/75 bg-[#140a0e]';
  return 'border border-slate-800/75 bg-[#0b1018]';
}

function countCellTextClass(row: RadarMapRowView, colKey: string, val: number): string {
  if (row.isCurrent) {
    return val > 0 ? 'text-amber-300 font-bold' : 'text-amber-300/60 font-bold';
  }
  if (val <= 0) return 'text-slate-600';
  if (colKey === '0') return 'text-emerald-300 font-bold';
  if (colKey === '5' || colKey === '6' || colKey === '14') return 'text-rose-300 font-bold';
  if (colKey === '2' || colKey === '11' || colKey === '13') return 'text-amber-200 font-semibold';
  if (colKey === '-1' && row.otherNote) return 'text-cyan-200 font-semibold underline decoration-dotted cursor-help';
  return 'text-slate-100 font-semibold';
}

function totalCellTextClass(colKey: string, val: number): string {
  if (val <= 0) return 'text-slate-600';
  if (colKey === '0') return 'text-emerald-300';
  if (colKey === '5' || colKey === '6' || colKey === '14') return 'text-rose-300';
  if (colKey === '2' || colKey === '11' || colKey === '13') return 'text-amber-200';
  return 'text-slate-100';
}
</script>
