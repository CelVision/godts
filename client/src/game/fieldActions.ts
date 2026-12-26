import type { ActorView, ClubInfoSummary, ClubTreeSkill } from './types';

export interface ActionHotbarSlot {
  key: 'Z' | 'X' | 'C';
  skill: ClubTreeSkill | null;
  needsBranchChoice?: boolean;
}

export interface ActionReadout {
  label: string;
  state: 'ready' | 'waiting' | 'locked' | 'active' | 'choice';
  sweep?: number;
}

function cooldown(left: number, max?: number): ActionReadout {
  return {
    label: `${Math.max(0.1, left).toFixed(1)}s`,
    state: 'waiting',
    sweep: max && max > 0 ? Math.min(1, left / max) : 1,
  };
}

// Advisory UI only. Actual skill availability and resource consumption stay server-side.
export function clubActionReadout(
  self: ActorView,
  action: ClubInfoSummary['mobility'] | NonNullable<ClubInfoSummary['active']>,
  mobility = false,
): ActionReadout {
  const remaining = mobility ? self.mobilityCd : self.activeCd;
  if (mobility && self.charging) return { label: '再按刹停', state: 'active' };
  if (!self.weaponMatched) return { label: '非本系', state: 'locked' };
  if (remaining > 0) return cooldown(remaining, action.cooldownSec);
  const sustained = 'holdToSustain' in action && action.holdToSustain;
  if (sustained && (self.sprinting || self.stealth)) return { label: '持续中', state: 'active' };
  if (self.sp < (action.staminaCost ?? 0)) return { label: '体力不足', state: 'locked' };
  if (sustained) return { label: '按住', state: 'ready' };
  return { label: '就绪', state: 'ready' };
}

export function treeActionReadout(self: ActorView, item: ActionHotbarSlot, tree?: ClubTreeSkill[]): ActionReadout {
  const skill = item.skill;
  if (!skill) return { label: '空位', state: 'locked' };
  if (item.needsBranchChoice) return { label: '选路线', state: 'choice' };
  if ((skill.unlockLevel ?? 0) > self.level) return { label: `Lv.${skill.unlockLevel}`, state: 'locked' };
  if (self.armedSkillId === skill.id) return { label: '已预备', state: 'active' };
  const remaining = self.skillCds?.[skill.id] ?? 0;
  if (remaining > 0) return cooldown(remaining, skill.cooldownSec);
  if (skill.id === 'c9_charge') {
    return (self.rage ?? 0) >= 255 ? { label: '怒气已满', state: 'locked' } : { label: '就绪', state: 'ready' };
  }
  if (!self.weaponMatched) return { label: '非本系', state: 'locked' };
  if (skill.maxUses) {
    const uses = skill.maxUses - (self.skillUses?.[skill.id] ?? 0);
    if (uses <= 0) return { label: '已耗尽', state: 'locked' };
    if (!skill.rageCost) return { label: `剩 ${uses} 次`, state: 'ready' };
  }
  if (skill.rageCost) {
    // Switching an armed battle skill returns the previous cost before checking the new one.
    const refund = self.armedSkillId && skill.kind === 'battle'
      ? tree?.find((s) => s.id === self.armedSkillId)?.rageCost ?? 0 : 0;
    const missing = skill.rageCost - (self.rage ?? 0) - refund;
    if (missing > 0) return { label: `差 ${missing} 怒`, state: 'locked' };
    return { label: `${skill.rageCost} 怒`, state: 'ready' };
  }
  return { label: '就绪', state: 'ready' };
}
