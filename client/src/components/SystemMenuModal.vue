<template>
  <div
    v-if="open"
    data-ui-panel="true"
    role="dialog" aria-labelledby="system-menu-title" aria-modal="true"
    class="fixed inset-0 z-[60] bg-black/72 flex items-center justify-center p-4"
    @mousedown.stop
  >
    <div
      data-ui-panel="true"
      class="w-full max-w-[500px] max-h-[92vh] overflow-y-auto p-5 space-y-3.5 shadow-2xl dts-panel border-[#6b768f] bg-[#10141d]/98"
    >
      <div
        class="flex items-center justify-between border-b pb-2.5 border-[#3b4252]"
      >
        <div>
          <div id="system-menu-title" class="text-lg font-bold text-[#cceafa]">系统菜单</div>
          <div class="text-xs text-slate-400">{{ roomName }} · {{ playerName }}</div>
        </div>
        <button class="dts-btn text-xs" @click="$emit('close')">[Esc] 返回</button>
      </div>

      <div class="p-2.5 bg-amber-950/55 border border-amber-500/60 text-[13px] text-amber-200 leading-relaxed rounded-xs">
        返回大厅后角色仍留在战场，可能受敌人或禁区伤害；连续超过 20 分钟无输入将被系统处死，期间可随时点击「返回游戏」直接回到战场。
      </div>
      <div class="space-y-2">
        <button class="dts-btn active w-full py-2.5 text-base font-bold" @click="$emit('close')">
          继续游戏 [Esc]
        </button>
        <button class="dts-btn w-full py-2 text-sm font-bold text-cyan-200" @click="$emit('detach-lobby')">
          返回大厅（默认挂机）
        </button>
      </div>

      <!-- UI Style / Preset Switcher (Instant live switch without disconnect) -->
      <div
        class="p-3 space-y-2 bg-[#0b0e15] border border-[#2c3342]"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-bold text-[#cceafa]">界面风格与布局方案</span>
          <span class="text-[11px] text-slate-400">实时切换 · 不断线</span>
        </div>
        <div class="grid grid-cols-2 gap-2 text-xs">
          <button
            type="button"
            class="dts-btn p-2 text-left space-y-0.5"
            :class="{ active: uiTheme === 'neo' }"
            @click="setUiTheme('neo')"
          >
            <div class="font-bold flex items-center justify-between">
              <span>调查卷宗 Neo（默认）</span>
              <span v-if="uiTheme === 'neo'" class="text-[10px] text-[#98fb98]">当前</span>
            </div>
            <div class="text-[11px] text-slate-400 font-normal">悬浮面板 · 全屏整备</div>
          </button>
          <button
            type="button"
            class="dts-btn p-2 text-left space-y-0.5"
            :class="{ active: uiTheme === 'classic' }"
            @click="setUiTheme('classic')"
          >
            <div class="font-bold flex items-center justify-between">
              <span>▤ 经典旧版 UI</span>
              <span v-if="uiTheme === 'classic'" class="text-[10px] text-[#98fb98]">当前</span>
            </div>
            <div class="text-[11px] text-slate-400 font-normal">悬浮面板 · 竖排背包</div>
          </button>
        </div>
      </div>

      <!-- Weather & Atmosphere Rendering Quality -->
      <div
        class="p-3 space-y-2 bg-[#0b0e15] border border-[#2c3342]"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-bold text-[#cceafa]">天气与环境渲染</span>
          <span
            v-if="prefersReducedMotion"
            class="px-1.5 py-0.5 text-[10px] bg-amber-950/70 border border-amber-500/50 text-amber-200"
          >系统减少动态已启用</span>
          <span v-else class="text-[11px] text-slate-400">实时切换 · 不断线</span>
        </div>
        <div class="grid grid-cols-3 gap-2 text-xs">
          <button
            type="button"
            class="dts-btn py-1.5 font-bold"
            :class="{ active: weatherQuality === 'off' }"
            @click="setWeatherQuality('off')"
          >关闭</button>
          <button
            type="button"
            class="dts-btn py-1.5 font-bold"
            :class="{ active: weatherQuality === 'simple' }"
            @click="setWeatherQuality('simple')"
          >简洁</button>
          <button
            type="button"
            class="dts-btn py-1.5 font-bold"
            :class="{ active: weatherQuality === 'full' }"
            @click="setWeatherQuality('full')"
          >完整</button>
        </div>
        <div class="flex items-center justify-between gap-2 text-[11px] pt-1 border-t border-[#1d2330]">
          <span class="text-slate-400 leading-relaxed">
            雾、雨雪主要显示在视野外围。
          </span>
          <button
            type="button"
            class="dts-btn !py-0.5 !px-2 text-[11px] shrink-0"
            :class="{ active: audioState.weatherAmbience }"
            @click="$emit('audio-toggle-weather-amb')"
          >
            雨风环境音: {{ audioState.weatherAmbience ? '开' : '关' }}
          </button>
        </div>
      </div>

      <!-- Audio & Dynamic Event BGM Controls -->
      <div
        class="p-3 space-y-2.5 bg-[#0b0e15] border border-[#2c3342]"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-bold text-[#cceafa]">背景音乐与事件音轨</span>
          <span class="px-1.5 py-0.5 text-[11px] bg-[#142030] border border-cyan-500/40 text-cyan-200 truncate max-w-[230px]">
            {{ audioState.bookReason || '常态探索' }}
          </span>
        </div>

        <div class="px-2.5 py-1.5 bg-[#070a10] border border-[#222938] flex items-center justify-between gap-2 text-xs">
          <div class="min-w-0 flex-1">
            <div class="truncate font-bold" :class="audioState.playing ? 'text-[#98fb98]' : 'text-slate-300'">
              ♪ {{ audioState.currentTrackName || '等待加载曲目' }}
            </div>
            <div class="text-[11px] text-slate-400">
              <span v-if="audioState.autoplayBlocked" class="text-amber-300">点击播放按钮或画面即可解锁浏览器音频</span>
              <span v-else-if="audioState.loadError" class="text-rose-300">音频资源加载受限，可尝试切换曲目</span>
              <span v-else-if="audioState.playing">正在播放 · 队列 {{ audioState.currentTrackIndex + 1 }}/{{ Math.max(1, audioState.playlistLength) }}</span>
              <span v-else>已暂停 · 队列 {{ audioState.currentTrackIndex + 1 }}/{{ Math.max(1, audioState.playlistLength) }}</span>
            </div>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button class="dts-btn !py-1 !px-2 text-xs" title="上一首" @click="$emit('audio-prev')">⏮</button>
            <button
              class="dts-btn !py-1 !px-2.5 text-xs"
              :class="{ active: audioState.playing }"
              @click="$emit('audio-toggle-play')"
            >
              {{ audioState.playing ? '⏸ 暂停' : '▶ 播放' }}
            </button>
            <button class="dts-btn !py-1 !px-2 text-xs" title="下一首" @click="$emit('audio-next')">⏭</button>
          </div>
        </div>

        <div class="flex items-center gap-2 text-xs">
          <button
            class="dts-btn !py-1 !px-2 text-xs shrink-0"
            :class="{ active: audioState.muted }"
            @click="$emit('audio-mute')"
          >
            {{ audioState.muted ? '🔇 静音' : '🔊 音量' }}
          </button>
          <button class="dts-btn !py-1 !px-1.5 text-xs shrink-0" @click="$emit('audio-volume', audioState.volumePct - 5)">-5%</button>
          <input
            type="range"
            min="0"
            max="100"
            step="1"
            :value="audioState.volumePct"
            class="flex-1 accent-[#98fb98] cursor-pointer"
            @input="onVolumeInput"
          />
          <button class="dts-btn !py-1 !px-1.5 text-xs shrink-0" @click="$emit('audio-volume', audioState.volumePct + 5)">+5%</button>
          <span class="font-mono text-amber-200 w-10 text-right shrink-0">
            {{ audioState.muted ? '0%' : `${audioState.volumePct}%` }}
          </span>
        </div>

        <div class="flex items-center justify-between gap-2 text-[11px] pt-1 border-t border-[#1d2330]">
          <span class="text-slate-400">地图、首领战和光玉雨可触发切歌</span>
          <button
            class="dts-btn !py-0.5 !px-2 text-[11px] shrink-0"
            :class="{ active: audioState.autoEvent }"
            @click="$emit('audio-toggle-auto')"
          >
            事件切歌: {{ audioState.autoEvent ? '开' : '关' }}
          </button>
        </div>
      </div>

      <!-- Quick Utility Actions & Keybind Reference -->
      <div class="p-3 bg-[#0b0e15] border border-[#2c3342] space-y-2">
        <div class="text-xs font-bold text-[#cceafa]">快捷功能与键位说明</div>
        <div class="grid grid-cols-2 gap-2 text-xs">
          <button class="dts-btn py-1.5" @click="$emit('open-tactical')">
            打开战术终端 [Tab]
          </button>
          <button class="dts-btn py-1.5" :class="{ active: showRings }" @click="$emit('toggle-rings')">
            探雷范围 {{ (trapDetectRadiusM ?? 1.3).toFixed(1) }}m · {{ showRings ? '开' : '关' }}
          </button>
          <button class="dts-btn py-1.5" @click="$emit('reset-zoom')">
            重置镜头缩放 ({{ zoomPct }}%)
          </button>
          <button class="dts-btn py-1.5" :class="{ active: showControls }" @click="showControls = !showControls">
            {{ showControls ? '收起操作键位' : '查看操作键位' }}
          </button>
        </div>
        <div v-if="showControls" class="pt-2 border-t border-[#232938] text-[13px] text-slate-300 space-y-1 leading-relaxed">
          <div><b class="text-[#98fb98]">WASD / 方向键</b> 移动 · <b class="text-[#98fb98]">左键 / {{ fieldKeys.J }}</b> 攻击与投掷 · <b class="text-[#98fb98]">{{ fieldKeys.R }}</b> 换弹</div>
          <div><b class="text-[#98fb98]">Shift / Space</b> 位移（疾跑、潜行需按住） · <b class="text-[#98fb98]">{{ fieldKeys.E }}</b> 主动技 · <b class="text-[#98fb98]">{{ fieldKeys.Z }} / {{ fieldKeys.X }} / {{ fieldKeys.C }}</b> 社团技能</div>
          <div><b class="text-[#98fb98]">Ctrl</b> 切换姿态 · <b class="text-[#98fb98]">{{ fieldKeys.F }}</b> 交互、拾取 · <b class="text-[#98fb98]">{{ fieldKeys.Q }}</b> 切换主副武器 · <b class="text-[#98fb98]">右键</b> 起爆地雷</div>
          <div><b class="text-[#98fb98]">2～7</b> 使用背包物品 · <b class="text-[#98fb98]">滚轮</b> 切换复合武器模组 · <b class="text-[#98fb98]">L</b> 锁定或释放光标</div>
          <div><b class="text-[#98fb98]">− / + / 0</b> 缩小、放大、复位 · <b class="text-[#98fb98]">Esc</b> 收起面板、取消读条或打开系统菜单</div>
          <div><b class="text-[#98fb98]">Tab / M</b> 开关战术终端。拖动物品换位或合并，拖到地面丢弃。</div>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import type { AudioStateView } from '../game/audio';
import { fieldKeys } from '../game/fieldKeys';
import { setUiTheme, uiTheme } from '../game/uiTheme';
import { prefersReducedMotion, setWeatherQuality, weatherQuality } from '../game/weatherSettings';

const props = defineProps<{
  open: boolean;
  roomName: string;
  playerName: string;
  showRings: boolean;
  trapDetectRadiusM?: number;
  zoomPct: number;
  audioState: AudioStateView;
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'detach-lobby'): void;
  (e: 'open-tactical'): void;
  (e: 'toggle-rings'): void;
  (e: 'reset-zoom'): void;
  (e: 'audio-toggle-play'): void;
  (e: 'audio-prev'): void;
  (e: 'audio-next'): void;
  (e: 'audio-volume', pct: number): void;
  (e: 'audio-mute'): void;
  (e: 'audio-toggle-auto'): void;
  (e: 'audio-toggle-weather-amb'): void;
}>();

const showControls = ref(false);

function onVolumeInput(ev: Event): void {
  const el = ev.target as HTMLInputElement | null;
  if (!el) return;
  emit('audio-volume', Number(el.value));
}

watch(
  () => props.open,
  (val) => {
    if (!val) {
      showControls.value = false;
    }
  },
);
</script>
