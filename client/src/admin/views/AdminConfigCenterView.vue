<template>
  <div class="space-y-4 max-w-[1440px]">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="space-y-0.5">
        <h2 class="text-base font-bold text-slate-100">可视化 JSON 配置阅读器与编辑器</h2>
        <p class="text-[11px] text-slate-400">
          支持地图掉落/刷新树状浏览、表格批量编辑、物品/NPC 中文反查选填、Diff 对比，保存时严格校验并热重载（失败自动回滚）。
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="adm-btn" @click="reloadRefs">刷新词典</button>
        <button type="button" class="adm-btn" @click="loadFiles">刷新文件列表</button>
      </div>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/50 px-3 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/50 px-3 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <!-- Left File Tree -->
      <section class="lg:col-span-3 adm-card p-3 space-y-2.5">
        <input v-model="filterText" type="text" class="adm-input w-full" placeholder="搜索文件名或中文名（如 无月/掉落）..." />
        <div class="flex gap-1 text-[11px]">
          <button
            v-for="cat in categoryTabs"
            :key="cat.id"
            type="button"
            class="px-2 py-1 rounded cursor-pointer flex-1"
            :class="catFilter === cat.id ? 'bg-sky-600 text-white font-semibold' : 'bg-slate-900 text-slate-300 hover:bg-slate-800'"
            @click="catFilter = cat.id"
          >
            {{ cat.label }}
          </button>
        </div>

        <div class="max-h-[68vh] overflow-y-auto space-y-1">
          <button
            v-for="f in filteredFiles"
            :key="f.path"
            type="button"
            class="w-full px-2.5 py-1.5 rounded text-left text-xs flex items-center justify-between gap-2 cursor-pointer"
            :class="selectedPath === f.path ? 'bg-sky-600 text-white font-semibold' : 'bg-slate-900/70 text-slate-300 hover:bg-slate-800'"
            @click="tryOpenFile(f.path)"
          >
            <div class="min-w-0">
              <div class="font-mono truncate">
                <span v-if="selectedPath === f.path && isDirty" class="text-amber-300 mr-1">●</span>{{ f.path }}
              </div>
              <div v-if="fileDisplayLabel(f.path)" class="text-[10px] opacity-80 truncate">
                {{ fileDisplayLabel(f.path) }}
              </div>
            </div>
            <span class="text-[10px] opacity-75 shrink-0 font-mono">{{ Math.ceil(f.sizeBytes / 1024) }}KB</span>
          </button>
        </div>
      </section>

      <!-- Right Visual Editor Workbench -->
      <section class="lg:col-span-9 adm-card p-4 space-y-3 min-w-0">
        <!-- Toolbar -->
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-800 pb-3">
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <span class="font-mono text-slate-200 font-semibold">{{ selectedPath || '未选择文件' }}</span>
            <span v-if="fileDisplayLabel(selectedPath)" class="px-1.5 py-0.5 rounded bg-slate-800 text-sky-300 text-[11px]">
              {{ fileDisplayLabel(selectedPath) }}
            </span>
            <span v-if="isDirty" class="px-1.5 py-0.5 rounded bg-amber-500/20 text-amber-300 text-[11px]">未保存</span>
            <span v-if="fileSha" class="text-[11px] font-mono text-slate-500">SHA:{{ fileSha.slice(0, 8) }}</span>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <button type="button" class="adm-btn" :disabled="undoStack.length === 0" @click="undo">撤销</button>
            <button type="button" class="adm-btn" :disabled="redoStack.length === 0" @click="redo">重做</button>
            <button type="button" class="adm-btn" :disabled="!selectedPath || !isDirty" @click="resetChanges">还原</button>
            <button type="button" class="adm-btn adm-btn-primary" :disabled="!selectedPath || saving" @click="saveFile">
              {{ saving ? '校验并重载中...' : '保存并热重载' }}
            </button>
          </div>
        </div>

        <!-- Mode Switcher & Search -->
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="m in editorModes"
              :key="m.id"
              type="button"
              class="adm-btn"
              :class="viewMode === m.id ? 'adm-btn-primary' : ''"
              @click="switchMode(m.id)"
            >
              {{ m.label }}
            </button>
          </div>

          <div v-if="viewMode === 'tree'" class="flex flex-wrap items-center gap-1.5">
            <input
              v-model="treeQuery"
              type="text"
              class="adm-input w-56"
              placeholder="搜键名、数值或物品/NPC中文名..."
            />
            <span v-if="treeQuery.trim()" class="text-[11px] font-mono text-amber-300">
              {{ treeMatches.matchKeys.size }} 处匹配
            </span>
            <button type="button" class="adm-btn" @click="expandDefault">展开2层</button>
            <button type="button" class="adm-btn" @click="collapseAll">折叠</button>
          </div>

          <div v-else-if="viewMode === 'table'" class="flex flex-wrap items-center gap-2">
            <span class="text-xs text-slate-400">目标数组:</span>
            <select v-model="selectedArrayKey" class="adm-input font-mono text-xs" @change="onSelectArrayByKey">
              <option v-for="arr in detectedArrays" :key="arr.pathKey" :value="arr.pathKey">
                {{ arr.label }}
              </option>
            </select>
          </div>

          <div v-else-if="viewMode === 'raw'" class="flex items-center gap-2">
            <button type="button" class="adm-btn" :disabled="!selectedPath" @click="formatRawJson">格式化 JSON</button>
          </div>
        </div>

        <!-- Mode 1: Visual Tree -->
        <div v-if="viewMode === 'tree'" class="border border-slate-800 rounded bg-slate-950/60 p-2.5 max-h-[65vh] overflow-auto">
          <div v-if="parseError" class="text-xs text-rose-300 p-2">{{ parseError }}</div>
          <JsonTreeNode
            v-else-if="parsedRoot !== null && parsedRoot !== undefined"
            node-key="root"
            :value="parsedRoot"
            :path="[]"
            :depth="0"
            :refs="refsData"
            :expanded-keys="expandedKeys"
            :match-keys="treeMatches.matchKeys"
            :ancestor-keys="treeMatches.ancestorKeys"
            :search-active="Boolean(treeQuery.trim())"
            @toggle-expand="toggleExpand"
            @update-value="onUpdateValue"
            @delete-node="onDeleteNode"
            @add-prop="onAddProp"
            @append-item="onAppendItem"
            @duplicate-item="onDuplicateItem"
            @move-item="onMoveItem"
            @open-table="openTableAtPath"
            @pick-item="openItemPicker"
          />
        </div>

        <!-- Mode 2: Smart Array Table -->
        <div v-else-if="viewMode === 'table'">
          <div v-if="detectedArrays.length === 0" class="adm-card p-6 text-center text-xs text-slate-400">
            当前文件中未检测到可表格编辑的对象数组，可切回「可视化树」或「JSON 源码」。
          </div>
          <JsonArrayTable
            v-else
            :root="parsedRoot"
            :array-path="activeTablePath"
            :refs="refsData"
            @close="viewMode = 'tree'"
            @update-value="onUpdateValue"
            @append-item="onAppendItem"
            @duplicate-item="onDuplicateItem"
            @move-item="onMoveItem"
            @delete-node="onDeleteNode"
            @pick-item="openItemPicker"
          />
        </div>

        <!-- Mode 3: Raw JSON Editor -->
        <div v-else-if="viewMode === 'raw'">
          <textarea
            v-model="editorContent"
            rows="26"
            spellcheck="false"
            class="adm-input w-full font-mono text-xs leading-relaxed"
            placeholder="选择配置文件后在此编辑 JSON 内容..."
          />
        </div>

        <!-- Mode 4: Line Diff Preview -->
        <div v-else class="border border-slate-800 rounded bg-slate-950/70 max-h-[65vh] overflow-auto font-mono text-xs">
          <div v-if="!isDirty" class="p-6 text-center text-slate-500">当前无未保存改动</div>
          <div v-else>
            <div
              v-for="(line, idx) in diffLines"
              :key="idx"
              class="px-3 py-0.5 whitespace-pre flex gap-3"
              :class="line.kind === 'add' ? 'bg-emerald-950/60 text-emerald-200' : line.kind === 'del' ? 'bg-rose-950/60 text-rose-200' : 'text-slate-400'"
            >
              <span class="w-4 shrink-0 select-none">{{ line.kind === 'add' ? '+' : line.kind === 'del' ? '-' : ' ' }}</span>
              <span>{{ line.text }}</span>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Item Template Picker Modal -->
    <ItemTemplatePickerModal
      :open="pickerOpen"
      :refs="refsData"
      :current-template-id="pickerCurrentTid"
      @select="onPickerSelect"
      @close="pickerOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { apiAdminConfigGetFile, apiAdminConfigRefs, apiAdminConfigSaveFile, apiAdminConfigsList } from '../api';
