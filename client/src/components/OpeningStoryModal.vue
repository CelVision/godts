<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 bg-black/80 backdrop-blur-[2px] flex items-center justify-center p-4"
      @click.self="skipAndEnter"
    >
      <div
        class="w-full max-w-[740px] max-h-[88vh] flex flex-col border rounded-sm shadow-2xl overflow-hidden"
        :class="isNeoUi
          ? 'bg-[#090e17]/95 border-teal-400/50 text-slate-100'
          : 'bg-[#10141d] border-[#525f75] text-[#e5e7eb]'"
        @click.stop
      >
        <!-- Header Bar -->
        <div
          class="px-4 py-2.5 flex flex-wrap items-center justify-between gap-2 border-b"
          :class="isNeoUi ? 'bg-[#0d1624] border-teal-400/25' : 'bg-[#181f2c] border-[#3c4558]'"
        >
          <div class="flex items-center gap-2 min-w-0">
            <span class="text-xs px-1.5 py-0.5 rounded-xs font-mono font-bold bg-rose-500/20 border border-rose-400/50 text-rose-300">
              开幕剧情
            </span>
            <span class="font-bold text-sm truncate">
              {{ currentPage?.title || 'ACFUN大逃杀2D · 序章' }}
            </span>
          </div>

          <div class="flex items-center gap-1.5 text-xs">
            <button
              v-if="hasModern"
              type="button"
              class="dts-btn !py-0.5 !px-2 text-[11px]"
              :class="{ active: scriptKind === 'classic' }"
              @click="switchScript('classic')"
            >
              动漫祭经典版
            </button>
            <button
              v-if="hasModern"
              type="button"
              class="dts-btn !py-0.5 !px-2 text-[11px]"
              :class="{ active: scriptKind === 'modern' }"
              @click="switchScript('modern')"
            >
              虚拟幻境 8 幕
            </button>
            <span class="font-mono text-[11px] text-slate-400 ml-1">
              {{ pageIdx + 1 }} / {{ Math.max(1, pages.length) }}
            </span>
          </div>
        </div>

        <!-- Body: Image + Lines -->
        <div
          class="p-5 overflow-y-auto space-y-4 cursor-pointer select-none min-h-[260px] flex-1"
          @click="finishTyping"
        >
          <div
            v-if="currentPage?.bannerTitle || currentPage?.bannerSubtitle"
            class="py-3 px-4 text-center border border-rose-500/45 bg-rose-950/25 rounded-xs space-y-1"
          >
            <div v-if="currentPage.bannerTitle" class="text-xs font-mono tracking-widest text-rose-300">
              {{ currentPage.bannerTitle }}
            </div>
            <div
              v-if="currentPage.bannerSubtitle"
              class="text-2xl font-black tracking-[0.28em] text-rose-400 drop-shadow-[0_0_10px_rgba(244,63,94,0.45)]"
            >
              {{ currentPage.bannerSubtitle }}
            </div>
          </div>

          <div v-if="currentPage?.image" class="flex justify-center">
            <img
              :src="currentPage.image"
              alt="opening story"
              class="max-h-56 w-auto max-w-full object-contain border border-[#3c4558] bg-[#070a10] rounded-xs"
            />
          </div>

          <div class="space-y-2.5 text-[14px] leading-relaxed">
            <p
              v-for="(ln, idx) in renderedLines"
              :key="`${scriptKind}-${pageIdx}-${idx}`"
              :class="lineColorClass(ln.color)"
            >
              <span v-if="ln.speaker" class="font-bold mr-1.5">[{{ ln.speaker }}]</span>
              <span>{{ ln.visibleText }}</span>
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
            <label class="inline-flex items-center gap-1.5 cursor-pointer select-none">
              <input v-model="dontShowAgain" type="checkbox" class="accent-teal-400" />
              <span>下次直接入场</span>
            </label>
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
              @click="completeAndEnter"
            >
              进入战场 [Space]
            </button>
            <button
              type="button"
              class="dts-btn !py-1 !px-2.5 text-slate-300"
              @click="skipAndEnter"
            >
              跳过
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script lang="ts">
export const SKIP_OPENING_STORAGE_KEY = 'dts2d_skip_opening_story';
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import type { EntryStoryBundle, StoryPage } from '../game/types';
import { isNeoUi } from '../game/uiTheme';

