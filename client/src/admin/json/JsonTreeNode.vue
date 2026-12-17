<template>
  <div class="select-text">
    <div
      class="group flex flex-wrap items-center gap-1.5 py-0.5 px-1.5 rounded text-xs"
      :class="[
        isMatched ? 'bg-amber-500/15 ring-1 ring-amber-400/40' : 'hover:bg-slate-900/80',
      ]"
    >
      <!-- Expand / Collapse Toggle for Containers -->
      <button
        v-if="isContainer"
        type="button"
        class="w-4 h-4 inline-flex items-center justify-center rounded text-[10px] font-mono bg-slate-800 text-slate-300 hover:bg-slate-700 cursor-pointer shrink-0"
        @click="$emit('toggle-expand', myPathKey)"
      >
        {{ effectivelyExpanded ? '▾' : '▸' }}
      </button>
      <span v-else class="w-4 inline-block shrink-0"></span>

      <!-- Key / Index Label -->
      <span
        class="font-mono shrink-0"
        :class="typeof nodeKey === 'number' ? 'text-slate-400' : 'text-sky-300 font-medium'"
      >
        {{ typeof nodeKey === 'number' ? `[${nodeKey}]` : nodeKey }}
      </span>
      <span class="text-slate-600">:</span>

      <!-- Container Preview & Quick Actions -->
      <template v-if="isContainer">
        <span class="text-[11px] font-mono text-slate-400">
          {{ containerSummary }}
        </span>

        <button
          v-if="isObjectArray"
          type="button"
          class="px-1.5 py-0.5 rounded bg-sky-900/60 border border-sky-500/40 text-sky-200 hover:bg-sky-800/80 text-[10px] cursor-pointer"
          @click="$emit('open-table', path)"
        >
          表格视图
        </button>

        <button
          v-if="valueType === 'object'"
          type="button"
          class="px-1.5 py-0.5 rounded bg-slate-800 text-emerald-300 hover:bg-slate-700 text-[10px] cursor-pointer opacity-75 group-hover:opacity-100"
          @click="addingProp = !addingProp"
        >
          + 字段
        </button>

        <button
          v-if="valueType === 'array'"
          type="button"
          class="px-1.5 py-0.5 rounded bg-slate-800 text-emerald-300 hover:bg-slate-700 text-[10px] cursor-pointer opacity-75 group-hover:opacity-100"
          @click="onAppendItem"
        >
          + 新增项
        </button>
      </template>

      <!-- Primitive Leaf Editors -->
      <template v-else>
        <input
          v-if="valueType === 'string'"
          :value="String(value ?? '')"
          type="text"
          class="bg-slate-950 border border-slate-700/80 focus:border-sky-400 rounded px-1.5 py-0.5 font-mono text-xs text-emerald-300 min-w-[160px] flex-1 max-w-lg"
          @change="onStringChange"
        />

        <input
          v-else-if="valueType === 'number'"
          :value="Number(value)"
          type="number"
          step="any"
          class="bg-slate-950 border border-slate-700/80 focus:border-sky-400 rounded px-1.5 py-0.5 font-mono text-xs text-amber-300 w-32"
          @change="onNumberChange"
        />

        <label
          v-else-if="valueType === 'boolean'"
          class="inline-flex items-center gap-1.5 cursor-pointer font-mono text-xs text-violet-300"
        >
          <input
            type="checkbox"
            :checked="Boolean(value)"
            @change="$emit('update-value', path, !Boolean(value))"
          />
          <span>{{ value ? 'true' : 'false' }}</span>
        </label>

        <span
          v-else
          class="px-1.5 py-0.5 rounded bg-slate-800 font-mono text-[11px] text-slate-400"
        >
          null
        </span>

        <!-- Inline Reference Name Badge -->
        <span
          v-if="refBadge"
          class="px-1.5 py-0.5 rounded text-[11px]"
          :class="refBadge.startsWith('未解析') ? 'bg-rose-950/70 text-rose-300 border border-rose-500/40' : 'bg-emerald-950/60 text-emerald-200 border border-emerald-500/30'"
        >
          {{ refBadge }}
        </span>

        <!-- Item Template Picker Trigger -->
        <button
          v-if="nodeKey === 'templateId'"
          type="button"
          class="px-1.5 py-0.5 rounded bg-sky-900/60 border border-sky-500/40 text-sky-200 hover:bg-sky-800/80 text-[10px] cursor-pointer"
          @click="$emit('pick-item', path, String(value ?? ''))"
        >
          选物品
        </button>

        <!-- Resolved description for NPC key map entries -->
        <span v-if="keyRefBadge" class="px-1.5 py-0.5 rounded bg-indigo-950/60 text-indigo-200 border border-indigo-500/30 text-[11px]">
          {{ keyRefBadge }}
        </span>

        <select
          v-if="path.length > 0"
          :value="valueType"
          class="bg-slate-900 border border-slate-700/70 rounded px-1 py-0.5 text-[10px] font-mono text-slate-400 opacity-50 group-hover:opacity-100"
          title="切换字段类型"
          @change="onTypeSwitch"
        >
          <option value="string">str</option>
          <option value="number">num</option>
          <option value="boolean">bool</option>
          <option value="null">null</option>
          <option value="object">obj</option>
          <option value="array">arr</option>
        </select>
      </template>

      <!-- Array Element & Node Operations -->
      <div v-if="path.length > 0" class="ml-auto flex items-center gap-1 opacity-55 group-hover:opacity-100">
        <template v-if="isArrayElement">
          <button
            type="button"
            class="px-1 py-0.5 rounded bg-slate-800 hover:bg-slate-700 text-[10px] text-slate-300 cursor-pointer"
            title="复制此项"
            @click="$emit('duplicate-item', parentPath, Number(nodeKey))"
          >
            复制
          </button>
          <button
            type="button"
            class="px-1 py-0.5 rounded bg-slate-800 hover:bg-slate-700 text-[10px] text-slate-300 cursor-pointer"
            title="上移"
            @click="$emit('move-item', parentPath, Number(nodeKey), -1)"
          >
            ↑
          </button>
          <button
            type="button"
            class="px-1 py-0.5 rounded bg-slate-800 hover:bg-slate-700 text-[10px] text-slate-300 cursor-pointer"
            title="下移"
            @click="$emit('move-item', parentPath, Number(nodeKey), 1)"
          >
            ↓
          </button>
        </template>
        <button
          type="button"
          class="px-1.5 py-0.5 rounded bg-rose-950/70 hover:bg-rose-900 text-[10px] text-rose-300 cursor-pointer"
          @click="$emit('delete-node', path)"
        >
          删
        </button>
      </div>
    </div>

    <!-- Inline Add Object Property Form -->
    <div v-if="addingProp && valueType === 'object'" class="ml-6 my-1 p-2 rounded border border-slate-700 bg-slate-900/90 flex flex-wrap items-center gap-2 text-xs">
      <input v-model="newPropKey" type="text" class="adm-input w-36 font-mono text-xs" placeholder="新字段名" />
      <select v-model="newPropType" class="adm-input text-xs">
        <option value="string">string</option>
        <option value="number">number</option>
        <option value="boolean">boolean</option>
        <option value="object">object {}</option>
        <option value="array">array []</option>
      </select>
      <input
        v-if="newPropType === 'string' || newPropType === 'number'"
        v-model="newPropVal"
        type="text"
        class="adm-input w-40 font-mono text-xs"
        placeholder="初始值"
      />
      <button type="button" class="adm-btn adm-btn-primary" @click="confirmAddProp">添加</button>
      <button type="button" class="adm-btn" @click="addingProp = false">取消</button>
    </div>

    <!-- Children Container -->
    <div v-if="isContainer && effectivelyExpanded" class="ml-4 pl-2.5 border-l border-slate-800/90 space-y-0.5">
      <template v-if="valueType === 'array'">
        <div v-if="arrayLen > pageSize" class="flex flex-wrap items-center gap-2 py-1 text-[11px] font-mono text-slate-400">
          <span>第 {{ pageIndex + 1 }} / {{ totalPages }} 页（显示 {{ pageStart }}~{{ pageEnd - 1 }} / 共 {{ arrayLen }} 项）</span>
          <button type="button" class="adm-btn !py-0.5 !px-2" :disabled="pageIndex <= 0" @click="pageIndex--">上一页</button>
          <button type="button" class="adm-btn !py-0.5 !px-2" :disabled="pageIndex + 1 >= totalPages" @click="pageIndex++">下一页</button>
        </div>
        <JsonTreeNode
          v-for="item in visibleArraySlice"
          :key="item.idx"
          :node-key="item.idx"
          :value="item.val"
          :path="[...path, item.idx]"
          :depth="depth + 1"
          :parent-key="nodeKey"
          :refs="refs"
          :expanded-keys="expandedKeys"
          :match-keys="matchKeys"
          :ancestor-keys="ancestorKeys"
          :search-active="searchActive"
          @toggle-expand="$emit('toggle-expand', $event)"
          @update-value="(p, v) => $emit('update-value', p, v)"
          @delete-node="$emit('delete-node', $event)"
          @add-prop="(p, k, v) => $emit('add-prop', p, k, v)"
          @append-item="(p, v) => $emit('append-item', p, v)"
          @duplicate-item="(p, idx) => $emit('duplicate-item', p, idx)"
          @move-item="(p, idx, d) => $emit('move-item', p, idx, d)"
          @open-table="$emit('open-table', $event)"
          @pick-item="(p, cur) => $emit('pick-item', p, cur)"
        />
      </template>

      <template v-else-if="valueType === 'object'">
        <JsonTreeNode
          v-for="k in objectKeys"
          :key="k"
          :node-key="k"
          :value="objectRecord[k]"
          :path="[...path, k]"
          :depth="depth + 1"
          :parent-key="nodeKey"
          :refs="refs"
          :expanded-keys="expandedKeys"
          :match-keys="matchKeys"
          :ancestor-keys="ancestorKeys"
          :search-active="searchActive"
          @toggle-expand="$emit('toggle-expand', $event)"
          @update-value="(p, v) => $emit('update-value', p, v)"
          @delete-node="$emit('delete-node', $event)"
          @add-prop="(p, k2, v) => $emit('add-prop', p, k2, v)"
          @append-item="(p, v) => $emit('append-item', p, v)"
          @duplicate-item="(p, idx) => $emit('duplicate-item', p, idx)"
          @move-item="(p, idx, d) => $emit('move-item', p, idx, d)"
          @open-table="$emit('open-table', $event)"
          @pick-item="(p, cur) => $emit('pick-item', p, cur)"
        />
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { AdminConfigRefsResponse } from '../types';
import {
  convertLeafType,
  createDefaultArrayItem,
  getValueType,
  isEditableObjectArray,
  isPlainObject,
  pathToKey,
  resolveRefBadge,
  summarizeContainer,
  type JsonPath,
  type JsonValueType,
} from './jsonHelpers';

