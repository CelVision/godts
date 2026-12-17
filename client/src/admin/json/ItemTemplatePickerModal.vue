<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 bg-black/75 flex items-center justify-center p-4"
    @click.self="$emit('close')"
  >
    <div class="adm-card w-full max-w-3xl max-h-[85vh] flex flex-col p-4 space-y-3">
      <div class="flex items-center justify-between gap-2 border-b border-slate-800 pb-2.5">
        <div>
          <h3 class="text-sm font-bold text-slate-100">选择物品模板 (templateId)</h3>
          <p v-if="currentTemplateId" class="text-[11px] font-mono text-slate-400">
            当前值: {{ currentTemplateId }}
          </p>
        </div>
        <button type="button" class="adm-btn" @click="$emit('close')">关闭</button>
      </div>

      <div class="flex flex-wrap gap-2">
        <input
          v-model="query"
          type="text"
          class="adm-input flex-1 min-w-[200px]"
          placeholder="搜索物品中文名、templateId 或 Kind..."
          autofocus
        />
        <select v-model="kindPrefix" class="adm-input">
          <option value="">全部分类</option>
          <option value="W">武器 (W*)</option>
          <option value="D">防具 (D*)</option>
          <option value="A">饰品 (A*)</option>
          <option value="H">补给 (H*)</option>
          <option value="T">陷阱 (T*)</option>
          <option value="G">弹药 (G*)</option>
          <option value="Y">特殊 (Y*)</option>
        </select>
      </div>

      <div class="text-[11px] text-slate-400 font-mono">
        匹配 {{ totalMatches }} 项（最多展示前 80 条，点击即可填入）
      </div>

      <div class="flex-1 overflow-y-auto border border-slate-800 rounded">
        <table class="adm-table">
          <thead>
            <tr>
              <th>物品名称</th>
              <th>Kind</th>
              <th>效 / 耐</th>
              <th>templateId</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in visibleItems"
              :key="item.templateId"
              class="hover:bg-slate-800/50 cursor-pointer"
              @click="selectItem(item.templateId)"
            >
              <td class="font-medium text-slate-100">{{ item.name }}</td>
              <td class="font-mono text-amber-300">{{ item.kind }}</td>
              <td class="font-mono">{{ item.effect }} / {{ item.stack }}</td>
              <td class="font-mono text-sky-300">{{ item.templateId }}</td>
              <td>
                <button type="button" class="adm-btn adm-btn-primary" @click.stop="selectItem(item.templateId)">
                  选用
                </button>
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
import type { AdminConfigRefItem, AdminConfigRefsResponse } from '../types';

const props = defineProps<{
  open: boolean;
  refs: AdminConfigRefsResponse | null;
  currentTemplateId?: string;
}>();

const emit = defineEmits<{
  (e: 'select', templateId: string): void;
  (e: 'close'): void;
}>();

const query = ref('');
const kindPrefix = ref('');

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      query.value = '';
      kindPrefix.value = '';
    }
  },
);

const allItems = computed<AdminConfigRefItem[]>(() => {
  if (!props.refs?.items) return [];
  return Object.values(props.refs.items);
});

const matchedItems = computed<AdminConfigRefItem[]>(() => {
  const q = query.value.trim().toLowerCase();
  const kp = kindPrefix.value;
  return allItems.value.filter((it) => {
    if (kp && !it.kind.startsWith(kp)) return false;
    if (!q) return true;
    return (
      it.name.toLowerCase().includes(q) ||
      it.templateId.toLowerCase().includes(q) ||
      it.kind.toLowerCase().includes(q)
    );
  });
});

const totalMatches = computed(() => matchedItems.value.length);
const visibleItems = computed(() => matchedItems.value.slice(0, 80));

function selectItem(tid: string): void {
  emit('select', tid);
  emit('close');
}
</script>