import ItemTemplatePickerModal from '../json/ItemTemplatePickerModal.vue';
import JsonArrayTable from '../json/JsonArrayTable.vue';
import JsonTreeNode from '../json/JsonTreeNode.vue';
import {
  addObjectProperty,
  appendArrayItem,
  collectDefaultExpandedKeys,
  computeLineDiff,
  deleteByPath,
  detectObjectArrays,
  duplicateArrayItem,
  findMatchingPaths,
  moveArrayItem,
  resolveConfigDisplayLabel,
  setByPath,
  type JsonPath,
} from '../json/jsonHelpers';
import type { AdminConfigFileSummary, AdminConfigRefsResponse } from '../types';

const props = defineProps<{ token: string }>();

type EditorMode = 'tree' | 'table' | 'raw' | 'diff';
type CatFilter = 'all' | 'core' | 'maps' | 'items';

const categoryTabs: Array<{ id: CatFilter; label: string }> = [
  { id: 'all', label: '全部' },
  { id: 'core', label: '核心' },
  { id: 'maps', label: '地图' },
  { id: 'items', label: '图鉴' },
];

const editorModes: Array<{ id: EditorMode; label: string }> = [
  { id: 'tree', label: '可视化树' },
  { id: 'table', label: '表格编辑' },
  { id: 'raw', label: 'JSON 源码' },
  { id: 'diff', label: '变更对比' },
];

