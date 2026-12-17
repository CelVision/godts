<template>
  <Teleport to="body">
    <div
      v-if="open && pages.length > 0"
      data-ui-panel="true"
      class="fixed inset-0 z-[60] bg-black/82 backdrop-blur-[2px] flex items-center justify-center p-4"
      @click.self="closeModal"
    >
      <div
        class="w-full max-w-[760px] max-h-[88vh] flex flex-col border rounded-sm shadow-2xl overflow-hidden"
        :class="isNeoUi
          ? 'neo-hud-frame neo-modal text-slate-100'
          : 'bg-[#10141d] border-[#525f75] text-[#e5e7eb]'"
        @click.stop
      >
        <!-- Header Bar -->
        <div
          class="px-4 py-2.5 flex flex-wrap items-center justify-between gap-2 border-b"
          :class="isNeoUi ? 'bg-[#0d1624] border-teal-400/25' : 'bg-[#181f2c] border-[#3c4558]'"
        >
          <div class="flex items-center gap-2 min-w-0">
            <span
              class="text-xs px-1.5 py-0.5 rounded-xs font-mono font-bold border"
              :class="isWinner
                ? 'bg-emerald-500/20 border-emerald-400/60 text-[#98fb98]'
                : 'bg-rose-500/20 border-rose-400/50 text-rose-300'"
            >
              {{ badgeText }}
            </span>
            <span class="font-bold text-sm truncate">
              {{ currentPage?.title || '终局剧情演出' }}
            </span>
          </div>

          <div class="flex items-center gap-2 text-xs">
            <span v-if="winnerNames && winnerNames.length > 0" class="text-amber-300 text-[11px] font-bold">
              胜者：{{ winnerNames.join('、') }}
            </span>
            <span class="font-mono text-[11px] text-slate-400">
              {{ pageIdx + 1 }} / {{ pages.length }}
            </span>
          </div>
        </div>

        <!-- Body: Banner + CG + Effect Layouts + Lines -->
        <div
          class="p-5 overflow-y-auto space-y-4 cursor-pointer select-none min-h-[260px] flex-1 transition-colors duration-300"
          :class="bodyEffectClass"
          @click="finishTyping"
        >
          <div
            v-if="currentPage?.bannerTitle || currentPage?.bannerSubtitle"
            class="py-3 px-4 text-center border rounded-xs space-y-1"
            :class="isWinner ? 'border-emerald-400/50 bg-emerald-950/25' : 'border-rose-500/45 bg-rose-950/25'"
          >
            <div
              v-if="currentPage.bannerTitle"
              class="text-xs font-mono tracking-widest"
              :class="isWinner ? 'text-[#98fb98]' : 'text-rose-300'"
            >
              {{ currentPage.bannerTitle }}
            </div>
            <div
              v-if="currentPage.bannerSubtitle"
              class="text-2xl font-black tracking-[0.24em]"
              :class="isWinner ? 'text-emerald-300' : 'text-rose-400'"
            >
              {{ currentPage.bannerSubtitle }}
            </div>
          </div>

          <div v-if="currentPage?.image" class="flex justify-center">
            <img
              :src="currentPage.image"
              alt="ending cg"
              class="max-h-60 w-auto max-w-full object-contain border border-[#3c4558] bg-[#070a10] rounded-xs"
            />
          </div>

          <!-- Scattered Origin Word Cloud (end7 Act 1) -->
          <div
            v-if="pageEffect === 'origin_wordcloud' && currentPage?.wordCloud?.length"
            class="p-3 border border-slate-300 bg-white/90 text-slate-700 font-mono text-xs rounded-xs space-y-2"
          >
            <div class="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 leading-relaxed">
              <span
                v-for="(word, wi) in currentPage.wordCloud"
                :key="wi"
                class="inline-block px-1.5 py-0.5 rounded-xs"
                :class="wordCloudItemClass(wi)"
              >{{ word }}</span>
            </div>
          </div>

          <div class="space-y-2.5 text-[14px] leading-relaxed">
            <p
              v-for="(ln, idx) in renderedLines"
              :key="`${pageIdx}-${idx}`"
              :class="[lineColorClass(ln.color), lineEffectClass(ln)]"
            >
              <span v-if="ln.speaker" class="font-bold mr-1.5">[{{ ln.speaker }}]</span>
              <span class="whitespace-pre-line">{{ ln.visibleText }}</span>
              <span
                v-if="!typingDone && idx === renderedLines.length - 1"
                class="inline-block w-1.5 h-3.5 align-middle ml-0.5 bg-current animate-pulse"
              ></span>
            </p>
          </div>
        </div>

        <!-- Footer Controls -->
        <div
          class="px-4 py-2.5 border-t flex flex-wrap items-center justify-between gap-2 text-xs"
          :class="isNeoUi ? 'bg-[#0d1624] border-teal-400/25' : 'bg-[#181f2c] border-[#3c4558]'"
        >
          <div class="flex items-center gap-3 text-[11px] text-slate-400">
            <button
              type="button"
              class="dts-btn !py-0.5 !px-2 text-[11px]"
              :class="{ active: autoPlay }"
              @click="autoPlay = !autoPlay"
            >
              {{ autoPlay ? '自动播放: 开' : '自动播放: 关' }}
            </button>
            <span class="hidden sm:inline text-slate-500">点击弹窗外区域可跳过</span>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="dts-btn !py-1 !px-3"
              :disabled="pageIdx <= 0"
              @click="prevPage"
            >
              上一页 [←]
            </button>
            <button
              v-if="pageIdx < pages.length - 1"
              type="button"
              class="dts-btn active !py-1 !px-3 font-bold"
              @click="nextOrFinish"
            >
              {{ typingDone ? '下一页 [→]' : '显示全页' }}
            </button>
            <button
              v-else
              type="button"
              class="dts-btn active !py-1 !px-4 font-bold !text-[#98fb98]"
              @click="closeModal"
            >
              {{ finishLabel }}
            </button>
            <button
              v-if="pageIdx < pages.length - 1"
              type="button"
              class="dts-btn !py-1 !px-2.5 text-slate-300"
              @click="closeModal"
            >
              跳过
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { StoryPage } from '../game/types';
import { isNeoUi } from '../game/uiTheme';

