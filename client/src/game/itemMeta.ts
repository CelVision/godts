export interface FlagBadge {
  code: string;
  label: string;
}

const ITEM_KIND_MAP: Record<string, string> = {
  // 复合与常规武器（对照原版 resources_1.php $iteminfo）
  WGK: '枪刃',
  WCF: '符札',
  WCP: '重物',
  WKF: '灵刃',
  WKP: '重剑',
  WFK: '魔刃',
  WDG: '巨炮',
  WDF: '落魂',
  WQ: '？？？？',
  WN: '空手',
  WK: '锐器',
  WP: '钝器',
  WG: '远程兵器',
  WJ: '重型枪械',
  WC: '投掷兵器',
  WD: '爆炸物',
  WF: '灵力兵器',
  WB: '弓',
  // 防具
  DB: '身体装备',
  DH: '头部装备',
  DA: '手臂装备',
  DF: '腿部装备',
  DN: '内衣',
  // 饰品
  Ag: '同志饰物',
  Al: '热恋饰物',
  AA: '数据护盾',
  AB: '毒物中和',
  Ah: '饰物',
  Ac: '饰物',
  A: '饰物',
  // 恢复与补给
  HH: '生命恢复',
  HS: '体力恢复',
  HB: '命体恢复',
  HR: '怒气增加',
  HM: '歌魂增加',
  HT: '歌魂恢复',
  PH: '生命恢复',
  PS: '体力恢复',
  PB: '命体恢复',
  PR: '怒气增加',
  PM: '歌魂增加',
  PT: '歌魂恢复',
  // 药物与强化
  MA: '攻熟提升',
  MD: '全防提升',
  ME: '经验药物',
  MH: '生命药物',
  MS: '技能提升',
  MV: '秘籍',
  M: '强化药物',
  Ca: '异常药剂',
  Ce: '麻痹药剂',
  Ci: '解冻药剂',
  Cp: '解毒药剂',
  Cu: '烫伤药剂',
  Cw: '清醒药剂',
  C: '药剂',
  // 弹药
  GBr: '机枪弹药',
  GBi: '气体弹药',
  GBh: '重型弹药',
  GBe: '能源弹药',
  GB: '手枪弹药',
  GA: '箭矢',
  // 特殊与道具
  EE: '电脑设备',
  EW: '天气控制',
  ER: '探测仪器',
  U: '扫雷设备',
  TN: '陷阱',
  TO: '陷阱',
  T: '陷阱',
  XA: '代码残片·绿',
  XB: '代码残片·紫',
  XC: '代码残片·黄',
  XX: '杀意已决',
  XY: '杀意未决',
  X: '合成专用',
  Y: '特殊',
  Z: '特殊',
  ZB: '称号卡',
  ZA: '代码漏洞',
  BE: '电池',
  BR: '电池',
  B: '电池',
  ygo: '卡包',
  fy: '礼物盒',
  ps: '技能书页',
  p: '礼物',
  N: '无',
  ss: '歌词卡片',
  VV: '技能书籍',
  VS: '技能书',
  V: '技能书籍',
  '🥚': '代码片段',
  '🎆': '余烬',
};

const SORTED_KIND_PREFIXES = Object.keys(ITEM_KIND_MAP).sort((a, b) => b.length - a.length);

const SLOT_DEFAULT_LABELS: Record<string, string> = {
  weapon: '主手武器',
  body: '身体装备',
  head: '头部装备',
  arm: '手臂装备',
  foot: '腿部装备',
  accessory: '饰物',
};

const WEAPON_KEY_LABELS: Record<string, string> = {
  WK: '斩系（锐器）',
  WP: '殴系（钝器）',
  WN: '空手',
  WG: '射系（远程）',
  WJ: '重型射系',
  WC: '投系（投掷）',
  WD: '爆系（爆炸物）',
  WF: '灵系（灵力）',
  WB: '弓系',
  WQ: '？？？？',
};

const WEAPON_SHORT_LABELS: Record<string, string> = {
  WK: '斩',
  WP: '殴',
  WN: '手',
  WG: '射',
  WJ: '重射',
  WC: '投',
  WD: '爆',
  WF: '灵',
  WB: '弓',
  WQ: '？',
  WGK: '枪刃',
  WCF: '符札',
  WCP: '重物',
  WKF: '灵刃',
  WKP: '重剑',
  WFK: '魔刃',
  WDG: '巨炮',
  WDF: '落魂',
};

export function weaponKeyLabel(key?: string): string {
  const k = (key ?? '').trim();
  if (!k) return '空手';
  if (WEAPON_KEY_LABELS[k]) return WEAPON_KEY_LABELS[k];
  for (const prefix of Object.keys(WEAPON_KEY_LABELS).sort((a, b) => b.length - a.length)) {
    if (k.startsWith(prefix)) return WEAPON_KEY_LABELS[prefix];
  }
  return '兵器';
}

