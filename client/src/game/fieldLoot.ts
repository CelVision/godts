import { computed, inject, provide, ref, shallowRef, watch, type InjectionKey, type Ref } from 'vue';
import { canMergeItemsPreview, isAutoWeaponMergeKind, torusDist, type DragItemPreview, type DragSource } from './dragDrop';
import { chestTargetId, nearbyChests } from './nearbyChests';
import { itemKindLabel } from './itemMeta';
import { useFieldLayout } from './fieldLayout';
import type { BagItemView, GroundItemView, LootExpectation, LootPayload, WorldSnapshot } from './types';

export function itemSummary(item: DragItemPreview): string {
  const k = item.kind;
  const effect = item.effect;
  if (/^W/.test(k)) return itemKindLabel(k) + ' · 攻击 ' + effect;
  if (/^D/.test(k)) return itemKindLabel(k) + ' · 防御 ' + effect;
  if (/^[HP]H/.test(k)) return '生命 +' + effect;
  if (/^[HP]S/.test(k)) return '体力 +' + effect;
  if (/^[HP][BR]/.test(k)) return '生命与体力 +' + effect;
  if (/^G/.test(k)) return itemKindLabel(k);
  return itemKindLabel(k) + (effect ? ' · 效果 ' + effect : '');
}

export const bagNumbers = [2, 3, 4, 5, 6, 7];
export function lootPage<T, U>(chests: T[], rows: U[], requested: number) {
  const capacity = 12;
  const pages = Math.max(1, Math.ceil((chests.length + rows.length) / capacity));
  const page = Math.max(0, Math.min(requested, pages - 1));
  const start = page * capacity;
  return {
    page, pages,
    chests: chests.slice(start, start + capacity),
    rows: rows.slice(Math.max(0, start - chests.length), Math.max(0, start + capacity - chests.length)),
  };
}
export type LootRow = {
  key: string;
  origin: '地面' | '容器' | '遗体';
  label: string;
  source: DragSource;
  item: BagItemView | GroundItemView;
  money?: number;
};
export function lootRows(s: WorldSnapshot): LootRow[] {
  const rows: LootRow[] = [];
  const distance = (o: { x: number; y: number }) => torusDist(s.self.x, s.self.y, o.x, o.y);
  for (const { chest } of nearbyChests(s, true)) {
    for (const item of chest.items ?? []) rows.push({
      key: 'c' + chest.id + '/' + item.slot, origin: '容器', label: chest.label || '容器', item,
      source: { sourceKind: 'chest', chestId: chest.id, chestItemIdx: item.slot, item },
    });
  }
  const byDistance = (a: GroundItemView, b: GroundItemView) => distance(a) - distance(b) || a.id - b.id;
  for (const item of (s.items ?? []).filter(i => distance(i) <= 2.5).sort(byDistance)) {
    rows.push({ key: 'g' + item.id, origin: '地面', label: '地面', item,
      source: { sourceKind: 'ground', itemId: item.id, item } });
  }
  for (const cp of s.corpses ?? []) {
    if (distance(cp) > 2.5) continue;
    const label = cp.name + '的遗体';
    if (cp.money > 0) {
      const item: BagItemView = { slot: -1, name: '金钱', kind: '', stack: cp.money, effect: 0, isEquipment: false };
      rows.push({ key: 'm' + cp.id, origin: '遗体', label, item, money: cp.money,
        source: { sourceKind: 'corpse', corpseId: cp.id, corpseItemIdx: -1, item } });
    }
    for (const item of cp.items ?? []) rows.push({
      key: 'r' + cp.id + '/' + item.slot, origin: '遗体', label, item,
      source: { sourceKind: 'corpse', corpseId: cp.id, corpseItemIdx: item.slot, item },
    });
  }
  return rows;
}

export function expectation(item: DragItemPreview): LootExpectation {
  const { name, kind, effect, stack, templateId, enhanceLv, flags } = item;
  return { name, kind, effect, stack, templateId, enhanceLv, flags };
}

function sameItem(a?: DragItemPreview, b?: DragItemPreview) {
  return !!a && !!b && a.kind === b.kind && a.name === b.name && a.stack === b.stack &&
    a.effect === b.effect && a.templateId === b.templateId && a.enhanceLv === b.enhanceLv &&
    (a.flags ?? []).join(',') === (b.flags ?? []).join(',');
}

export function pickupPlan(s: WorldSnapshot, row: LootRow, merge: boolean): number {
  if (row.money) return 0;
  if (merge) {
    const weapon = s.self.equipment?.find(e => e.slot === 'weapon');
    if (isAutoWeaponMergeKind(row.item.kind) && canMergeItemsPreview(weapon, row.item, false).canMerge) return 0;
    if (s.inventory?.some(it => canMergeItemsPreview(it, row.item, false).canMerge)) return 0;
  }
  const empty = bagNumbers.find(n => !s.inventory?.some(it => it.slot === n));
  if (empty) return merge ? 0 : empty;
  return -1;
}

