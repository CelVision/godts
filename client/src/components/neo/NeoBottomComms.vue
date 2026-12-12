<template>
  <footer
    data-ui-panel="true"
    class="neo-area-bottom neo-dock-panel border-t relative flex items-center min-h-0 overflow-visible bg-[#070a0f]"
  >
    <!-- Floating Battle Speech Subtitle (completely hidden when idle: 0px wasted!) -->
    <div
      class="absolute bottom-full left-2 right-2 mb-1.5 z-30 pointer-events-none flex justify-center"
      :class="historyOpen ? 'hidden' : ''"
    >
      <BattleSpeechBar ref="speechBarRef" compact hide-when-idle class="max-w-2xl w-full" />
    </div>

    <!-- Upward Expandable History Drawer (on demand; never shrinks battlefield canvas) -->
    <div
      v-if="historyOpen"
      data-ui-panel="true"
      class="absolute bottom-full left-0 right-0 z-30 h-[228px] bg-[#070b11]/96 backdrop-blur-md border-t border-r border-slate-700/80 shadow-[0_-12px_32px_rgba(0,0,0,0.72)] flex flex-col overflow-hidden"
    >
      <div class="h-6 px-2 border-b border-slate-800/80 bg-[#0a0f18] flex items-center justify-between text-[11px] shrink-0">
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="px-1.5 py-0 rounded-xs border cursor-pointer"
            :class="feedTab === 'status' ? 'border-emerald-500/55 bg-emerald-950/40 text-emerald-300 font-bold' : 'border-transparent text-slate-400 hover:text-slate-200'"
            @click="switchFeedTab('status')"
          >战况</button>
          <button
            type="button"
            class="px-1.5 py-0 rounded-xs border cursor-pointer"
            :class="feedTab === 'news' ? 'border-amber-500/55 bg-amber-950/40 text-amber-200 font-bold' : 'border-transparent text-slate-400 hover:text-slate-200'"
            @click="switchFeedTab('news')"
          >进行状况</button>
          <span class="text-slate-600">|</span>
          <span class="text-cyan-200/90 font-semibold">聊天记录</span>
        </div>
        <button
          type="button"
          class="px-1.5 py-0 rounded-xs border border-slate-700/80 bg-[#101723] text-slate-300 hover:text-white cursor-pointer text-[10.5px] font-mono"
          @click="closeHistory"
        >▼ 收起 [Esc]</button>
      </div>

      <div class="flex-1 min-h-0 grid grid-cols-2 divide-x divide-slate-800/80">
        <!-- History Col 1: Status / News -->
        <div
          ref="feedListRef"
          class="min-w-0 min-h-0 overflow-y-auto px-2.5 py-1.5 space-y-0.5 text-[12px] leading-snug"
          @scroll="onColScroll('feed')"
        >
          <div v-for="(lg, idx) in activeFeedLogs" :key="feedTab + '-' + idx" :class="logClass(lg.channel)">
            <span class="text-slate-500 mr-1 font-mono text-[10px]">{{ lg.ts }}</span>
            <span>{{ lg.text }}</span>
          </div>
          <div v-if="!activeFeedLogs.length" class="text-slate-600 text-xs py-2">暂无记录</div>
        </div>

        <!-- History Col 2: Chat -->
        <div
          ref="chatListRef"
          class="min-w-0 min-h-0 overflow-y-auto px-2.5 py-1.5 space-y-0.5 text-[12px] leading-snug"
          @scroll="onColScroll('chat')"
        >
          <div v-for="(lg, idx) in chatLogs" :key="'cl-' + idx" :class="logClass(lg.channel)">
            <span class="text-slate-500 mr-1 font-mono text-[10px]">{{ lg.ts }}</span>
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
          <div v-if="!chatLogs.length" class="text-slate-600 text-xs py-2">暂无聊天消息</div>
        </div>
      </div>
    </div>

    <!-- Ultra-Slim Single-Row Comms Bar (Default 40~44px height) -->
    <div class="w-full h-full px-2 flex items-center justify-between gap-2 text-xs min-w-0">
      <!-- Left: Compact Tab Pills + Latest Single-Line Ticker + Expand History Button -->
      <div class="flex-1 min-w-0 flex items-center gap-1.5">
        <div class="flex items-center gap-0.5 shrink-0">
          <button
            type="button"
            class="px-1.5 py-0.5 text-[11px] rounded-xs border transition-colors cursor-pointer flex items-center gap-1"
            :class="feedTab === 'status' ? 'border-slate-600 bg-[#121926] text-emerald-300 font-semibold' : 'border-transparent text-slate-400 hover:text-slate-200'"
            @click="switchFeedTab('status')"
          >
            <span>战况</span>
            <span v-if="unreadStatus > 0" class="px-1 bg-rose-600 text-white text-[9.5px] rounded-xs font-mono">{{ unreadStatus }}</span>
          </button>
          <button
            type="button"
            class="px-1.5 py-0.5 text-[11px] rounded-xs border transition-colors cursor-pointer flex items-center gap-1"
            :class="feedTab === 'news' ? 'border-slate-600 bg-[#121926] text-amber-200 font-semibold' : 'border-transparent text-slate-400 hover:text-slate-200'"
            @click="switchFeedTab('news')"
          >
            <span>进行</span>
            <span v-if="unreadNews > 0" class="px-1 bg-amber-500 text-black text-[9.5px] rounded-xs font-mono font-bold">{{ unreadNews }}</span>
          </button>
        </div>

        <button
          type="button"
          class="flex-1 min-w-0 text-left truncate px-1.5 py-0.5 rounded-xs hover:bg-slate-800/45 cursor-pointer text-[12px]"
          :class="latestFeedEntry ? logClass(latestFeedEntry.channel) : 'text-slate-600'"
          title="点击展开/收起完整战况与聊天记录"
          @click="toggleHistory($event)"
        >
          <template v-if="latestFeedEntry">
            <span class="text-slate-500 font-mono text-[10px] mr-1">[{{ latestFeedEntry.ts }}]</span>
            <span>{{ latestFeedEntry.text }}</span>
          </template>
          <template v-else>暂无战况消息</template>
        </button>

        <button
          type="button"
          class="px-1.5 py-0.5 rounded-xs border border-slate-800 bg-[#0b1018] hover:border-slate-600 text-slate-400 hover:text-slate-100 text-[10.5px] shrink-0 cursor-pointer flex items-center gap-1"
          :title="historyOpen ? '收起历史记录' : '展开战况与聊天记录'"
          @click="toggleHistory($event)"
        >
          <span>{{ historyOpen ? '▼' : '▲' }}</span>
          <span v-if="!historyOpen && unreadChat > 0" class="px-1 bg-cyan-500 text-black text-[9.5px] rounded-xs font-mono font-bold">
            聊{{ unreadChat }}
          </span>
        </button>
      </div>

      <!-- Divider -->
      <span class="h-4 w-px bg-slate-800 shrink-0"></span>

      <!-- Right: Speech Mute Toggle + Single-Line Chat Input -->
      <div class="w-[34%] min-w-[216px] max-w-[360px] flex items-center gap-1 shrink-0">
        <button
          type="button"
          class="px-1 py-0.5 rounded-xs border text-[10px] shrink-0 cursor-pointer transition-colors"
          :class="speechEnabled ? 'border-slate-700 bg-[#101824] text-emerald-300/90' : 'border-slate-800 bg-[#090d14] text-slate-600'"
          :title="speechEnabled ? '交战台词已开启（仅演出时浮现）' : '交战台词已静音'"
          @click="toggleSpeechMute($event)"
        >{{ speechEnabled ? '词' : '静' }}</button>

        <select
          v-model="chatScope"
          class="bg-[#0a0f18] border border-slate-800 px-1 py-0.5 text-[10.5px] text-slate-300 rounded-xs outline-none focus:border-slate-500 shrink-0"
        >
          <option value="public">公频</option>
          <option value="team" :disabled="!teamId">队内</option>
        </select>

        <input
          ref="chatInputRef"
          v-model="chatInput"
          type="text"
          maxlength="120"
          :placeholder="chatScope === 'team' ? '[Enter] 队内聊天...' : '[Enter] 聊天...'"
          class="flex-1 min-w-0 bg-[#0a0f18] border border-slate-800 px-2 py-0.5 text-[11.5px] text-slate-100 placeholder:text-slate-600 rounded-xs outline-none focus:border-slate-500"
          @focus="onChatInputFocus"
          @keydown.enter.prevent="submit"
          @keydown.escape.prevent="onChatInputEsc"
        />

        <button
          type="button"
          class="px-2 py-0.5 rounded-xs border border-slate-700/80 bg-[#111926] hover:border-slate-500 text-slate-200 text-[11px] shrink-0 cursor-pointer"
          @click="submit"
        >发</button>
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
const chatInputRef = ref<HTMLInputElement | null>(null);

