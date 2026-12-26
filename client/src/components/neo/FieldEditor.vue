<template>
  <div ref="editor" class="field-editor" @keydown="key">
    <div class="edit-target" :style="rect(metrics.aim)">
      <span>{{ valid ? '保留瞄准区' : '请避开其他面板、瞄准区和倒计时' }}</span>
    </div>
    <div class="edit-target time" :style="rect(metrics.time)"></div>
    <button v-for="id in panelIds" :key="id" :data-edit="id" class="edit-frame" :style="rect(boxes[id])"
      :aria-pressed="active === id" :class="{ invalid: !valid && active === id }" @focus="active = id"
      @pointerdown="start($event, id)" @pointermove="move" @pointerup="end" @pointercancel="abort" @lostpointercapture="end">
      <span :class="{ above: boxes[id].y > metrics.height / 2 }">{{ panelNames[id] }}</span>
    </button>
    <div class="edit-controls" :style="{ '--scale': Math.min(metrics.scale, 1) }">
      <div><strong>{{ panelNames[active] }}</strong> 拖动或用方向键微调
        <small>Shift 加速 · Tab 切换面板</small>
      </div>
      <button :disabled="!history.length" @click="undo"><FieldIcon name="undo" :size="16" />撤销</button>
      <button @click="reset">恢复默认</button>
      <button @click="finish(false)">取消 <kbd>Esc</kbd></button>
      <button class="field-promote" :disabled="!valid" @click="finish(true)">保存布局</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, shallowRef } from 'vue';
import { panelIds, panelNames, presetLayout, useFieldLayout, relativePositions, type Box, type Positions, type PanelId } from '../../game/fieldLayout';
import FieldIcon from './FieldIcon.vue';

const { metrics, boxes, valid, draft, finish } = useFieldLayout();
const editor = ref<HTMLElement>();
const active = ref<PanelId>('pack');
const history = shallowRef<Positions[]>([]);
let drag: { pointer: number; x: number; y: number; id: PanelId; before: Positions } | undefined;
function rect(b: Box) {
  return { left: b.x + 'px', top: b.y + 'px', width: b.width + 'px', height: b.height + 'px' };
}
function select(id: PanelId) {
  editor.value?.querySelector<HTMLButtonElement>('[data-edit="' + id + '"]')?.focus({ preventScroll: true });
}
function remember(previous: Positions) {
  history.value = [...history.value.slice(-49), previous];
}
function undo() {
  if (drag || !history.value.length) return;
  draft.value = history.value[history.value.length - 1];
  history.value = history.value.slice(0, -1);
}
function reset() {
  remember(draft.value);
  draft.value = presetLayout('standard');
}
function place(id: PanelId, x: number, y: number) {
  const updated = { ...boxes.value, [id]: { ...boxes.value[id], x, y } };
  draft.value = { ...draft.value, [id]: relativePositions(metrics.value, updated)[id] };
}
function start(ev: PointerEvent, id: PanelId) {
  if (ev.button !== 0 || drag) return;
  const el = ev.currentTarget as HTMLButtonElement;
  el.setPointerCapture(ev.pointerId);
  select(id);
  const box = boxes.value[id];
  drag = { id, pointer: ev.pointerId, x: ev.clientX - box.x, y: ev.clientY - box.y, before: draft.value };
}
function move(ev: PointerEvent) {
  if (ev.pointerId !== drag?.pointer) return;
  place(drag.id, ev.clientX - drag.x, ev.clientY - drag.y);
}
function end(ev: PointerEvent) {
  if (ev.pointerId !== drag?.pointer) return;
  if (drag.before !== draft.value) remember(drag.before);
  drag = undefined;
}
function abort(ev: PointerEvent) {
  if (ev.pointerId !== drag?.pointer) return;
  draft.value = drag.before;
  drag = undefined;
}
function key(e: KeyboardEvent) {
  if (drag || e.altKey || e.isComposing) return;
  if ((e.ctrlKey || e.metaKey) && e.code === 'KeyZ') {
    e.preventDefault();
    undo();
    return;
  }
  if (!(e.target as HTMLElement).hasAttribute('data-edit')) return;
  const box = boxes.value[active.value];
  const step = e.shiftKey ? 10 : 1;
  const dx = e.code === 'ArrowRight' ? step : e.code === 'ArrowLeft' ? -step : 0;
  const dy = e.code === 'ArrowDown' ? step : e.code === 'ArrowUp' ? -step : 0;
  if (!dx && !dy) return;
  e.preventDefault();
  if (!e.repeat) remember(draft.value);
  place(active.value, box.x + dx, box.y + dy);
}
onMounted(() => select('pack'));
</script>
