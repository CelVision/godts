<template>
  <div
    v-if="active"
    data-ui-panel="true"
    class="rep-trans-root"
    :class="[`mode-${mode}`, { 'is-collapse': phase === 'collapse', 'is-rewind': phase === 'rewind', 'is-shatter': phase === 'shatter' }]"
    @click="finishNow"
  >
    <img class="rep-trans-bg" :src="backdropSrc" alt="" aria-hidden="true" />
    <div class="rep-trans-scrim" aria-hidden="true"></div>
    <div class="rep-trans-fx" aria-hidden="true">
      <div v-if="mode === 'death'" class="fx-scanlines"></div>
      <div v-if="mode === 'death'" class="fx-flatline"></div>
      <div v-if="mode === 'victory'" class="fx-dawn-rays"></div>
      <div v-if="mode === 'dissolve'" class="fx-shards">
        <span v-for="i in 10" :key="i" class="shard" :style="shardStyle(i)"></span>
      </div>
    </div>

    <div class="rep-trans-card">
      <div class="rep-trans-status">{{ statusText }}</div>
      <div v-if="mode === 'death'" class="rep-trans-clock">{{ clockText }}</div>
      <div v-else class="rep-trans-headline">{{ headlineText }}</div>
      <div class="rep-trans-echo">{{ echoText }}</div>
      <div class="rep-trans-hint">点击任意处或按 [Space] / [Esc] 跳过</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { formatElapsedMMSS } from '../../game/reportBuilder';
import type { InvestigationReportView } from '../../game/types';

export type TransitionMode = 'death' | 'victory' | 'dissolve';

const props = defineProps<{
  active: boolean;
  mode: TransitionMode;
  report?: InvestigationReportView | null;
}>();

const emit = defineEmits<{
  (e: 'done'): void;
}>();

const phase = ref<'idle' | 'collapse' | 'rewind' | 'shatter'>('idle');
const statusText = ref('');
const clockText = ref('00:00');
const headlineText = ref('');
const echoText = ref('');
let timers: number[] = [];

const backdropSrc = computed(() => {
  if (props.mode === 'victory') return '/assets/ui/dossier/exit_door_dawn.jpg';
  if (props.mode === 'dissolve') return '/assets/ui/dossier/origin_altar_dissolve.jpg';
  return '/assets/ui/dossier/chrono_rewind_dial.jpg';
});

function clearTimers(): void {
  for (const id of timers) window.clearTimeout(id);
  timers = [];
}

function finishNow(): void {
  if (!props.active) return;
  clearTimers();
  phase.value = 'idle';
  emit('done');
}

function shardStyle(i: number): Record<string, string> {
  const angle = (i - 1) * 36;
  const dist = 140 + (i % 3) * 90;
  return {
    '--angle': `${angle}deg`,
    '--dist': `${dist}px`,
    '--delay': `${(i % 4) * 0.05}s`,
  };
}

