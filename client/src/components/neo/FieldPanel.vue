<template>
  <div :data-float="panel" class="field-float" :style="boxStyle(boxes[panel], metrics.scale)" data-ui-panel="true">
    <slot />
  </div>
</template>
<script setup lang="ts">
import { boxStyle, useFieldLayout, type PanelId } from '../../game/fieldLayout';
defineProps<{ panel: PanelId }>();
const { boxes, metrics } = useFieldLayout();
</script>
