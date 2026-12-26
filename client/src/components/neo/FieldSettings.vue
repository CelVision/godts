<template>
  <dialog ref="dialog" class="field-settings" :class="{ arranging: editing }" aria-label="系统设置" data-ui-panel="true"
    @cancel.prevent="back" @click.self="!editing && back()">
    <FieldEditor v-if="editing" />
    <div v-else class="settings-panel">
      <header class="settings-head">
        <FieldIcon name="mark" :size="40" /><h1 autofocus tabindex="-1">系统设置</h1>
        <span class="settings-health" :class="{ critical: s.hp <= s.maxHp / 4 }">
          <FieldIcon name="hp" /><strong>{{ s.hp }}</strong> / {{ s.maxHp }}
        </span>
        <FieldClock :snap="snap" brief />
        <button aria-label="关闭设置" @click="emit('close')"><FieldIcon name="cross" :size="22" /></button>
      </header>
      <aside>
        <nav aria-label="设置分类">
          <button v-for="(item, id) in pages" :key="id" :aria-pressed="page === id"
            @click="page = id">
            <FieldIcon :name="item.icon" :size="21" />{{ item.label }}
            <FieldIcon v-if="page === id" name="arrow" :size="16" />
          </button>
        </nav>
        <div class="settings-user">
          <img :src="'/img/' + s.avatar" alt="" />
          <div class="truncate"><strong>{{ s.name }}</strong><small>{{ snap.mapName }} {{ grid }}</small></div>
        </div>
      </aside>
      <section :key="page" class="settings-body" :aria-label="pages[page].label">
        <header>
          <div><h2>{{ pages[page].label }}</h2><small>{{ pages[page].note }}</small></div>
          <button v-if="page !== 'leave'" class="settings-reset" @click="restore">
            <FieldIcon name="undo" :size="16" /> 恢复默认
          </button>
        </header>
        <template v-if="page === 'layout'">
          <div class="settings-layout">
            <div class="settings-example">
              <canvas ref="mini" aria-label="战场布局预览"></canvas>
              <div v-for="id in panelIds" :key="id" :data-mini="id" :style="miniStyle(boxes[id])">
                <template v-if="id === 'pack'">
                  <span v-for="n in bagNumbers" :key="n"><img v-if="icons[n]" :src="icons[n]" alt="" /></span>
                </template>
                <template v-if="id === 'life'"><img :src="'/img/' + s.avatar" alt="" /><i></i></template>
                <template v-if="id === 'actions'">
                  <FieldIcon v-for="icon in actionIcons" :key="icon" :name="icon" />
                </template>
                <FieldIcon v-if="id === 'arms'" name="sword" />
              </div>
              <FieldClock :snap="snap" brief />
            </div>
            <div class="settings-copy">
              <small>当前布局</small>
              <h2>{{ fallback ? '标准（临时）' : prefs.preset === 'custom' ? '自定义' : presetNames[prefs.preset] }}</h2>
              <p>{{ fallback ? '当前窗口放不下已保存的布局。放大窗口后自动恢复。' : '在战场上拖动背包、血条、小地图、技能栏和武器栏。' }}</p>
              <button ref="editButton" class="field-promote" @click="edit"><FieldIcon name="move" />编辑布局</button>
            </div>
          </div>
          <div class="settings-line">快速布局
            <div class="settings-choice">
              <button v-for="(label, id) in presetNames" :key="id" :aria-pressed="prefs.preset === id" @click="preset(id)">{{ label }}</button>
            </div>
          </div>
          <div class="settings-line">天气效果
            <div class="settings-choice">
              <button v-for="(label, id) in weather" :key="id" :aria-pressed="weatherQuality === id" @click="setWeatherQuality(id)">{{ label }}</button>
            </div>
          </div>
          <button class="settings-line" role="switch" :aria-checked="rings" @click="emit('toggle-rings')">
            <span>显示探雷范围<small>在角色脚下标记探测边界{{ s.trapDetectRadiusM ? ' · ' + s.trapDetectRadiusM.toFixed(1) + ' 米' : '' }}</small></span><i></i>
          </button>
          <div class="settings-line">镜头缩放 {{ zoom }}% <button class="field-control" @click="emit('reset-zoom')">重置镜头 <kbd>0</kbd></button></div>
          <div class="settings-line">界面风格
            <button class="field-control" @click="setUiTheme('classic')">切换经典界面</button>
          </div>
        </template>
        <template v-else-if="page === 'loot'">
          <div class="settings-loot">
            <img src="/assets/items/item_bread.png" alt="" /><div>面包 <small>生命 +120 · 容器</small></div>
            <FieldIcon name="arrow" :size="21" />
            <img src="/assets/items/item_bread.png" alt="" />
            <div>{{ prefs.merge ? '合并至原格' : '优先放入空格' }}
              <small>{{ prefs.merge ? '15 + 15 → 30' : '15 / 15' }}</small></div>
          </div>
          <div class="settings-line"><span>附近物资<small>列表最多显示的行数</small></span>
            <div class="settings-choice">
              <button v-for="n in rowCounts" :key="n" :aria-pressed="prefs.rows === n" @click="save({ rows: n })">{{ n }} 行</button>
            </div>
          </div>
          <button v-for="(item, id) in lootOptions" :key="id" role="switch" class="settings-line" :aria-checked="prefs[id]"
            @click="save({ [id]: !prefs[id] })">
            <span>{{ item.label }}<small>{{ item.note }}</small></span><i></i>
          </button>
        </template>
        <FieldMixer v-else-if="page === 'sound'" ref="mixer" :audio="audio" />
        <template v-else-if="page === 'keys'">
          <NeoKeySettings ref="bindings" />
          <div class="settings-reference">
            <span v-for="(key, label) in fixed" :key="label">{{ label }} <kbd>{{ key }}</kbd></span>
          </div>
        </template>
        <template v-else>
          <div class="settings-exit">
            <FieldIcon name="timer" :size="27" />
            <div><h3>返回大厅（默认挂机）</h3><p>返回大厅后角色仍留在战场，可能受敌人或禁区伤害；连续超过 20 分钟无输入将被系统处死，期间可随时点击「返回游戏」直接回到战场。</p>
              <button class="field-control" @click="emit('detach-lobby')">返回大厅</button>
            </div>
          </div>
        </template>
      </section>
      <footer>
        <span>{{ connected ? '对局进行中' : '正在重连' }}</span>
        <span role="status"><FieldIcon :name="saved ? 'check' : 'alarm'" :size="16" />{{ saved ? '设置保存在本机' : '浏览器未允许保存' }}</span>
        <button class="field-promote" @click="emit('close')">返回战场 <kbd>Esc</kbd></button>
      </footer>
    </div>
  </dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useFieldLayout, presetNames, panelIds, type Box } from '../../game/fieldLayout';
