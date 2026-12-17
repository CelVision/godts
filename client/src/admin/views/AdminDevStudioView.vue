<template>
  <div class="space-y-4 max-w-7xl">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-base font-bold text-slate-100">开发者可视化工坊（地图 / 掉落 / NPC / 物品模板）</h2>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          class="adm-btn"
          :class="activeTab === tab.id ? 'adm-btn-primary' : ''"
          @click="selectTab(tab.id)"
        >
          {{ tab.label }}
        </button>
      </div>
    </div>

    <DevMapEditor v-if="activeTab === 'maps'" :token="token" />
    <DevLootEditor v-else-if="activeTab === 'loot'" :token="token" />
    <DevNpcEditor v-else-if="activeTab === 'npcs'" :token="token" />
    <DevItemEditor v-else-if="activeTab === 'items'" :token="token" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import DevItemEditor from '../dev/DevItemEditor.vue';
import DevLootEditor from '../dev/DevLootEditor.vue';
import DevMapEditor from '../dev/DevMapEditor.vue';
import DevNpcEditor from '../dev/DevNpcEditor.vue';

defineProps<{ token: string }>();

type DevTab = 'maps' | 'loot' | 'npcs' | 'items';

const tabs: Array<{ id: DevTab; label: string }> = [
  { id: 'maps', label: '地图建筑与布景' },
  { id: 'loot', label: '掉落物与价值重分配' },
  { id: 'npcs', label: 'NPC 模板' },
  { id: 'items', label: '物品图鉴模板' },
];

const activeTab = ref<DevTab>('maps');

function selectTab(id: DevTab): void {
  activeTab.value = id;
  try {
    sessionStorage.setItem('dts2d_admin_dev_tab', id);
  } catch {
    // ignore storage errors
  }
}

onMounted(() => {
  try {
    const saved = sessionStorage.getItem('dts2d_admin_dev_tab');
    if (saved === 'maps' || saved === 'loot' || saved === 'npcs' || saved === 'items') {
      activeTab.value = saved;
    }
  } catch {
    // ignore
  }
});
</script>