function startSequence(): void {
  clearTimers();
  if (typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
    timers.push(window.setTimeout(finishNow, 180));
    return;
  }

  const rep = props.report;
  if (props.mode === 'death') {
    const endSec = rep?.survivalSec ?? 0;
    const cause = rep?.headline || '信号中断';
    const reversed = [...(rep?.timeline ?? [])].reverse().slice(0, 4);
    phase.value = 'collapse';
    statusText.value = '♥ 000 // VITAL LOST';
    clockText.value = formatElapsedMMSS(endSec);
    echoText.value = `死因确认：${cause}`;

    const steps: Array<{ t: number; p: 'collapse' | 'rewind'; st: string; clk: string; ec: string }> = [
      { t: 440, p: 'rewind', st: '◀◀ CHRONO REWIND // 时空装置启动', clk: formatElapsedMMSS(endSec), ec: '正在提取死亡前记忆片段……' },
    ];
    reversed.forEach((ev, idx) => {
      steps.push({
        t: 700 + idx * 190,
        p: 'rewind',
        st: '◀◀ CHRONO REWIND // 记忆回溯中',
        clk: formatElapsedMMSS(ev.elapsedSec),
        ec: ev.text.length > 34 ? `${ev.text.slice(0, 33)}…` : ev.text,
      });
    });
    const endT = 700 + reversed.length * 190;
    steps.push({
      t: endT,
      p: 'rewind',
      st: '■ 记忆锚点锁定 · 正在撰写卷宗',
      clk: '00:00',
      ec: '时间已倒流至调查开始之前',
    });
    steps.forEach((s) => {
      timers.push(window.setTimeout(() => {
        phase.value = s.p;
        statusText.value = s.st;
        clockText.value = s.clk;
        echoText.value = s.ec;
      }, s.t));
    });
    timers.push(window.setTimeout(finishNow, endT + 320));
    return;
  }

  if (props.mode === 'dissolve') {
    phase.value = 'idle';
    statusText.value = 'END #7 // ORIGIN DISSOLUTION';
    headlineText.value = '起源之门 · 纯白解离';
    echoText.value = '正在剥离虚拟回环……';
    timers.push(window.setTimeout(() => {
      phase.value = 'shatter';
      statusText.value = 'TIMELINE RESONANCE // 重构中';
      headlineText.value = '世界线残响重组';
      echoText.value = '正在将解离记忆封缄为调查档案';
    }, 680));
    timers.push(window.setTimeout(finishNow, 1580));
    return;
  }

  // victory
  phase.value = 'idle';
  const m = String(rep?.endingType || '').match(/^end(\d+)/i);
  const code = m ? `END #${m[1]}` : 'VICTORY';
  statusText.value = `${code} // LOCK RELEASED`;
  headlineText.value = rep?.headline || '意识弹出成功';
  echoText.value = '白色出口在前方展开……';
  timers.push(window.setTimeout(() => {
    statusText.value = 'UPLOADING ARCHIVE // 归档中';
    headlineText.value = '正在汇总优胜档案';
    echoText.value = '优胜记录已写入历史档案库';
  }, 520));
  timers.push(window.setTimeout(() => {
    statusText.value = 'ARCHIVE READY // 封缄就绪';
    headlineText.value = '调查终结';
    echoText.value = '请填写本次脱出的胜者宣言';
  }, 1080));
  timers.push(window.setTimeout(finishNow, 1550));
}

function onKey(e: KeyboardEvent): void {
  if (!props.active) return;
  if (e.code === 'Space' || e.code === 'Escape' || e.code === 'Enter') {
    e.preventDefault();
    finishNow();
  }
}

watch(
  () => props.active,
  (isActive) => {
    if (isActive) {
      window.addEventListener('keydown', onKey);
      startSequence();
    } else {
      window.removeEventListener('keydown', onKey);
      clearTimers();
      phase.value = 'idle';
    }
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey);
  clearTimers();
});
</script>