const props = defineProps<{
  open: boolean;
  stories?: EntryStoryBundle;
}>();

const emit = defineEmits<{
  (e: 'finish'): void;
  (e: 'close'): void;
}>();

const FALLBACK_CLASSIC: StoryPage[] = [
  {
    id: 'fallback_1',
    title: 'ACFUN 动漫祭开幕',
    image: '/img/story_0.gif',
    bannerTitle: '■ ACFUN LIFE GAME ■',
    bannerSubtitle: 'ACFUN 大 逃 杀',
    lines: [
      { text: '会场的灯光熄灭，执行官三人组在主席台上宣告「ACFUN 大逃杀」强行启动。', color: 'yellow' },
      { speaker: '红暮', color: 'crimson', text: '“我的名字是红暮，红杀将军 红暮。祝你们好运，参战者。”' },
    ],
  },
];

const scriptKind = ref<'classic' | 'modern'>('classic');
const pageIdx = ref(0);
const charCursor = ref(0);
const autoPlay = ref(false);
const dontShowAgain = ref(localStorage.getItem(SKIP_OPENING_STORAGE_KEY) === '1');

const hasModern = computed(() => (props.stories?.openingModern?.length ?? 0) > 0);
const pages = computed<StoryPage[]>(() => {
  if (scriptKind.value === 'modern' && props.stories?.openingModern?.length) {
    return props.stories.openingModern;
  }
  if (props.stories?.openingClassic?.length) {
    return props.stories.openingClassic;
  }
  return FALLBACK_CLASSIC;
});

const currentPage = computed<StoryPage | undefined>(() => pages.value[pageIdx.value]);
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
  }, 26);
}

function scheduleAutoAdvance(): void {
  if (autoTimer !== null) {
    window.clearTimeout(autoTimer);
    autoTimer = null;
  }
  if (!props.open || !autoPlay.value || !typingDone.value) return;
  if (pageIdx.value < pages.value.length - 1) {
    autoTimer = window.setTimeout(() => {
      pageIdx.value += 1;
    }, 2400);
  }
}

function finishTyping(): void {
  charCursor.value = totalChars.value;
  scheduleAutoAdvance();
}

function switchScript(kind: 'classic' | 'modern'): void {
  scriptKind.value = kind;
  pageIdx.value = 0;
  startTyping();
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
  if (pageIdx.value < pages.value.length - 1) {
    pageIdx.value += 1;
  } else {
    completeAndEnter();
  }
}

function persistSkipPref(): void {
  if (dontShowAgain.value) {
    localStorage.setItem(SKIP_OPENING_STORAGE_KEY, '1');
  } else {
    localStorage.removeItem(SKIP_OPENING_STORAGE_KEY);
  }
}

function completeAndEnter(): void {
  persistSkipPref();
  stopTimers();
  emit('finish');
}

function skipAndEnter(): void {
  persistSkipPref();
  stopTimers();
  emit('close');
}

function lineColorClass(color?: string): string {
  switch (color) {
    case 'crimson':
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
    skipAndEnter();
  } else if (e.code === 'ArrowLeft' || e.code === 'KeyI') {
    e.preventDefault();
    prevPage();
  } else if (e.code === 'ArrowRight' || e.code === 'KeyP' || e.code === 'Space' || e.code === 'Enter') {
    e.preventDefault();
    nextOrFinish();
  }
}

watch(
  () => props.open,
  (val) => {
    if (val) {
      dontShowAgain.value = localStorage.getItem(SKIP_OPENING_STORAGE_KEY) === '1';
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
