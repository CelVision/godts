import type { BagItemView } from './types';

export interface ClientBatchUsePolicy {
  eligible: boolean;
  maxQty: number;
  risky: boolean;
  mode: string;
}

export const MAX_BATCH_USE_QTY = 99;

/**
 * Mirrors server/internal/engine/judge_items.go JudgeBatchUsePolicy.
 * Includes maintenance mods (risky stop-on-fail for whetstones/nails) and stackable
 * instant stat potions / skill books (single aggregated broadcast). Excludes healing items.
 */
export function getClientBatchUsePolicy(item?: Pick<BagItemView, 'behaviorId' | 'stack'> | null): ClientBatchUsePolicy {
  if (!item || !(item.stack > 0)) {
    return { eligible: false, maxQty: 0, risky: false, mode: '' };
  }
  const maxQty = Math.min(MAX_BATCH_USE_QTY, item.stack);
  switch (item.behaviorId) {
    case 'mod_whetstone':
    case 'mod_whetstone_dark':
    case 'mod_whetstone_silence':
      return { eligible: true, maxQty, risky: true, mode: 'whetstone' };
    case 'mod_nail':
      return { eligible: true, maxQty, risky: true, mode: 'nail' };
    case 'mod_needle':
      return { eligible: true, maxQty, risky: false, mode: 'needle' };
    case 'mod_button':
      return { eligible: true, maxQty, risky: false, mode: 'button' };
    case 'stat_att':
    case 'stat_def':
    case 'stat_mhp':
    case 'stat_msp':
    case 'stat_exp':
    case 'stat_all_prof':
    case 'book_prof':
      return { eligible: true, maxQty, risky: false, mode: item.behaviorId };
    default:
      return { eligible: false, maxQty: 1, risky: false, mode: '' };
  }
}