<style scoped>
.rep-trans-root {
  position: fixed;
  inset: 0;
  z-index: 60;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: #090b10;
  cursor: pointer;
}
.rep-trans-bg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0.56;
  transform: scale(1.04);
  transition: transform 1.4s ease, filter 0.6s ease, opacity 0.6s ease;
}
.rep-trans-root.mode-death.is-rewind .rep-trans-bg {
  transform: scale(1.16) rotate(-4deg);
  filter: contrast(1.18) saturate(1.12);
  opacity: 0.72;
}
.rep-trans-root.mode-victory .rep-trans-bg {
  opacity: 0.76;
  filter: brightness(1.08);
  animation: dawnZoom 1.6s ease-out both;
}
.rep-trans-root.mode-dissolve .rep-trans-bg {
  opacity: 0.8;
  filter: brightness(1.15) contrast(1.05);
}
.rep-trans-root.mode-dissolve.is-shatter .rep-trans-bg {
  transform: scale(1.22);
  filter: brightness(1.45) blur(2px);
}
.rep-trans-scrim {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at center, rgba(10, 12, 16, 0.25), rgba(5, 7, 10, 0.82) 78%);
}
.rep-trans-root.mode-victory .rep-trans-scrim {
  background: radial-gradient(circle at center, rgba(254, 243, 199, 0.14), rgba(6, 36, 28, 0.72) 82%);
}
.rep-trans-root.mode-dissolve .rep-trans-scrim {
  background: radial-gradient(circle at center, rgba(240, 249, 255, 0.28), rgba(10, 24, 44, 0.76) 80%);
}
.rep-trans-fx {
  position: absolute;
  inset: 0;
  pointer-events: none;
}
.fx-scanlines {
  position: absolute;
  inset: 0;
  background: repeating-linear-gradient(0deg, rgba(255, 255, 255, 0.04) 0 1px, transparent 1px 4px);
}
.fx-flatline {
  position: absolute;
  left: 0;
  right: 0;
  top: 50%;
  height: 2px;
  background: rgba(248, 113, 113, 0.65);
  box-shadow: 0 0 18px rgba(239, 68, 68, 0.9);
  opacity: 0;
}
.rep-trans-root.mode-death.is-collapse .fx-flatline {
  opacity: 1;
  animation: flatPulse 0.45s ease-out forwards;
}
.fx-dawn-rays {
  position: absolute;
  inset: -20%;
  background: conic-gradient(from 0deg, transparent, rgba(254, 243, 199, 0.18), transparent 14%, rgba(167, 243, 208, 0.14), transparent 32%);
  animation: slowSpin 14s linear infinite;
}
.fx-shards .shard {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 28px;
  height: 10px;
  background: linear-gradient(90deg, rgba(224, 242, 254, 0.85), rgba(244, 63, 94, 0.5));
  opacity: 0;
}
.rep-trans-root.mode-dissolve.is-shatter .fx-shards .shard {
  animation: shardBurst 0.9s cubic-bezier(0.2, 0.8, 0.2, 1) var(--delay) forwards;
}
.rep-trans-card {
  position: relative;
  z-index: 4;
  text-align: center;
  padding: 28px 38px;
  max-width: 560px;
  background: rgba(9, 12, 18, 0.72);
  border: 1px solid rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(4px);
  color: #f8fafc;
}
.rep-trans-status {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  letter-spacing: 0.14em;
  color: #fca5a5;
  font-weight: 700;
}
.mode-victory .rep-trans-status { color: #a7f3d0; }
.mode-dissolve .rep-trans-status { color: #bae6fd; }
.rep-trans-clock {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 56px;
  font-weight: 800;
  letter-spacing: 0.08em;
  margin: 8px 0;
  color: #fff7e6;
  text-shadow: 0 0 24px rgba(248, 113, 113, 0.55);
}
.rep-trans-headline {
  font-size: 32px;
  font-weight: 700;
  letter-spacing: 0.08em;
  margin: 10px 0;
  color: #fef9ee;
  text-shadow: 0 0 22px rgba(253, 230, 138, 0.45);
}
.mode-dissolve .rep-trans-headline {
  text-shadow: 0 0 26px rgba(125, 211, 252, 0.65);
}
.rep-trans-echo {
  font-size: 14px;
  color: #e2e8f0;
  min-height: 22px;
}
.rep-trans-hint {
  margin-top: 16px;
  font-size: 11px;
  color: rgba(226, 232, 240, 0.65);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
@keyframes flatPulse {
  0% { transform: scaleY(3); opacity: 0.2; }
  40% { transform: scaleY(1); opacity: 1; }
  100% { transform: scaleY(0.6); opacity: 0.55; }
}
@keyframes dawnZoom {
  from { transform: scale(1.0); }
  to { transform: scale(1.1); }
}
@keyframes slowSpin {
  to { transform: rotate(360deg); }
}
@keyframes shardBurst {
  0% { opacity: 0; transform: translate(-50%, -50%) rotate(var(--angle)) translateX(10px) scale(0.5); }
  20% { opacity: 0.95; }
  100% { opacity: 0; transform: translate(-50%, -50%) rotate(var(--angle)) translateX(var(--dist)) scale(1.4); }
}
</style>
