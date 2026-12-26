<template>
  <div class="field-clock" :class="{ urgent }" aria-label="禁区倒计时">
    <FieldIcon :name="urgent ? 'alarm' : 'timer'" :size="20" />
    <span>{{ label }}</span><time>{{ countdown }}</time>
    <small v-if="!brief">{{ snap.restrictStage }} / {{ snap.maxRestrictStages }}</small>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue';
import FieldIcon from './FieldIcon.vue';
import type { WorldSnapshot } from '../../game/types';
const props = defineProps<{ snap: WorldSnapshot; brief?: boolean }>();
const region = computed(() => props.snap.maps?.find(m => m.id === props.snap.mapId));
const urgent = computed(() => props.snap.matchPhase !== 'ended' &&
  (props.snap.nextRestrictSec <= 20 || region.value?.restricted || region.value?.nextRestricted));
const label = computed(() => region.value?.restricted ? '身处禁区' : region.value?.nextRestricted ? '本区将禁' : '下次禁区');
const countdown = computed(() => {
  if (props.snap.matchPhase === 'ended') return '结束';
  const s = Math.max(0, Math.ceil(props.snap.nextRestrictSec || 0));
  return String(Math.floor(s / 60)).padStart(2, '0') + ':' + String(s % 60).padStart(2, '0');
});
</script>