const files = ref<AdminConfigFileSummary[]>([]);
const refsData = ref<AdminConfigRefsResponse | null>(null);
const filterText = ref('');
const catFilter = ref<CatFilter>('all');

const selectedPath = ref('');
const originalContent = ref('');
const editorContent = ref('');
const parsedRoot = ref<unknown>(null);
const parseError = ref('');
const fileSha = ref('');
const saving = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');

const viewMode = ref<EditorMode>('tree');
const treeQuery = ref('');
const expandedKeys = ref<Set<string>>(new Set(['$']));
const activeTablePath = ref<JsonPath>([]);
const selectedArrayKey = ref('');

const undoStack = ref<string[]>([]);
const redoStack = ref<string[]>([]);

const pickerOpen = ref(false);
const pickerPath = ref<JsonPath>([]);
const pickerCurrentTid = ref('');

const isDirty = computed(() => Boolean(selectedPath.value) && editorContent.value !== originalContent.value);

function fileDisplayLabel(path: string): string {
  return path ? resolveConfigDisplayLabel(path, refsData.value) : '';
}

const filteredFiles = computed(() => {
  const q = filterText.value.trim().toLowerCase();
  return files.value.filter((f) => {
    if (catFilter.value !== 'all' && f.category !== catFilter.value) return false;
    if (!q) return true;
    const label = fileDisplayLabel(f.path).toLowerCase();
    return f.path.toLowerCase().includes(q) || label.includes(q);
  });
});

const detectedArrays = computed(() => detectObjectArrays(parsedRoot.value));

