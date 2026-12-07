<template>
  <section
    class="border-t-2 pt-3 mt-3 space-y-2.5"
    :class="isNeoUi ? 'border-teal-400/25' : 'border-[#3b4252]'"
  >
    <div
      class="flex items-center justify-between gap-2 px-3 py-2 border"
      :class="isNeoUi ? 'neo-panel-soft border-teal-400/30 bg-[#08101c]' : 'bg-[#161b26] border-[#3b4252]'"
    >
      <div class="flex items-center gap-2">
        <span v-if="isNeoUi" class="neo-eyebrow text-[9px] text-teal-300/75 hidden sm:inline">MODULE //</span>
        <span class="text-xs font-bold tracking-wider text-[#cceafa]">子面板 · 战场控制模块</span>
        <span
          v-if="unlocked"
          class="px-1.5 py-0.2 text-[10px] font-mono rounded-xs bg-emerald-950/80 border border-emerald-500/60 text-[#98fb98]"
        >
          UNLOCKED
        </span>
        <span
          v-else
          class="px-1.5 py-0.2 text-[10px] font-mono rounded-xs bg-rose-950/80 border border-rose-500/60 text-rose-300"
        >
          LOCKED
        </span>
      </div>
      <div v-if="unlocked" class="text-[11px] font-mono neo-tabular text-slate-300">
        可用信道
        <b :class="apiCur > 0 ? 'text-[#98fb98]' : 'text-rose-400'">{{ apiCur }}/{{ apiMax }}</b>
      </div>
    </div>

    <!-- Locked State -->
    <div
      v-if="!unlocked"
      class="flex items-center gap-3 p-3 border text-xs text-slate-400"
      :class="isNeoUi ? 'neo-panel-soft border-slate-700/70' : 'border-[#3b4252] bg-[#0b0e14]/90'"
    >
      <img
        src="/img/lock.png"
        alt="已锁定"
        class="w-10 h-10 object-contain border border-[#495264] bg-[#07090e] p-1 shrink-0 rounded-xs"
      />
      <div class="space-y-1 min-w-0">
        <div class="text-rose-300 font-bold">[LOCKED · 权限未解锁]</div>
        <div class="leading-relaxed">
          战场控制模块初始锁定，当前仅开放区域传送地图。需先触发特定世界异变突破防火墙重载权限后方可使用（天气覆写 / 数据检索 / 生命探测 / 禁区控制）。
        </div>
      </div>
    </div>

    <!-- Unlocked Console Controls -->
    <div
      v-else
      class="space-y-2.5 p-2.5 border text-xs"
      :class="isNeoUi ? 'neo-hud-frame border-emerald-400/45 bg-[#070d16]/90' : 'bg-[#0c0f15] border-emerald-500/40'"
    >
      <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-slate-400 border-b border-slate-700/50 pb-1.5">
        <span>禁区推进或使用「调制解调器」可恢复 +1 信道</span>
        <span>当前天气：<b class="text-amber-300">{{ snap.weatherName }}</b></span>
      </div>

      <!-- 1. Weather Control & Area Control -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div
          class="p-2 border space-y-1.5"
          :class="isNeoUi ? 'neo-panel-soft' : 'border-[#2c3342] bg-[#10141d]'"
        >
          <div class="font-bold text-[#cceafa]">天气控制 <span class="text-[10px] font-normal text-amber-300">(-1信道)</span></div>
          <div class="flex items-center gap-1.5">
            <select
              v-model.number="selectedWeather"
              class="flex-1 min-w-0 bg-[#090c12] border border-[#495264] rounded-xs px-2 py-1 text-xs text-slate-100 outline-none focus:border-teal-400"
            >
              <option v-for="w in weatherOptions" :key="w.id" :value="w.id">
                {{ w.id }} · {{ w.name }}
              </option>
            </select>
            <button
              type="button"
              class="dts-btn shrink-0 !py-1 !px-2 text-[11px]"
              :disabled="apiCur <= 0"
              @click="$emit('cmd', 'console_weather', { weatherId: selectedWeather })"
            >
              变更天气
            </button>
          </div>
        </div>

        <div
          class="p-2 border space-y-1.5"
          :class="isNeoUi ? 'neo-panel-soft' : 'border-[#2c3342] bg-[#10141d]'"
        >
          <div class="font-bold text-[#cceafa]">禁区与生命控制</div>
          <div class="flex flex-wrap gap-1.5">
            <button
              type="button"
              class="dts-btn !py-1 !px-2 text-[11px]"
              @click="$emit('cmd', 'console_radar')"
            >
              生命探测 (0信道)
            </button>
            <button
              type="button"
              class="dts-btn !py-1 !px-2 text-[11px]"
              @click="$emit('cmd', 'console_area', { action: 'hack' })"
            >
              解除全禁区 (0信道)
            </button>
            <button
              type="button"
              class="dts-btn !py-1 !px-2 text-[11px]"
              :disabled="apiCur <= 0"
              @click="$emit('cmd', 'console_area', { action: 'addarea' })"
            >
              5秒加速下禁 (-1信道)
            </button>
          </div>
        </div>
      </div>

      <!-- 2. Data Search -->
      <div
        class="p-2 border space-y-1.5"
        :class="isNeoUi ? 'neo-panel-soft' : 'border-[#2c3342] bg-[#10141d]'"
      >
        <div class="flex items-center justify-between">
          <span class="font-bold text-[#cceafa]">数据控制 · 精确检索 <span class="text-[10px] font-normal text-amber-300">(命中 -1 信道，未命中不扣)</span></span>
        </div>
        <div class="flex flex-wrap items-center gap-1.5">
          <select
            v-model.number="searchKind"
            class="bg-[#090c12] border border-[#495264] rounded-xs px-2 py-1 text-xs text-slate-100 outline-none focus:border-teal-400"
          >
            <option :value="2">角色 / NPC</option>
            <option :value="0">物品</option>
            <option :value="1">陷阱</option>
          </select>
          <select
            v-if="searchKind === 2"
            v-model.number="searchNpcType"
            class="bg-[#090c12] border border-[#495264] rounded-xs px-2 py-1 text-xs text-slate-100 outline-none focus:border-teal-400"
          >
            <option :value="-1">全部身份</option>
            <option :value="0">玩家</option>
            <option :value="1">红暮 / 首领</option>
            <option :value="4">拟似意识 ■</option>
            <option :value="7">幻影执行官</option>
            <option :value="14">数据碎片三女主</option>
            <option :value="90">各路党派</option>
            <option :value="92">种火</option>
          </select>
          <input
            v-model="searchQuery"
            type="text"
            maxlength="32"
            placeholder="输入完整名称（不支持模糊）"
            class="flex-1 min-w-[150px] bg-[#090c12] border border-[#495264] rounded-xs px-2 py-1 text-xs text-white outline-none focus:border-teal-400"
            @keydown.enter.prevent="submitSearch"
          />
          <button
            type="button"
            class="dts-btn shrink-0 !py-1 !px-2.5 text-[11px]"
            :disabled="apiCur <= 0 || !searchQuery.trim()"
            @click="submitSearch"
          >
            开始检索
          </button>
        </div>
      </div>

      <!-- 3. DON'T PUSH Button + Feedback -->
      <div class="flex flex-wrap items-center justify-between gap-2 pt-0.5">
        <button
          v-if="!snap.self.consoleNoButton"
          type="button"
          class="px-3 py-1.5 rounded-xs border border-rose-500/80 bg-rose-950/75 hover:bg-rose-900/90 text-rose-200 font-bold text-[11px] cursor-pointer tracking-wide"
          @click="$emit('cmd', 'console_dbutton')"
        >
          DON&apos;T PUSH · 危险勿触
        </button>
        <div
          v-else
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xs border border-[#3b4252] bg-[#0a0c11] text-[11px] text-slate-500"
        >
          <img src="/img/lock.png" alt="locked" class="w-4 h-4 object-contain" />
          <span>危险按钮已脱落</span>
        </div>

        <div
          v-if="snap.self.consoleLastResult"
          class="flex-1 min-w-[200px] px-2.5 py-1.5 rounded-xs bg-[#090c12] border border-[#2c3342] text-[11px] text-[#98fb98] leading-snug"
        >
          {{ snap.self.consoleLastResult }}
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { WorldSnapshot } from '../game/types';
import { isNeoUi } from '../game/uiTheme';

const props = defineProps<{
  snap: WorldSnapshot;
}>();

const emit = defineEmits<{
  (e: 'cmd', type: string, payload?: unknown): void;
}>();

const weatherOptions = [
  { id: 0, name: '晴天' },
  { id: 1, name: '大晴' },
  { id: 2, name: '多云' },
  { id: 3, name: '小雨' },
  { id: 4, name: '暴雨' },
  { id: 5, name: '台风' },
  { id: 6, name: '雷雨' },
  { id: 7, name: '下雪' },
  { id: 8, name: '起雾' },
  { id: 9, name: '浓雾' },
  { id: 10, name: '瘴气' },
  { id: 11, name: '龙卷风' },
  { id: 12, name: '暴风雪' },
  { id: 13, name: '冰雹' },
  { id: 14, name: '离子暴' },
  { id: 15, name: '辐射尘' },
  { id: 16, name: '臭氧洞' },
  { id: 17, name: '极光' },
];

const unlocked = computed(() => Boolean(props.snap.self?.consoleUnlocked));
const apiCur = computed(() => props.snap.consoleApi ?? 0);
const apiMax = computed(() => props.snap.consoleApiMax ?? 0);

const selectedWeather = ref(props.snap.weatherId <= 17 ? props.snap.weatherId : 0);
const searchKind = ref<0 | 1 | 2>(2);
const searchNpcType = ref(-1);
const searchQuery = ref('');

watch(
  () => props.snap.weatherId,
  (wid) => {
    if (wid >= 0 && wid <= 17) {
      selectedWeather.value = wid;
    }
  },
);

function submitSearch(): void {
  const q = searchQuery.value.trim();
  if (!q || apiCur.value <= 0) return;
  emit('cmd', 'console_search', {
    kind: searchKind.value,
    query: q,
    npcType: searchKind.value === 2 ? searchNpcType.value : -1,
  });
}
</script>
