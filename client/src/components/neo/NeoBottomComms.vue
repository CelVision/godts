<template>
  <footer
    data-ui-panel="true"
    class="neo-area-bottom neo-dock-panel border-t flex flex-col min-h-0 overflow-hidden"
  >
    <BattleSpeechBar ref="speechBarRef" compact class="shrink-0" />

    <div class="flex-1 min-h-0 grid grid-cols-2 divide-x divide-teal-400/20">
      <!-- Column 1: Merged Tabbed Feed (战况 / 进行状况) -->
      <div class="flex flex-col min-w-0 min-h-0 overflow-hidden">
        <div class="neo-dock-hdr px-1.5 flex items-center justify-between gap-1 text-slate-200 shrink-0">
          <div class="flex items-center gap-1 min-w-0">
            <button
              type="button"
              class="px-2 py-0.5 text-[11px] rounded-xs border transition-colors cursor-pointer flex items-center gap-1"
              :class="feedTab === 'status' ? 'border-teal-400/70 bg-teal-950/55 text-[#98fb98] font-bold' : 'border-transparent text-slate-400 hover:text-slate-200'"
              @click="switchFeedTab('status')"
            >
              <span>战况</span>
              <span v-if="unreadStatus > 0" class="px-1 bg-rose-600 text-white text-[10px] rounded-xs font-mono">{{ unreadStatus }}</span>
            </button>
            <button
              type="button"
              class="px-2 py-0.5 text-[11px] rounded-xs border transition-colors cursor-pointer flex items-center gap-1"
              :class="feedTab === 'news' ? 'border-teal-400/70 bg-teal-950/55 text-amber-200 font-bold' : 'border-transparent text-slate-400 hover:text-slate-200'"
              @click="switchFeedTab('news')"
            >
              <span>进行状况</span>
              <span v-if="unreadNews > 0" class="px-1 bg-amber-500 text-black text-[10px] rounded-xs font-mono font-bold">{{ unreadNews }}</span>
            </button>
          </div>
          <button
            v-if="!pinnedFeed"
            type="button"
            class="px-1 text-[10px] text-teal-300 hover:text-white cursor-pointer shrink-0"
            title="回到底部"
            @click="scrollColToBottom('feed')"
          >↓ 最新</button>
        </div>
        <div
          ref="feedListRef"
          class="flex-1 min-h-0 overflow-y-auto px-2 py-1 space-y-0.5 text-[12.5px] leading-snug"
          @scroll="onColScroll('feed')"
        >
          <div v-for="(lg, idx) in activeFeedLogs" :key="feedTab + '-' + idx" :class="logClass(lg.channel)">
            <span class="text-slate-500 mr-1 font-mono text-[10.5px]">{{ lg.ts }}</span>
            <span>{{ lg.text }}</span>
          </div>
          <div v-if="!activeFeedLogs.length" class="text-slate-600 text-xs py-1">暂无</div>
        </div>
      </div>

      <!-- Column 2: Chat + Last Words + Input -->
      <div class="flex flex-col min-w-0 min-h-0 overflow-hidden">
        <div class="neo-dock-hdr px-2 flex items-center justify-between text-slate-200 shrink-0">
          <span class="text-cyan-200">聊天</span>
          <button
            v-if="!pinnedChat"
            type="button"
            class="px-1 text-[10px] text-teal-300 hover:text-white cursor-pointer"
            title="回到底部"
            @click="scrollColToBottom('chat')"
          >↓ 最新</button>
        </div>
        <div
          ref="chatListRef"
          class="flex-1 min-h-0 overflow-y-auto px-2 py-1 space-y-0.5 text-[12.5px] leading-snug"
          @scroll="onColScroll('chat')"
        >
          <div v-for="(lg, idx) in chatLogs" :key="'cl-' + idx" :class="logClass(lg.channel)">
            <span class="text-slate-500 mr-1 font-mono text-[10.5px]">{{ lg.ts }}</span>
            <template v-if="lg.channel === 'chat_public'">
              <span class="text-slate-400 mr-0.5">【全】</span>
              <b class="text-white mr-0.5">{{ lg.sender }}:</b>
              <span>{{ lg.text }}</span>
            </template>
            <template v-else-if="lg.channel === 'chat_team'">
              <span class="text-cyan-400 mr-0.5">【队·{{ lg.teamId }}】</span>
              <b class="text-cyan-200 mr-0.5">{{ lg.sender }}:</b>
              <span>{{ lg.text }}</span>
            </template>
            <template v-else-if="lg.channel === 'chat_story'">
              <span class="text-[#86efac] mr-0.5">【剧情】</span>
              <b v-if="lg.sender" class="text-[#98fb98] mr-0.5">{{ lg.sender }}:</b>
              <span>{{ lg.text }}</span>
            </template>
            <template v-else-if="lg.channel === 'chat_lastword'">
              <span class="text-rose-300 font-semibold mr-0.5">【遗言】</span>
              <span>{{ lg.text }}</span>
            </template>
            <template v-else-if="lg.channel === 'chat_notice'">
              <span class="text-amber-300 font-bold mr-0.5">【公告】</span>
              <span>{{ lg.text }}</span>
            </template>
            <template v-else-if="lg.channel === 'chat_system'">
              <span class="text-amber-300 mr-0.5">【系统】</span>
              <span>{{ lg.text }}</span>
            </template>
            <template v-else>
              <span>{{ lg.text }}</span>
            </template>
          </div>
          <div v-if="!chatLogs.length" class="text-slate-600 text-xs py-1">暂无</div>
        </div>

        <div class="shrink-0 flex items-center gap-1 px-1.5 py-1 border-t border-teal-400/20 bg-[#050810]">
          <select
            v-model="chatScope"
            class="bg-[#080d17] border border-slate-700 px-1 py-0.5 text-[11px] text-slate-200 rounded-xs outline-none focus:border-teal-400"
          >
            <option value="public">公频</option>
            <option value="team" :disabled="!teamId">队内</option>
          </select>
          <input
            v-model="chatInput"
            type="text"
            maxlength="120"
            :placeholder="chatScope === 'team' ? '队内消息 (Enter)' : '公频消息 (Enter)'"
            class="flex-1 min-w-0 bg-[#080d17] border border-slate-700 px-2 py-0.5 text-xs text-slate-100 rounded-xs outline-none focus:border-teal-400"
            @keydown.enter.prevent="submit"
          />
          <button type="button" class="dts-btn active !py-0.5 !px-2 text-[11px] shrink-0" @click="submit">发</button>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import type { LogEntry, SpeechEvent } from '../../game/types';