const treeMatches = computed(() => {
  if (!treeQuery.value.trim()) {
    return { matchKeys: new Set<string>(), ancestorKeys: new Set<string>(['$']) };
  }
  return findMatchingPaths(parsedRoot.value, treeQuery.value, refsData.value, 300);
});

const diffLines = computed(() => {
  if (viewMode.value !== 'diff' || !isDirty.value) return [];
  return computeLineDiff(originalContent.value, editorContent.value);
});

function clearMsgs(): void {
  statusMsg.value = '';
  errorMsg.value = '';
}

function syncParsedFromText(): boolean {
  try {
    parsedRoot.value = JSON.parse(editorContent.value);
    parseError.value = '';
    return true;
  } catch (e: any) {
    parseError.value = `JSON 语法错误，无法解析为树状结构：${e?.message || ''}`;
    return false;
  }
}

function applyRootMutation(nextRoot: unknown): void {
  undoStack.value.push(editorContent.value);
  if (undoStack.value.length > 30) undoStack.value.shift();
  redoStack.value = [];
  parsedRoot.value = nextRoot;
  parseError.value = '';
  editorContent.value = `${JSON.stringify(nextRoot, null, 2)}\n`;
}

function undo(): void {
  const prev = undoStack.value.pop();
  if (prev === undefined) return;
  redoStack.value.push(editorContent.value);
  editorContent.value = prev;
  syncParsedFromText();
}

function redo(): void {
  const next = redoStack.value.pop();
  if (next === undefined) return;
  undoStack.value.push(editorContent.value);
  editorContent.value = next;
  syncParsedFromText();
}

function resetChanges(): void {
  editorContent.value = originalContent.value;
  undoStack.value = [];
  redoStack.value = [];
  syncParsedFromText();
  expandDefault();
}

function switchMode(mode: EditorMode): void {
  errorMsg.value = '';
  if (viewMode.value === 'raw' && mode !== 'raw') {
    if (!syncParsedFromText()) {
      errorMsg.value = parseError.value;
      return;
    }
  }
  viewMode.value = mode;
  if (mode === 'table' && detectedArrays.value.length > 0) {
    const stillValid = detectedArrays.value.some((a) => a.pathKey === selectedArrayKey.value);
    if (!stillValid) {
      const preferred = detectedArrays.value.find((a) => a.pathKey.includes('itemSpawns')) ?? detectedArrays.value[0];
      activeTablePath.value = preferred.path;
      selectedArrayKey.value = preferred.pathKey;
    }
  }
}

function toggleExpand(key: string): void {
  const next = new Set(expandedKeys.value);
  if (next.has(key)) next.delete(key);
  else next.add(key);
  expandedKeys.value = next;
}

function expandDefault(): void {
  expandedKeys.value = collectDefaultExpandedKeys(parsedRoot.value, 2);
}

function collapseAll(): void {
  expandedKeys.value = new Set(['$']);
}

function onUpdateValue(path: JsonPath, val: unknown): void {
  applyRootMutation(setByPath(parsedRoot.value, path, val));
}

function onDeleteNode(path: JsonPath): void {
  applyRootMutation(deleteByPath(parsedRoot.value, path));
}

function onAddProp(path: JsonPath, key: string, val: unknown): void {
  applyRootMutation(addObjectProperty(parsedRoot.value, path, key, val));
  const nextExp = new Set(expandedKeys.value);
  nextExp.add('$');
  expandedKeys.value = nextExp;
}

function onAppendItem(path: JsonPath, val: unknown): void {
  applyRootMutation(appendArrayItem(parsedRoot.value, path, val));
}

function onDuplicateItem(path: JsonPath, index: number): void {
  applyRootMutation(duplicateArrayItem(parsedRoot.value, path, index));
}

function onMoveItem(path: JsonPath, index: number, delta: -1 | 1): void {
  applyRootMutation(moveArrayItem(parsedRoot.value, path, index, delta));
}

