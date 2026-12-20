<template>
  <span
    v-if="displayText"
    class="inline-flex items-center gap-1 align-middle"
    :class="titleRarityCssClass(resolvedCss)"
    :title="resolvedTooltip"
  >
    <img
      v-if="resolvedImg"
      :src="resolvedImg"
      :alt="displayText"
      class="w-3.5 h-3.5 object-contain shrink-0 rounded-[2px]"
      loading="lazy"
    />
    <span>{{ bracketed ? `[${displayText}]` : displayText }}</span>
  </span>
</template>

<script lang="ts">
import { ref } from 'vue';
import { getTitlesCatalog } from '../game/configCache';
import type { TitleSpec } from '../game/types';

const cachedById = ref<Map<number, TitleSpec>>(new Map());
const cachedByName = ref<Map<string, TitleSpec>>(new Map());
let loadStarted = false;

function ensureTitlesLoaded(): void {
  if (loadStarted) return;
  loadStarted = true;
  void getTitlesCatalog()
    .then((res) => {
      const byId = new Map<number, TitleSpec>();
      const byName = new Map<string, TitleSpec>();
      for (const t of res.titles ?? []) {
        byId.set(t.id, t);
        if (t.name) byName.set(t.name, t);
      }
      cachedById.value = byId;
      cachedByName.value = byName;
    })
    .catch(() => {
      loadStarted = false;
    });
}
</script>

<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { titleRarityCssClass } from '../game/archiveMeta';

const props = withDefaults(
  defineProps<{
    titleId?: number;
    name?: string;
    cssClass?: string;
    bracketed?: boolean;
    fallback?: string;
  }>(),
  {
    titleId: 0,
    name: '',
    cssClass: '',
    bracketed: false,
    fallback: '',
  },
);

onMounted(() => {
  ensureTitlesLoaded();
});

const spec = computed<TitleSpec | undefined>(() => {
  if (props.titleId && props.titleId > 0) {
    const byId = cachedById.value.get(props.titleId);
    if (byId) return byId;
  }
  const n = props.name?.trim();
  if (n) {
    return cachedByName.value.get(n);
  }
  return undefined;
});

const displayText = computed(() => props.name?.trim() || spec.value?.name || props.fallback || '');
const resolvedCss = computed(() => props.cssClass || spec.value?.cssClass || spec.value?.rarity || 'tgrey');
const resolvedImg = computed(() => spec.value?.img || '');
const resolvedTooltip = computed(() => {
  if (spec.value?.tooltip) return spec.value.tooltip;
  if (spec.value?.flavor) return spec.value.flavor;
  return displayText.value;
});
</script>
