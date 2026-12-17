<template>
  <div class="space-y-4 max-w-6xl">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-base font-bold text-slate-100">操作审计日志与在线安全备份</h2>
      <div class="flex flex-wrap gap-2">
        <button type="button" class="adm-btn adm-btn-primary" :disabled="backingUp" @click="downloadDbBackup">
          下载 SQLite 快照 (.db)
        </button>
        <button type="button" class="adm-btn" :disabled="backingUp" @click="downloadDataBackup">
          下载配置归档 (.tar.gz)
        </button>
      </div>
    </div>

    <div v-if="statusMsg" class="rounded border border-emerald-500/40 bg-emerald-950/50 px-3 py-2 text-xs text-emerald-200">
      {{ statusMsg }}
    </div>
    <div v-if="errorMsg" class="rounded border border-rose-500/40 bg-rose-950/50 px-3 py-2 text-xs text-rose-200">
      {{ errorMsg }}
    </div>

    <section class="adm-card p-4 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="text-xs text-slate-300 font-semibold">审计记录（共 {{ total }} 条）</div>
        <div class="flex items-center gap-2">
          <input v-model="actionFilter" type="text" class="adm-input w-48" placeholder="按 action 筛选 (如 config)" @keyup.enter="loadLogs(0)" />
          <button type="button" class="adm-btn" @click="loadLogs(0)">筛选</button>
          <button type="button" class="adm-btn" :disabled="offset <= 0" @click="loadLogs(Math.max(0, offset - limit))">上一页</button>
          <button type="button" class="adm-btn" :disabled="offset + limit >= total" @click="loadLogs(offset + limit)">下一页</button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="adm-table">
          <thead>
            <tr>
              <th>#</th>
              <th>时间 (UTC)</th>
              <th>管理员</th>
              <th>动作</th>
              <th>目标</th>
              <th>状态</th>
              <th>来源 IP</th>
              <th>详情</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="log in items" :key="log.id">
              <td class="font-mono text-slate-400">{{ log.id }}</td>
              <td class="font-mono whitespace-nowrap">{{ log.createdAt }}</td>
              <td class="font-mono">{{ log.adminName || '--' }}</td>
              <td class="font-mono text-sky-300">{{ log.action }}</td>
              <td class="font-mono">{{ log.target }}</td>
              <td>
                <span
                  class="px-1.5 py-0.5 rounded font-mono text-[11px]"
                  :class="log.status === 'ok' ? 'bg-emerald-500/20 text-emerald-300' : 'bg-rose-500/20 text-rose-300'"
                >
                  {{ log.status }}
                </span>
              </td>
              <td class="font-mono text-slate-400">{{ log.remoteAddr }}</td>
              <td class="font-mono max-w-xs truncate text-slate-300" :title="log.detailJson">{{ log.detailJson }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { adminDownloadBlob, apiAdminAuditList } from '../api';
import type { AdminAuditLog } from '../types';

const props = defineProps<{ token: string }>();

const items = ref<AdminAuditLog[]>([]);
const total = ref(0);
const limit = 50;
const offset = ref(0);
const actionFilter = ref('');
const backingUp = ref(false);
const statusMsg = ref('');
const errorMsg = ref('');

async function loadLogs(nextOffset = 0): Promise<void> {
  errorMsg.value = '';
  try {
    const res = await apiAdminAuditList(props.token, {
      action: actionFilter.value.trim() || undefined,
      limit,
      offset: nextOffset,
    });
    items.value = res.items ?? [];
    total.value = res.total;
    offset.value = res.offset;
  } catch (e: any) {
    errorMsg.value = e?.message || '读取审计日志失败';
  }
}

async function downloadDbBackup(): Promise<void> {
  backingUp.value = true;
  statusMsg.value = '';
  errorMsg.value = '';
  try {
    const name = await adminDownloadBlob('/api/admin/backup/db', 'dts2d-backup.db', props.token);
    statusMsg.value = `数据库快照已开始下载：${name}`;
    await loadLogs(0);
  } catch (e: any) {
    errorMsg.value = e?.message || '下载数据库快照失败';
  } finally {
    backingUp.value = false;
  }
}

async function downloadDataBackup(): Promise<void> {
  backingUp.value = true;
  statusMsg.value = '';
  errorMsg.value = '';
  try {
    const name = await adminDownloadBlob('/api/admin/backup/data', 'dts2d-data.tar.gz', props.token);
    statusMsg.value = `配置归档已开始下载：${name}`;
    await loadLogs(0);
  } catch (e: any) {
    errorMsg.value = e?.message || '下载配置归档失败';
  } finally {
    backingUp.value = false;
  }
}

onMounted(() => {
  void loadLogs(0);
});
</script>
