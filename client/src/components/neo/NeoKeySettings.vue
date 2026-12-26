<template>
  <section class="field-bindings">

    <div class="binding-grid">
      <button v-for="(label, slot) in fieldActions" :key="slot" type="button"
        :aria-pressed="listening === slot" :aria-label="label + '，当前 ' + fieldKeys[slot]"
        @click="listen($event, slot)" @keydown="capture($event, slot)" @blur="cancel">
        <span>{{ label }}</span>
        <kbd>{{ listening === slot ? '按键…' : fieldKeys[slot] }}</kbd>
      </button>
    </div>
    <div aria-live="polite" :class="{ warning }">{{ notice || '点击动作再按字母键。已占用的键会互换，Esc 取消。' }}</div>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { bindFieldKey, canBindLetter, fieldActions, fieldKeys, resetFieldKeys, type FieldKey } from '../../game/fieldKeys';

const listening = ref<FieldKey>();
const notice = ref('');
const warning = ref(false);
function cancel(): void {
  if (!listening.value) return;
  listening.value = undefined;
  notice.value = '';
  warning.value = false;
}
function listen(event: MouseEvent, slot: FieldKey): void {
  if (listening.value === slot) return cancel();
  (event.currentTarget as HTMLButtonElement).focus();
  listening.value = slot;
  warning.value = false;
  notice.value = '请按字母键，WASD、M、L 为固定键。Esc 取消。';
}
function finish(saved: boolean, message: string): void {
  listening.value = undefined;
  warning.value = !saved;
  notice.value = saved ? message : message + '。浏览器未允许保存，仅本次有效。';
}
function restore(): void {
  finish(resetFieldKeys(), '已恢复默认键位');
}
function capture(ev: KeyboardEvent, slot: FieldKey): void {
  if (listening.value !== slot || ev.code === 'Tab') return;
  ev.stopPropagation();
  if (ev.metaKey || ev.altKey || ev.ctrlKey) return;
  ev.preventDefault();
  if (ev.isComposing || ev.repeat) return;
  if (ev.code === 'Escape') return cancel();
  const letter = ev.code.startsWith('Key') ? ev.code.slice(3) : '';
  if (!canBindLetter(letter)) {
    notice.value = '此键不可用。请使用 WASD、M、L 以外的字母键。';
    warning.value = true;
    return;
  }
  const other = (Object.keys(fieldActions) as FieldKey[]).find((s) => s !== slot && fieldKeys.value[s] === letter);
  const message = fieldActions[slot] + ' → ' + letter + (other ? '，' + fieldActions[other] + ' → ' + fieldKeys.value[slot] : '');
  finish(bindFieldKey(slot, letter), message);
}
defineExpose({ restore });
</script>

<style scoped>
.field-bindings { display: grid; gap: 8px; color: #bfceca; font-size: 13px; }
.binding-grid button { display: flex; align-items: center; justify-content: space-between; }
.binding-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 5px 8px; }
.binding-grid button {
  background: #243134; padding: 6px 9px; color: var(--field-paper);
  border: 1px solid #455356; border-radius: 3px;
}
.binding-grid button:hover { border-color: var(--field-gold); }
.binding-grid button[aria-pressed="true"] { border-color: var(--field-signal); background: #214438; }
.binding-grid kbd { color: var(--field-gold); min-width: 25px; }
.warning { color: var(--field-danger); }
</style>