import { bagNumbers } from '../../game/fieldLoot';
import { itemIconUrl } from '../../game/assets';
import { setUiTheme } from '../../game/uiTheme';
import { prefersReducedMotion, weatherQuality, setWeatherQuality } from '../../game/weatherSettings';
import type { GameAudioManager } from '../../game/audio';
import type { WorldSnapshot } from '../../game/types';
import FieldIcon from './FieldIcon.vue';
import FieldClock from './FieldClock.vue';
import FieldEditor from './FieldEditor.vue';
import FieldMixer from './FieldMixer.vue';
import NeoKeySettings from './NeoKeySettings.vue';

const props = defineProps<{ snap: WorldSnapshot; audio: GameAudioManager; connected: boolean; zoom: number; rings: boolean }>();
const emit = defineEmits<{
  (e: 'close' | 'detach-lobby' | 'toggle-rings' | 'reset-zoom'): void;
  (e: 'preview', canvas: HTMLCanvasElement | undefined): void;
}>();
const pages = {
  layout: { label: '界面布局', icon: 'frame', note: '选择预设或直接在战场上调整面板。' },
  loot: { label: '拾取与背包', icon: 'bag', note: '选择拾取、合并和替换物品的方式。' },
  sound: { label: '声音', icon: 'sound', note: '拖动滑块即时调节，点击扬声器试听。' },
  keys: { label: '按键绑定', icon: 'keys', note: '八个战斗动作可改键，下方列出固定键位。' },
  leave: { label: '返回大厅', icon: 'exit', note: '返回大厅后角色默认留场挂机。' },
} as const;
const weather = { off: '关闭', simple: '简洁', full: '完整' };
const rowCounts = [1, 2, 3, 4] as const;
const actionIcons = ['move', 'shield', 'sword', 'star', 'aim'] as const;
const lootOptions = {
  merge: { label: '自动合并同类物品', note: '拾取时优先合并兼容的补给、弹药和投掷物' },
  ask: { label: '替换前确认', note: '换下的物品放回容器，从地面或遗体拾取时落在脚边' },
  names: { label: '快捷格显示物品名', note: '在战场背包的图标下方显示名称' },
};
const fixed = { 移动: 'W A S D / 方向键', 位移: 'Shift / 空格', 切换姿态: 'Ctrl', 锁定光标: 'L',
  打开地图: 'M', 使用背包: '2 – 7', 整备: 'Tab', 系统菜单: 'Esc', 聊天: 'Enter', 镜头缩放: '− / + / 0',
  攻击与投掷: '鼠标左键', 起爆地雷: '鼠标右键', 选择附近物资: '列表滚轮', 切换武器模组: '战场滚轮' };
const { prefs, preset, save, saved, edit, editing, finish, boxes, metrics, fallback } = useFieldLayout();
const page = ref<keyof typeof pages>('layout');
const dialog = ref<HTMLDialogElement>();
const bindings = ref<InstanceType<typeof NeoKeySettings>>();
const mixer = ref<InstanceType<typeof FieldMixer>>();
const mini = ref<HTMLCanvasElement>();
const editButton = ref<HTMLButtonElement>();
const s = computed(() => props.snap.self);
const grid = computed(() => props.snap.maps?.find(m => m.id === props.snap.mapId)?.gridCoord);
const icons = computed(() => Object.fromEntries((props.snap.inventory ?? []).map(i => [i.slot, itemIconUrl(i)])));

function miniStyle(b: Box) {
  const m = metrics.value;
  const w = m.width + 2 * m.margin;
  const h = m.height + m.margin + Math.ceil(m.scale * 39);
  return { left: b.x / w * 100 + '%', top: b.y / h * 100 + '%', width: b.width / w * 100 + '%', height: b.height / h * 100 + '%' };
}
function restore() {
  if (page.value === 'layout') {
    preset('standard');
    setWeatherQuality(prefersReducedMotion.value ? 'simple' : 'full');
    if (props.rings) emit('toggle-rings');
    emit('reset-zoom');
  } else if (page.value === 'loot') save({ merge: true, ask: true, names: false, rows: 3 });
  else if (page.value === 'keys') bindings.value?.restore();
  else mixer.value?.restore();
}
function back() {
  if (editing.value) finish(false);
  else emit('close');
}
watch([mini, metrics], () => emit('preview', mini.value), { flush: 'post' });
watch(editing, active => { if (!active) editButton.value?.focus(); }, { flush: 'post' });
defineExpose({ back });
onMounted(() => dialog.value?.showModal());
onBeforeUnmount(() => {
  emit('preview', undefined);
  if (editing.value) finish(false);
  dialog.value?.close();
});
</script>