const historyOpen = ref(false);
const feedTab = ref<'status' | 'news'>('status');
const unreadStatus = ref(0);
const unreadNews = ref(0);
const unreadChat = ref(0);
const pinnedFeed = ref(true);
const pinnedChat = ref(true);
const speechEnabled = ref(localStorage.getItem('dts2d_battle_speech_enabled') !== '0');

const chatScope = ref<'public' | 'team'>('public');
const chatInput = ref('');

let lastSeenStatusEntry: LogEntry | undefined = props.statusLogs[props.statusLogs.length - 1];
let lastSeenNewsEntry: LogEntry | undefined = props.newsLogs[props.newsLogs.length - 1];
let lastSeenChatEntry: LogEntry | undefined = props.chatLogs[props.chatLogs.length - 1];

const activeFeedLogs = computed(() => (feedTab.value === 'news' ? props.newsLogs : props.statusLogs));
const latestFeedEntry = computed(() => {
  const list = activeFeedLogs.value;
  return list.length > 0 ? list[list.length - 1] : null;
});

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

function toggleHistory(ev?: Event): void {
  (ev?.currentTarget as HTMLElement | undefined)?.blur();
  historyOpen.value = !historyOpen.value;
  if (historyOpen.value) {
    unreadChat.value = 0;
    lastSeenChatEntry = props.chatLogs[props.chatLogs.length - 1];
    scrollColToBottom('feed');
    scrollColToBottom('chat');
  }
}

