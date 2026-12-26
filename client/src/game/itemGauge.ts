import { computeDurabilityRatio, itemCategoryTheme } from './itemMeta';
import type { ActorView, EquipSlotView } from './types';

type GaugeItem = { kind: string; stack: number; maxStack?: number };

export function itemGauge({ kind, stack, maxStack }: GaugeItem) {
  const ratio = computeDurabilityRatio(stack, maxStack, kind);
  const theme = itemCategoryTheme(kind);
  const metric = /^W[GJ]/.test(kind) ? '弹药' : /^(W|D|A|ss)/.test(kind) ? '耐久' : '数量';
  const { pct, curLabel, maxLabel, isInfinite } = ratio;
  const hasMax = !isInfinite && maxStack !== undefined && maxStack > 0;
  const amount = hasMax ? curLabel + '/' + maxLabel : curLabel;
  return {
    ...ratio, metric, amount, category: theme.id,
    label: metric + ' ' + amount,
    compact: metric === '数量' && !isInfinite ? '×' + curLabel : metric === '弹药' ? amount : curLabel,
    style: {
      '--item-track': theme.trackBg,
      '--item-fill': theme.fillBg,
      '--item-border': theme.borderColor,
      '--item-accent': theme.accentColor,
      '--item-edge': pct > 0 && pct < 100 ? theme.edgeColor : 'transparent',
      '--item-remaining': pct + '%',
    },
  };
}

// A held gun's loaded rounds can change independently of the template count.
export function primaryGauge(s: ActorView) {
  const gun = /^W[GJ]/.test(s.weaponKey);
  return itemGauge({
    kind: s.weaponKey,
    stack: gun ? s.magAmmo : s.weaponStack ?? -1,
    maxStack: gun && s.magMax > 0 ? s.magMax : s.weaponMaxStack,
  });
}

export function equippedGauge(s: ActorView, eq: EquipSlotView) {
  if (!eq.name || eq.kind === 'WN') return;
  return eq.slot === 'weapon' ? primaryGauge(s) : itemGauge(eq);
}
