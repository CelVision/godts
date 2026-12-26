import { fieldKeys } from './fieldKeys';
import type { BagItemView, ChestView, WorldSnapshot } from './types';

// F resolves doors and devices before containers. Only advertise the actual target.
export function chestTargetId(snap: WorldSnapshot): number | undefined {
  return snap.nearDoorId || snap.nearDeviceId ? undefined : snap.nearChestId;
}

export function chestPrompt(ch: ChestView): string {
  if (ch.dormant) return `${ch.unlockStage ?? 1}禁解锁`;
  if (ch.searchProgress) return `搜索 ${Math.round(ch.searchProgress * 100)}%`;
  return '按[' + fieldKeys.value.F + ']' + (ch.locked ? '解锁' : '打开');
}

export function chestDetails(ch: ChestView): string {
  const name = ch.label || '补给箱';
  if (ch.locked) return name + ' · 需要' + (ch.unlockKey || '钥匙');
  if (ch.searchSec) return name + ' · 搜索 ' + ch.searchSec + ' 秒';
  if (ch.spCost) return name + ' · 消耗 ' + ch.spCost + ' 体力';
  return name;
}

// The server measures contact at the nearest furniture edge and checks sight.
// Presence of items already certifies reach, including snapshots without a distance.
export function nearbyChests(snap: WorldSnapshot | null | undefined, opened: boolean) {
  const rows: Array<{ chest: ChestView; dist?: number }> = [];
  for (const chest of snap?.chests ?? []) {
    if (chest.opened !== opened) continue;
    if (opened) {
      if (chest.dormant || !chest.items?.length) continue;
    } else if (chest.reachDistanceM == null && chest.id !== snap?.nearChestId) {
      // Older servers still identify the reachable F target, without a distance.
      continue;
    }
    rows.push({ chest, dist: chest.reachDistanceM });
  }
  rows.sort((a, b) => (a.dist ?? Infinity) - (b.dist ?? Infinity) || a.chest.id - b.chest.id);
  return rows;
}

export function nearbyChestItems(snap: WorldSnapshot | null | undefined) {
  const items: Array<{ chestId: number; item: BagItemView }> = [];
  for (const { chest } of nearbyChests(snap, true)) {
    for (const item of chest.items ?? []) items.push({ chestId: chest.id, item });
  }
  return items;
}