defineOptions({ name: 'JsonTreeNode' });

const props = defineProps<{
  nodeKey: string | number;
  value: unknown;
  path: JsonPath;
  depth: number;
  parentKey?: string | number;
  refs: AdminConfigRefsResponse | null;
  expandedKeys: Set<string>;
  matchKeys: Set<string>;
  ancestorKeys: Set<string>;
  searchActive: boolean;
}>();

const emit = defineEmits<{
  (e: 'toggle-expand', pathKey: string): void;
  (e: 'update-value', path: JsonPath, val: unknown): void;
  (e: 'delete-node', path: JsonPath): void;
  (e: 'add-prop', path: JsonPath, key: string, val: unknown): void;
  (e: 'append-item', path: JsonPath, val: unknown): void;
  (e: 'duplicate-item', path: JsonPath, index: number): void;
  (e: 'move-item', path: JsonPath, index: number, delta: -1 | 1): void;
  (e: 'open-table', path: JsonPath): void;
  (e: 'pick-item', path: JsonPath, currentVal: string): void;
}>();

const pageSize = 50;
const pageIndex = ref(0);
const addingProp = ref(false);
const newPropKey = ref('');
const newPropType = ref<'string' | 'number' | 'boolean' | 'object' | 'array'>('string');
const newPropVal = ref('');