function openTableAtPath(path: JsonPath): void {
  if (viewMode.value === 'raw' && !syncParsedFromText()) return;
  activeTablePath.value = path;
  const hit = detectedArrays.value.find((a) => JSON.stringify(a.path) === JSON.stringify(path));
  selectedArrayKey.value = hit ? hit.pathKey : '';
  viewMode.value = 'table';
}

function onSelectArrayByKey(): void {
  const hit = detectedArrays.value.find((a) => a.pathKey === selectedArrayKey.value);
  if (hit) activeTablePath.value = hit.path;
}

function openItemPicker(path: JsonPath, curVal: string): void {
  pickerPath.value = path;
  pickerCurrentTid.value = curVal;
  pickerOpen.value = true;
}

function onPickerSelect(tid: string): void {
  applyRootMutation(setByPath(parsedRoot.value, pickerPath.value, tid));
}

function formatRawJson(): void {
  clearMsgs();
  try {
    const parsed = JSON.parse(editorContent.value);
    editorContent.value = `${JSON.stringify(parsed, null, 2)}\n`;
    parsedRoot.value = parsed;
    parseError.value = '';
  } catch (e: any) {
    errorMsg.value = `JSON 格式错误，无法格式化：${e?.message || ''}`;
  }
}

async function reloadRefs(): Promise<void> {
  try {
    refsData.value = await apiAdminConfigRefs(props.token);
  } catch {
    // ignore optional lookup errors
  }
}

async function loadFiles(): Promise<void> {
  clearMsgs();
  try {
    const res = await apiAdminConfigsList(props.token);
    files.value = res.files ?? [];
    if (!selectedPath.value && files.value.length > 0) {
      const preferred = files.value.find((f) => f.path === 'maps/map_00.json') ?? files.value[0];
      await openFile(preferred.path);
    }
  } catch (e: any) {
    errorMsg.value = e?.message || '读取配置文件清单失败';
  }
}

async function tryOpenFile(path: string): Promise<void> {
  if (path === selectedPath.value) return;
  if (isDirty.value && !window.confirm(`文件 ${selectedPath.value} 有未保存修改，确定放弃并切换吗？`)) {
    return;
  }
  await openFile(path);
}

async function openFile(path: string): Promise<void> {
  if (!path) return;
  clearMsgs();
  try {
    const res = await apiAdminConfigGetFile(props.token, path);
    selectedPath.value = res.path;
    originalContent.value = res.content;
    editorContent.value = res.content;
    fileSha.value = res.sha256;
    undoStack.value = [];
    redoStack.value = [];
    treeQuery.value = '';
    syncParsedFromText();
    expandDefault();
    if (viewMode.value === 'table') {
      const preferred = detectedArrays.value.find((a) => a.pathKey.includes('itemSpawns')) ?? detectedArrays.value[0];
      activeTablePath.value = preferred ? preferred.path : [];
      selectedArrayKey.value = preferred ? preferred.pathKey : '';
    }
  } catch (e: any) {
    errorMsg.value = e?.message || '读取配置文件失败';
  }
}

async function saveFile(): Promise<void> {
  if (!selectedPath.value) return;
  clearMsgs();
  saving.value = true;
  try {
    const res = await apiAdminConfigSaveFile(props.token, {
      path: selectedPath.value,
      content: editorContent.value,
      expectedSha256: fileSha.value,
    });
    fileSha.value = res.sha256;
    originalContent.value = editorContent.value;
    undoStack.value = [];
    redoStack.value = [];
    statusMsg.value = `已保存并热重载 ${res.path}（模板总数 ${res.health.templateCount}，未解析引用 ${res.health.unresolvedRefs?.length ?? 0}）`;
    await reloadRefs();
  } catch (e: any) {
    errorMsg.value = e?.message || '保存失败（服务端已回滚）';
  } finally {
    saving.value = false;
  }
}

onMounted(async () => {
  await Promise.all([reloadRefs(), loadFiles()]);
});
</script>