const props = withDefaults(
  defineProps<{
    open: boolean;
    pages: StoryPage[];
    badgeText?: string;
    isWinner?: boolean;
    winnerNames?: string[];
    finishLabel?: string;
  }>(),
  {
    badgeText: '终局剧情',
    isWinner: false,
    winnerNames: () => [],
    finishLabel: '查看本局结算 [Space]',
  },
);

const emit = defineEmits<{
  (e: 'close'): void;
}>();

const pageIdx = ref(0);
const charCursor = ref(0);
const autoPlay = ref(false);

const currentPage = computed<StoryPage | undefined>(() => props.pages[pageIdx.value]);
const pageEffect = computed(() => currentPage.value?.effect || '');
const bodyEffectClass = computed(() => {
  switch (pageEffect.value) {
    case 'origin_wordcloud':
      return 'bg-[#f8fafc] text-[#1e293b]';
    case 'crimson_break':
      return 'bg-gradient-to-b from-[#1a070c] via-[#130609] to-[#24080f] border-y border-rose-500/40';
    case 'epilogue':
      return 'border-y border-amber-400/20';
    default:
      return '';
  }
});
const totalChars = computed(() =>
  (currentPage.value?.lines ?? []).reduce((acc, ln) => acc + ln.text.length, 0),
);
const typingDone = computed(() => charCursor.value >= totalChars.value);

const renderedLines = computed(() => {
  const lines = currentPage.value?.lines ?? [];
  let rem = charCursor.value;
  const out: Array<{ speaker?: string; color?: string; visibleText: string }> = [];
  for (const ln of lines) {
    if (rem <= 0) break;
    const take = Math.min(ln.text.length, rem);
    out.push({
      speaker: ln.speaker,
      color: ln.color,
      visibleText: ln.text.slice(0, take),
    });
    rem -= take;
  }
  return out;
});

let typeTimer: number | null = null;
let autoTimer: number | null = null;

function stopTimers(): void {
  if (typeTimer !== null) {
    window.clearInterval(typeTimer);
    typeTimer = null;
  }
  if (autoTimer !== null) {
    window.clearTimeout(autoTimer);
    autoTimer = null;
  }
}

function startTyping(): void {
  stopTimers();
  charCursor.value = 0;
  if (totalChars.value === 0) return;
  typeTimer = window.setInterval(() => {
    if (charCursor.value < totalChars.value) {
      charCursor.value += 1;
    } else {
      if (typeTimer !== null) {
        window.clearInterval(typeTimer);
        typeTimer = null;
      }
      scheduleAutoAdvance();
    }
  }, 24);
}

