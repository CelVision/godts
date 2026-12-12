<template>
  <img
    :src="iconSrc"
    :alt="alt"
    class="inline-block shrink-0 select-none pointer-events-none object-contain"
    :style="{ width: `${size}px`, height: `${size}px` }"
    draggable="false"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue';

const props = withDefaults(
  defineProps<{
    name: string;
    group?: 'icons' | 'status';
    size?: number;
    alt?: string;
  }>(),
  {
    group: 'icons',
    size: 14,
    alt: '',
  },
);

const iconSrc = computed(() => `/assets/ui/${props.group}/${props.name}.svg`);
</script>