export function lootCommand(row: LootRow, targetSlot: number, old?: BagItemView) {
  const src = row.source;
  const data: LootPayload = { targetSlot };
  if (targetSlot >= 2 && targetSlot <= 7) {
    if (old) {
      data.destination = expectation(old);
      if (canMergeItemsPreview(old, row.item, false).canMerge) data.requireMerge = true;
    }
    else data.requireEmpty = true;
  }
  if (src.sourceKind === 'ground') {
    data.itemId = src.itemId;
    return { type: 'pickup_item', data };
  }
  if (!row.money) data.source = expectation(row.item);
  if (src.sourceKind === 'chest') {
    data.chestId = src.chestId;
    data.itemIdx = src.chestItemIdx;
    return { type: 'loot_chest', data };
  }
  data.corpseId = src.corpseId;
  data.itemIdx = src.corpseItemIdx;
  return { type: 'loot_corpse', data };
}

type Pending = { row: LootRow; mix?: boolean; previous?: BagItemView; slot?: number };
function makeLoot(snap: Ref<WorldSnapshot | null>, send: (type: string, data?: unknown) => void,
  enabled: Ref<boolean>, prefs: ReturnType<typeof useFieldLayout>['prefs']) {
  const rows = computed(() => enabled.value && snap.value ? lootRows(snap.value) : []);
  const chests = computed(() => enabled.value ? nearbyChests(snap.value, false) : []);
  const interactFirst = computed(() => {
    const s = snap.value;
    return !!(s && (s.nearDoorId || s.nearDeviceId ||
      chests.value.some(c => !c.chest.dormant && c.chest.id === chestTargetId(s))));
  });
  const key = ref('');
  const pending = shallowRef<Pending>();
  const compact = ref(false);
  const folded = ref(false);
  const selected = computed(() => rows.value.find(r => r.key === key.value) ?? rows.value[0]);
  const index = computed(() => rows.value.indexOf(selected.value));
  const slotAt = (n: number) => snap.value?.inventory?.find(i => i.slot === n);
  const primaryKey = computed(() => pending.value?.row.key);
  watch(() => snap.value?.mapId, () => { key.value = ''; cancel(); });
  watch(() => prefs.value.rows, () => { compact.value = false; });
  watch([rows, primaryKey], () => {
    const p = pending.value;
    if (key.value && !rows.value.some(r => r.key === key.value)) key.value = '';
    if (!p) return;
    const current = rows.value.find(r => r.key === p.row.key);
    if (!snap.value?.self.alive || !sameItem(current?.item, p.row.item) ||
        (p.slot && !sameItem(slotAt(p.slot), p.previous))) cancel();
  }, { flush: 'sync' });

  function cancel() { pending.value = undefined; }
  function choose(row: LootRow) { key.value = row.key; }
  function shift(delta: number) {
    if (!rows.value.length || pending.value) return;
    choose(rows.value[(index.value + delta + rows.value.length) % rows.value.length]);
  }
  function take(row: LootRow, slot?: number, confirmed = false) {
    const s = snap.value;
    if (!s?.self.alive || !sameItem(row.item, rows.value.find(r => r.key === row.key)?.item)) return;
    choose(row);
    const dest = slot ?? pickupPlan(s, row, prefs.value.merge);
    const old = slotAt(dest);
    const safe = canMergeItemsPreview(old, row.item, false).canMerge;
    const mix = !safe && canMergeItemsPreview(old, row.item, true).anyPoison;
    if (dest < 0 || (old && !confirmed && !safe && (prefs.value.ask || mix))) {
      pending.value = { row, previous: old, mix, slot: dest > 0 ? dest : undefined };
      folded.value = false;
      return;
    }
    const cmd = lootCommand(row, dest, old);
    cancel();
    send(cmd.type, cmd.data);
  }
  function replace(n: number) {
    if (pending.value && bagNumbers.includes(n)) take(pending.value.row, n);
  }
  function confirm() {
    const p = pending.value;
    if (p?.slot && sameItem(slotAt(p.slot), p.previous)) take(p.row, p.slot, true);
  }
  function interact(terminal = false) {
    if (pending.value) confirm();
    else if (selected.value && (terminal || !interactFirst.value)) take(selected.value);
    else if (!terminal || interactFirst.value) send('interact');
  }
  function drop(src: DragSource, slot: number) {
    const row = rows.value.find(r => {
      const a = r.source;
      return a.sourceKind === src.sourceKind && a.itemId === src.itemId && a.chestId === src.chestId &&
        a.corpseId === src.corpseId && a.chestItemIdx === src.chestItemIdx && a.corpseItemIdx === src.corpseItemIdx;
    });
    if (row && sameItem(row.item, src.item)) take(row, slot);
  }
  return { rows, chests, selected, pending, index, compact, folded, interactFirst, cancel, choose, shift,
    take, replace, confirm, interact, drop };
}
const lootKey: InjectionKey<ReturnType<typeof makeLoot>> = Symbol('fieldLoot');
export function provideFieldLoot(snap: Ref<WorldSnapshot | null>, send: (type: string, data?: unknown) => void,
  enabled: Ref<boolean>, prefs: ReturnType<typeof useFieldLayout>['prefs']) {
  const loot = makeLoot(snap, send, enabled, prefs);
  provide(lootKey, loot);
  return loot;
}
export function useFieldLoot() { return inject(lootKey)!; }
