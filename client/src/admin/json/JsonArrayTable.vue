<template>
  <div class="space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 pb-2">
      <div class="flex flex-wrap items-center gap-2 text-xs">
        <span class="font-mono text-sky-300 font-semibold">{{ pathLabel }}</span>
        <span class="text-slate-400">共 {{ rawArray.length }} 行（筛选后 {{ filteredRows.length }} 行）</span>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <input
          v-model="filterText"
          type="text"
          class="adm-input w-56"
          placeholder="搜索物品名/templateId/数值..."
        />
        <button type="button" class="adm-btn adm-btn-primary" @click="appendRow">+ 新增行</button>
        <button type="button" class="adm-btn" @click="$emit('close')">返回树视图</button>
      </div>
    </div>

    <div v-if="totalPages > 1" class="flex flex-wrap items-center gap-2 text-xs font-mono text-slate-400">
      <span>第 {{ pageIndex + 1 }} / {{ totalPages }} 页</span>
      <button type="button" class="adm-btn" :disabled="pageIndex <= 0" @click="pageIndex--">上一页</button>
      <button type="button" class="adm-btn" :disabled="pageIndex + 1 >= totalPages" @click="pageIndex++">下一页</button>
    </div>

    <div class="overflow-x-auto border border-slate-800 rounded max-h-[62vh] overflow-y-auto">
      <table class="adm-table">
        <thead>
          <tr>
            <th class="w-12">#</th>
            <th v-for="col in columns" :key="col" class="font-mono">{{ col }}</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="pagedRows.length === 0">
            <td :colspan="columns.length + 2" class="text-center text-slate-500 py-6">
              当前没有可显示的记录
            </td>
          </tr>
          <tr v-for="row in pagedRows" :key="row.idx" class="hover:bg-slate-800/35">
            <td class="font-mono text-slate-400">{{ row.idx }}</td>

            <td v-for="col in columns" :key="col" class="align-top">
              <template v-if="col === 'spawnTier'">
                <select
                  :value="String(cellVal(row.obj, col) ?? 'ground')"
                  class="adm-input !py-1 !text-xs font-mono"
                  @change="updateCell(row.idx, col, ($event.target as HTMLSelectElement).value)"
                >
                  <option value="ground">ground</option>
                  <option value="ground_forced">ground_forced</option>
                  <option value="small_chest">small_chest</option>
                  <option value="large_chest">large_chest</option>
                  <option value="chest">chest</option>
                </select>
              </template>

              <template v-else-if="col === 'templateId' || col === 'item.templateId'">
                <div class="space-y-1 min-w-[210px]">
                  <div class="flex items-center gap-1">
                    <input
                      :value="String(cellVal(row.obj, col) ?? '')"
                      type="text"
                      class="adm-input !py-1 !text-xs font-mono flex-1 min-w-[130px]"
                      @change="updateCell(row.idx, col, ($event.target as HTMLInputElement).value)"
                    />
                    <button
                      type="button"
                      class="adm-btn !py-1 !px-2 !text-[11px]"
                      @click="pickItemForCell(row.idx, col, String(cellVal(row.obj, col) ?? ''))"
                    >
                      选物品
                    </button>
                  </div>
                  <div v-if="resolveItemLabel(cellVal(row.obj, col))" class="text-[11px] text-emerald-300 truncate max-w-[240px]">
                    {{ resolveItemLabel(cellVal(row.obj, col)) }}
                  </div>
                </div>
              </template>

              <template v-else-if="typeof cellVal(row.obj, col) === 'boolean'">
                <input
                  type="checkbox"
                  :checked="Boolean(cellVal(row.obj, col))"
                  @change="updateCell(row.idx, col, !Boolean(cellVal(row.obj, col)))"
                />
              </template>

              <template v-else-if="typeof cellVal(row.obj, col) === 'number'">
                <input
                  :value="Number(cellVal(row.obj, col))"
                  type="number"
                  step="any"
                  class="adm-input !py-1 !text-xs font-mono w-24"
                  @change="updateNumberCell(row.idx, col, ($event.target as HTMLInputElement).value)"
                />
              </template>

              <template v-else-if="isComplexCell(cellVal(row.obj, col))">
                <input
                  :value="JSON.stringify(cellVal(row.obj, col))"
                  type="text"
                  class="adm-input !py-1 !text-xs font-mono min-w-[150px]"
                  title="编辑 JSON 数组或对象"
                  @change="updateJsonCell(row.idx, col, $event)"
                />
              </template>

              <template v-else>
                <input
                  :value="cellVal(row.obj, col) === undefined || cellVal(row.obj, col) === null ? '' : String(cellVal(row.obj, col))"
                  type="text"
                  class="adm-input !py-1 !text-xs font-mono min-w-[120px]"
                  @change="updateCell(row.idx, col, ($event.target as HTMLInputElement).value)"
                />
              </template>
            </td>

            <td class="whitespace-nowrap">
              <div class="flex items-center gap-1">
                <button type="button" class="adm-btn !py-0.5 !px-1.5" @click="$emit('duplicate-item', arrayPath, row.idx)">复制</button>
                <button type="button" class="adm-btn !py-0.5 !px-1.5" @click="$emit('move-item', arrayPath, row.idx, -1)">↑</button>
                <button type="button" class="adm-btn !py-0.5 !px-1.5" @click="$emit('move-item', arrayPath, row.idx, 1)">↓</button>
                <button type="button" class="adm-btn adm-btn-danger !py-0.5 !px-1.5" @click="$emit('delete-node', [...arrayPath, row.idx])">删</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { AdminConfigRefsResponse } from '../types';