export function weaponShortLabel(key?: string): string {
  const k = (key ?? '').trim();
  if (!k) return '手';
  if (WEAPON_SHORT_LABELS[k]) return WEAPON_SHORT_LABELS[k];
  for (const prefix of Object.keys(WEAPON_SHORT_LABELS).sort((a, b) => b.length - a.length)) {
    if (k.startsWith(prefix)) return WEAPON_SHORT_LABELS[prefix];
  }
  return '器';
}

export function ammoKindLabel(kind?: string): string {
  const k = (kind ?? '').trim();
  if (!k) return '弹药';
  return ITEM_KIND_MAP[k] ?? '弹药';
}

export function itemKindLabel(kind?: string, fallbackSlot?: string): string {
  const k = (kind ?? '').trim();
  if (k) {
    if (ITEM_KIND_MAP[k]) {
      return ITEM_KIND_MAP[k];
    }
    for (const prefix of SORTED_KIND_PREFIXES) {
      if (k.startsWith(prefix)) {
        return ITEM_KIND_MAP[prefix];
      }
    }
    return '特殊物品';
  }
  if (fallbackSlot && SLOT_DEFAULT_LABELS[fallbackSlot]) {
    return SLOT_DEFAULT_LABELS[fallbackSlot];
  }
  return '空';
}

const ITEM_FLAG_MAP: Record<string, string> = {
  A: '全系防御',
  a: '属性防御',
  B: '伤害抹消',
  b: '属性抹消',
  C: '防投',
  c: '重击辅助',
  D: '防爆',
  d: '爆炸',
  E: '绝缘',
  e: '电击',
  F: '防符',
  f: '灼焰',
  G: '防弹',
  g: '同志',
  H: 'HP制御',
  h: '伤害制御',
  I: '防冻',
  i: '冻气',
  J: '超量素材',
  j: '多重',
  K: '防斩',
  k: '冰华',
  L: '致残',
  l: '热恋',
  M: '陷阱探测',
  m: '陷阱迎击',
  N: '冲击',
  n: '贯穿',
  o: '一发',
  P: '防殴',
  p: '带毒',
  q: '防毒',
  R: '混沌',
  r: '连击',
  S: '消音',
  s: '调整',
  U: '防火',
  u: '火焰',
  V: '诅咒',
  v: '灵魂绑定',
  W: '隔音',
  w: '音波',
  X: '直死',
  x: '奇迹',
  y: '破格',
  Z: '菁英/可强化',
  z: '天然',
  '-': '精神抽取',
  '*': '灵魂抽取',
  '+': '技能抽取',
  '^': '背包',
};

export function formatItemFlags(flags?: string[]): FlagBadge[] {
  if (!flags || flags.length === 0) return [];
  const out: FlagBadge[] = [];
  for (const code of flags) {
    if (!code) continue;
    out.push({
      code,
      label: ITEM_FLAG_MAP[code] ?? code,
    });
  }
  return out;
}

export function formatDurability(stack?: number, kind?: string): string {
  if (stack === undefined || stack === null) return '-';
  if (kind && (kind.startsWith('WG') || kind.startsWith('WJ'))) {
    if (stack <= 0) return '0(空)';
    return String(stack);
  }
  if (stack < 0) return '∞';
  return String(stack);
}

export type ItemCategoryId =
  | 'weapon'
  | 'armor'
  | 'accessory'
  | 'supply'
  | 'poison'
  | 'electronic'
  | 'ammo'
  | 'special';

export interface ItemCategoryTheme {
  id: ItemCategoryId;
  label: string;
  trackBg: string;
  fillBg: string;
  borderColor: string;
  edgeColor: string;
  accentColor: string;
}