import BattleSpeechBar from '../BattleSpeechBar.vue';

const props = defineProps<{
  statusLogs: LogEntry[];
  newsLogs: LogEntry[];
  chatLogs: LogEntry[];
  teamId?: string;
}>();

const emit = defineEmits<{
  (e: 'send-chat', scope: 'public' | 'team', text: string): void;
}>();

const speechBarRef = ref<InstanceType<typeof BattleSpeechBar> | null>(null);
const feedListRef = ref<HTMLElement | null>(null);
const chatListRef = ref<HTMLElement | null>(null);

const feedTab = ref<'status' | 'news'>('status');
const unreadStatus = ref(0);
const unreadNews = ref(0);
const pinnedFeed = ref(true);
const pinnedChat = ref(true);

const chatScope = ref<'public' | 'team'>('public');
const chatInput = ref('');

let lastSeenStatusEntry: LogEntry | undefined = props.statusLogs[props.statusLogs.length - 1];
let lastSeenNewsEntry: LogEntry | undefined = props.newsLogs[props.newsLogs.length - 1];

const activeFeedLogs = computed(() => (feedTab.value === 'news' ? props.newsLogs : props.statusLogs));

function countNewEntries(list: LogEntry[], lastSeen: LogEntry | undefined): number {
  if (!list.length) return 0;
  if (!lastSeen) return list.length;
  const idx = list.lastIndexOf(lastSeen);
  return idx === -1 ? list.length : Math.max(0, list.length - 1 - idx);
}