const myPathKey = computed(() => pathToKey(props.path));
const parentPath = computed(() => props.path.slice(0, -1));
const valueType = computed(() => getValueType(props.value));
const isContainer = computed(() => valueType.value === 'object' || valueType.value === 'array');
const isArrayElement = computed(() => props.path.length > 0 && typeof props.nodeKey === 'number');
const isObjectArray = computed(() => isEditableObjectArray(props.value));

const isMatched = computed(() => props.searchActive && props.matchKeys.has(myPathKey.value));
const effectivelyExpanded = computed(() => {
  if (!isContainer.value) return false;
  if (props.expandedKeys.has(myPathKey.value)) return true;
  return props.searchActive && props.ancestorKeys.has(myPathKey.value);
});

const containerSummary = computed(() => summarizeContainer(props.value, props.refs));

const refBadge = computed(() => {
  if (isContainer.value) return '';
  if (String(props.parentKey ?? '') === 'npcSpawns') return '';
  return resolveRefBadge(props.nodeKey, props.value, props.parentKey, props.refs);
});

const keyRefBadge = computed(() => {
  if (String(props.parentKey ?? '') !== 'npcSpawns') return '';
  return resolveRefBadge(props.nodeKey, props.value, props.parentKey, props.refs);
});

const objectRecord = computed<Record<string, unknown>>(() => (isPlainObject(props.value) ? props.value : {}));
const objectKeys = computed(() => Object.keys(objectRecord.value));