function closeHistory(): void {
  historyOpen.value = false;
}

function isHistoryOpen(): boolean {
  return historyOpen.value;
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
  if (historyOpen.value) scrollColToBottom('feed');
}

function toggleSpeechMute(ev: Event): void {
  (ev.currentTarget as HTMLElement | undefined)?.blur();
  if (speechBarRef.value) {
    speechEnabled.value = speechBarRef.value.toggleEnabledByApi();
  } else {
    speechEnabled.value = !speechEnabled.value;
    localStorage.setItem('dts2d_battle_speech_enabled', speechEnabled.value ? '1' : '0');
  }
}

function focusChatInput(): void {
  if (!historyOpen.value && props.chatLogs.length > 0) {
    historyOpen.value = true;
    unreadChat.value = 0;
    lastSeenChatEntry = props.chatLogs[props.chatLogs.length - 1];
    scrollColToBottom('feed');
    scrollColToBottom('chat');
  }
  nextTick(() => {
    chatInputRef.value?.focus();
  });
}

function onChatInputFocus(): void {
  unreadChat.value = 0;
  lastSeenChatEntry = props.chatLogs[props.chatLogs.length - 1];
}

function onChatInputEsc(): void {
  chatInputRef.value?.blur();
  historyOpen.value = false;
}

watch(
  () => props.statusLogs[props.statusLogs.length - 1],
  (latest) => {
    if (!latest) return;
    if (feedTab.value === 'status') {
      unreadStatus.value = 0;
      lastSeenStatusEntry = latest;
      if (historyOpen.value && pinnedFeed.value) scrollColToBottom('feed');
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
      if (historyOpen.value && pinnedFeed.value) scrollColToBottom('feed');
    } else {
      unreadNews.value += countNewEntries(props.newsLogs, lastSeenNewsEntry);
      lastSeenNewsEntry = latest;
    }
  },
);

watch(
  () => props.chatLogs[props.chatLogs.length - 1],
  (latest) => {
    if (!latest) return;
    if (historyOpen.value) {
      unreadChat.value = 0;
      lastSeenChatEntry = latest;
      if (pinnedChat.value) scrollColToBottom('chat');
    } else {
      unreadChat.value += countNewEntries(props.chatLogs, lastSeenChatEntry);
      lastSeenChatEntry = latest;
    }
  },
);

function submit(): void {
  const txt = chatInput.value.trim();
  if (!txt) {
    chatInputRef.value?.blur();
    return;
  }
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

defineExpose({ enqueueSpeech, clearSpeech, focusChatInput, isHistoryOpen, closeHistory });
</script>