import {
  columnToSubPath,
  createDefaultArrayItem,
  extractTableColumns,
  getByPath,
  getCellByColumn,
  isPlainObject,
  pathToKey,
  type JsonPath,
} from './jsonHelpers';

const props = defineProps<{
  root: unknown;
  arrayPath: JsonPath;
  refs: AdminConfigRefsResponse | null;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'update-value', path: JsonPath, val: unknown): void;
  (e: 'append-item', arrayPath: JsonPath, val: unknown): void;
  (e: 'duplicate-item', arrayPath: JsonPath, index: number): void;
  (e: 'move-item', arrayPath: JsonPath, index: number, delta: -1 | 1): void;
  (e: 'delete-node', path: JsonPath): void;
  (e: 'pick-item', path: JsonPath, currentVal: string): void;
}>();

const filterText = ref('');
const pageIndex = ref(0);
const pageSize = 50;

const pathLabel = computed(() => pathToKey(props.arrayPath));

const rawArray = computed<unknown[]>(() => {
  const v = getByPath(props.root, props.arrayPath);
  return Array.isArray(v) ? v : [];
});

const columns = computed(() => extractTableColumns(rawArray.value));

const objectRows = computed(() => {
  const out: Array<{ idx: number; obj: Record<string, unknown> }> = [];
  rawArray.value.forEach((item, idx) => {
    if (isPlainObject(item)) {
      out.push({ idx, obj: item });
    }
  });
  return out;
});

function resolveItemLabel(val: unknown): string {
  if (typeof val !== 'string' || !val || !props.refs?.items) return '';
  const it = props.refs.items[val];
  return it ? `${it.name} (${it.kind} 效${it.effect}/耐${it.stack})` : `未解析: ${val}`;
}

const filteredRows = computed(() => {
  const q = filterText.value.trim().toLowerCase();
  if (!q) return objectRows.value;
  return objectRows.value.filter(({ obj }) => {
    const rawStr = JSON.stringify(obj).toLowerCase();
    if (rawStr.includes(q)) return true;
    const tid = (isPlainObject(obj.item) ? obj.item.templateId : obj.templateId) as unknown;
    if (typeof tid === 'string' && tid) {
      const label = resolveItemLabel(tid).toLowerCase();
      if (label.includes(q)) return true;
    }
    return false;
  });
});

const totalPages = computed(() => Math.max(1, Math.ceil(filteredRows.value.length / pageSize)));
const pagedRows = computed(() => {
  const start = pageIndex.value * pageSize;
  return filteredRows.value.slice(start, start + pageSize);
});

watch([filterText, () => props.arrayPath], () => {
  pageIndex.value = 0;
});

function cellVal(obj: Record<string, unknown>, col: string): unknown {
  return getCellByColumn(obj, col);
}

function isComplexCell(v: unknown): boolean {
  return Array.isArray(v) || isPlainObject(v);
}

function updateCell(rowIdx: number, col: string, val: unknown): void {
  emit('update-value', [...props.arrayPath, ...columnToSubPath(rowIdx, col)], val);
}

function updateNumberCell(rowIdx: number, col: string, raw: string): void {
  const n = Number(raw);
  updateCell(rowIdx, col, Number.isFinite(n) ? n : 0);
}

function updateJsonCell(rowIdx: number, col: string, ev: Event): void {
  const input = ev.target as HTMLInputElement;
  try {
    const parsed = JSON.parse(input.value);
    updateCell(rowIdx, col, parsed);
  } catch {
    input.value = JSON.stringify(cellVal(rawArray.value[rowIdx] as Record<string, unknown>, col));
  }
}

function pickItemForCell(rowIdx: number, col: string, curVal: string): void {
  emit('pick-item', [...props.arrayPath, ...columnToSubPath(rowIdx, col)], curVal);
}

function appendRow(): void {
  emit('append-item', props.arrayPath, createDefaultArrayItem(rawArray.value));
}
</script>