function elOf(col: 'feed' | 'chat'): HTMLElement | null {
  return col === 'feed' ? feedListRef.value : chatListRef.value;
}

function setPinned(col: 'feed' | 'chat', val: boolean): void {
  if (col === 'feed') pinnedFeed.value = val;
  else pinnedChat.value = val;
}

function onColScroll(col: 'feed' | 'chat'): void {
  const el = elOf(col);
  if (!el) return;
  const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight <= 24;
  setPinned(col, atBottom);
}

function scrollColToBottom(col: 'feed' | 'chat'): void {
  setPinned(col, true);
  nextTick(() => {
    const el = elOf(col);
    if (el) el.scrollTop = el.scrollHeight;
  });
}

function switchFeedTab(tab: 'status' | 'news'): void {
  feedTab.value = tab;
  if (tab === 'status') {
    unreadStatus.value = 0;
    lastSeenStatusEntry = props.statusLogs[props.statusLogs.length - 1];
  } else {
    unreadNews.value = 0;
    lastSeenNewsEntry = props.newsLogs[props.newsLogs.length - 1];
  }
  scrollColToBottom('feed');
}

watch(
  () => props.statusLogs[props.statusLogs.length - 1],
  (latest) => {
    if (!latest) return;
    if (feedTab.value === 'status') {
      unreadStatus.value = 0;
      lastSeenStatusEntry = latest;
      if (pinnedFeed.value) scrollColToBottom('feed');
    } else {
      unreadStatus.value += countNewEntries(props.statusLogs, lastSeenStatusEntry);
      lastSeenStatusEntry = latest;
    }
  },
);

watch(
  () => props.newsLogs[props.newsLogs.length - 1],
  (latest) => {
    if (!latest) return;
    if (feedTab.value === 'news') {
      unreadNews.value = 0;
      lastSeenNewsEntry = latest;
      if (pinnedFeed.value) scrollColToBottom('feed');
    } else {
      unreadNews.value += countNewEntries(props.newsLogs, lastSeenNewsEntry);
      lastSeenNewsEntry = latest;
    }
  },
);

watch(
  () => props.chatLogs[props.chatLogs.length - 1],
  (latest) => {
    if (latest && pinnedChat.value) scrollColToBottom('chat');
  },
);

function submit(): void {
  const txt = chatInput.value.trim();
  if (!txt) return;
  const scope = chatScope.value === 'team' && props.teamId ? 'team' : 'public';
  emit('send-chat', scope, txt);
  chatInput.value = '';
}

function logClass(ch: string): string {
  if (ch === 'combat') return 'text-rose-300';
  if (ch === 'loot') return 'text-emerald-300';
  if (ch === 'achievement') return 'text-amber-300 font-bold';
  if (ch === 'dialogue') return 'text-amber-100';
  if (ch === 'lastword') return 'text-amber-300 font-semibold';
  if (ch === 'broadcast') return 'text-amber-300 font-bold';
  if (ch === 'chat_team') return 'text-cyan-200';
  if (ch === 'chat_public') return 'text-slate-100';
  if (ch === 'chat_story') return 'text-[#98fb98]';
  if (ch === 'chat_lastword') return 'text-rose-400';
  if (ch === 'chat_notice') return 'text-amber-300 font-semibold';
  if (ch === 'chat_system') return 'text-amber-300';
  return 'text-sky-200';
}

function enqueueSpeech(ev: SpeechEvent): void {
  speechBarRef.value?.enqueue(ev);
}

function clearSpeech(): void {
  speechBarRef.value?.clear();
}

defineExpose({ enqueueSpeech, clearSpeech });
</script>
