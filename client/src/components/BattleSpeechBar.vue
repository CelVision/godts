<template>
  <div
    v-if="!hideWhenIdle || (enabled && current)"
    class="flex items-center gap-2 text-xs select-none"
    :class="[
      hideWhenIdle
        ? 'px-2.5 py-1 rounded-xs border border-slate-700/85 bg-[#080c13]/95 shadow-lg pointer-events-auto'
        : [
            'border-t',
            compact ? 'px-2 py-0.5 h-[26px] border-b border-t-0' : 'px-2.5 py-1.5',
            isNeoUi ? 'border-teal-400/20 bg-[#070b14]/90' : 'border-[#3b4252] bg-[#0b0e15]/90',
          ],
    ]"
  >
    <template v-if="enabled && current">
      <img
        v-if="current.avatar"
        :src="`/img/${current.avatar}`"
        alt="speaker"
        class="object-cover rounded-xs border shrink-0 bg-[#05070c]"
        :class="[compact ? 'w-5 h-5' : 'w-7 h-7', avatarBorderClass(current.kind)]"
      />
      <div v-if="compact" class="min-w-0 flex-1 flex items-center gap-1.5 text-[11px] leading-none">
        <span
          class="px-1 py-0.2 text-[10px] rounded-xs font-bold shrink-0 border"
          :class="badgeClass(current.kind)"
        >{{ kindLabel(current.kind) }}</span>
        <span class="font-bold shrink-0" :class="textColorClass(current.color)">{{ current.speaker }}:</span>
        <span class="truncate flex-1" :class="textColorClass(current.color)">{{ typedText }}</span>
        <span v-if="queue.length > 0" class="text-[10px] font-mono text-slate-500 shrink-0">+{{ queue.length }}</span>
      </div>
      <div v-else class="min-w-0 flex-1 leading-tight">
        <div class="flex items-center gap-1.5">
          <span
            class="px-1 py-0 text-[10px] rounded-xs font-bold shrink-0 border"
            :class="badgeClass(current.kind)"
          >
            {{ kindLabel(current.kind) }}
          </span>
          <span class="font-bold truncate text-[11px]" :class="textColorClass(current.color)">
            {{ current.speaker }}
          </span>
          <span v-if="current.global && current.mapName" class="text-[10px] text-slate-400 shrink-0">
            · {{ current.mapName }}
          </span>
          <span v-if="queue.length > 0" class="text-[10px] font-mono text-slate-500 ml-auto shrink-0">
            +{{ queue.length }}
          </span>
        </div>
        <div class="text-[12px] truncate mt-0.5" :class="textColorClass(current.color)">
          {{ typedText }}
        </div>
      </div>
    </template>
    <div v-else class="flex-1 text-[11px] text-slate-500 truncate">
      <template v-if="compact">{{ enabled ? '台词待命' : '台词关' }}</template>
      <template v-else>{{ enabled ? '台词播放器待命中（交战台词与遗言将在此演出）' : '战场台词播放器已静音' }}</template>
    </div>

    <button
      v-if="!hideWhenIdle"
      type="button"
      class="dts-btn !py-0.5 !px-1.5 text-[10px] shrink-0"
      :class="{ active: enabled }"
      title="切换台词显示"
      @click="toggleEnabled($event)"
    >
      {{ compact ? (enabled ? '词开' : '词关') : (enabled ? '台词开' : '台词关') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import type { SpeechEvent } from '../game/types';
import { isNeoUi } from '../game/uiTheme';

defineProps<{
  compact?: boolean;
  hideWhenIdle?: boolean;
}>();

const STORAGE_KEY = 'dts2d_battle_speech_enabled';

const enabled = ref(localStorage.getItem(STORAGE_KEY) !== '0');
const current = ref<SpeechEvent | null>(null);
const queue = ref<SpeechEvent[]>([]);
const charCount = ref(0);

const typedText = computed(() => {
  if (!current.value) return '';
  return current.value.text.slice(0, charCount.value);
});

let typeTimer: number | null = null;
let holdTimer: number | null = null;

function priorityOf(kind: string): number {
  switch (kind) {
    case 'lastword':
      return 4;
    case 'kill':
      return 3;
    case 'critical':
    case 'meet':
      return 2;
    default:
      return 1;
  }
}

function clearTimers(): void {
  if (typeTimer !== null) {
    window.clearInterval(typeTimer);
    typeTimer = null;
  }
  if (holdTimer !== null) {
    window.clearTimeout(holdTimer);
    holdTimer = null;
  }
}

function playNext(): void {
  clearTimers();
  const next = queue.value.shift() ?? null;
  current.value = next;
  if (!next) {
    charCount.value = 0;
    return;
  }
  charCount.value = 0;
  const targetLen = next.text.length;
  typeTimer = window.setInterval(() => {
    if (charCount.value < targetLen) {
      charCount.value += 2;
    } else if (typeTimer !== null) {
      window.clearInterval(typeTimer);
      typeTimer = null;
    }
  }, 24);
  const durMs = Math.max(2200, Math.min(4800, Math.round((next.durationS || 3.2) * 1000)));
  holdTimer = window.setTimeout(() => {
    playNext();
  }, durMs);
}

function enqueue(ev: SpeechEvent): void {
  if (!enabled.value || !ev.text) return;
  const p = priorityOf(ev.kind);

  // High-priority death/kill speeches preempt regular combat chatter immediately.
  if (current.value && p > priorityOf(current.value.kind) && p >= 3) {
    queue.value.unshift(ev);
    if (queue.value.length > 3) queue.value.length = 3;
    playNext();
    return;
  }

  // Deduplicate rapid repeat from same actor still queued.
  queue.value = queue.value.filter((item) => item.actorId !== ev.actorId || item.kind !== ev.kind);
  queue.value.push(ev);
  queue.value.sort((a, b) => priorityOf(b.kind) - priorityOf(a.kind));
  if (queue.value.length > 3) {
    queue.value.length = 3;
  }
  if (!current.value) {
    playNext();
  }
}

function clear(): void {
  clearTimers();
  current.value = null;
  queue.value = [];
  charCount.value = 0;
}

function toggleEnabled(ev: Event): void {
  (ev.currentTarget as HTMLElement | null)?.blur?.();
  enabled.value = !enabled.value;
  localStorage.setItem(STORAGE_KEY, enabled.value ? '1' : '0');
  if (!enabled.value) clear();
}

function kindLabel(kind: string): string {
  switch (kind) {
    case 'lastword':
      return '遗言';
    case 'kill':
      return '击杀';
    case 'critical':
      return '奥义';
    case 'meet':
      return '初遇';
    default:
      return '交战';
  }
}

function badgeClass(kind: string): string {
  switch (kind) {
    case 'lastword':
      return 'bg-amber-950/90 border-amber-400/70 text-amber-200';
    case 'kill':
      return 'bg-rose-950/90 border-rose-400/70 text-rose-200';
    case 'critical':
      return 'bg-fuchsia-950/90 border-fuchsia-400/70 text-fuchsia-200';
    case 'meet':
      return 'bg-teal-950/90 border-teal-400/70 text-teal-200';
    default:
      return 'bg-slate-800/90 border-slate-500/60 text-slate-200';
  }
}

function avatarBorderClass(kind: string): string {
  switch (kind) {
    case 'lastword':
      return 'border-amber-400/80';
    case 'kill':
      return 'border-rose-400/80';
    default:
      return 'border-slate-500/70';
  }
}

function textColorClass(color?: string): string {
  switch (color) {
    case 'crimson':
    case 'ltcrimson':
      return 'text-rose-300';
    case 'evergreen':
      return 'text-[#98fb98]';
    case 'yellow':
      return 'text-amber-200';
    case 'clan':
      return 'text-cyan-200';
    case 'lime':
      return 'text-lime-200';
    case 'violet':
      return 'text-fuchsia-200';
    default:
      return 'text-slate-100';
  }
}

function isEnabled(): boolean {
  return enabled.value;
}

function toggleEnabledByApi(): boolean {
  enabled.value = !enabled.value;
  localStorage.setItem(STORAGE_KEY, enabled.value ? '1' : '0');
  if (!enabled.value) clear();
  return enabled.value;
}

defineExpose({ enqueue, clear, isEnabled, toggleEnabledByApi });

onBeforeUnmount(() => {
  clearTimers();
});
</script>
