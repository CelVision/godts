import { endingModeLabel } from './archiveMeta';
import { formatDurability, formatItemFlags, itemKindLabel } from './itemMeta';
import type {
  ArchivedItemSnapshot,
  BagItemView,
  EquipSlotView,
  InvestigationReportView,
  MatchArchiveSummary,
  MatchNewsEntry,
  NpcTierKillsView,
  ReportTimelineEntry,
  WinnerActorSnapshot,
} from './types';

export const REPORT_EQUIP_SLOTS: ReadonlyArray<{ slot: string; code: string; fallbackLabel: string }> = [
  { slot: 'weapon', code: '主', fallbackLabel: '武器' },
  { slot: 'offhand', code: '副', fallbackLabel: '副手' },
  { slot: 'body', code: '体', fallbackLabel: '防具' },
  { slot: 'head', code: '头', fallbackLabel: '头饰' },
  { slot: 'arm', code: '腕', fallbackLabel: '护腕' },
  { slot: 'foot', code: '足', fallbackLabel: '鞋靴' },
  { slot: 'accessory', code: '饰', fallbackLabel: '饰品' },
];

export const REPORT_BAG_COUNT = 6;

export interface ReportLoadoutRow {
  key: string;
  slotCode: string;
  kindLabel: string;
  name: string;
  effectText: string;
  stackText: string;
  flags: Array<{ label: string; warn?: boolean }>;
  empty: boolean;
  dividerBefore: boolean;
}

export function formatElapsedMMSS(sec?: number): string {
  const s = Math.max(0, Math.floor(sec ?? 0));
  const m = Math.floor(s / 60);
  const r = s % 60;
  return `${String(m).padStart(2, '0')}:${String(r).padStart(2, '0')}`;
}

export function roomModeShortLabel(mode?: string): string {
  if (mode === 'standard') return '标准大房';
  if (mode === 'demo') return '演练模式';
  return '快速模式';
}

function formatFlagChips(flags?: string[]): Array<{ label: string; warn?: boolean }> {
  if (!flags?.length) return [];
  return formatItemFlags(flags).map((f) => ({
    label: f.label,
    warn: f.code === 'h' || f.code === 'd' || f.code === 'v' || f.code === 'c',
  }));
}

export function buildReportLoadoutRows(report: InvestigationReportView): ReportLoadoutRow[] {
  const equipBySlot = new Map<string, EquipSlotView>();
  for (const eq of report.equipment ?? []) {
    if (eq && eq.slot) equipBySlot.set(eq.slot, eq);
  }
  const rows: ReportLoadoutRow[] = REPORT_EQUIP_SLOTS.map((meta) => {
    const it = equipBySlot.get(meta.slot);
    if (!it || !it.name) {
      return {
        key: `eq-${meta.slot}`,
        slotCode: meta.code,
        kindLabel: meta.fallbackLabel,
        name: '—',
        effectText: '—',
        stackText: '—',
        flags: [],
        empty: true,
        dividerBefore: false,
      };
    }
    return {
      key: `eq-${meta.slot}`,
      slotCode: meta.code,
      kindLabel: itemKindLabel(it.kind, meta.slot),
      name: it.name,
      effectText: it.effect ? String(it.effect) : '0',
      stackText: formatDurability(it.stack, it.kind),
      flags: formatFlagChips(it.flags),
      empty: false,
      dividerBefore: false,
    };
  });

  const bagBySlot = new Map<number, BagItemView>();
  for (const b of report.bag ?? []) {
    if (b && b.name) bagBySlot.set(b.slot, b);
  }
  for (let i = 0; i < REPORT_BAG_COUNT; i++) {
    const hotbar = i + 2;
    const it = bagBySlot.get(hotbar);
    rows.push({
      key: `bag-${hotbar}`,
      slotCode: `包${i + 1}`,
      kindLabel: it ? itemKindLabel(it.kind) : '空位',
      name: it ? it.name : '—',
      effectText: it ? (it.effect ? String(it.effect) : '0') : '—',
      stackText: it ? formatDurability(it.stack, it.kind) : '—',
      flags: it ? formatFlagChips(it.flags) : [],
      empty: !it,
      dividerBefore: i === 0,
    });
  }
  return rows;
}

