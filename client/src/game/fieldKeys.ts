import { computed, shallowRef } from 'vue';
import type { LogEntry } from './types';
import { isNeoUi } from './uiTheme';

export const fieldActions = {
  F: '交互拾取', J: '攻击投掷', Q: '切换武器', R: '换弹',
  E: '战术技', Z: '社团技 1', X: '社团技 2', C: '社团技 3',
} as const;
export type FieldKey = keyof typeof fieldActions;
type Layout = Readonly<Record<FieldKey, string>>;

const STORAGE_KEY = 'dts2d_neo_keys';
const slots = Object.keys(fieldActions) as FieldKey[];
const defaults: Layout = { F: 'F', J: 'J', Q: 'Q', R: 'R', E: 'E', Z: 'Z', X: 'X', C: 'C' };

// WASD, map and pointer lock always keep their dedicated keys.
export function canBindLetter(letter: string): boolean {
  return /^[A-Z]$/.test(letter) && !'WASDML'.includes(letter);
}

export function parseLayout(raw: string | null): Layout {
  if (!raw) return defaults;
  try {
    const saved = JSON.parse(raw);
    const values = slots.map((k) => saved[k]);
    if (values.every((v) => typeof v === 'string' && canBindLetter(v)) && new Set(values).size === slots.length) {
      return Object.fromEntries(slots.map((k) => [k, saved[k]])) as Layout;
    }
  } catch { /* Fall back to the complete default layout on damaged preferences. */ }
  return defaults;
}

function loadLayout(): Layout {
  try {
    return parseLayout(window.localStorage.getItem(STORAGE_KEY));
  } catch {
    return defaults;
  }
}

const preference = shallowRef(loadLayout());
export const fieldKeys = computed(() => isNeoUi.value ? preference.value : defaults);
const inverse = computed(() => {
  const codes = new Map<string, string>();
  for (const key of slots) codes.set('Key' + fieldKeys.value[key], 'Key' + key);
  return codes;
});

export function fieldKeyLabel(slot: string): string {
  return Object.hasOwn(fieldActions, slot) ? fieldKeys.value[slot as FieldKey] : slot;
}

// An already running match can still send the previous keyboard hints after a
// client update. Only adjust known game instructions, never player messages.
export function normalizeFieldHint(entry: LogEntry): LogEntry {
  let text = entry.text;
  if (entry.channel === 'system') {
    text = text.replace(/ 当前(?:暂未挂载|无)社团，可在 \[M\] 技能页下拉(?:选择|挂载)社团。$/, ' 可在「技能」页选择社团。')
      .replace(/^尚未加入社团，请按 \[M\] 打开「技能」页下拉选择社团！$/, '尚未加入社团，请打开「技能」页选择社团。');
  } else if (entry.channel === 'loot') {
    text = text.replace(/，可在 \[M\] 技能页下拉选择并挂载契合社团。$/, '，可在「技能」页选择契合当前武器的社团。')
      .replace('」尚未开启，请先按 [F] ', '」尚未开启，请先按交互键');
  } else if (entry.channel === 'combat' && text.startsWith('已耗能预备「')) {
    text = text.replace('下次部署或按 E 引爆', '下次部署或右键引爆');
  }
  return text === entry.text ? entry : { ...entry, text };
}

// Translate physical codes only at the input boundary. Protocol and club slot IDs remain unchanged.
export function actionCode(code: string): string {
  if (!code.startsWith('Key') || !canBindLetter(code.slice(3))) return code;
  return inverse.value.get(code) ?? '';
}

function saveLayout(value: Layout): boolean {
  preference.value = value;
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(value));
    return true;
  } catch {
    return false;
  }
}

export function bindFieldKey(slot: FieldKey, letter: string): boolean {
  if (!canBindLetter(letter)) return false;
  const next = { ...preference.value };
  const other = slots.find((key) => next[key] === letter);
  if (other) next[other] = next[slot];
  next[slot] = letter;
  return saveLayout(next);
}

export function resetFieldKeys(): boolean {
  return saveLayout(defaults);
}