const ITEM_CATEGORY_THEMES: Record<ItemCategoryId, ItemCategoryTheme> = {
  weapon: {
    id: 'weapon',
    label: '武器',
    trackBg: 'rgba(46, 16, 22, 0.36)',
    fillBg: 'linear-gradient(90deg, rgba(225, 29, 72, 0.34) 0%, rgba(251, 113, 133, 0.22) 100%)',
    borderColor: 'rgba(251, 113, 133, 0.34)',
    edgeColor: 'rgba(253, 164, 175, 0.62)',
    accentColor: '#fda4af',
  },
  supply: {
    id: 'supply',
    label: '补给',
    trackBg: 'rgba(12, 38, 28, 0.36)',
    fillBg: 'linear-gradient(90deg, rgba(16, 185, 129, 0.34) 0%, rgba(52, 211, 153, 0.22) 100%)',
    borderColor: 'rgba(52, 211, 153, 0.34)',
    edgeColor: 'rgba(110, 231, 183, 0.62)',
    accentColor: '#6ee7b7',
  },
  poison: {
    id: 'poison',
    label: '毒补给',
    trackBg: 'rgba(42, 16, 52, 0.38)',
    fillBg: 'linear-gradient(90deg, rgba(168, 85, 247, 0.36) 0%, rgba(192, 132, 252, 0.22) 100%)',
    borderColor: 'rgba(192, 132, 252, 0.42)',
    edgeColor: 'rgba(216, 180, 254, 0.68)',
    accentColor: '#d8b4fe',
  },
  electronic: {
    id: 'electronic',
    label: '电子设备',
    trackBg: 'rgba(12, 32, 58, 0.38)',
    fillBg: 'linear-gradient(90deg, rgba(14, 165, 233, 0.36) 0%, rgba(56, 189, 248, 0.22) 100%)',
    borderColor: 'rgba(56, 189, 248, 0.38)',
    edgeColor: 'rgba(125, 211, 252, 0.65)',
    accentColor: '#7dd3fc',
  },
  armor: {
    id: 'armor',
    label: '防具',
    trackBg: 'rgba(22, 26, 52, 0.38)',
    fillBg: 'linear-gradient(90deg, rgba(99, 102, 241, 0.32) 0%, rgba(129, 140, 248, 0.20) 100%)',
    borderColor: 'rgba(129, 140, 248, 0.34)',
    edgeColor: 'rgba(165, 180, 252, 0.60)',
    accentColor: '#a5b4fc',
  },
  accessory: {
    id: 'accessory',
    label: '饰品',
    trackBg: 'rgba(46, 18, 52, 0.36)',
    fillBg: 'linear-gradient(90deg, rgba(217, 70, 239, 0.30) 0%, rgba(232, 121, 249, 0.18) 100%)',
    borderColor: 'rgba(232, 121, 249, 0.34)',
    edgeColor: 'rgba(240, 171, 252, 0.60)',
    accentColor: '#f0abfc',
  },
  ammo: {
    id: 'ammo',
    label: '弹药/陷阱',
    trackBg: 'rgba(50, 26, 12, 0.36)',
    fillBg: 'linear-gradient(90deg, rgba(249, 115, 22, 0.34) 0%, rgba(251, 146, 60, 0.22) 100%)',
    borderColor: 'rgba(251, 146, 60, 0.38)',
    edgeColor: 'rgba(253, 186, 116, 0.64)',
    accentColor: '#fdba74',
  },
  special: {
    id: 'special',
    label: '药剂/特殊',
    trackBg: 'rgba(48, 38, 10, 0.36)',
    fillBg: 'linear-gradient(90deg, rgba(234, 179, 8, 0.32) 0%, rgba(250, 204, 21, 0.20) 100%)',
    borderColor: 'rgba(250, 204, 21, 0.36)',
    edgeColor: 'rgba(253, 224, 71, 0.62)',
    accentColor: '#fde047',
  },
};

export function classifyItemCategory(kind?: string): ItemCategoryId {
  const k = (kind ?? '').trim();
  if (!k) return 'special';
  if (k.startsWith('W')) return 'weapon';
  if (k.startsWith('D')) return 'armor';
  if (k.startsWith('A') || k.startsWith('ss')) return 'accessory';
  if (
    k.startsWith('H') ||
    k.startsWith('PH') ||
    k.startsWith('PS') ||
    k.startsWith('PB') ||
    k.startsWith('PR') ||
    k.startsWith('PM') ||
    k.startsWith('PT')
  ) {
    return 'supply';
  }
  if (k === 'P') {
    return 'poison';
  }
  if (k.startsWith('E') || k === 'U' || k.startsWith('B')) return 'electronic';
  if (k.startsWith('G') || k.startsWith('T')) return 'ammo';
  return 'special';
}

export function itemCategoryTheme(kind?: string): ItemCategoryTheme {
  return ITEM_CATEGORY_THEMES[classifyItemCategory(kind)];
}

export function computeDurabilityRatio(
  stack?: number,
  maxStack?: number,
  kind?: string,
): { pct: number; curLabel: string; maxLabel: string; isInfinite: boolean } {
  const k = (kind ?? '').trim();
  const isGun = k.startsWith('WG') || k.startsWith('WJ');
  if (isGun) {
    const cur = stack !== undefined && stack > 0 ? stack : 0;
    const den = maxStack !== undefined && maxStack > 0 ? maxStack : Math.max(1, cur);
    const pct = Math.max(0, Math.min(100, (cur / den) * 100));
    return {
      pct,
      curLabel: String(cur),
      maxLabel: String(den),
      isInfinite: false,
    };
  }
  if ((stack !== undefined && stack < 0) || (maxStack !== undefined && maxStack < 0)) {
    return { pct: 100, curLabel: '∞', maxLabel: '∞', isInfinite: true };
  }
  const cur = Math.max(0, stack ?? 0);
  const den = maxStack !== undefined && maxStack > 0 ? maxStack : Math.max(1, cur);
  const pct = Math.max(0, Math.min(100, (cur / den) * 100));
  return {
    pct,
    curLabel: String(cur),
    maxLabel: String(den),
    isInfinite: false,
  };
}