function archivedToEquipSlot(it: ArchivedItemSnapshot): EquipSlotView {
  return {
    slot: it.slot,
    name: it.name,
    kind: it.kind,
    effect: it.effect,
    stack: it.stack,
    flags: it.flags ? [...it.flags] : undefined,
  };
}

function archivedToBagItem(it: ArchivedItemSnapshot, fallbackIdx: number): BagItemView {
  const num = Number(it.slot.replace('bag', '')) || fallbackIdx + 1;
  return {
    slot: num + 1, // hotbar 2..7
    name: it.name,
    kind: it.kind,
    effect: it.effect,
    stack: it.stack,
    flags: it.flags ? [...it.flags] : undefined,
    isEquipment: false,
  };
}

function extractArchiveTimeline(news: MatchNewsEntry[], playerName: string, maxItems = 7): ReportTimelineEntry[] {
  if (!playerName || !news?.length) return [];
  const quoted = `「${playerName}」`;
  const matched: ReportTimelineEntry[] = [];
  for (const ev of news) {
    if (!ev.text?.includes(quoted) && ev.sender !== playerName) continue;
    matched.push({
      elapsedSec: ev.elapsedSec ?? 0,
      newsType: ev.newsType,
      text: ev.text,
      isFatal: Boolean(ev.newsType && ev.newsType.startsWith('death')),
    });
  }
  if (matched.length <= maxItems) return matched;
  return [matched[0], ...matched.slice(-(maxItems - 1))];
}

function normalizeNpcKills(nk?: NpcTierKillsView): NpcTierKillsView {
  if (!nk) {
    return { minion: 0, hologram: 0, artisan: 0, boss: 0, special: 0, total: 0 };
  }
  const total =
    nk.total ||
    (nk.minion || 0) + (nk.hologram || 0) + (nk.artisan || 0) + (nk.boss || 0) + (nk.special || 0);
  return {
    minion: nk.minion || 0,
    hologram: nk.hologram || 0,
    artisan: nk.artisan || 0,
    boss: nk.boss || 0,
    special: nk.special || 0,
    total,
  };
}

/**
 * Hydrates the shared InvestigationReportView strictly from persisted winner + match archive data.
 * Historical archive views never include 【Ｅ】/【Ｐ】 death commentary.
 */
export function buildVictoryReportFromArchive(
  match: MatchArchiveSummary,
  winner: WinnerActorSnapshot,
  news: MatchNewsEntry[],
  currentUserId?: number,
): InvestigationReportView {
  const isDissolve = match.endingType === 'end7_chaos_dissolve';
  const npcKills = normalizeNpcKills(winner.npcKills);
  const equipment = (winner.equipment ?? []).map(archivedToEquipSlot);
  const bag = (winner.bag ?? []).map((it, idx) => archivedToBagItem(it, idx));
  const manifesto = (winner.manifesto || '').trim() || (winner.motto || '').trim();
  const canEdit = Boolean(currentUserId && winner.userId && currentUserId === winner.userId);

  return {
    kind: isDissolve ? 'dissolve' : 'victory',
    endingType: match.endingType,
    headline: match.endingTitle || endingModeLabel(match.endingType),
    narrative: match.endingReason || '',
    roomId: match.roomId,
    matchId: match.id,
    roomMode: match.mode,
    actorName: winner.name,
    avatar: winner.avatar || 'f_0.gif',
    activeTitleId: winner.activeTitleId,
    activeTitle: winner.activeTitle,
    activeTitleCss: winner.activeTitleCss,
    clubName: winner.clubName || '无社团',
    level: winner.level || 1,
    finalMapName: winner.mapName || '虚拟幻境',
    weatherName: winner.weatherName || '—',
    survivalSec: winner.survivalSec || match.durationSec || 0,
    maxDamage: winner.maxDamage || 0,
    damageDealt: winner.damageDealt || 0,
    damageTaken: winner.damageTaken || 0,
    playerKills: winner.playerKills ?? winner.kills ?? 0,
    npcKills,
    money: winner.money || 0,
    equipment,
    bag,
    timeline: extractArchiveTimeline(news, winner.name, 7),
    comments: [],
    manifesto,
    canEditManifesto: canEdit,
  };
}
