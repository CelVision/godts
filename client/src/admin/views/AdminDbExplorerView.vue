<template>
  <div class="space-y-4 max-w-7xl">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-base font-bold text-slate-100">数据库可视化浏览与只读 SQL 诊断</h2>
      <button type="button" class="adm-btn" @click="loadTables">刷新表清单</button>
    </div>

    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/50 px-3 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <!-- Whitelisted Tables Sidebar -->
      <section class="lg:col-span-3 adm-card p-3 space-y-2">
        <div class="text-xs font-semibold text-slate-300">白名单数据表</div>
        <div class="space-y-1">
          <button
            v-for="t in tables"
            :key="t.name"
            type="button"
            class="w-full px-2.5 py-2 rounded text-left text-xs flex items-center justify-between cursor-pointer"
            :class="selectedTable === t.name ? 'bg-sky-600 text-white font-semibold' : 'bg-slate-900/70 text-slate-300 hover:bg-slate-800'"
            @click="selectTable(t.name)"
          >
            <span class="font-mono truncate">{{ t.name }}</span>
            <span class="font-mono text-[11px] opacity-80">{{ t.rowCount }}</span>
          </button>
        </div>

        <div v-if="activeTableMeta" class="pt-2 border-t border-slate-800 space-y-1">
          <div class="text-[11px] text-slate-400">字段结构 ({{ activeTableMeta.columns.length }})</div>
          <div class="max-h-56 overflow-y-auto space-y-0.5 text-[11px] font-mono">
            <div v-for="c in activeTableMeta.columns" :key="c.name" class="flex items-center justify-between gap-2 text-slate-300">
              <span>{{ c.name }}<span v-if="c.primaryKey" class="text-amber-300 ml-1">PK</span></span>
              <span class="text-slate-500">{{ c.redacted ? 'REDACTED' : c.type }}</span>
            </div>
          </div>
        </div>
      </section>

      <!-- Table Rows & Read-Only SQL -->
      <section class="lg:col-span-9 space-y-4 min-w-0">
        <div class="adm-card p-4 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="text-xs font-mono text-slate-300">
              {{ selectedTable || '--' }} · 共 {{ tableTotal }} 条
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <input v-model="tableSearch" type="text" class="adm-input w-48" placeholder="关键词检索..." @keyup.enter="fetchTableRows(0)" />
              <button type="button" class="adm-btn" @click="fetchTableRows(0)">搜索</button>
              <button type="button" class="adm-btn" :disabled="tableOffset <= 0" @click="fetchTableRows(Math.max(0, tableOffset - tableLimit))">上一页</button>
              <button type="button" class="adm-btn" :disabled="tableOffset + tableLimit >= tableTotal" @click="fetchTableRows(tableOffset + tableLimit)">下一页</button>
            </div>
          </div>

          <div class="overflow-x-auto max-h-96 overflow-y-auto">
            <table class="adm-table">
              <thead>
                <tr>
                  <th v-for="col in tableColumns" :key="col" class="font-mono">{{ col }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(row, rIdx) in tableRows"
                  :key="rIdx"
                  class="hover:bg-slate-800/40 cursor-pointer"
                  @click="inspectRow = { columns: tableColumns, values: row }"
                >
                  <td v-for="(cell, cIdx) in row" :key="cIdx" class="font-mono max-w-[240px] truncate">
                    {{ formatCell(cell) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Read-Only SQL Diagnostic Console -->
        <div class="adm-card p-4 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="text-xs font-semibold text-slate-300">只读 SQL 诊断台（mode=ro · 2s 超时 · 上限 200 行 · 自动脱敏）</div>
            <button type="button" class="adm-btn adm-btn-primary" @click="runSql">执行只读查询</button>
          </div>
          <textarea
            v-model="sqlInput"
            rows="3"
            class="adm-input w-full font-mono text-xs"
            placeholder="SELECT id, username, role, credits, credits2 FROM users ORDER BY id DESC LIMIT 20"
          />
          <div v-if="sqlResult" class="space-y-2">
            <div class="text-[11px] font-mono text-emerald-300">
              返回 {{ sqlResult.rowCount }} 行 · 耗时 {{ sqlResult.durationMs }} ms {{ sqlResult.truncated ? '（已按 200 行截断）' : '' }}
            </div>
            <div class="overflow-x-auto max-h-72 overflow-y-auto">
              <table class="adm-table">
                <thead>
                  <tr>
                    <th v-for="col in sqlResult.columns" :key="col" class="font-mono">{{ col }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(row, idx) in sqlResult.rows" :key="idx">
                    <td v-for="(cell, cIdx) in row" :key="cIdx" class="font-mono max-w-[260px] truncate">
                      {{ formatCell(cell) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Row Detail Modal -->
    <div v-if="inspectRow" class="fixed inset-0 z-40 bg-black/70 flex items-center justify-center p-4" @click.self="inspectRow = null">
      <div class="adm-card w-full max-w-3xl max-h-[85vh] overflow-y-auto p-4 space-y-3">
        <div class="flex items-center justify-between border-b border-slate-800 pb-2">
          <span class="text-xs font-bold text-slate-200">行记录完整详情 ({{ selectedTable }})</span>
          <button type="button" class="adm-btn" @click="inspectRow = null">关闭</button>
        </div>
        <div class="space-y-2 text-xs font-mono">
          <div v-for="(col, idx) in inspectRow.columns" :key="col" class="border-b border-slate-800/70 pb-1.5">
            <div class="text-sky-300">{{ col }}</div>
            <pre class="whitespace-pre-wrap break-all text-slate-200 mt-0.5">{{ formatDetail(inspectRow.values[idx]) }}</pre>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { apiAdminDbQuery, apiAdminDbTableRows, apiAdminDbTables } from '../api';
import type { AdminDbQueryResponse, AdminDbTableSummary } from '../types';

const props = defineProps<{ token: string }>();

const tables = ref<AdminDbTableSummary[]>([]);
const selectedTable = ref('');
const tableSearch = ref('');
const tableLimit = 50;
const tableOffset = ref(0);
const tableTotal = ref(0);
const tableColumns = ref<string[]>([]);
const tableRows = ref<unknown[][]>([]);
const errorMsg = ref('');

const sqlInput = ref('SELECT id, username, display_name, role, credits, credits2 FROM users ORDER BY id DESC LIMIT 20');
const sqlResult = ref<AdminDbQueryResponse | null>(null);
const inspectRow = ref<{ columns: string[]; values: unknown[] } | null>(null);

const activeTableMeta = computed(() => tables.value.find((t) => t.name === selectedTable.value) ?? null);

function formatCell(val: unknown): string {
  if (val === null || val === undefined) return 'NULL';
  if (typeof val === 'string') return val;
  return JSON.stringify(val);
}

function formatDetail(val: unknown): string {
  if (val === null || val === undefined) return 'NULL';
  if (typeof val === 'string') {
    const trimmed = val.trim();
    if ((trimmed.startsWith('{') && trimmed.endsWith('}')) || (trimmed.startsWith('[') && trimmed.endsWith(']'))) {
      try {
        return JSON.stringify(JSON.parse(trimmed), null, 2);
      } catch {
        return val;
      }
    }
    return val;
  }
  return JSON.stringify(val, null, 2);
}

async function loadTables(): Promise<void> {
  errorMsg.value = '';
  try {
    const res = await apiAdminDbTables(props.token);
    tables.value = res.tables ?? [];
    if (!selectedTable.value && tables.value.length > 0) {
      await selectTable(tables.value[0].name);
    }
  } catch (e: any) {
    errorMsg.value = e?.message || '读取数据库表失败';
  }
}

async function selectTable(name: string): Promise<void> {
  selectedTable.value = name;
  tableSearch.value = '';
  await fetchTableRows(0);
}

async function fetchTableRows(offset: number): Promise<void> {
  if (!selectedTable.value) return;
  errorMsg.value = '';
  try {
    const res = await apiAdminDbTableRows(props.token, selectedTable.value, {
      q: tableSearch.value.trim() || undefined,
      limit: tableLimit,
      offset,
    });
    tableOffset.value = res.offset;
    tableTotal.value = res.total;
    tableColumns.value = res.columns ?? [];
    tableRows.value = res.rows ?? [];
  } catch (e: any) {
    errorMsg.value = e?.message || '查询表数据失败';
  }
}

async function runSql(): Promise<void> {
  errorMsg.value = '';
  try {
    sqlResult.value = await apiAdminDbQuery(props.token, sqlInput.value);
  } catch (e: any) {
    errorMsg.value = e?.message || 'SQL 执行失败';
  }
}

onMounted(() => {
  void loadTables();
});
</script>
