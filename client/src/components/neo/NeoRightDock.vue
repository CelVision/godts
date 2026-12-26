<template>
  <aside class="field-region" aria-label="区域情报">
    <div class="scope-main">
      <button type="button" class="scope-meta" title="打开传送地图 [M]" @click="$emit('open-teleport-modal', $event)">
        <strong :title="snap.mapName">{{ snap.mapName }}</strong>
        <span><FieldIcon name="point" :size="15" /> {{ currentMapEntry?.gridCoord || '#' + snap.mapId }}</span>
        <span><FieldIcon name="person" :size="15" /> 存活 <b>{{ snap.alivePlayers ?? 0 }}</b></span>
        <span><FieldIcon name="sun" :size="15" />{{ snap.weatherName }}</span>
        <small v-if="phaseLabel || currentMapEntry?.isShop || currentMapEntry?.isDeepZone || snap.self.hacked">
          {{ [phaseLabel, currentMapEntry?.isShop && '商店', currentMapEntry?.isDeepZone && '深区', snap.self.hacked && '解禁'].filter(Boolean).join(' · ') }}
        </small>
      </button>
      <div class="scope-circle">
        <TacticalRadar ref="radarRef" neo :size="150" />
        <button class="scope-map" aria-label="传送地图" @click="$emit('open-teleport-modal', $event)"><kbd>M</kbd></button>
      </div>
    </div>
    <div class="scope-tools">
      <button v-if="snap.self.consoleUnlocked" @click="$emit('open-teleport-modal', $event)">
        信道 {{ snap.consoleApi ?? 0 }}/{{ snap.consoleApiMax ?? 0 }}
      </button>
      <button title="锁定或释放战场光标 [L]" :aria-pressed="cursorLocked" @click="$emit('cursor-lock', $event)">
        <kbd>L</kbd> {{ cursorLocked ? '解锁' : '锁定' }}
      </button>
      <button title="系统菜单 [Esc]" @click="$emit('open-system-menu', $event)"><kbd>Esc</kbd> 设置</button>
    </div>
    <div v-if="hoveredEnemy" class="scope-enemy"><EnemyIntelCard :enemy="hoveredEnemy" docked compact /></div>
  </aside>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import type { ActorView, WorldSnapshot } from '../../game/types';
import EnemyIntelCard from '../EnemyIntelCard.vue';
import TacticalRadar from '../TacticalRadar.vue';
import FieldIcon from './FieldIcon.vue';

const props = defineProps<{ snap: WorldSnapshot; hoveredEnemy: ActorView | null; cursorLocked: boolean }>();
defineEmits<{
  (e: 'open-teleport-modal', ev?: Event): void;
  (e: 'open-system-menu', ev: Event): void;
  (e: 'cursor-lock', ev: Event): void;
}>();
const radarRef = ref<InstanceType<typeof TacticalRadar> | null>(null);
const currentMapEntry = computed(() => props.snap.maps?.find((m) => m.id === props.snap.mapId));
const phaseLabel = computed(() => {
  switch (props.snap.matchPhase) {
    case 'duel': return '死斗';
    case 'combo': return '连斗';
    case 'stop_entry': return '停激活';
    default: return '';
  }
});

function drawRadar(snap: WorldSnapshot, x: number, y: number, now: number) {
  radarRef.value?.draw(snap, x, y, now);
}
defineExpose({ drawRadar });
</script>