const arrayList = computed<unknown[]>(() => (Array.isArray(props.value) ? props.value : []));
const arrayLen = computed(() => arrayList.value.length);
const totalPages = computed(() => Math.max(1, Math.ceil(arrayLen.value / pageSize)));
const pageStart = computed(() => pageIndex.value * pageSize);
const pageEnd = computed(() => Math.min(arrayLen.value, pageStart.value + pageSize));
const visibleArraySlice = computed(() => {
  const arr = arrayList.value;
  const out: Array<{ idx: number; val: unknown }> = [];
  for (let i = pageStart.value; i < pageEnd.value; i++) {
    out.push({ idx: i, val: arr[i] });
  }
  return out;
});

watch(arrayLen, (nextLen) => {
  const maxPage = Math.max(0, Math.ceil(nextLen / pageSize) - 1);
  if (pageIndex.value > maxPage) {
    pageIndex.value = maxPage;
  }
});

function onStringChange(ev: Event): void {
  const val = (ev.target as HTMLInputElement).value;
  emit('update-value', props.path, val);
}

function onNumberChange(ev: Event): void {
  const raw = (ev.target as HTMLInputElement).value;
  const num = Number(raw);
  emit('update-value', props.path, Number.isFinite(num) ? num : 0);
}

function onTypeSwitch(ev: Event): void {
  const nextType = (ev.target as HTMLSelectElement).value as JsonValueType;
  emit('update-value', props.path, convertLeafType(props.value, nextType));
}

function onAppendItem(): void {
  const skeleton = createDefaultArrayItem(arrayList.value);
  emit('append-item', props.path, skeleton);
}

function confirmAddProp(): void {
  const k = newPropKey.value.trim();
  if (!k) return;
  let val: unknown;
  if (newPropType.value === 'number') {
    const n = Number(newPropVal.value);
    val = Number.isFinite(n) && newPropVal.value.trim() !== '' ? n : 0;
  } else if (newPropType.value === 'boolean') {
    val = false;
  } else if (newPropType.value === 'object') {
    val = {};
  } else if (newPropType.value === 'array') {
    val = [];
  } else {
    val = newPropVal.value;
  }
  emit('add-prop', props.path, k, val);
  newPropKey.value = '';
  newPropVal.value = '';
  addingProp.value = false;
}
</script>