function scheduleAutoAdvance(): void {
  if (autoTimer !== null) {
    window.clearTimeout(autoTimer);
    autoTimer = null;
  }
  if (!props.open || !autoPlay.value || !typingDone.value) return;
  if (pageIdx.value < props.pages.length - 1) {
    autoTimer = window.setTimeout(() => {
      pageIdx.value += 1;
    }, 2400);
  }
}

function finishTyping(): void {
  charCursor.value = totalChars.value;
  scheduleAutoAdvance();
}

function prevPage(): void {
  if (pageIdx.value > 0) {
    pageIdx.value -= 1;
  }
}

function nextOrFinish(): void {
  if (!typingDone.value) {
    finishTyping();
    return;
  }
  if (pageIdx.value < props.pages.length - 1) {
    pageIdx.value += 1;
  } else {
    closeModal();
  }
}

function closeModal(): void {
  stopTimers();
  emit('close');
}

function wordCloudItemClass(idx: number): string {
  const palette = [
    'text-slate-500 text-[11px] -translate-y-0.5',
    'text-sky-700 text-xs font-bold translate-y-0.5',
    'text-slate-800 text-sm font-semibold',
    'text-indigo-700 text-[11px]',
    'text-rose-700 text-xs font-bold',
  ];
  return palette[idx % palette.length];
}

function lineEffectClass(ln: { color?: string; visibleText: string }): string {
  if (pageEffect.value === 'origin_wordcloud') {
    if (ln.color === 'crimson') {
      return 'text-center text-xl font-black tracking-widest !text-rose-600 py-1';
    }
    return '!text-slate-800';
  }
  if (pageEffect.value === 'timeline_echo' && ln.visibleText.startsWith('『')) {
    return 'pl-3 border-l-2 border-sky-400/35 text-[13px] opacity-90 italic';
  }
  if (pageEffect.value === 'crimson_break') {
    if (ln.visibleText.startsWith('『')) {
      return 'pl-3 border-l-2 border-rose-400/40 text-[13px] opacity-85';
    }
    if (ln.color === 'crimson') {
      return 'text-lg font-black tracking-wide text-center pt-1';
    }
  }
  if (pageEffect.value === 'glitch_hint' && (ln.visibleText.includes('■') || ln.visibleText.includes('PROJECT'))) {
    return 'font-mono text-center py-2 px-3 bg-amber-950/35 border border-amber-400/45 text-amber-200 tracking-wider';
  }
  return '';
}

function lineColorClass(color?: string): string {
  switch (color) {
    case 'crimson':
      return 'text-rose-400';
    case 'ltcrimson':
      return 'text-rose-300';
    case 'evergreen':
      return 'text-[#98fb98]';
    case 'yellow':
      return 'text-amber-300';
    case 'clan':
      return 'text-cyan-300';
    case 'lime':
      return 'text-lime-300';
    case 'seagreen':
      return 'text-emerald-300';
    case 'lightblue':
      return 'text-sky-300';
    case 'lightpink':
      return 'text-pink-300';
    case 'linen':
      return 'text-amber-100';
    case 'slate':
      return 'text-slate-300';
    default:
      return 'text-slate-100';
  }
}

function onKeyDown(e: KeyboardEvent): void {
  if (!props.open) return;
  if (e.code === 'Escape') {
    e.preventDefault();
    closeModal();
  } else if (e.code === 'ArrowLeft') {
    e.preventDefault();
    prevPage();
  } else if (e.code === 'ArrowRight' || e.code === 'Space' || e.code === 'Enter') {
    e.preventDefault();
    nextOrFinish();
  }
}

watch(
  () => props.open,
  (val) => {
    if (val) {
      pageIdx.value = 0;
      startTyping();
      window.addEventListener('keydown', onKeyDown);
    } else {
      stopTimers();
      window.removeEventListener('keydown', onKeyDown);
    }
  },
);

watch(pageIdx, () => {
  if (props.open) startTyping();
});

watch(autoPlay, (val) => {
  if (val && typingDone.value) scheduleAutoAdvance();
});

onBeforeUnmount(() => {
  stopTimers();
  window.removeEventListener('keydown', onKeyDown);
});
</script>
