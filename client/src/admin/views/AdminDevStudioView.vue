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
    <DevRoomShellEditor v-else-if="activeTab === 'room-shells'" :token="token" />
    <DevMapWorkshopV2 v-else-if="activeTab === 'workshop-v2'" :token="token" />
    <DevMapInspect v-else-if="activeTab === 'inspect'" :token="token" />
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
import DevMapInspect from '../dev/DevMapInspect.vue';
import DevMapWorkshopV2 from '../dev/DevMapWorkshopV2.vue';
import DevNpcEditor from '../dev/DevNpcEditor.vue';
import DevRoomShellEditor from '../dev/DevRoomShellEditor.vue';

defineProps<{ token: string }>();

type DevTab = 'maps' | 'room-shells' | 'workshop-v2' | 'inspect' | 'loot' | 'npcs' | 'items';

const tabs: Array<{ id: DevTab; label: string }> = [
  { id: 'maps', label: '地图建筑与布景' },
  { id: 'room-shells', label: '房间壳工坊' },
  { id: 'workshop-v2', label: 'V2 整图装配' },
  { id: 'inspect', label: '全图全照亮巡检' },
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
    if (
      saved === 'maps' ||
      saved === 'room-shells' ||
      saved === 'workshop-v2' ||
      saved === 'inspect' ||
      saved === 'loot' ||
      saved === 'npcs' ||
      saved === 'items'
    ) {
      activeTab.value = saved;
    }
  } catch {
    // ignore
  }
});
</script>
